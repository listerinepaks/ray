# Ray Goravel backend

EX-008 foundation: health-only HTTP application. No Ray domain endpoint,
authentication, administrative frontend, schema migration or background service
is enabled. Existing Django/deployment files are unchanged.

Requires the pinned **Go 1.27.5** toolchain; `go.mod` declares the providers'
minimum Go 1.26.10. Module versions and checksums are committed. The approved
Goravel framework/Gin/SQLite pins remain **v1.19.0**. Use `-mod=readonly` for
verification/builds and review intentional dependency updates separately.

## Run locally

From `ray-go/`, supply a 32-byte `APP_KEY` through the environment or a local
`.env` based on `.env.example`. A test-only example for a disposable shell:

```sh
export APP_KEY=synthetic-only-key-0000000000000
go run .
```

The application binds `127.0.0.1:8092`. Process environment takes precedence
over `.env`, then `config/.env`, matching Quickmill. Parsing/key validation runs
before framework boot; parser errors do not print contents. No secrets are
generated into source. Only `APP_ENV=local|testing` and literal loopback addresses
are accepted. Production startup is deliberately unavailable until the deployment
workstream establishes its safeguards. No command-line Artisan/migration entrypoint
is exposed; this binary starts the HTTP server only.

| Configuration | Default / validation |
| --- | --- |
| `APP_KEY` | Required, exactly 32 bytes; framework key requirement even in health-only mode |
| `APP_ENV` | `local`; `testing` also supported |
| `APP_DEBUG` | false; true/debug request dumps refused |
| `APP_HOST`, `APP_PORT` | `127.0.0.1`, `8092`; loopback IP and port 1–65535 |
| `DB_DATABASE` | Empty means no database connection, readiness 503 |
| `RAY_SHUTDOWN_TIMEOUT` | `5s`, bounded to 1–30 seconds |

`GET /health/live` returns 200 with build identity. `GET /health/ready` returns
200 only after a bounded read-only SQLite schema-version query while accepting work, otherwise a
redacted JSON 503. Both support HEAD, set no cookies and perform no session work.
Unmatched routes return JSON 404; they never fall through to an SPA.

To use EX-005 fixtures, generate the bundle from the repository root using the
[fixture instructions](../docs/migration/fixtures.md), then set the absolute path
to its **Goravel copy**:

```sh
export DB_DATABASE=/tmp/ray-migration/fixtures/goravel/db.sqlite3
go run .
```

Only existing regular SQLite files beneath `/tmp/ray-migration/`, the OS temp
directory's `ray-migration/`, or the checkout's `.migration-artifacts/` are allowed.
Missing files, arbitrary paths, symlink components, hard links, in-memory names,
remote/file-URI options, and `seed`/`django` copy paths are refused. Normal absolute
paths and local `file:///absolute/path?mode=rw` URIs are accepted. Supplied pragmas
are forbidden; the application constructs its own DSN with `mode=rw`, per-connection
foreign keys, a provisional 1000ms busy timeout and SQLite datetime formatting.
OS aliases such as macOS `/tmp` are normalized. Directory ownership still needs
to be trusted: this is not protection against a hostile local actor racing path
checks. No database is created, migrated, switched to WAL or otherwise mutated
at startup. Scratch directories/files are created by fixture/test tools only.

The pool starts at one open/idle connection. That is a bounded proof default,
not a verified production contention/memory setting. EX-009's
[SQLite evidence](../docs/migration/sqlite-verification.md) covers canonical
schema, per-connection settings, rollback/locking/WAL experiments and health
failures. EX-014 retains mapped/fresh-schema acceptance and journal-policy review.
Public and admin writes must
later use atomic domain services; no such mutations are implemented here.

## Architecture and operational behavior

| Path | Responsibility |
| --- | --- |
| `main.go` | Environment preflight, boot, listener ownership and exit status |
| `config/` | Typed validated inputs and explicit framework configuration |
| `bootstrap/` | Minimal providers, database pool and application assembly |
| `routes/` | Transport registration only |
| `app/http/controllers/` | Health HTTP response translation |
| `app/http/middleware/` | Safe request metadata/logging and outer panic boundary |
| `app/runtime/` | SQLite target guard and bounded HTTP lifecycle |
| `app/models/` | Explicit legacy identity/moment records, calendar/decimal values and redacted credentials |
| `app/identity/` | Read-only identity/group/permission/token persistence; no authentication/authorization policy |
| `app/moments/` | Raw moment/relationship reads; no authorization or reconciliation |
| `app/notifications/` | Raw notification/device reads; credential-safe tokens, no visibility/delivery/lifecycle policy |
| `app/observability/` | JSON logging and safe framework-log channel |

Identity storage is implemented and fixture-tested; it is not wired into HTTP
authentication. Future domain services/stores/models belong under `app/` as actual
behavior is implemented. Follow [repository instructions](../AGENTS.md) and
[implementation conventions](../docs/migration/implementation-conventions.md).
There are no placeholder models, repositories, generic base classes or shared
packages. D9 remains deferred; this scaffold chooses no administrative toolkit.

