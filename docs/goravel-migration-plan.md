# Ray: Goravel migration implementation backlog

Status: EX-001/EX-002 committed; EX-003 administrative/deployment inventory ready for review;
Ray runtime implementation has not started. Execute only
individually authorized increments using the companion
[execution plan](goravel-execution-plan.md) and
[progress log](goravel-progress.md). Quickmill remains the primary project;
bounded Ray work may proceed opportunistically when authorized. Reuse only
verified, stable Quickmill conventions. This document does not authorize starting
implementation or automatically advancing to the next increment.

The target is one Goravel backend serving the existing web and mobile clients,
with a required administrative replacement whose frontend/shared framework is
deferred to a separate evaluation (D9). The compatibility proof is independent
of that choice. The strategic
goal is a common development platform across applications. Reducing server
memory consumption is the primary operational motivation. Resource efficiency
must be measured alongside functional compatibility; the provisional idle target
is an evaluation aid, not an established release threshold.

This plan records the required admin scope, database, authentication-transition, and
deployment directions. Remaining product decisions are listed below. No runtime
changes or production operations are part of this planning change.

## Engineering principles

Codex usage allowances constrain scheduling and session size, not engineering
quality. Invest additional effort when it produces durable architecture,
reusable components, reliable tests, improved security, or meaningful operational
benefits. Favor long-term maintainability and demonstrated cross-application
reuse over short-term implementation convenience.

Evaluate alternatives by correctness, security, maintainability, testability,
resource behavior, operational complexity, reuse evidence, and lifecycle cost.
Immediate implementation effort is one factor, not the deciding criterion.
Avoid speculative abstractions, unnecessary infrastructure, and repetitive
discovery. Record consequential tradeoffs once and revisit them when new evidence
or requirements warrant it. Follow-up classification controls release sequencing;
it is not a judgment that an enhancement lacks long-term value.

## Target and boundaries

- Keep the required administrative capabilities and basic change attribution.
  Evaluate the administrative frontend/shared framework separately under D9;
  the prior `ray-web` React-admin proposal is provisional, not a selected stack.
  Protected `/admin/` and dedicated `/api/admin/` remain candidate boundaries.
- Place the Goravel application in `ray-go/` at the repository root
  (`ray/ray-go`, local path `/Users/jwright/Code/ray/ray-go`). Keep the existing
  `ray-web/`, `ray-mobile/`, and `ray-shared/` directories alongside it. Keep
  deployment configuration in `deploy/` and nginx configuration in `nginx/`;
  retain the Django source during the compatibility and rollback period.
- Keep existing public API contracts and shared TypeScript behavior wherever
  practical. Admin endpoints may use their own explicit contracts.
- Retain SQLite at `/opt/ray/db.sqlite3` on Takin, as verified by the user from
  the deployed Django configuration. Preserve IDs, schema names, and media
  object keys. No database-engine migration is required or included.
- Preserve existing passwords, native mobile tokens, and client authentication
  contracts. Plan fresh browser sign-in at cutover rather than translating active
  Django sessions. Preserve browser CSRF protection and cookie/API behavior.
- Preserve systemd and nginx. Start with one Goravel application service; do not
  introduce containers, a broker, or another persistent service without a
  documented operational justification and full memory-cost accounting.
- Develop and validate against isolated data copies. Use one production write
  owner at cutover; avoid dual writing.
- Share application services between public and administrative operations.
  Admin authorization is explicit and elevated where needed; ordinary user
  ownership rules alone must not prevent authorized moderation.
- Preserve validation, transactions, relationship integrity, and access
  synchronization for both entry points. Do not reproduce arbitrary raw-table
  editing as the administrative architecture.
- Retire Django only after the migration-required and retirement-required tasks
  pass. Follow-up enhancements must not become indirect release dependencies.

During development Django already owns `/admin/`. Preview the React admin on a
separate development origin or temporary preview route. Transfer production
`/admin/` routing only during the controlled cutover.

## Repository evidence

