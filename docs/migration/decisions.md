# Ray Goravel implementation decisions

EX-004, 2026-12-23: approved and committed as `3f946ad`.
EX-008, 2026-12-24: [scaffold/runtime evidence](scaffold.md) added with the
approved pins unchanged. Health-only app ready for review; Linux execution,
Takin/deployment and comparative memory remain unverified.
EX-008 is now approved/committed as `3caca7f`. EX-009's
[SQLite/health evidence](sqlite-verification.md) verifies canonical raw SQLite
behavior and retains pool 1/1, 1000ms busy timeout and inherited journal mode.
Readiness now performs a real bounded DB read instead of Ping alone. No memory
tuning or final WAL decision; full mapped/fresh-schema and Linux workload gates
remain open. Dependency pins are unchanged.
Owner: migration implementer for technical choices; user for unresolved product
policies. [Authoritative decisions](../goravel-migration-plan.md#decisions-to-resolve-during-discovery)
remain controlling. This document records D1 and conventions, not resolution of
D2, D4–D7 or deferred D9. D3 is settled; D8 remains optional follow-up.

## D1: reuse structure, pin a supported dependency set

Use [EX-001's verified Quickmill reference](quickmill-reuse.md) for explicit
provider registration, narrow authentication/storage boundaries, legacy table
mapping, isolated database guards, health checks and build provenance. Do not
copy its PostgreSQL provider, sessions, domain policy or memory assumptions.

Selected pins for EX-008:

| Component | Selection | Evidence / constraint |
| --- | --- | --- |
| Go language minimum | `1.26.10` | Gin 1.19 manifest minimum |
| Build toolchain | `go1.27.5` | Gin toolchain; installed SDK locally verified |
| `github.com/goravel/framework` | `v1.19.0` | Official stable release, published 2026-12-21 |
| `github.com/goravel/gin` | `v1.19.0` | Aligned provider release |
| `github.com/goravel/sqlite` | `v1.19.0` | Official SQLite provider |
| `gorm.io/gorm` | `v1.31.2` | Selected SQLite provider requirement |
| `github.com/stretchr/testify` | `v1.12.1` when tests need it | Gin's test dependency; prefer standard testing where sufficient |
| SQLite engine/adapter (transitive) | ncruces `v0.35.5`, gormlite `v0.34.0`, wasm/v6 `v6.2.35304` | Resolved disposable graph; do not override independently without checks |

Sources: pinned [framework manifest](https://github.com/goravel/framework/blob/v1.19.0/go.mod),
[Gin manifest](https://github.com/goravel/gin/blob/v1.19.0/go.mod),
[SQLite manifest](https://github.com/goravel/sqlite/blob/v1.19.0/go.mod),
[release](https://github.com/goravel/framework/releases/tag/v1.19.0).
Retain exact module versions/checksums in the eventual app; no `@latest` in its
setup recipe. This selects dependencies, not an unverified starter template.
EX-008 must verify bootstrap, build, configuration and provider runtime wiring.

### Why diverge from Quickmill's 1.18.1 pins?

Quickmill's structural conventions are verified; freezing its older dependency
graph is not required. Framework 1.18.1 and 1.18.2 retain OpenTelemetry log SDK
0.20.0. Version 1.19.0 selects SDK/log 1.48.0 and log exporters 0.24.0, beyond the
affected version ranges in [GO-2026-6974](https://pkg.go.dev/vuln/GO-2026-6974)
and [GO-2026-6508](https://pkg.go.dev/vuln/GO-2026-6508). These are dependency
selection findings, not proof of exploitability in Ray or Quickmill. The newer
release has limited field history; exercise its actual boot and behavior in
EX-008 onward. A full application `govulncheck ./...` remains required after
scaffolding; this increment did not establish a vulnerability-free graph.

## SQLite driver decision: official CGO-free provider for the proof

| Alternative | Merits | Costs / verification | Disposition |
| --- | --- | --- | --- |
| Official provider 1.19 / ncruces | Supported framework integration, CGO-free builds; local SQL/transaction smoke passed | Sandboxed engine has per-connection memory cost; Linux workload evidence absent | Selected for compatibility proof; production suitability measured, not assumed |
| CGO / mattn via GORM SQLite | Native SQLite; meaningful memory/performance comparator | Requires adapted Goravel driver integration, C toolchain/cross-build story, build/link provenance and SQLite-version checks | Evaluate if measurements warrant; not rejected merely for implementation effort |
| Other pure-Go drivers (e.g. modernc-based) | Another portability/performance option | Separate adapter, semantics and maintenance evaluation; pure Go does not imply less memory | Unselected; revisit only with a concrete advantage |

The official provider is **not modernc**. Its 1.18.0 dependency ncruces 0.25.0
used wazero; selected ncruces 0.35.5 uses wasm2go-translated Go. The upstream
[versioned README](https://github.com/ncruces/go-sqlite3/blob/v0.35.5/README.md)
still identifies higher per-connection sandbox memory. Do not carry old-engine
benchmark claims forward. CGO alternative manifest versions are not vetted pins.

Start the proof with one open/idle connection, context deadlines and explicit
per-connection foreign keys and busy timeout. The disposable test uses two
connections to verify initialization, not as a production pool recommendation.
Its 1000ms timeout is a test value; determine the service value from contention
and latency tests. `_timefmt=sqlite` is selected for legacy datetime compatibility;
expand tests to nulls, fractions, timezone interpretation and real schema types
in EX-010/011/013. Do not silently change journal mode, synchronous policy or
locking mode. Decide WAL through measured contention and backup/recovery tests.

SQLite foreign keys must be initialized for every connection, before transactions;
see [SQLite foreign keys](https://www.sqlite.org/foreignkeys.html). Transaction
mode and busy handling need integration tests against this driver: no ad hoc
`BEGIN IMMEDIATE` inside an already-started framework transaction. Repeat an
entire bounded operation only when retry is safe; never retry a partial write
sequence. Preserve legacy deletion semantics explicitly rather than assuming
database cascades reproduce Django's collector.

### Verification performed and reproducibility

Disposable module under `/tmp/ray-ex004-deps`, synthetic file-backed SQLite,
macOS arm64, installed `/Users/jwright/sdk/go/bin/go` 1.27.5 (not on shell PATH).
Preserved inputs: [test source](dependency-check/dependencies_test.go.txt),
[resolved manifest](dependency-check/go.mod.txt),
[checksums](dependency-check/go.sum.txt). Copy these into a scratch directory as
`dependencies_test.go`, `go.mod`, `go.sum`; never into a production database path.

```sh
GOTOOLCHAIN=local CGO_ENABLED=0 go test -mod=readonly -run '^TestSelectedSQLiteDependency$' -count=1 -v .
```

Both default-CGO and explicit `CGO_ENABLED=0` results are recorded in
[progress](../goravel-progress.md). The test compiles foundation and provider
interfaces, opens the selected SQLite dialector, checks foreign-key and timeout
settings on two connections, rolls back a failed transaction and decodes a
Django-style datetime/boolean. Reported SQLite version: 3.53.4. It does not boot
Goravel, enforce a real legacy foreign-key relationship, exercise concurrent
writes or measure memory. Those remain integration checks, not inferred passes.

### Remaining gates and owners

| Gate | Owner / increment |
| --- | --- |
| Boot/template/provider wiring, clean build and application dependency scan | Implementer, EX-008; retain unresolved scan findings explicitly |
| Connection/path guards, per-connection configuration, readiness | Implementer, EX-009 |
| Legacy types, FK violations, transactions, lock contention and migration baselines | Implementer, EX-010–014 and owning mutation increments |
| Comparable systemd idle/sustained/peak/recovery measurements | Implementer, EX-006/007 and EX-019–020; isolated Linux host still needed |
| Takin CPU/OS, binary compatibility, filesystem permissions, SQLite features and shutdown | Deployment workstream, before cutover; production inspection requires separate authority |
| Driver reassessment if measured memory is unsuitable | EX-020 measurements / EX-021 checkpoint; compare native option on equivalent workload |

No Linux build/run or Takin environment verification occurred in EX-004. No
memory result or prediction follows from the smoke test. Thirty MiB idle remains
a provisional goal; service accounting includes native allocations, connections,
media and background work, not just Go heap. Tune GC and memory limits only after
measurement. Preserve systemd/nginx; no additional persistent services selected.

## EX-011 storage finding — PROV-001

[Moment storage evidence](moment-storage.md#prov-001--grant-provenance-is-not-stored)
records that explicit and derived access share one table without reliable origin
metadata. Use raw `StoredMomentAccess` records without authorization or provenance
inference. C1/C2/A4 own the eventual resolution under D4/D6/D7; EX-016 must account
for invalid/stale rows. No schema or reconciliation design is selected here; the
existing decisions and deferred D9 remain open.

EX-012/user direction makes [PROV-001](access-provenance.md) an explicit unresolved
architectural gate. EX-023 must resolve grant preservation, stale-access handling,
reconstruction limits and future provenance representation before reconciliation
or production access-data transformation. No schema change, heuristic, rebuild or
production activity is authorized by this record. D9 remains deferred.