[EX-010 identity evidence](../docs/migration/identity-storage.md) covers all eight
explicit identity tables, flag/permission separation, credential redaction and
byte-identical database state after reads. Password hashes/native keys remain
opaque stored values. Use explicit HTTP DTOs and never log `Credential.Reveal()`
or its raw SQL driver value. Existing stored tokens are not yet authenticated by
the app; that proof remains EX-015 behind the retained resource/schema gates.

[EX-011 moment storage evidence](../docs/migration/moment-storage.md) covers eight
additional tables and byte-identical read state. `StoredMomentAccess` is raw data,
not a valid-permission or explicit-grant assertion: legacy storage has no reliable
grant provenance. Authorization/reconciliation remain separate future increments.

[EX-012 notification/device evidence](../docs/migration/notification-storage.md)
covers recipient ordering, read state, nullable historical references and opaque
push-token preservation/redaction. These records are not response DTOs; a stored
notification never establishes content access. No read marks, device updates or
push sends occur. [PROV-001](../docs/migration/access-provenance.md) must be resolved
before reconciliation or production access-data transformation.

Seven explicit providers: log, validation, view, database, SQLite, route and Gin.
Validation/view are Gin provider dependencies. Goravel also registers its base
config/console/process providers. No session/auth/cache/queue/scheduler/mail/Redis/
gRPC/telemetry provider is registered. Transitive packages in the module graph
do not imply these services are running.

The pinned Gin provider installs maintenance/CORS/TLS/async timeout middleware
by default; the health-only scaffold explicitly replaces that stack. This avoids
unneeded facades and session/maintenance dependencies. Set recovery **before**
route registration: this version's recovery setter rebuilds the engine. HTTP
tests verify the live engine, not just the global route inventory. Later browser
origins/CSRF/middleware require their own compatibility increments.

The Goravel route handler is served by an explicitly owned `net/http.Server`
instead of `app.Start()`. Framework runners and Artisan commands are disabled.
This keeps header/read/write/idle timeouts and shutdown exit status explicit,
without a second HTTP listener. SIGINT/SIGTERM use the framework context, mark
readiness unavailable, stop accepts, drain bounded in-flight requests, then close
the shared ORM pool and framework. Expired drain forces connection closure and
returns nonzero. In-flight success and forced deadline are tested independently.

JSON logs go to stderr for eventual journald collection. Request logs contain
generated request ID, allowlisted operation/method, status and duration, excluding
raw URLs/query strings, headers, bodies and panic values. Framework log entries
are reduced to level plus `framework_event`; raw messages/SQL/context are dropped
until a reviewed field-level projection exists. This intentionally limits raw
framework debugging detail. Application boundaries emit safe actionable codes.
No remote error reporter is installed, and no inherited Sentry endpoint is used.
No profiling/public debug endpoints or GC/memory-limit tuning are enabled.
Cancelled callers for which no response was rendered are logged with status 0
and `cancelled=true`; that value is a log marker, not a wire HTTP status.

## Verify and build

```sh
go mod verify
CGO_ENABLED=0 go test -mod=readonly ./... -count=1 -v
go vet ./...
CGO_ENABLED=1 go test -race -mod=readonly ./... -count=1 -v
go build -mod=readonly ./...
./scripts/build-linux.sh amd64 /tmp/ray-go-build
./scripts/build-linux.sh arm64 /tmp/ray-go-build
```

Canonical integration tests require this full Ray checkout and Python with its
Django dependencies (`.venv/bin/python` preferred, otherwise `python3`). They
generate new EX-005 bundles and never silently skip missing prerequisites. The
application itself has no Python runtime dependency. Direct fixture file copying
is limited to the closed immutable DELETE-journal seed; never copy a live WAL DB.

Tests use synthetic scratch databases and temporary loopback listeners; the
process test builds a CGO-free binary and checks HTTP plus SIGTERM. Race tests
need a supported native C toolchain; the SQLite deployment driver remains
CGO-free. Use normal optimized binaries for resource work, never race binaries.
Linux builds target amd64/v1 or arm64/v8.0, use trimpath, fixed version/commit
ldflags and no automatic VCS stamping/build ID, and emit SHA-256 sidecars.
`GO` selects the Go executable. `BUILD_VERSION`/`BUILD_COMMIT` may supply a fixed
reviewed identity; otherwise the script records HEAD with a dirty suffix.
Reproducibility is for identical inputs and pinned toolchain, not changing HEAD.

The app's current security scan uses `govulncheck v1.11.0`, querying the public
Go vulnerability database. Install/use that pinned tool separately from the app:

```sh
go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 -format=json ./...
```

See [EX-008 evidence](../docs/migration/scaffold.md) for actual results, source
hashes, scope limits, preliminary native process RSS and remaining Linux/Takin
runtime, service accounting and full workload requirements. The optional
`scripts/idle-smoke.py` samples only a child scaffold process; it does not replace
EX-006/007/020 or establish a Django memory saving.