| Source | What it establishes |
| --- | --- |
| `moments/admin.py` | Existing user admin, group/permission inheritance, linked-person inline, missing-profile action, and person/moment/comment/reaction/friendship administration |
| `config/auth_views.py` | Registration, browser sessions, native token issuance/revocation, and group names returned to clients |
| `config/settings.py` | SQLite, DRF authentication, CSRF/CORS settings, and local/private S3 storage configuration |
| `config/urls.py` and `moments/views.py` | API routes, nested resources, conversion action, uploads, profiles, friends, and notifications |
| `moments/access.py` and `moments/permissions.py` | Access derivation, permission checks, friendship resynchronization, and profile-link effects |
| `moments/serializers.py` and `moments/models.py` | Nested writes, validation, constraints, deletion relationships, serialization, and solar calculation hooks |
| `moments/notifications.py` and `moments/push.py` | Notification deduplication and synchronous Expo delivery |
| `ray-shared/README.md`, `ray-web/src/api.ts`, and `ray-mobile/lib/api.ts` | Shared client rules and distinct authentication/upload transports |
| `moments/tests.py` and `Taskfile.yml` | Existing backend examples and verification/deployment commands |
| `deploy/ray.service` and `README.md` | Current systemd/nginx deployment; Gunicorn has one worker and two threads; Supervisor configuration is retained for rollback |

Notification and push-device administration extend the existing registered
Django admin models, but are included in the agreed replacement scope. Basic
administrative change attribution is required. Rich history views, durable push
delivery, and persisted delivery diagnostics are follow-up enhancements.

### User-verified operational baseline

The user supplied these measurements from the current systemd-managed Django
deployment on Takin (one Gunicorn worker, two threads). They have not been
remeasured by this planning change.

| Measurement | Recorded value |
| --- | --- |
| Database configuration | `sqlite`, `/opt/ray/db.sqlite3` |
| `MemoryCurrent` | 77,963,264 bytes (74.35 MiB) |
| `MemoryPeak` | 79,544,320 bytes (75.86 MiB) |
| Provisional Go idle-memory target | 30 MiB (31,457,280 bytes) |

The capture's workload, uptime, warm-up state, and peak-accounting window were
not supplied. These figures establish context, not a controlled idle/load
benchmark. E1 establishes the comparable baseline. E2 revisits the 30 MiB target
after the proof; it is not a hard acceptance threshold. Do not compare Go heap
bytes or a single process's RSS directly with systemd service memory.

## Decisions to resolve during discovery

These require recorded human architectural or product judgment. They need not
block independent contract inventory or fixture work.

| ID | Decision | Proposed starting point | Must resolve before |
| --- | --- | --- | --- |
| D1 | Quickmill reuse and dependency selection — recorded | EX-001 verified [source/adaptation limits](migration/quickmill-reuse.md); EX-004 selects [1.19.0 pins and official CGO-free SQLite proof driver](migration/decisions.md), with local dialector smoke evidence. Boot/Linux/operational compatibility remains G1/G2 and E1–E3 verification | G1 |
| D2 | Administrative privileges | Distinguish staff access from privileged user/group administration; map existing staff/superuser flags and relevant grants explicitly | A1 |
| D3 | Browser transition — settled | Fresh browser sign-in at cutover; preserve passwords, mobile tokens, and client authentication contracts | I2 records the transition procedure |
| D4 | Person claiming and relinking | Require a deliberate identity-link policy; admin relinking must revoke old derived access as well as grant new access | C2 |
| D5 | Notification visibility | Notify only recipients permitted to see referenced content; document intentional differences from existing behavior | N1 |
| D6 | Omitted custom-sharing data in PATCH | Preserve current explicit grants when `access` is omitted; distinguish omission from intentional replacement | C1 |
| D7 | Admin deletion and group/permission workflows | Define supported delete/reassign/deactivate actions and map any used Django permission grants; protect the last privileged account | A2/A3 |
| D8 | Optional delivery modernization | Retain bounded existing delivery behavior for migration; evaluate durable outbox/retries later, reusing Quickmill where appropriate and justifying additional services | N2 only; does not block N1 or retirement |
| D9 | Administrative architecture — deferred | Separately evaluate frontend and shared toolkit on their merits; prior React-specific details are provisional; does not block the compatibility/memory proof | A1 / EX-029 |
| PROV-001 | Access provenance — unresolved | [Issue and required evidence](migration/access-provenance.md): preserve legitimate custom grants, revoke stale derived access, establish reconstruction limits and future source representation; no blind rebuild | EX-023; before any access reconciliation or production access-data transformation |

## Release classifications

Classification is independent of task IDs (`P1` remains the inventory task).

| Classification | Meaning | Gate |
| --- | --- | --- |
| Migration required | Compatibility, security, data integrity, concurrency verification, and resource-efficiency evidence | Required before production cutover |
| Retirement required | Agreed admin replacement, basic change attribution, operations, and recovery | Required for cutover and retirement; R3 executes cutover and R4 follows observation |
| Follow-up | Modernization or richer tooling beyond safe replacement | Excluded from cutover and Django-retirement dependencies |

