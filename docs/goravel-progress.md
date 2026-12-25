# Goravel migration progress

Status: EX-010 committed; EX-011 complete and ready for review, uncommitted.
No later increment is authorized. Health-only backend exists; no Ray domain API.
Quickmill remains the primary project; Ray can advance one authorized increment
at a time. Last execution update: 2026-12-25.

- Authoritative scope and decisions: [40-task backlog](goravel-migration-plan.md).
- Session objectives, prerequisites, commands, and stopping points:
  [execution plan](goravel-execution-plan.md).
- Completed: **EX-001** committed as `aa57d1709418c84c47dfc564732e2787556a1acf`;
  **EX-002** committed as `b2f370ff32d812a617fdbf592f85536c15af89de`;
  **EX-003** committed as `51894120fab601b36c9ec2d777f7200bf5c329cf`;
  **EX-004** committed as `3f946ad`;
  **EX-005** committed as `c7c9de8`;
  **EX-008** committed as `3caca7f`;
  **EX-009** committed as `02a0c50` (approved based on reported verification;
  single-connection throughput remains provisional pending representative load).
- **EX-010** committed as `a980055` following user approval of reported verification;
  credential safety still needs endpoint/error/admin integration verification.
- Current increment: **EX-011**, [moment storage report](migration/moment-storage.md)
  and [test/source hashes](migration/ex011-evidence.json).
- Next recommended increment, awaiting authorization: **EX-012 — notification and
  device storage mappings**, small. EX-006 remains not started
  (eligible, unauthorized); EX-007 remains blocked on EX-006 and an isolated Linux
  host. **No gate was bypassed:** EX-008 required completed EX-004; EX-015 still
  requires EX-007 and EX-014, and EX-020 still requires the controlled baseline.

## Decisions and blockers

The backlog records SQLite at `/opt/ray/db.sqlite3`, `ray-go/`, systemd/nginx,
fresh browser sign-in, preserved passwords/mobile tokens, required admin and
basic attribution, and the provisional 30 MiB idle target. Do not reopen these
without new evidence or user direction. D1 records Quickmill structural reuse,
Goravel framework/Gin/SQLite **1.19.0**, GORM **1.31.2**, Go minimum **1.26.10** /
toolchain **1.27.5**, and the official CGO-free SQLite provider for the proof.
The newer release avoids the documented affected OpenTelemetry version ranges
in the older reference graph; this is not a whole-application security scan.
Production driver suitability remains subject to Linux compatibility/memory
evidence; CGO remains a valid comparator if results warrant it.
Remaining decisions: D2, D4–D7, and deferred admin frontend/shared toolkit D9.
D8 concerns optional follow-up only. Admin choice does not block the proof.

Operating principle: budget limits schedule sessions; engineering quality and
acceptance criteria remain intact. Favor durable design and demonstrated reuse;
evaluate alternatives using the backlog's engineering principles. Split work
when needed rather than take shortcuts to fit a session.

- Quickmill source verified through connected GitHub at
  `listerinepaks/espressiot-control`, commit
  `4504e295538bac5d4d270add80e16d6c9a47d621`, application `server-go/`.
  Local checkout is initial-only and was not updated. Inventory links preserve
  exact source locations; repeat broad discovery only if the reference changes.
- Quickmill uses PostgreSQL; its SQLite applicability, current production state,
  tests, and recorded memory figures have not been runtime-verified here.
  Its documented Takin PSS is not directly comparable with Ray service memory.
- A comparable isolated Linux measurement host/service has not been selected.
  Historical Takin memory figures are context, not controlled benchmark results.
- P1 inventory, P2 fixtures, P4 conventions and G1 foundation complete;
  36 other parent tasks remain open. G2 and E1–E3 remain outstanding.
  P3 remains open for unresolved decisions. Documentation completion is not
  implementation or proof of production safety.
- The independent production register tracks 13 findings/review areas, with
  local reproduction distinguished from source-only risks. All production
  exposure remains unassessed and human ownership unassigned. Django fixes,
  production inspection, repair and credential rotation need separate authority.

## Verification and review state

The 86-increment plan and 40-parent mapping remain intact. EX-002's original
53 isolated API observations/probe script are preserved unchanged from its
commit. Catalog v2 now has 89 cases: all eight original defects have separate
legacy/target assertions and named planned Go regressions with task ownership;
ten admin cases add permission/group/token/attribution coverage. Those target Go
regression tests remain specified, not implemented/passed; scaffold tests below
are a separate foundation suite.

Historical verification commands/results remain in each increment's linked
report and evidence below. The original 89-case catalog/observations are unchanged;
its target Go domain regressions are separate from these infrastructure tests.
EX-008's approved scan and reproducible-build evidence are historical snapshots.

Retained EX-008 Darwin arm64 development baseline: **32.47 MiB RSS** empty /
**34.41 MiB RSS** with one synthetic SQLite connection. The original artifacts
are unchanged; EX-009 did not remeasure or tune memory. These are not systemd
accounting, Go heap, peak/workload results, a 30 MiB gate or a Django comparison.
Linux execution/deployment and comparable resource evidence remain outstanding.

