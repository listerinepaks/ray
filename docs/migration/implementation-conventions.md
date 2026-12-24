# Implementation conventions

EX-004; ready for review. Applies to future `ray-go/`, with dependency choices in
[decisions](decisions.md) and evidence in [Quickmill reuse](quickmill-reuse.md).
This specifies boundaries rather than creating packages or an application.

## Transport, domain and persistence

Use thin controllers and explicit request/response DTOs. Requests distinguish
omitted fields from explicit null/empty collections. Validation reports the
catalogued status and error structure without relying on Gin/GORM defaults.
Bind allowlisted fields only; authenticated identity, ownership, permissions,
audit actor and server timestamps come from trusted server context. Preserve
dates, decimal strings, pagination and ordering through explicit serializers.

Use application domain services for both public and admin operations. Services
take `context.Context`, an explicit actor and narrow consumer-owned store/clock/
media/notifier interfaces; they do not depend on HTTP contexts or global facades.
Wire concrete implementations at bootstrap. Keep policy functions independently
testable; authorization-sensitive reads and writes use the same transaction when
state can change. Authentication establishes identity; authorization checks each
resource and action. Staff admission never implies all administrative privileges.
Recheck visibility for notifications and nested resources, including deletion.

Stores map explicit legacy table/column names and nullable types. No default
`gorm.Model`, soft deletion, automatic timestamps or AutoMigrate. GORM query
construction stays in stores; never expose unrestricted queries to controllers.
Avoid a universal repository interface: use operation-specific boundaries such
as identity lookup and transactional sharing reconciliation. Preserve database
identifiers and enforce uniqueness/integrity with existing constraints plus
explicit legacy deletion/relationship behavior.

## Mutations, security and attribution

One service operation owns one atomic unit of work. Pass its transaction handle
to every participating store; never accidentally fall back to the global DB.
Validate before side effects and perform state-dependent checks inside the unit.
Reconcile both old and new derived grants on identity/relationship changes,
retaining unrelated explicit grants. An error must leave no claims, grants,
notifications or audit records from a failed operation. External push/media
effects cannot roll back with SQLite: stage/clean up files explicitly and send
after commit, with recorded failure semantics. Do not introduce an outbox service
for the read-only proof or promise durable delivery without implementing it.

Administrative mutations use the same services with distinct action permissions.
Persist basic change attribution atomically with successful changes: actor ID,
action, resource type/ID, timestamp and safe field-level summary. Preserve useful
attribution if the actor/resource is later deleted. Never include passwords,
token keys, session/CSRF cookies, secrets or full request bodies in summaries.
Token lists/history expose safe metadata and a non-secret reference; revocation
must not log the credential. If token issuance is needed, define a deliberate
one-time credential response in its owning increment. Historical Django log
projections must redact keys; retain restricted evidence for separately approved
exposure review. D2/D4–D7 define remaining product policies; D9 remains deferred.

Ordinary writes cannot bypass these services. Exceptions are versioned schema
migrations, deterministic fixture generators and documented maintenance/repair
commands with dry-run/verification and explicit target guards. No production
repair or Django fix is authorized by these conventions.

## Configuration and operations

Register only providers required by the actual dependency graph, following
Quickmill's explicit setup. Do not enable queue, Redis, gRPC, mail, scheduler or
browser-session providers merely because a template includes them. Validate any
transitive provider requirements by booting the app in EX-008. Retain Go's
standard layout conventions inside Goravel's app/config/routes structure; place
domain services/stores under app packages without inventing a shared framework.

Document configuration defaults, required values and bounds in an example file.
Use framework `APP_*`/`DB_*` names where appropriate and `RAY_*` for application
policy. Fail closed on missing/invalid secrets or database targets. Before opening
SQLite, normalize file URIs, resolve symlinks and canonical paths, reject unsafe
targets and require the expected existing file outside explicit fixture creation.
Do not silently create an empty replacement database or migrate on server startup.
Proof/testing must reject the known live path and production-configured targets;
an allowlisted scratch root is stronger than a single blocked filename.

Structured logs carry request ID, operation, status, duration and safe error code.
Exclude credentials, raw request bodies, signed media URLs, DSNs and bound SQL
parameters. Configure parameterized/redacted ORM logging and sanitize panic/error
reporting. Test redaction with synthetic sentinel secrets. Keep secrets out of
source and fixture output intended for publication.

Health endpoints are stateless and precede session middleware. Readiness checks
the DB with a bounded deadline (start at Quickmill's two seconds); liveness must
not depend on an external network. Do not route failed API/health requests to an
SPA fallback. On shutdown stop accepting work, drain with a bounded timeout,
cancel background work and close the DB. Preserve systemd/nginx and record build
version/commit/checksum; verify Type/stop-timeout compatibility in deployment work.

Bound upload bytes, decoded image pixels, thumbnail concurrency, temporary files,
DB connections, goroutines and background queues. Stream where supported; measure
decode allocations rather than equating streaming uploads with bounded image
memory. Propagate cancellation and backpressure. Heap profiling is development
only, explicit opt-in and loopback-only, never an nginx/public route. Production
builds disable it. Measure whole-service memory separately from heap; decide
GOGC/GOMEMLIMIT only after controlled evidence. Do not change system limits to
make an idle measurement look smaller while workloads fail.

## Verification conventions

Use standard `testing` plus selected Testify where it improves clarity. Name
tests for behavior; keep contract IDs in cases/subtests for traceability. Derive
fixtures from the machine-readable [89-case catalog](api-contracts.json), not
production exports. Fix clocks and identifiers, and isolate DB/media per test.
Use file-backed SQLite for connection/locking tests: in-memory tests alone cannot
prove this deployment's behavior. Verify per-connection FK violations, rollback,
busy/cancellation behavior, schema/deletion integrity and concurrent operations
in the increments that implement them. Bound retry time and count.

Differential tests run Django and Go against separate copies of the same fixture;
never share a writable database between servers. Compare status, shape, nulls,
ordering, authorization and persisted effects. Legacy observations and target
security corrections are distinct oracles: an intentional difference requires
a catalog reference and target regression, not unexplained parity suppression.
Mocks are suitable for push/clock boundaries; database semantics need actual
SQLite. Unimplemented target test names in the catalog are not passing tests.

Once `ray-go/` exists, use scoped `go test ./path -run '^TestName$' -count=1`
during increments; run `go test ./...`, `go vet ./...`, normal build and the
applicable compatibility suite at milestones. Run `CGO_ENABLED=1 go test -race
./...` on a supported development/CI host with C toolchain; race instrumentation
does not require choosing a CGO database driver. Deployment/resource evidence uses
the normal `CGO_ENABLED=0` build, never a race binary. Verify clean-checkout build
and `govulncheck ./...` after scaffolding; record findings rather than suppressing
them. These commands are future app checks, not EX-004 results.

## Reuse boundaries

Candidates for later shared packages include bootstrap/config guards, redaction,
health, testing helpers and deployment conventions once a second real consumer
confirms their API. Ray's sharing, claiming, moments and notification policies
remain application code. Define narrow seams now; extract only demonstrated
common behavior with tests for both applications. Do not create base controllers,
generic permission engines, admin DSLs or a multi-app platform preemptively.
Required admin workflows/attribution inform later design without selecting a
frontend or toolkit in this increment.