Preserve safe intended behavior, not known privacy or integrity defects. Record
and verify intentional corrections separately from compatibility exceptions.
The full agreed admin replacement stays mandatory; this is not reduced to a
subset of administrative workflows.

## Work packages

Task checkboxes record verified parent acceptance, not just increment completion.
Dependencies refer to task IDs. Each task includes
its own verification; the release phase adds cross-system verification rather
than deferring all testing until the end.

### 0. Contracts and platform decisions

- [x] **P1 — Inventory behavior.** Record every route, method, auth mechanism,
  response/error shape, status, ordering, trailing-slash behavior, dates,
  decimals, null/empty values, uploads, and conversion behavior. Inventory
  existing staff workflows and inherited Django user/group functionality.
  **Done:** every route and admin workflow maps to a backlog task or a recorded
  exclusion; include generated DRF routes and viewset actions.
  Evidence: EX-002 [API contracts](migration/api-contracts.md) and EX-003
  [administrative/deployment contracts](migration/admin-contracts.md). Production
  exposure/configuration questions are explicitly unresolved, not assumed.
  **Classification:** Migration required.
- [x] **P2 — Build a parity fixture specification.** Define synthetic users,
  groups, profiles, sharing modes, friendships, content, and media examples.
  Cover authors, view/comment/edit recipients, unrelated users, inactive users,
  staff, and superusers. **Done:** expected access and response behavior is
  explicit, including failed requests and relation changes. Depends on P1.
  Evidence: EX-005 [fixture specification/generator](migration/fixtures.md),
  89 explicit catalog bindings, independent SQLite/media copies and a 240-entry
  legacy/target detail-access matrix. This completes reusable fixture preparation,
  not the full runtime compatibility suite or pending product-policy decisions.
  **Classification:** Migration required.
- [ ] **P3 — Record architecture decisions.** Resolve required decisions as their dependent
  tasks approach; record framework/driver versions and intentional behavior
  changes. **Done:** a decision has an owner, rationale, and verification
  requirement; unresolved decisions remain visible rather than implicit.
  D1's reference/pins are recorded in EX-001/004; D3 is settled; D8 is deferred to N2;
  D9 is a separate admin evaluation after the proof. **Classification:** Migration required.
- [x] **P4 — Document coding-agent and development conventions.** Record
  service boundaries, public/admin authorization, test requirements, framework
  versions, and approved database mutation paths in repository-level instructions.
  Administrative writes must use domain services; schema/fixture/maintenance
  operations have documented exceptions. **Done:** conventions reflect verified
  Quickmill experience and are usable from a clean checkout; do not build a
  generic cross-application framework prematurely. Depends on P1, D1.
  Evidence: EX-004 [repository instructions](../AGENTS.md),
  [implementation conventions](migration/implementation-conventions.md), and
  [dependency decisions/evidence](migration/decisions.md). This completes
  conventions only, not application implementation or production verification.
  **Classification:** Migration required.

### 1. Foundation and compatibility proof

- [x] **G1 — Create the Goravel application foundation in `ray-go/`.** Establish
  configuration, dependency pins, logging/error reporting, health
  checks, local setup, formatting, and verification commands. **Done:** a clean
  checkout boots and runs framework/integration checks using documented steps.
  Include supported development/CI race-detection commands. Depends on D1, P4.
  Evidence: EX-008 [foundation report](migration/scaffold.md) and
  [application](../ray-go/README.md); native/race tests, clean-copy boot/build,
  static Linux cross-builds, repeatability and dependency scan passed. Health/
  isolation foundation was explicitly authorized in EX-008; G2 and E1–E3 remain
  open, including EX-006/007 and Linux runtime/deployment verification.
  **Classification:** Migration required.
