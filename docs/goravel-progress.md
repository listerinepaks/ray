# Goravel migration progress

Status: EX-001 approved for commit; EX-002 authorized and starting.
No later increment is authorized. Ray runtime implementation has not started.
Quickmill remains the primary project; Ray can advance one authorized increment
at a time. Last execution update: 2026-12-23.

- Authoritative scope and decisions: [40-task backlog](goravel-migration-plan.md).
- Session objectives, prerequisites, commands, and stopping points:
  [execution plan](goravel-execution-plan.md).
- Completed increment: **EX-001**, [Quickmill conventions inventory](migration/quickmill-reuse.md).
- Current increment: **EX-002** (medium), Ray's public API contract inventory.
  No `ray-go/` application has been created; do not scaffold ahead of the plan.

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
- All 40 parent tasks remain unchecked. Increment completion closes only its
  stated slice; close a parent after all its acceptance criteria are verified.

## Verification and review state

Planning-only validation passed: 86 unique increments have all requested fields;
all 40 parent tasks are mapped; prerequisites are valid and acyclic; required
increments do not depend on follow-ups; local document links resolve. Whitespace
checks passed. EX-001 adds pinned source inspection and local Ray auth/routing
cross-checks, with detailed evidence in the inventory. No migration tests,
runtime measurements, or deployments have run. Changes have not been committed
by the agent; review with `git status`.

## Increment record

Append one compact row after an authorized increment. Link detailed artifacts;
keep this file concise. Never mark an unrun command as passing.

| Increment | Status/date | Evidence and verification | Review/commit | Remaining issue / next increment |
| --- | --- | --- | --- | --- |
| EX-001 | Approved / 2026-12-23 | [Inventory](migration/quickmill-reuse.md); pinned GitHub source/tree checked; `rg` of Ray auth/routing; whitespace and documentation-reference checks | Approved for commit; hash will be recorded in EX-002 update | User approved reported outcome/approach, not independent source verification; no runtime verification required |

Statuses: authorized, in progress, blocked, ready for review, committed. A
verified increment may be ready for review without being committed. Record the
actual commit hash when available; never invent one or assume a commit occurred.

For each completed increment record its objective, exact verification command
and outcome, changed paths/artifact links, decision IDs affected, unresolved
issues, and next eligible increment. Keep lengthy output outside this log. At
session end leave no unfinished runtime feature enabled; record failures and
pending review explicitly. Do not erase unrelated working-tree changes.
