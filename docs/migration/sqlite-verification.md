# EX-009 SQLite configuration and health verification

2026-12-24. Ready for review, uncommitted. EX-008 was approved and committed as
`3caca7f`. This increment verifies existing SQLite integration on canonical
synthetic Django fixtures; it does not map application models, implement domain
writes, migrate schemas or access production. The user's authorization brings
raw transaction/contention/WAL experiments forward from EX-014. That later gate
remains open for mapped-schema/fresh-install acceptance and configuration review.

## Changes and defaults

The proof policy is now named in
[database.go](../../ray-go/app/runtime/database.go), consumed by the DSN builder,
framework configuration and probes. Values remain deliberately conservative
proof defaults, not production settings derived from a representative workload.

| Setting | Policy and rationale |
| --- | --- |
| Maximum open/idle connections | **1/1**, unchanged. Bounds connections/SQLite caches and serializes in-process DB work. Additional connections allow overlapping reads but cannot remove SQLite's single-writer constraint. Tests temporarily exercise two physical connections; the application default is restored. No reserve health pool is added. |
| Busy timeout | **1000ms per connection**, unchanged. Explicitly overrides this driver's otherwise longer default and remains below the probe's two-second budget. Tests exercise the actual wait rather than trusting a config string. Not a final application latency/retry policy. |
| Readiness/startup query budget | **2 seconds**, including waiting for the pool. The query reads `PRAGMA schema_version`; it neither scans the whole DB nor certifies all tables/data. |
| Foreign keys | Explicit **ON on every physical connection**, including replacements. Deferred legacy constraints are tested at commit. |
| Journal mode | **Preserve the existing mode**. The generated Django fixture is DELETE; WAL experiments run only on disposable copies. Startup does not set journal mode or select WAL for production. |
| Synchronous, cache size, page size, checkpoint policy | Preserve driver/database defaults; no memory/durability tuning. Local observations: synchronous=2, cache_size=-2000, page_size=4096, WAL autocheckpoint=1000. These are observations, not a Takin configuration claim. |
| Connection lifetime/idle expiry | Unchanged, no timed churn. Failed/retired connections must reapply DSN pragmas when replaced. |
| Datetime/statement handling | `_timefmt=sqlite`, no prepared-statement cache, unchanged. Basic legacy UTC datetime, NULL, boolean and numeric-decimal reads pass; full model/wire mapping remains EX-010–013. |
| File opening | Guarded existing scratch file, `mode=rw`; no creation/migration. The framework's database identity is now the canonical filename, separate from DSN options. |