- [ ] **G2 — Map the existing schema.** Explicitly map Django table/column
  names, IDs, timestamps, decimals, nullability, and relationships. Establish a
  migration baseline for both an existing database and an empty installation.
  **Done:** an isolated database copy opens without destructive schema changes;
  constraints, foreign-key enforcement, and cascade/protect behavior have
  executable checks. Avoid accidental soft-delete or timestamp conventions.
  Configure and verify SQLite connection-pool limits, per-connection foreign-key
  enforcement, busy timeouts, and transaction behavior. Evaluate WAL for this
  deployment rather than assuming it; document its effect on backup/checkpointing
  and test the selected mode. Account for connection-related memory in E3.
  Partial evidence: EX-009 [canonical SQLite/health verification](migration/sqlite-verification.md)
  covers raw FK/transactions/locking/WAL and schema preservation. G2 remains open
  for model mappings, legacy/fresh baselines, deletion semantics and final
  configuration review under EX-010–014; no production journal change selected.
  EX-010 adds verified [identity storage mappings](migration/identity-storage.md)
  without changing the database. EX-011 adds verified [raw moment/relationship
  mappings](migration/moment-storage.md), including the unresolved grant-provenance
  finding. EX-012 adds verified [notification/device storage](migration/notification-storage.md)
  without visibility/delivery/lifecycle policy; EX-013/014 and complete G2 acceptance remain open.
  Depends on G1, P1. **Classification:** Migration required.
- [ ] **G3 — Prove native authentication plus the read-only feed.** Accept
  existing-style DRF tokens and implement moment listing/detail with nested
  response fields. **Done:** the same synthetic requests against Django and Go
  return equivalent access, ordering, and payloads, with documented exceptions.
  No production routing or writes. Depends on G2, P2, E1.
  **Classification:** Migration required.

Milestone: continue once the proof demonstrates the highest-risk compatibility
boundary and E2 provides an initial memory comparison. Reassess if preserving
credentials/schema or reproducing access requires a materially larger project
than estimated. Review the observed memory opportunity and revise the target;
a partial read-only application does not establish final workload efficiency.

### 2. Identity and administrative access

- [ ] **I1 — Implement identity and native-token services.** Preserve user IDs,
  existing password verification through established implementations, inactive
  account handling, group membership, token reuse, and token revocation.
  **Done:** login/registration/revocation and legacy credential fixtures pass;
  no forced JWT transition for existing mobile clients. Depends on G3.
  **Classification:** Migration required.
- [ ] **I2 — Implement browser sessions and CSRF compatibility.** Preserve
  login/logout/me/registration contracts, cookie behavior, trusted origins,
  and credentialed requests. **Done:** real-browser sign-in and authenticated
  mutations work; missing/invalid CSRF and inactive users are rejected. Old Django
  browser sessions prompt sign-in without breaking the clients; passwords and
  mobile tokens remain valid. No active-session translation is required.
  Depends on I1. **Classification:** Migration required.
- [ ] **A1 — Build the admin shell and authorization boundary.** Add navigation,
  protected routes, server-side staff/capability checks, paginated searchable
  lists, forms, and explicit destructive-action confirmation. **Done:** direct
  endpoint requests from anonymous/non-staff users fail; disabled or demoted
  accounts lose access; changing a URL or hidden UI control grants no privilege.
  Ordinary staff cannot elevate themselves. After D9, build reusable UI
  primitives for tables, pagination, filters, edit forms, relationship selectors,
  permission-aware controls, and action confirmations. **Done** also requires
  these patterns to be reused by subsequent admin screens in the selected stack.
  Do not build a speculative generic framework. Depends on I2, D2, D9.
  **Classification:** Retirement required.
- [ ] **A2 — Replace user and group administration.** Create/edit/deactivate
  users, set/reset passwords, and manage groups and approved privilege grants.
  Include existing DRF Token administration: metadata inspection, separately
  authorized issuance and revocation, nonsecret target references, and credential
  redaction. EX-003's admin contracts and named `ADMIN-*` target cases define the
  required workflow/security invariants without selecting a frontend.
  Preserve group names consumed by clients. **Done:** supported existing user
  workflows work end to end, unauthorized privilege changes fail, last-admin
  protection works, and account/password changes apply the chosen session/token
  invalidation policy. Depends on A1, A3, D7.
  **Classification:** Retirement required.
- [ ] **A3 — Preserve basic administrative change attribution.** Record actor, operation,
  target, timestamp, and relevant changes for privileged writes. **Done:**
  successful admin writes, including A2 operations, have a minimal attributable
  record committed consistently with the change and a basic way for authorized
  operators to inspect it. Preserve existing Django admin log records without
  assuming identical storage for new records; redact credential-bearing legacy
  object representations on display. Custom/bulk action writes need explicit
  attribution, not an assumption that form logging covers them. Secrets, passwords, raw credentials,
  and signed URLs are excluded. Retention/access rules are explicit. Rich history
  search/diffs/export belong to A9. Depends on A1.
  **Classification:** Retirement required.

