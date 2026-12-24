# EX-008 Goravel application scaffold

2026-12-24; ready for review, uncommitted. EX-005 was approved and committed as
`c7c9de8`. Its reported verification was accepted without independent inspection.
The application is in [ray-go/](../../ray-go/README.md), module `ray/ray-go`.
No Django application or deployment files were changed and no production host,
database or configuration was accessed.

## Acceptance gates and authorized scope

EX-008's recorded prerequisite is EX-004, which is complete and committed.
G1's D1/P4 prerequisites are also complete. EX-005 is additionally complete.
Proceeding directly to scaffolding therefore waives **no required gate**.

The user's EX-008 authorization explicitly adds health, SQLite registration and
isolation, shutdown, vulnerability scanning and preliminary idle sampling. These
foundation pieces overlap the original EX-009 card; they are recorded here
rather than counted as an independently authorized/completed EX-009 increment.

| Increment / gate | Current disposition |
| --- | --- |
| EX-006 resource protocol/collector | Not started, not authorized; prerequisites EX-003/005 satisfied |
| EX-007 controlled Django baseline | Blocked on EX-006 and selection of an isolated comparable Linux host; no host selected |
| EX-008 / G1 foundation | Completed evidence below; ready for review |
| EX-009 configuration/health verification | Not executed as a separate increment; extend the foundation's focused failure/deadline/configuration checks, avoiding duplicate scaffolding |
| EX-010–014 / G2 | Schema mappings, baseline migrations, per-connection integrity, contention/transactions remain outstanding |
| EX-015 native token proof | Still requires EX-007 **and** EX-014; no dependency changed |
| EX-019/020/021 | Differential compatibility, same-host service memory comparison and milestone review still required |
| D9 | Administrative frontend/shared toolkit remains deferred |

G1 is complete as a runnable tested foundation. G2/E1/E2 and broader P3 decisions
are not closed by scaffolding. No domain route or authentication is implemented.
The mandatory administrative replacement and attribution requirements remain.

## Implementation and decisions

Framework/Gin/SQLite remain pinned to approved **v1.19.0**, toolchain **1.27.5**,
minimum Go **1.26.10**. `go.mod`/`go.sum` preserve exact selections; direct dotenv
and test SQLite imports are recorded explicitly after tidy. No shared framework
or new persistent service was added. Models/services/stores will appear only as
real domain behavior is implemented, following the documented app boundaries.

Verified Quickmill patterns informed environment precedence, explicit providers,
bootstrap, controlled database targets and reproducible build identity. Ray uses
SQLite-specific safeguards instead of PostgreSQL settings. Configuration is
validated before boot, only local/testing loopback serving is permitted, and no
Artisan arguments or startup migrations are exposed. Empty DB configuration is
an explicit no-connection mode: live 200, ready 503. Configured targets must be
existing scratch SQLite files; seed/Django copies and live/arbitrary targets are
refused. Normal startup/readiness do not change database bytes in the test.

The ORM uses the registered official SQLite provider, one bounded connection,
explicit foreign keys/timeout/datetime DSN settings and `mode=rw` to prohibit
implicit creation. No journal mode is changed. This establishes actual provider
wiring, not full legacy-schema/transaction correctness or a final pool policy.

Two pinned-provider details were established by runtime tests:

- Default Gin middleware includes maintenance handling that expects additional
  HTTP facades. The health-only app explicitly replaces that stack instead of
  registering otherwise unused services. Its own HTTP server and readiness
  controller supply bounded deadlines. Browser/CORS/CSRF middleware remains later
  work; this is not a reusable browser-security configuration.
- The Gin recovery setter rebuilds the engine. Recovery is therefore configured
  before route registration; tests exercise the actual HTTP engine so a route
  inventory cannot mask lost registrations.

The standard HTTP server wraps Goravel's route handler to make transport timeouts,
drain behavior and failure exit status explicit. Framework runners are disabled,
so there is only one listener. Shutdown marks readiness unavailable, stops accepts,
drains requests and closes the DB; expired drain forces closure and returns an
error. Structured logs are stateless and contain safe metadata/codes. Raw URLs,
request bodies, headers, SQL parameters and panic values are excluded. Framework
events deliberately lose raw message/context detail pending a reviewed safe
projection. No remote error reporter or profiler is enabled.