The constraints behind these choices are described in SQLite's
[isolation documentation](https://www.sqlite.org/isolation.html). Per-connection
FK initialization must precede transactions; changing it inside a transaction
does not enforce the intended policy. See
[SQLite foreign keys](https://www.sqlite.org/foreignkeys.html). Query actual
pragma values because unsupported pragmas can be ignored, as described in
[SQLite PRAGMA documentation](https://www.sqlite.org/pragma.html).

One connection has a real tradeoff: an occupied connection queues other work,
including readiness. A transaction must pass its own handle to every participating
store rather than acquire the global pool again. Tests distinguish pool queuing
from SQLite lock waits. Representative read/write/media/admin concurrency and
connection-related service memory must inform any later change; these tiny tests
do not establish optimum pool size. Existing EX-008 memory samples stay intact.

## Health correction

The selected driver does not implement `driver.Pinger`; `database/sql.PingContext`
can therefore acquire a connection without doing SQLite I/O. It was insufficient
to detect a held exclusive rollback-journal lock. Startup and readiness now share
a bounded, read-only schema-version probe instead.

Actual HTTP tests verify ready 200 normally, generic JSON 503 under an exclusive
lock, pool exhaustion, draining or a closed pool, and recovery after the lock or
connection hold is released. Liveness stays 200 without taking a DB connection.
Missing/corrupt/refused configured files fail startup before serving; omitted DB
configuration remains explicit live-only mode. Paths, SQL, credentials and raw
driver errors do not appear in health responses or logs.

Caller cancellation is distinct from a probe deadline: Goravel suppresses
rendering once the caller's context is cancelled. Tests require cancellation to
reach the DB and no response body to be rendered, not a fabricated HTTP status
to a disconnected caller. Request logging now uses `status=0, cancelled=true`
when nothing was written, instead of recording an implicit successful 200.

## Canonical fixture and transaction evidence

[Internal test fixture support](../../ray-go/internal/testfixtures/fixtures.go)
runs the existing EX-005 generator with Ray's Python/Django dependencies. It
fails if prerequisites are absent rather than skipping acceptance. Each suite
owns a fresh marked bundle; each experiment receives its own closed-file seed
copy. The helper never copies a live/WAL DB or uses production settings. Cleanup
checks the canonical seed and independent baseline copies remain pristine.

[TestSQLiteConfiguration](../../ray-go/bootstrap/app_test.go) boots the real
Goravel providers against the Django schema. It verifies legacy user/password
representations, identifiers, datetime/decimal/NULL values and the 31-entry
local migration history. Startup/ordinary health checks leave database bytes
unchanged. It also verifies the filename/DSN separation, safe providers/logging,
two simultaneously held physical connections and deterministic connection
replacement. Each connection rejects a real orphan tag at deferred commit and
remains usable after failure.

Goravel ORM transaction tests execute multiple writes through the transaction
handle and exercise callback error, panic and deferred-FK commit failure. The
title change is rolled back; no failed orphan survives, and a later valid
operation succeeds. This verifies transaction mechanics, **not** the future
claim/access/audit domain regressions, which remain specified in the catalog.

[TestSQLiteConnectionIntegrity and TestSQLiteTransactions](../../ray-go/tests/sqlite_test.go)
check schema preservation, integrity/FKs, absence of a Goravel migrations table,
pool queuing, locking, isolation and cancellation on independent fixture copies.
No table/schema migration or production journal change is performed.

## Local observations

Detailed results, source hashes and commands are in
[ex009-evidence.json](ex009-evidence.json). These are correctness/timing observations
on Darwin arm64, Go 1.27.5 and embedded SQLite **3.53.4**, with fixtures generated
by Django 5.2.13 / Python SQLite 3.54.1. They are not throughput benchmarks.

| Experiment | Native observed result |
| --- | --- |
| Held application connection; another query has 80ms deadline | Pool wait ended around 80ms; WaitCount incremented |
| Readiness queued behind the single held connection | Redacted 503 around 2000ms; liveness remained available |
| Exclusive DELETE-journal lock during readiness | Redacted 503 around 1000ms; 200 after release |
| Second writer blocked by an uncommitted writer, DELETE and WAL | SQLITE_BUSY around 1001–1002ms; uncommitted content never visible |
| Same write conflict with 80ms context | Returned around 80–81ms; context expired but driver returned SQLITE_BUSY |
| DELETE-journal reader retaining a snapshot | Writer COMMIT waited around 1001ms then failed BUSY; driver rolled back the transaction |
| WAL reader retaining a snapshot | Writer committed; existing reader retained its earlier view |
| WAL checkpoint with that reader still active | TRUNCATE checkpoint reported busy; one 4152-byte WAL frame remained pinned |
| Reader tries to promote its stale WAL snapshot to a write | BUSY_SNAPSHOT immediately; rollback and a new operation were required |
| Release reader and truncate checkpoint | Checkpoint succeeded; WAL size returned to zero |
| Cancel a transaction after changing the title | No partial change remained; connection could be reused |

When a call fails, inspect its context first: cancellation during this driver's
busy wait may appear as SQLITE_BUSY, not `context.DeadlineExceeded` or INTERRUPT.
Do not classify every BUSY as permission to retry, or retry only the last write.
Any later retry policy must bound the **whole** operation, re-read state and
recheck authorization. No retry mechanism is added here.

WAL's concurrent-reader benefit does not remove writer serialization or pinned
snapshot/checkpoint costs. Its sidecar/backup and same-host filesystem requirements
are documented by [SQLite WAL](https://www.sqlite.org/wal.html). Never copy just
an actively written WAL database's main file as a backup. Use an established
consistent SQLite backup procedure or a verified offline/checkpointed procedure;
recovery/deployment rehearsal remains required. No backup tool or persistent
checkpoint worker is introduced by this increment.

## Verification and retained gates

From `ray-go/`, using the same Go SDK and temporary caches recorded in EX-008:

```sh
CGO_ENABLED=0 go test -mod=readonly ./... -count=1 -v
CGO_ENABLED=1 go test -race -mod=readonly ./... -count=1 -v
go vet ./...
./scripts/build-linux.sh amd64 /tmp/ray-ex009-linux
./scripts/build-linux.sh arm64 /tmp/ray-ex009-linux
```

Both suites passed **12 named top-level tests** plus subtests; vet and both
CGO-free Linux cross-builds passed. Native tests include actual boot/health/
SIGTERM and bounded refusal of missing/corrupt/production-path configuration.
Linux execution is still unverified. No dependency pin changed; EX-008's scan
and memory reports remain historical baseline evidence, not a new scan or memory
measurement for this increment.

EX-009 is complete and ready for review; G2 remains open. EX-010–013 must map
identities/relations and establish legacy/fresh schemas. EX-014 must reuse these
raw SQLite tests against those completed baselines, review journal policy and
close the remaining G2 acceptance checks, including Django deletion semantics.
EX-006 and EX-007 remain required before EX-015, and comparable measurement
remains EX-020. No tuning decision or 30 MiB acceptance gate is introduced.
D9 stays deferred. Next: EX-010 (small), legacy user/group/token storage mapping.