### 3. Content, relationships, and their admin workflows

- [ ] **C1 — Implement moment application services and public endpoints.**
  Cover create/edit/delete/convert, people replacement, sharing, ordering,
  counters, and countdown fields. Keep operations transactional. **Done:** all
  public contracts pass for each sharing/access level; omitted fields and
  explicit replacements behave as decided; failed writes leave no partial
  moment/relationship/access changes. Depends on I1, P2, D6.
  **Classification:** Migration required.
- [ ] **C2 — Implement person/profile linking services.** Cover registration
  profiles, self-editing, claiming, missing-profile creation, and authorized
  admin linking/relinking plus safe person deletion. **Done:** uniqueness and identity-link rules hold;
  linking/relinking updates historical derived access for both old and new
  identities atomically; failed validation leaves no partial link; person deletion
  revokes obsolete derived access while preserving unrelated valid grants.
  Named target regressions are linked in the compatibility catalog. Depends on C1, D4.
  **Classification:** Migration required.
- [ ] **C3 — Implement friendship services.** Cover requests, reciprocal
  acceptance, rejection of duplicates/self-friendship, and removal. **Done:**
  both users' friends-only access is resynchronized atomically on every relevant
  transition, including admin changes and concurrent requests. Depends on C1.
  **Classification:** Migration required.
- [ ] **C4 — Implement comments and reactions.** Preserve nested-resource
  filtering, author/editor rights, duplicate-reaction behavior, and response
  shapes. **Done:** cross-moment IDs cannot bypass visibility; removing moment
  access removes access to nested resources. Depends on C1.
  **Classification:** Migration required.
- [ ] **A4 — Replace person/profile administration.** Add search, edit,
  account linking, missing-profile action, and safe delete/reassign workflows.
  **Done:** supported operations use C2 and A3, show consequences of identity
  changes, and preserve person/user uniqueness. Depends on A2, A3, C2, D7.
  **Classification:** Retirement required.
- [ ] **A5 — Replace moment administration.** Add search/filter/detail/edit,
  conversion, tagged people, and sharing controls. **Done:** staff can perform
  authorized moderation regardless of personal moment access; edits preserve
  author access, derived sharing rules, and validation. Derived rows cannot be
  independently edited into a contradictory state. Depends on A1, A3, C1, C2.
  **Classification:** Retirement required.
- [ ] **A6 — Replace relationship and content moderation.** Inspect/moderate
  comments and reactions; inspect/change friendships through explicit actions.
  **Done:** moderation follows C3/C4, updates dependent records/counters/access,
  and leaves change history. Depends on A3, C3, C4.
  **Classification:** Retirement required.

### 4. Media, solar calculations, and delivery

- [ ] **M1 — Implement storage and upload compatibility.** Preserve existing
  object keys and local/private S3 access, multipart fields, filenames, returned
  URLs, and avatar handling. **Done:** representative old media loads on both
  clients; new uploads cannot overwrite unrelated existing objects; failure and
  cleanup behavior is verified. Prefer streamed uploads/storage copies where
  practical; specify file-byte, decoded-pixel, and concurrent-upload bounds before
  allocating large buffers. Verify rejection behavior against client contracts.
  Depends on G2, C1. **Classification:** Migration required.
- [ ] **M2 — Implement thumbnail processing.** Match supported formats,
  orientation, size limits, and thumbnail dimensions/quality closely enough
  for product parity. **Done:** portrait/rotated/transparent/invalid fixtures
  behave as specified; replacement and deletion do not break other references.
  Image decoding may require full image buffers; bound simultaneous decodes and
  queued work, handle cancellation/failure, and measure memory in E3 rather than
  assuming multipart streaming bounds decoded memory. Depends on M1.
  **Classification:** Migration required.
- [ ] **M3 — Implement solar and date behavior.** Select and validate the Go
  implementation against recorded Astral examples and the current timezone
  rules. **Done:** documented tolerance, missing coordinates, polar dates,
  daylight-saving boundaries, and null-result behavior are covered. Depends on
  C1, P2.
  **Classification:** Migration required.
- [ ] **A7 — Add photo administration.** Upload, preview, edit captions,
  reorder, replace, and delete photos within moment administration. **Done:**
  server-side privileges and storage lifecycle checks pass; previews work for
  private storage. Depends on A5, M2.
  **Classification:** Retirement required.
