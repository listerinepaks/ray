# Goravel migration progress

Status: EX-004 committed; EX-005 complete and ready for review, uncommitted.
No later increment is authorized. Ray backend runtime implementation has not started.
Quickmill remains the primary project; Ray can advance one authorized increment
at a time. Last execution update: 2026-12-24.

- Authoritative scope and decisions: [40-task backlog](goravel-migration-plan.md).
- Session objectives, prerequisites, commands, and stopping points:
  [execution plan](goravel-execution-plan.md).
- Completed: **EX-001** committed as `aa57d1709418c84c47dfc564732e2787556a1acf`;
  **EX-002** committed as `b2f370ff32d812a617fdbf592f85536c15af89de`;
  **EX-003** committed as `51894120fab601b36c9ec2d777f7200bf5c329cf`;
  **EX-004** committed as `3f946ad` (user approved reported verification,
  without independent source inspection).
- Current increment: **EX-005**, [fixture contract/verification](migration/fixtures.md),
  [generator](../scripts/migration/fixtures.py) and explicit 89-case mappings.
  No `ray-go/` application has been created.
- Recommended next increment, awaiting authorization: **EX-008 — scaffold the
  pinned Goravel app**, small complexity, now dependency-eligible. This brings
  forward app scaffolding without bypassing EX-006 resource protocol (medium)
  or EX-007 controlled Linux baseline, both still required before EX-015.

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
- P1 inventory, P2 fixtures and P4 conventions complete; 37 other parent tasks remain open.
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
ten admin cases add permission/group/token/attribution coverage. Go tests are
specified, not implemented or passed.

EX-003 verification: `.venv/bin/python -B docs/migration/admin-contract-probes.py
--output /tmp/ray-admin-behavior.json` passed four HTTP/state characterizations
and 44 admission/resource method combinations. This characterizes current gaps,
not target correctness. JSON/reference/ownership/hash and whitespace checks pass.
No application source, production database/configuration, deployment, or resource
measurement changed. EX-003 is committed; detailed evidence is in its inventory.

EX-004's default/CGO-free local smoke passed; exact commands, inputs, results and
limits are preserved in [dependency decisions](migration/decisions.md) and
[evidence](migration/dependency-check/evidence.json). Goravel boot, Linux/Takin,
resource, race and full dependency scans remain unverified; D9 stays deferred.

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
Pillow 12.2.0, Python SQLite 3.54.1. No production access, app scaffold or shared
package extraction. Suggested commit: `test(ray): add deterministic migration compatibility fixtures`.

## Increment record

Append one compact row after an authorized increment. Link detailed artifacts;
keep this file concise. Never mark an unrun command as passing.

| Increment | Status/date | Evidence and verification | Review/commit | Remaining issue / next increment |
| --- | --- | --- | --- | --- |
| EX-001 | Committed / 2026-12-23 | [Inventory](migration/quickmill-reuse.md); source inspection, no runtime verification required | `aa57d17` | User approved reported outcome/approach, not independent verification of the 27 references |
| EX-002 | Committed / 2026-12-23 | [Inventory](migration/api-contracts.md); 79 original cases, 53 observations, eight current defects | `b2f370f` | User approved reported outcome, not independent catalog/probe inspection; production exposure unassessed |
| EX-003 | Committed / 2026-12-23 | [Admin/deployment inventory](migration/admin-contracts.md); catalog v2 ownership/dual expectations; four HTTP + 44 method checks | `5189412` | User approved reported results, not independent catalog/permission/production inspection; D9 deferred |
| EX-004 | Committed / 2026-12-24 | [Conventions](migration/implementation-conventions.md), [D1 pins/driver evidence](migration/decisions.md), [security register](production-security-review.md); default/CGO-free smoke passed | `3f946ad` | User approved reported verification without independent source inspection; deployment/memory gates retained |
| EX-005 | Ready for review / 2026-12-24 | [Fixtures](migration/fixtures.md); 89 mappings, 240-entry matrix; nine tests, generation/check/reset passed | Uncommitted; checkpoint reached | Next recommended EX-008 small; EX-006/007 remain required; target Go regressions not implemented |

Statuses: authorized, in progress, blocked, ready for review, committed. A
verified increment may be ready for review without being committed. Record the
actual commit hash when available; never invent one or assume a commit occurred.

For each completed increment record its objective, exact verification command
and outcome, changed paths/artifact links, decision IDs affected, unresolved
issues, and next eligible increment. Keep lengthy output outside this log. At
session end leave no unfinished runtime feature enabled; record failures and
pending review explicitly. Do not erase unrelated working-tree changes.
