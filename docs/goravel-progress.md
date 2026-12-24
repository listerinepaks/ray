# Goravel migration progress

Status: EX-003 approved for commit; EX-004 authorized and starting.
No later increment is authorized. Ray runtime implementation has not started.
Quickmill remains the primary project; Ray can advance one authorized increment
at a time. Last execution update: 2026-12-23.

- Authoritative scope and decisions: [40-task backlog](goravel-migration-plan.md).
- Session objectives, prerequisites, commands, and stopping points:
  [execution plan](goravel-execution-plan.md).
- Completed: **EX-001** committed as `aa57d1709418c84c47dfc564732e2787556a1acf`;
  **EX-002** committed as `b2f370ff32d812a617fdbf592f85536c15af89de`.
- Current increment: **EX-004**, scoped implementation conventions, dependency
  choices, and a separate production-exposure review register. No `ray-go/`
  application has been created.

## Decisions and blockers

The backlog records SQLite at `/opt/ray/db.sqlite3`, `ray-go/`, systemd/nginx,
fresh browser sign-in, preserved passwords/mobile tokens, required admin and
basic attribution, and the provisional 30 MiB idle target. Do not reopen these
without new evidence or user direction. D1's reference is recorded from pinned
Quickmill source; Ray's dependency pins/SQLite driver remain EX-004/EX-008 work.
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
- P1 inventory complete; 39 other parent tasks remain open. Completion of an
  inventory is not implementation or proof of production safety.
- [Production remediation review](migration/admin-contracts.md#production-remediation-review)
  flags stale grants, claiming, notifications and restricted-staff/token risks.
  Actual exposure remains unassessed; Django remediation needs separate authority.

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
measurement changed. EX-003 is uncommitted; detailed evidence is in its inventory.

## Increment record

Append one compact row after an authorized increment. Link detailed artifacts;
keep this file concise. Never mark an unrun command as passing.

| Increment | Status/date | Evidence and verification | Review/commit | Remaining issue / next increment |
| --- | --- | --- | --- | --- |
| EX-001 | Committed / 2026-12-23 | [Inventory](migration/quickmill-reuse.md); source inspection, no runtime verification required | `aa57d17` | User approved reported outcome/approach, not independent verification of the 27 references |
| EX-002 | Committed / 2026-12-23 | [Inventory](migration/api-contracts.md); 79 original cases, 53 observations, eight current defects | `b2f370f` | User approved reported outcome, not independent catalog/probe inspection; production exposure unassessed |
| EX-003 | Approved / 2026-12-23 | [Admin/deployment inventory](migration/admin-contracts.md); catalog v2 ownership/dual expectations; four HTTP + 44 method checks | Approved for commit; hash follows in EX-004 update | User approved reported results, not independent catalog/permission/production inspection; D9 deferred |

Statuses: authorized, in progress, blocked, ready for review, committed. A
verified increment may be ready for review without being committed. Record the
actual commit hash when available; never invent one or assume a commit occurred.

For each completed increment record its objective, exact verification command
and outcome, changed paths/artifact links, decision IDs affected, unresolved
issues, and next eligible increment. Keep lengthy output outside this log. At
session end leave no unfinished runtime feature enabled; record failures and
pending review explicitly. Do not erase unrelated working-tree changes.