- [ ] **N1 — Preserve notifications and push delivery safely.** Preserve
  notification API/deep-link contracts and deduplication, implement the chosen
  visibility policy, and coordinate delivery with committed application writes.
  **Done:** failed/rolled-back writes send no push; in-app notification
  deduplication holds; visibility rules prevent notifying unauthorized recipients;
  invalid devices are disabled; outbound timeouts/failures are handled. Keep
  request/delivery concurrency and response buffers bounded and observable.
  Preserve the existing best-effort delivery model; no broker, durable outbox,
  persistent delivery history, or retry worker is required for this task.
  Depends on C2, C3, C4, D5. **Classification:** Migration required.
- [ ] **A8 — Add essential notification and device operations.** Inspect
  existing notification records and device enabled state; disable devices.
  **Done:** staff can perform these agreed workflows, credentials are redacted,
  and changes are attributed. No persisted delivery-state diagnostics are
  required. Depends on A3, N1. **Classification:** Retirement required.

### 5. Resource efficiency

Resource measurement is required work. The provisional 30 MiB idle target is not
a hard gate. Review memory benefit and compatibility together; do not achieve a
lower number by dropping required functionality, excluding workers, or measuring
only Go heap allocations.

- [ ] **E1 — Establish a comparable Django resource baseline.** Define and
  record the protocol before implementing the proof: same host or equivalent
  isolated environment, systemd/cgroup accounting, application build/runtime,
  database/media dataset, cache state, warm-up, time windows, request mix/rate,
  concurrency, and repetitions. Include quiescent idle, sustained representative
  use, upload bursts, thumbnail generation, and post-load recovery. **Done:**
  repeatable fixtures and raw time series report idle/sustained memory, peak,
  error rate, throughput, and latency; startup/binary or artifact size are
  informational. State the peak reset or fresh-unit procedure and accounting
  window. Attribute anonymous/file memory where available. Preserve the supplied
  Takin readings as historical context, not a measured idle baseline. Depends on
  P1, P2. **Classification:** Migration required.
- [ ] **E2 — Measure the Go compatibility proof.** Run the comparable idle and
  feed workload portions of E1 against G3 using an optimized normal build,
  separately from race/profiling instrumentation. **Done:** compare complete
  service memory with Django, describe features absent from the proof, and
  establish a realistic provisional idle budget. Report the gap to 30 MiB and
  likely remaining memory costs; record the continuation decision without
  treating 30 MiB as a fixed threshold. Depends on E1, G3.
  **Classification:** Migration required.
- [ ] **E3 — Bound and measure the complete application's working set.** Run
  E1 across required public/admin workflows, large supported photos, thumbnail
  decodes, database pool saturation, push processing, and repeated load/recovery
  cycles. Verify streaming where feasible and bounds on buffers, goroutines,
  queues, requests, and database connections, including failure paths. **Done:**
  report idle, sustained, peak, and recovery memory plus errors/latency; explain
  retained growth and account for every application process. No new persistent
  worker/service is assumed; if one is justified, include it and its idle cost.
  Depends on E2, I2, C1–C4, M1–M3, N1, A1–A8.
  **Classification:** Migration required.
- [ ] **E4 — Provide development-only Go heap profiling.** Document and add
  explicitly enabled development profiling for allocation/retention diagnosis.
  **Done:** heap captures explain upload, database, and background-processing
  allocations; profiling endpoints are absent or disabled and inaccessible in
  production by default. Profile data uses synthetic fixtures and is treated as
  potentially sensitive. Compare normal service measurements separately from
  profiler overhead. Depends on G1. **Classification:** Migration required.
- [ ] **E5 — Evaluate GC and runtime memory configuration from measurements.**
  Use E3/E4 evidence to compare defaults with candidate garbage-collection and
  Go runtime memory-limit settings. **Done:** record the chosen settings or the
  decision to retain defaults, CPU/latency tradeoffs, allocation/heap behavior,
  and complete service memory with OS/cgo/SQLite headroom. Distinguish the Go
  runtime memory budget from systemd's service limit; do not treat either as a
  guarantee that image requests fit. Confirm selected behavior with E1's protocol.
  Depends on E3, E4. **Classification:** Migration required.

### 6. Follow-up enhancements (not release dependencies)

- [ ] **N2 — Evaluate durable push delivery.** Consider an outbox, retries,
  deduplication across crashes, retention, and optional workers after the baseline
  migration. Reuse proven Quickmill infrastructure where appropriate. **Done:**
  D8 records the reliability benefit, extra memory/operations cost, and justification
  for any additional persistent service; adopted behavior has crash/retry checks
  and updated resource measurements. Depends on N1, E5, R4.
  **Classification:** Follow-up.
