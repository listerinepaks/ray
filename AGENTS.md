# Ray migration working instructions

## Scope and resuming work

These instructions govern Goravel migration work and the future `ray-go/`
backend. Existing Django behavior remains the source for characterization;
intentional corrections are recorded separately. User instructions take precedence.

Read [progress](docs/goravel-progress.md), the authorized increment in the
[execution plan](docs/goravel-execution-plan.md), and its linked evidence. The
[40-task backlog](docs/goravel-migration-plan.md) defines scope. Reuse recorded
discovery unless evidence changes. Execute only the authorized increment, update
progress with actual verification and unresolved issues, and stop at its review
checkpoint. Routine implementation decisions need no additional approval.
Commit when authorized; preserve unrelated work. Budget affects scheduling, not
architecture or verification quality; split work at safe boundaries if needed.

## Backend conventions

- Put the backend in `ray-go/`. Follow the pinned dependencies and rationale in
  [decisions](docs/migration/decisions.md) and the concrete boundaries in
  [implementation conventions](docs/migration/implementation-conventions.md).
  Neither document authorizes scaffolding outside its execution increment.
- Preserve SQLite, legacy identifiers, passwords/native tokens, client contracts,
  systemd and nginx. Browser users sign in afresh at cutover. Use isolated
  synthetic data for the proof. Do not open production paths or access production
  without separate authorization; do not fix Django defects without authority.
- Controllers translate transport; domain services own policy and mutations;
  stores own explicit legacy mappings. Public and administrative writes use the
  same services, with explicit action-level authorization. Do not serialize ORM
  models directly or use unrestricted binding/mass assignment.
- Services receive narrow dependencies and `context.Context`; use one transaction
  handle for related writes, authorization-sensitive reads, access reconciliation
  and required administrative attribution. Send external effects after commit.
- Only explicit versioned schema migrations, fixture generators and documented
  repair/maintenance commands may bypass domain mutation services. They require
  isolated-path guards, integrity checks and their own verification. Never use
  AutoMigrate against the legacy schema or create a missing live database.
- Test declared contracts, permission denials, rollback and persisted state.
  Distinguish legacy observations from target regressions in the compatibility
  catalog. Never report a named test passing unless it ran assertions. Use
  targeted verification per increment and broader checks at milestone boundaries.
- Use minimal explicit providers, structured redacted logging, bounded resource
  use and cancellation. Add no persistent service without justification. Future
  shared packages require demonstrated reuse; keep Ray domain policy local.
- The complete administrative replacement and basic attribution remain required.
  D9 frontend/shared toolkit selection is deferred and does not block the proof.
  Track existing-system risks independently in the
  [production security review register](docs/production-security-review.md).