## Verification performed

Machine-readable [evidence and source hashes](ex008-evidence.json) preserve the
actual tested source, scanner configuration and binary checksums. Commands from
`ray-go/` used Go at `/Users/jwright/sdk/go/bin/go`, with `GOTOOLCHAIN=local`,
`GOCACHE=/tmp/ray-ex004-cache`, `GOMODCACHE=/tmp/ray-ex004-modcache` and
`GOPATH=/tmp/ray-ex004-gopath`. Downloads/scans and loopback tests required
approved sandbox escalation; no production access was involved.

| Check | Result |
| --- | --- |
| `CGO_ENABLED=0 go test -mod=readonly ./... -count=1 -v` | PASS, eight named top-level tests plus configuration/process subtests |
| `CGO_ENABLED=1 go test -race -mod=readonly ./... -count=1 -v` | PASS, same eight tests; no race reported |
| `go vet ./...`, `go mod verify` | PASS; all modules verified |
| Clean source copy with no `.env`, Git metadata or build artifacts | Readonly build and real process boot/health/SIGTERM test passed |
| Linux build script, amd64/v1 and arm64/v8.0, `CGO_ENABLED=0` | PASS; both statically linked ELF executables |
| Repeat amd64 build with identical source/toolchain/identity | PASS, byte-identical SHA-256 |
| `govulncheck v1.11.0 -format=json ./...` | Exit 0, no reported findings; public `vuln.go.dev` source scan |
| EX-005 fixture `--check` after SQLite-connected runs | PASS; pristine synthetic copies/seed and integrity retained |

Tests cover process boot in empty and SQLite modes, GET health/status/no cookies,
safe 404/panic response, configuration/env precedence, refused paths/URIs/links,
bounded connection settings, closed-pool readiness failure, credential/panic/SQL
log suppression, real SIGTERM exit, in-flight drain and forced drain deadline.
The process test consumes response bodies and closes idle client connections;
separate server tests hold an actual request open during drain.

The dependency scan reports no findings for this source graph; it does not
certify the application secure or remove the need to scan future dependencies.
Large transitive framework packages remain in the graph even when no matching
provider/service runs. No application pin was silently upgraded to obtain this
result. Raw scan/test logs remain in `/tmp`; durable summary/hashes are linked.

## Preliminary idle memory, not comparative evidence

Normal stripped CGO-free **Darwin arm64** binary, Go 1.27.5. Each local run made
startup liveness/readiness probes, settled for one second, then took ten `ps` RSS
samples 0.5 seconds apart without application requests. SIGTERM exited 0. No
GOGC/GOMEMLIMIT/GOMAXPROCS override was set; environment details are recorded.

| Mode | Median process RSS | Evidence |
| --- | --- | --- |
| Empty framework, database disabled | **32.47 MiB** | [Raw short-run samples](ex008-idle-empty.json) |
| Same scaffold, one synthetic SQLite connection | **34.41 MiB** | [Raw short-run samples](ex008-idle-sqlite.json) |

Reproduce with a normal native build and `ray-go/scripts/idle-smoke.py --binary
/absolute/native/binary --output /tmp/idle.json`, optionally specifying the
synthetic Go database copy using `--database`. This helper is intentionally not
the resource collector/protocol planned in EX-006.

These are single short macOS process-RSS readings, with uncontrolled cache/host
conditions. They do not measure systemd service memory, sustained load, true
peak/recovery, uploads/thumbnails, full domain/admin behavior or Go heap alone.
Do not subtract them from Django's historical 74.35 MiB MemoryCurrent, claim a
saving, or treat them as success/failure against the provisional 30 MiB target.
No GC tuning or driver reassessment follows from these numbers alone.

Linux compilation is verified; Linux execution, Takin architecture/permissions,
systemd/nginx integration, deployment recovery and comparable service memory are
not. Production startup remains disabled in this scaffold. The next recommended
increment is EX-009 (medium), retaining EX-006/007 and all proof gates above.
Stop here for review.