- [ ] **A9 — Add richer administrative history tooling.** Consider reusable
  history displays, diff/search/export, and optional historical-log presentation
  after basic attribution is working. **Done:** scope follows actual staff needs
  and preserves record visibility/redaction rules. Depends on A3, R4.
  **Classification:** Follow-up.
- [ ] **A10 — Add durable delivery diagnostics.** Expose persisted delivery
  attempts and provider outcomes only if N2 implements the underlying state.
  **Done:** distinguish queued/attempted/provider-accepted/failed states without
  implying provider acceptance proves device delivery. Depends on A8, N2.
  **Classification:** Follow-up.

### 7. Validation, release, and Django retirement

- [ ] **V1 — Run public API and client parity checks.** Cover all P1 routes
  with synthetic differential requests plus web/mobile journeys: registration,
  login/logout, posting/uploading, sharing, friends, comments/reactions,
  conversion, notifications, and profile changes. **Done:** every required
  contract passes; intentional changes are documented; shared TypeScript checks
  and client builds/typechecks pass. Depends on I2, C1–C4, M1–M3, N1.
  **Classification:** Migration required.
- [ ] **V2 — Run the admin acceptance suite.** Exercise every required workflow
  A1–A8 with privileged, restricted-staff, non-staff, and inactive identities.
  **Done:** workflows are usable end to end; direct requests enforce privileges;
  relationship effects, error handling, and change history pass. Depends on A1–A8.
  Basic attribution includes user/group operations. Rich history and delivery
  diagnostics are explicitly excluded from this gate.
  **Classification:** Retirement required.
- [ ] **V3 — Verify Go and SQLite concurrency.** Run `go test -race ./...` from
  `ray-go/` on supported development/CI environments, and separate database
  integration scenarios using the selected pool limits, busy timeout, journal
  mode, and transaction boundaries. Exercise simultaneous friendship changes,
  competing profile claims/relinks, custom-sharing updates, and public/admin
  writes. **Done:** no detected Go data races; database-level checks demonstrate
  no lost grants/revocations, duplicate identity links, partial writes, or broken
  foreign keys. Lock contention/timeouts produce documented bounded behavior.
  Repeat relevant load cases under normal builds for E3; race detection is not
  proof of database transaction correctness. Depends on G2, C1–C4, A1–A8.
  **Classification:** Migration required.
- [ ] **R1 — Prepare deployment and recovery.** Add production build/service
  configuration using the existing systemd and nginx architecture, health/error monitoring,
  backup instructions, and an operator/bootstrap-admin recovery command.
  **Done:** isolated rehearsal deploys from a clean checkout; staff can recover
  access; public and admin route ownership is unambiguous; service readiness,
  graceful shutdown, restart, journal logging, and database-file permissions are
  verified. Use the existing SQLite path, avoid port/socket conflicts, and apply
  the measured runtime/resource configuration. No persistent worker is required
  by baseline N1. Depends on G1, A2, N1, E5.
  **Classification:** Retirement required.
- [ ] **R2 — Rehearse cutover and rollback.** Restore a consistent database and
  media backup in isolation; verify rows, IDs, constraints, access reconciliation,
  and old/new media. Stop writes/workers during the ownership switch and test
  routing back to Django with compatible post-cutover data. **Done:** measured
  steps, maintenance window, rollback triggers, and post-write rollback limits
  are documented. Do not assume restoring an old backup preserves new writes.
  Verify backups under the selected SQLite journal mode, including consistent
  handling of WAL/checkpoints if selected. Rehearse fresh browser sign-in while
  preserving passwords/mobile tokens. Dependencies exclude N2/A9/A10.
  Depends on V1, V2, V3, R1. **Classification:** Retirement required.
- [ ] **R3 — Execute the approved production cutover.** Capture backups, stop
  the old write owner, apply rehearsed changes, switch public/admin routes,
  start the new application/workers, and perform user/admin smoke checks.
  **Done:** checks pass within the agreed window or the rollback procedure runs.
  Capture comparable post-cutover idle/service measurements and start the E1
  observation protocol; do not treat the historical peak as a controlled test.
  Depends on R2 and explicit production authorization.
  **Classification:** Retirement required.
