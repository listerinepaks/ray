# Goravel migration progress

Status: EX-005 committed; EX-008 complete and ready for review, uncommitted.
No later increment is authorized. Health-only backend exists; no Ray domain API.
Quickmill remains the primary project; Ray can advance one authorized increment
at a time. Last execution update: 2026-12-24.

- Authoritative scope and decisions: [40-task backlog](goravel-migration-plan.md).
- Session objectives, prerequisites, commands, and stopping points:
  [execution plan](goravel-execution-plan.md).
- Completed: **EX-001** committed as `aa57d1709418c84c47dfc564732e2787556a1acf`;
  **EX-002** committed as `b2f370ff32d812a617fdbf592f85536c15af89de`;
  **EX-003** committed as `51894120fab601b36c9ec2d777f7200bf5c329cf`;
  **EX-004** committed as `3f946ad`;
  **EX-005** committed as `c7c9de8` (user approved reported verification and
  prerequisite assessment without independent source/plan inspection).
- Current increment: **EX-008**, [application](../ray-go/README.md),
  [scaffold report](migration/scaffold.md) and [evidence](migration/ex008-evidence.json).
- Next recommended increment, awaiting authorization: **EX-009 — SQLite
  configuration/health verification**, medium. It extends the authorized EX-008
  foundation rather than recreating health/guards. EX-006 remains not started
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

EX-003 verification: `.venv/bin/python -B docs/migration/admin-contract-probes.py
--output /tmp/ray-admin-behavior.json` passed four HTTP/state characterizations
and 44 admission/resource method combinations. This characterizes current gaps,
not target correctness. JSON/reference/ownership/hash and whitespace checks pass.
No application source, production database/configuration, deployment, or resource
measurement changed. EX-003 is committed; detailed evidence is in its inventory.

EX-004's default/CGO-free local smoke passed; preserved in
[dependency decisions](migration/decisions.md). EX-008 now verifies actual boot,
native race tests, Linux cross-builds and a source dependency scan; Linux/Takin
execution/deployment and formal resource evidence remain unverified. D9 deferred.

EX-005 verification (2026-12-24): `.venv/bin/python -B -m unittest discover -s
scripts/migration/tests -p test_fixtures.py -v` passed **9 tests**. Includes
repeat generation with hostile ambient settings ignored, independent DB/media
copies and targeted reset, unsafe-path/link/journal/source/manifest rejection,
real constraint violations including deferred FK commit, 240 legacy detail-access
checks, all eight confirmed API defects and four observed admin findings.
All 89 cases are mapped; this is not 89 executed runtime cases or any Go pass.
The final bundle at `/tmp/ray-migration/ex005-review-20261224` was generated and
checked with `--output` / `--check`; its `--reset --copy django`, full reset and
post-reset pristine checks passed. SQLite integrity/foreign-key, local link,
source fingerprint, count and whitespace checks pass. Source/catalog/observations
remain unchanged. Synthetic-only artifact versions: Django 5.2.13, DRF 3.17.1,
Pillow 12.2.0, Python SQLite 3.54.1. EX-005 involved no production access, app
scaffold or shared package extraction. Committed as `c7c9de8`.

EX-008 verification (2026-12-24): from `ray-go/`, `CGO_ENABLED=0 go test
-mod=readonly ./... -count=1 -v` and `CGO_ENABLED=1 go test -race -mod=readonly
./... -count=1 -v` passed all **eight named tests** plus subtests. `go vet ./...`
and `go mod verify` passed. Go 1.27.5 at `/Users/jwright/sdk/go/bin/go` used the
same temporary caches as EX-004. Actual process health/SIGTERM passed in empty
and SQLite modes, including from a clean source copy without env/Git artifacts.
The Linux build script produced static CGO-free amd64 and arm64 ELF binaries;
repeat amd64 builds were byte-identical. `govulncheck v1.11.0 -format=json ./...`
exited 0 with no findings. Network/loopback verification needed approved sandbox
escalation. Detailed commands, source/binary hashes and limitations are in the
scaffold report/evidence. Fixture pristine/integrity check passed after the runs.

Normal native Darwin arm64 preliminary RSS: **32.47 MiB** empty / **34.41 MiB**
with one synthetic SQLite connection (median of ten short idle samples). Not
systemd accounting, Go heap, a peak/workload result, a 30 MiB gate, or a Django
comparison. EX-006/007/020 remain mandatory. No runtime production support,
domain/auth/admin behavior, schema mutation, profiler or additional persistent
service enabled. Suggested commit: `feat(ray): scaffold isolated Goravel backend`.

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
| EX-008 | Ready for review / 2026-12-24 | [Scaffold](migration/scaffold.md); eight native/race tests, clean boot/build, static Linux builds, identical repeat amd64 binary, scan clear, preliminary native RSS | Uncommitted; checkpoint reached | Next EX-009 medium; EX-006/007 pending; Linux execution and formal memory comparison unverified; D9 deferred |

Statuses: authorized, in progress, blocked, ready for review, committed. A
verified increment may be ready for review without being committed. Record the
actual commit hash when available; never invent one or assume a commit occurred.

For each completed increment record its objective, exact verification command
and outcome, changed paths/artifact links, decision IDs affected, unresolved
issues, and next eligible increment. Keep lengthy output outside this log. At
session end leave no unfinished runtime feature enabled; record failures and
pending review explicitly. Do not erase unrelated working-tree changes.
