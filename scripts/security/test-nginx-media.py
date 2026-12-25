"""Exercise the candidate with synthetic files on a local, isolated nginx."""
import pathlib
import re
import shutil
import socket
import subprocess
import tempfile
import time
import urllib.error
import urllib.request

nginx = shutil.which("nginx")
if not nginx:
    raise SystemExit("BLOCKED: nginx executable is not installed on this test host")

root = pathlib.Path(__file__).resolve().parents[2]
candidate = (root / "nginx/media-containment-candidate.conf").read_text()
site = (root / "nginx/nginx-production.conf").read_text()
pattern = r"location\s+\^~\s+/media/\s*\{[^{}]*\}"
normalize = lambda value: re.sub(r"\s+", " ", value).strip()
candidate_block = re.search(pattern, candidate)
site_block = re.search(pattern, site)
assert candidate_block and site_block, "candidate media location missing"
assert normalize(candidate_block.group()) == normalize(site_block.group()), "site and candidate differ"
with tempfile.TemporaryDirectory(prefix="ray-media-nginx-") as temp:
    base = pathlib.Path(temp)
    (base / "objects").mkdir()
    (base / "media").mkdir()
    (base / "logs").mkdir()
    (base / "objects/synthetic.jpg").write_bytes(b"synthetic-image")
    (base / "media/synthetic.jpg").write_bytes(b"synthetic-private-image")
    with socket.socket() as sock:
        sock.bind(("127.0.0.1", 0))
        port = sock.getsockname()[1]
    config = f"""daemon off;
error_log stderr;
pid {base}/nginx.pid;
events {{ worker_connections 32; }}
http {{
  access_log off;
  client_body_temp_path {base}; proxy_temp_path {base};
  fastcgi_temp_path {base}; uwsgi_temp_path {base}; scgi_temp_path {base};
  server {{ listen 127.0.0.1:{port}; root {base};
    {candidate}
    location ~ \\.jpg$ {{ root {base}; }}
  }}
}}
"""
    config_path = base / "nginx.conf"
    config_path.write_text(config)
    subprocess.run([nginx, "-t", "-p", temp, "-c", str(config_path)], check=True)
    proc = subprocess.Popen([nginx, "-p", temp, "-c", str(config_path)], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    try:
        for _ in range(100):
            try:
                with socket.create_connection(("127.0.0.1", port), timeout=0.1):
                    break
            except OSError:
                time.sleep(0.05)
        else:
            raise RuntimeError("synthetic nginx did not start")
        for method in ("GET", "HEAD"):
            for suffix in ("/media/synthetic.jpg", "/media/thumbnails/example.jpg", "/media/people/example.jpg"):
                try:
                    urllib.request.urlopen(urllib.request.Request(f"http://127.0.0.1:{port}{suffix}", method=method))
                    raise AssertionError("local media request was allowed")
                except urllib.error.HTTPError as e:
                    assert e.code == 404
                    assert "no-store" in e.headers.get("Cache-Control", "")
        with urllib.request.urlopen(f"http://127.0.0.1:{port}/objects/synthetic.jpg") as response:
            assert response.read() == b"synthetic-image"
        print("synthetic nginx media-denial and unrelated-object tests passed")
    finally:
        proc.terminate()
        proc.wait(timeout=10)
