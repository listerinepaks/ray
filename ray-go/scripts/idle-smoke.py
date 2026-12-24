#!/usr/bin/env python3
"""Local scaffold process-RSS sample, deliberately not EX-006's resource protocol."""

import argparse
import hashlib
import http.client
import json
import os
from pathlib import Path
import platform
import signal
import socket
import statistics
import subprocess
import tempfile
import time


def get(port, path):
    connection = http.client.HTTPConnection('127.0.0.1', port, timeout=1)
    try:
        connection.request('GET', path)
        response = connection.getresponse()
        response.read()
        return response.status
    finally:
        connection.close()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--binary', required=True, type=Path)
    parser.add_argument('--output', required=True, type=Path)
    parser.add_argument('--database', default='', help='Optional isolated SQLite copy; app validates its path')
    args = parser.parse_args()
    binary = args.binary.resolve(strict=True)
    with socket.socket() as reservation:
        reservation.bind(('127.0.0.1', 0))
        port = reservation.getsockname()[1]
    environment = dict(os.environ, APP_ENV='testing', APP_DEBUG='false',
                       APP_HOST='127.0.0.1', APP_PORT=str(port), DB_DATABASE=args.database,
                       RAY_SHUTDOWN_TIMEOUT='2s')
    # Exactly 32 bytes, public test-only value; no ambient .env in the empty cwd.
    environment['APP_KEY'] = 'k' * 32
    started = time.monotonic()
    with tempfile.TemporaryDirectory(prefix='ray-empty-cwd-') as working, tempfile.TemporaryFile() as logs:
        process = subprocess.Popen([str(binary)], cwd=working, env=environment, stdout=logs, stderr=logs)
        samples = []
        try:
            deadline = time.monotonic() + 10
            while time.monotonic() < deadline:
                if process.poll() is not None:
                    raise RuntimeError('scaffold exited before health became available')
                try:
                    if get(port, '/health/live') == 200:
                        break
                except OSError:
                    pass
                time.sleep(0.02)
            else:
                raise RuntimeError('health deadline exceeded')
            ready = get(port, '/health/ready')
            if ready != (200 if args.database else 503):
                raise RuntimeError('unexpected readiness status')
            time.sleep(1)  # Short settling period; not a formal warm-up protocol.
            for _ in range(10):
                if process.poll() is not None:
                    raise RuntimeError('scaffold exited while sampling')
                rss = int(subprocess.check_output(['/bin/ps', '-o', 'rss=', '-p', str(process.pid)], text=True).strip())
                samples.append({'elapsed_s': round(time.monotonic()-started, 3), 'rss_kib': rss})
                time.sleep(0.5)
            process.send_signal(signal.SIGTERM)
            if process.wait(timeout=4) != 0:
                raise RuntimeError('shutdown returned nonzero status')
        finally:
            if process.poll() is None:
                process.kill()
                process.wait()
    result = {
        'scope': 'Preliminary local scaffold process RSS only; not a Django comparison or service-accounting result',
        'host': {'os': platform.system(), 'release': platform.release(), 'architecture': platform.machine()},
        'binary_sha256': hashlib.sha256(binary.read_bytes()).hexdigest(),
        'database': 'isolated SQLite connection' if args.database else 'disabled; empty framework',
        'workload': 'startup liveness/readiness probes, one second settling, ten RSS samples 0.5s apart, no requests during sampling',
        'metric': 'ps process RSS KiB', 'samples': samples,
        'rss_mib': {'minimum': min(s['rss_kib'] for s in samples)/1024,
                    'median': statistics.median(s['rss_kib'] for s in samples)/1024,
                    'maximum_sample': max(s['rss_kib'] for s in samples)/1024},
        'sigterm_exit': 0,
        'limitations': ['Single short macOS/native run; caches uncontrolled', 'No sustained/peak/media/admin workloads',
                        'RSS includes shared/file-backed memory; no systemd accounting or Go heap attribution',
                        'GOGC/GOMEMLIMIT inherited defaults unless recorded in runtime_environment'],
        'runtime_environment': {key: environment.get(key, 'unset') for key in ['GOGC', 'GOMEMLIMIT', 'GOMAXPROCS']},
    }
    args.output.write_text(json.dumps(result, indent=2)+'\n')
    print(json.dumps({'result': 'PASS', 'output': str(args.output), 'rss_mib': result['rss_mib']}))


if __name__ == '__main__':
    main()