- [ ] **R4 — Retire Django after the observation window.** Remove temporary
  preview/compatibility infrastructure only after stability and recovery are
  demonstrated. **Done:** no required workflow depends on Django, admin
  acceptance remains green, and operational documentation matches deployment.
  Record post-migration idle, sustained, and peak service memory plus workload
  context during the observation window; reconcile material differences from
  E5's rehearsal and report the operational benefit and gap to the provisional
  target. Retirement requires reviewed resource evidence, not an unapproved
  numerical memory threshold or follow-up enhancements.
  Depends on R3 and completion of the observation window defined in R2.
  **Classification:** Retirement required (post-cutover).

## Estimates and sequencing

These are provisional planning allowances, not delivery predictions. They assume
one developer familiar with Ray, coding-agent assistance, a stable framework
choice, and SQLite retained. Routine translation is suitable for agent
implementation; identity, authorization, deletion, transaction, memory tradeoffs,
and cutover decisions need human review. Each workstream includes its local
checks; the integrated verification row covers cross-system checks/rehearsals.

| Workstream | Engineering days | Main uncertainty |
| --- | --- | --- |
| Contracts, fixtures, decisions, conventions (P1–P4) | 3–5 | Undocumented workflows and verified Quickmill reuse |
| Foundation, schema, proof (G1–G3) | 6–10 | Legacy schema and driver behavior |
| Identity compatibility (I1–I2) | 5–9 | Legacy credentials and browser contract parity; active-session translation excluded |
| Content and relationships (C1–C4) | 7–12 | Access invariants and intentional behavior changes |
| Media and solar behavior (M1–M3) | 5–8 | Image format and calculation parity |
| Required notifications and push (N1) | 2–4 | Visibility, deduplication, and bounded best-effort delivery |
| Full agreed admin scope with basic attribution (A1–A8) | 10–17 | Privilege model and actual administrative usage |
| Resource efficiency (E1–E5) | 4–7 | Measured upload/runtime behavior and justified tuning |
| Integrated verification and release (V1–V3, R1–R4) | 8–13 | Concurrency, device validation, and rollback compatibility |
| **Required total** | **50–85** | Before additional contingency; follow-ups excluded |

Retain approximately **60–100 engineering days (12–20 full-time weeks)** as a
provisional allowance with contingency, not a calibrated promise. Scope removed
from the release is offset here by explicit resource/concurrency work; do not
infer a reliable speedup or treat this range as justification to fill the budget.
N2/A9/A10 require separate estimates only if scheduled. Calendar duration also
includes part-time availability, decisions, and the observation window.

Recalibrate as stable Quickmill evidence becomes available using its actual scope, elapsed engineering
effort, reusable components, and time spent on architectural review/testing.
Re-estimate again after G3/E2 and the admin inventory. Quickmill's completion,
reuse inventory, and observed coding-agent velocity have not been independently
verified in this planning change.

Suggested sequence when implementation resumes:

1. Review Quickmill; complete P1/P2/P4 and relevant P3 decisions; establish E1.
2. Complete G1–G3 and E2. Add E4 development profiling after G1. Review the
   compatibility evidence, likely memory benefit, provisional target, and effort.
3. Implement I1/I2, A1/A3/A2, C1–C4, A4–A6, M1–M3/A7, and N1/A8 in dependency
   order. A3 and A2 may develop together, but A2 is not accepted without attribution.
4. Complete V1/V2/V3 and E3/E5, then R1/R2. Resource and concurrency checks feed
   fixes back into the relevant workstream; profile/race builds stay separate
   from the final memory comparison.
5. Execute R3 only with production authorization; complete observation and R4.
6. Schedule N2/A9/A10 separately if their value warrants the operational cost.

Some workstreams can overlap once prerequisites are complete. No required task
depends on a follow-up task. EX-003 is ready for review; later increments require
individual authorization. Admin architecture D9 does not block the proof.

## Required retirement gate

Django retirement requires public contracts, admin workflows A1–A8 including
basic change attribution, authorization/integrity/concurrency checks, media
compatibility, resource evidence E1–E5, and recovery rehearsals. Review the
post-cutover resource report during observation. An unfinished agreed admin
replacement is a blocker; N2, A9, and A10 are not. The 30 MiB idle target remains
provisional unless a later evidence-based decision explicitly changes it.

Keep SQLite, systemd, and nginx. Preserve passwords/mobile tokens and require
fresh browser sign-in. Keeping Django admin temporarily is a development bridge,
not the completed target architecture. Ray runtime implementation has not begun.