EX-009's [SQLite report](migration/sqlite-verification.md) retains canonical FK,
rollback, locking/WAL and readiness evidence. Pool 1/1, busy timeout 1000ms and
inherited journal/durability/cache settings remain provisional and unchanged.
Real schema-read readiness replaces Ping; context cancellation may surface as
BUSY during lock waits. G2/EX-014 remain open and resource gates are intact.

EX-010's [identity report](migration/identity-storage.md) retains its 14-test native/
race, vet, Linux cross-build and byte-identical database evidence. It is now committed.

EX-011 verification (2026-12-25): eight explicit moment/relationship mappings and
read methods, calendar/decimal adapters, nullable fields, nested ordering and
known defect states pass deterministic fixture tests. Full native and race suites
passed 16 named tests; after a final test-only nullable-person extension, the
targeted mapping test passed again in both modes. Vet and CGO-free Linux amd64/
arm64 all-package cross-builds passed. Traced reads each issue one statement; the
private DB remains byte-identical after ORM boot/reads/shutdown. Fixture integrity
checks pass. Exact commands/limits are in the linked report/evidence.

PROV-001: the schema has no reliable explicit-versus-derived grant provenance.
`StoredMomentAccess` preserves raw rows, including stale/missing/unknown states,
without authorizing or repairing them. Future EX-016 and C1/C2/A4 must account for
this; D4/D6/D7 remain unresolved. Catalog target regressions remain unimplemented.
No domain HTTP/auth policy, mutation, schema/dependency/SQLite setting changes,
Django changes, production access, new memory measurement or vulnerability scan.
Linux execution/resource gates remain outstanding; D9 stays deferred.
Suggested commit: `feat(ray): map moment and access relationship storage`.

## Increment record

Append one compact row after an authorized increment. Link detailed artifacts;
keep this file concise. Never mark an unrun command as passing.

| Increment | Status/date | Evidence and verification | Review/commit | Remaining issue / next increment |
| --- | --- | --- | --- | --- |
| EX-001 | Committed / 2026-12-23 | [Inventory](migration/quickmill-reuse.md); source inspection, no runtime verification required | `aa57d17` | User approved reported outcome/approach, not independent verification of the 27 references |
| EX-002 | Committed / 2026-12-23 | [Inventory](migration/api-contracts.md); 79 original cases, 53 observations, eight current defects | `b2f370f` | User approved reported outcome, not independent catalog/probe inspection; production exposure unassessed |
| EX-003 | Committed / 2026-12-23 | [Admin/deployment inventory](migration/admin-contracts.md); catalog v2 ownership/dual expectations; four HTTP + 44 method checks | `5189412` | User approved reported results, not independent catalog/permission/production inspection; D9 deferred |
| EX-004 | Committed / 2026-12-24 | [Conventions](migration/implementation-conventions.md), [D1 pins/driver evidence](migration/decisions.md), [security register](production-security-review.md); default/CGO-free smoke passed | `3f946ad` | User approved reported verification without independent source inspection; deployment/memory gates retained |
| EX-005 | Committed / 2026-12-24 | [Fixtures](migration/fixtures.md); 89 mappings, 240-entry matrix; nine tests, generation/check/reset passed | `c7c9de8` | User approved reported results/prerequisites without independent inspection; EX-006/007 gates retained |
| EX-008 | Committed / 2026-12-24 | [Scaffold](migration/scaffold.md); eight native/race tests, clean boot/build, static Linux builds, identical repeat amd64 binary, scan clear, preliminary native RSS | `3caca7f` | User approved reported results; Linux execution and comparable workload/memory evidence outstanding |
| EX-009 | Committed / 2026-12-24 | [SQLite/health](migration/sqlite-verification.md); 12 native/race tests, canonical fixtures, FK/rollback/locking/WAL/probes, vet/static Linux builds | `02a0c50` | User approved reported results; pool throughput under representative load remains provisional |
| EX-010 | Committed / 2026-12-24 | [Identity storage](migration/identity-storage.md); eight table mappings, safe credential values/store, byte-identical read state, 14 native/race tests, vet/Linux builds | `a980055`; approved reported results | Credential redaction needs endpoint/error/admin verification; Linux runtime outstanding |
| EX-011 | Ready for review / 2026-12-25 | [Moment storage](migration/moment-storage.md); eight mappings, one-query reads, byte-identical DB, 16 native/race tests, vet/Linux cross-builds | Uncommitted; checkpoint reached | Next EX-012 small; grant provenance unresolved; gates and D9 retained |

Statuses: authorized, in progress, blocked, ready for review, committed. A
verified increment may be ready for review without being committed. Record the
actual commit hash when available; never invent one or assume a commit occurred.

For each completed increment record its objective, exact verification command
and outcome, changed paths/artifact links, decision IDs affected, unresolved
issues, and next eligible increment. Keep lengthy output outside this log. At
session end leave no unfinished runtime feature enabled; record failures and
pending review explicitly. Do not erase unrelated working-tree changes.
