# Goravel migration: bounded execution increments

Status: EX-011 committed; EX-012 ready for review. No later increment authorized.
Health-only Goravel foundation exists; no Ray domain functionality is enabled.

The [40-task backlog](goravel-migration-plan.md) is authoritative for scope,
release classifications, decisions, and parent acceptance criteria. This plan
decomposes it into work sessions. The [progress log](goravel-progress.md) is the
resume point. An increment completes only its stated slice, not its whole parent.

The initial compatibility/memory proof remains independent of administrative
architecture. The user has deferred the admin frontend/shared-framework choice
to D9. Later React-specific cards, paths, and `U(CASE)` commands are provisional
and must be aligned with that evaluation before EX-029; they do not select a
framework or add a prerequisite to EX-001–EX-021.

Usage allowances determine when work pauses and resumes. Apply the backlog's
[engineering principles](goravel-migration-plan.md#engineering-principles) when
choosing architecture and implementation: durable design, reliable verification,
security, and demonstrated reuse justify additional effort. Compare alternatives
on their merits, including long-term maintenance and operations, rather than
selecting whichever fits the current session fastest.

**Open architectural gate:** [PROV-001 access provenance](migration/access-provenance.md)
must be resolved under EX-023 before access reconciliation or production access-data
transformation. Storage mappings do not satisfy this gate or authorize schema changes.

## Session contract

1. The user authorizes one ID, for example: “Implement EX-002, verify it, and stop
   for review.” Do not automatically advance to another increment. A production
   action requires authorization for that specific production increment.
2. Read the progress log, the selected card, its parent task, applicable repository
   instructions, and only the relevant files. Check `git status --short` and the
   prerequisites. Do not repeat whole-repository discovery or replan the migration.
3. Make one bounded change. Use established conventions and routine judgment;
   ask only for missing access or consequential unresolved decisions. If a card
   proves too large, split its remaining scope into suffixed IDs such as EX-038a
   before coding that remainder. Record the split and dependencies; never silently
   expand the objective. Split implementation across sessions rather than reduce
   necessary design, security, or testing work to fit the allowance. Avoid
   unrelated refactoring and speculative abstractions.
4. Run targeted verification and `git diff --check`. The commands below are
   planned interfaces, not evidence that files or tests already exist. The owning
   increment creates its tests/tools; record actual paths and commands in the
   progress log. A named Go test must appear and pass in verbose output; zero
   matching tests is not success. Do not add placeholder tests to satisfy a card.
   Targeted checks control iteration scope; broaden verification when coupling or
   risk requires it, even outside a milestone. If verification cannot finish in
   the session, record the increment as incomplete rather than weaken acceptance.
5. Update the progress log with results, artifacts, decisions, and the next
   eligible ID. Stop at the stated boundary with a coherent diff ready for review.
   The user reviews and commits, or explicitly authorizes Codex to commit only
   that increment after its checks pass. Do not stage unrelated changes. Record
   the commit hash after it exists. Prefer the next increment to start from that
   reviewed, committed state.
6. If blocked or budget is tight, stop before starting another feature. Never
   claim completion on failing checks. Leave incomplete code isolated/disabled
   and clearly record it; do not discard unrelated work to manufacture a clean
   tree. A preflight may consume the session if a required prerequisite is absent.

Small means one narrow adapter, test case, document, or endpoint. Medium means
one cohesive behavior with its failure cases. No large increment is scheduled;
split anything discovered to be large. These labels are not token guarantees.

All cards inherit authorization, relevant decision resolution, and their
parent's scope boundaries. Prerequisites below describe increment dependencies;
full parent closure still requires the backlog's dependencies and acceptance
criteria. Upstream slices may be developed before a parent closes, but no
incomplete feature may be represented as production ready. Tasks such as P3
and G3 close only after their final evidence/decision increments.

## Verification notation and artifact layout

Paths below are expected components, not pre-created files. Keep Go code inside
`ray-go/`, admin UI inside `ray-web/`, test harnesses inside `scripts/migration/`,
and detailed evidence/decisions inside `docs/migration/`. Keep generated databases,
uploads, raw profiles, tokens, and long output in a scratch directory such as
`/tmp/ray-migration/`, outside version control. Never use the live database as a
fixture. Adopt the pinned framework's actual package conventions at EX-008;
record any path changes once rather than rediscovering them every session.

The following command shorthand keeps cards compact. Substitute the card's
literal test name for `NAME`; it names an expected Go test added by that card.

| Notation | Targeted command / check |
| --- | --- |
| `D` | `git diff --check`; manually check the card's cited sources/links and acceptance checklist |
| `G(NAME)` | From `ray-go/`: `go test ./... -run '^NAME$' -count=1 -v`; confirm the named test actually runs |
| `W` | `npm --prefix ray-web run build` |
| `U(CASE)` | `npm --prefix ray-web run test:admin -- CASE`; EX-029 establishes this focused component-test script and documents the selected runner |
| `Client` | `node --test ray-shared/tests/*.test.cjs ray-mobile/tests/*.test.cjs` and, from `ray-mobile/`, `npx tsc --noEmit` |
| `Proof` | `python3 scripts/migration/compare.py --suite proof`; EX-019 creates the harness against isolated Django/Go instances |
| `Full` | `python3 scripts/migration/compare.py --suite public`; EX-070 extends the same harness |

Commands that require Linux service accounting run only on an explicitly selected
isolated benchmark host, not automatically on Takin. Resource tooling must accept
explicit service/manifest/output arguments and refuse live database writes.
EX-006 defines their final interface; example service names here are test units.
Production access is not assumed or granted by this planning document.

## Initial compatibility and memory checkpoint

This milestone is intentionally more than the suggested thirteen sessions: it
separates the controlled Django baseline, schema checks, and proof endpoints so
each can stop safely. EX-020/EX-021 give an early memory/compatibility decision
before implementing the rest of the product. A read-only proof cannot predict
upload peaks or the full admin application's final footprint.

### EX-001 — Inventory stable Quickmill conventions

Parent: P3. Prerequisites: authorized Quickmill repository access. Effort: small.
Objective/components: document verified framework/version, structure, SQLite,
auth, tests, deployment, and reusable assets in `docs/migration/quickmill-reuse.md`.
Acceptance: source references distinguish stable patterns from work in progress;
D1 is recorded or remains explicitly blocked; no code copied wholesale.
Verification: D; inspect only the referenced Quickmill files and manifests.
Safe stop: reusable-pattern inventory ready for review; Ray runtime untouched.

### EX-002 — Inventory Ray's public API contracts

Parent: P1. Prerequisites: none beyond session authorization. Effort: medium.
Objective/components: document routes and contract examples in
`docs/migration/api-contracts.md`, citing `config/urls.py`, viewsets, serializers,
and the two client transports.
Acceptance: generated routes, conversion, auth, errors, nulls/decimals/dates,
ordering, and upload fields are mapped; uncertain behavior is marked for fixtures.
Verification: D; `rg -n 'path\(|register\(|@action' config/urls.py moments/views.py`.
Safe stop: inventory committed/reviewable without adding endpoints or fixtures.

### EX-003 — Inventory administrative and deployment contracts

Parent: P1. Prerequisites: EX-002. Effort: small.
Objective/components: inventory `moments/admin.py`, inherited user/group actions,
`deploy/ray.service`, nginx, and current operational constraints in
`docs/migration/admin-contracts.md`.
Acceptance: each required admin workflow maps to A1–A8; additions are identified;
SQLite/systemd/nginx and one-worker/two-thread baseline remain explicit.
Verification: D; compare the inventory with existing registrations and deployment files.
Safe stop: P1 evidence complete; no deployment configuration changes.

### EX-004 — Record implementation conventions

Parents: P3, P4. Prerequisites: EX-001, EX-003. Effort: small.
Objective/components: add scoped repository instructions for `ray-go/`, domain
services, public/admin boundaries, test naming, mutations, and bounded sessions;
record chosen dependency versions in `docs/migration/decisions.md`.
Evidence: [scoped instructions](../AGENTS.md),
[conventions](migration/implementation-conventions.md),
[dependency choices and smoke evidence](migration/decisions.md), and independent
[production exposure register](production-security-review.md). The official
CGO-free driver is selected for the proof; Linux resource suitability remains
unverified. EX-008 verifies bootstrap/build and scans application dependencies;
EX-009–014 verify path guards and full SQLite semantics. Keep D9 deferred.
Acceptance: stable Quickmill conventions are cited; exceptions and remaining
decisions are explicit; no new approval requirement for routine work.
Verification: D; check instructions against the backlog and D1 evidence.
Safe stop: conventions ready; application directory still unscaffolded.

### EX-005 — Create synthetic compatibility fixtures

Parent: P2. Prerequisites: EX-003. Effort: medium.
Objective/components: create a repeatable Django fixture generator and expected
access matrix in `scripts/migration/fixtures.py` and `docs/migration/fixtures.md`.
Acceptance: isolated users/tokens/groups and all sharing modes, nested content,
friendships, and representative media exist; fixed dates and explicit expected
outcomes make reruns deterministic; no production data or credentials.
Evidence: [fixture contract and limits](migration/fixtures.md); generator,
explicit mappings for all 89 catalog cases, independent seed/Django/Go copies
and a 240-entry legacy/target detail-access matrix. Runtime behavior remains
distinct from prepared fixture coverage; no target Go tests exist yet.
Verification: `.venv/bin/python -B scripts/migration/fixtures.py --output /tmp/ray-migration/fixtures`;
`.venv/bin/python -B scripts/migration/fixtures.py --check /tmp/ray-migration/fixtures`;
`.venv/bin/python -B -m unittest discover -s scripts/migration/tests -p test_fixtures.py -v`; D.
Safe stop: fixture artifacts validated and ignored; live SQLite unchanged.

### EX-006 — Define the comparable resource protocol and collector

Parent: E1. Prerequisites: EX-003, EX-005. Effort: medium.
Status: not started/not authorized; prerequisites satisfied. Still required before
EX-007; EX-008's native RSS smoke is not substitute evidence.
Objective/components: add `docs/migration/resource-protocol.json` and a bounded
collector/validator in `scripts/migration/resources.py` for idle, sustained,
peak, recovery, warm-up, repetitions, and whole-service accounting.
Acceptance: workloads, dataset, concurrency, windows, host/cache/runtime metadata,
peak-reset method, errors, and latency are explicit; synthetic collector tests
verify accounting; Go heap and service memory are distinguished.
Verification: `python3 scripts/migration/resources.py validate --manifest docs/migration/resource-protocol.json`;
`python3 -m unittest discover -s scripts/migration/tests -p test_resources.py`; D.
Safe stop: protocol/tool ready; no host benchmark or production operation run.

### EX-007 — Capture the controlled Django baseline

Parent: E1. Prerequisites: EX-005, EX-006; selected comparable isolated Linux host.
Effort: small.
Status: pending EX-006 and host selection. Still required by EX-015 and EX-020.
No prerequisite or acceptance gate is waived by doing EX-008 first.
Objective/components: run the existing Django application with synthetic data
under test systemd accounting and link a summarized baseline report.
Acceptance: idle, sustained, peak, and recovery results are reproducible and
include workload/window metadata; historical Takin readings remain separate.
Verification: `python3 scripts/migration/resources.py measure --manifest docs/migration/resource-protocol.json --service ray-migration-django --label django-baseline --output /tmp/ray-migration/django-baseline`;
collector validation and D. Record actual host and command in progress.
Safe stop: E1 evidence stored; temporary workload stopped; production untouched.

### EX-008 — Scaffold the pinned Goravel application

Parent: G1. Prerequisites: EX-004. Effort: small.
Scope clarification: the user's EX-008 authorization includes SQLite registration/
target safeguards, health, structured logging, shutdown, vulnerability scanning,
Linux CGO-free builds and preliminary native idle RSS. These bring foundation
parts of EX-009 forward without closing its later configuration/integration slice.
Objective/components: scaffold `ray-go/`, configuration examples, pinned Go
module dependencies, normal build, and targeted verification instructions.
Acceptance: clean-checkout boot/build works; no production secrets or routing;
logging, error-reporting configuration, and supported race command are documented.
Verification: from `ray-go/`, `go build ./...` and `go test ./...`; D.
Evidence: [scaffold report](migration/scaffold.md), [machine-readable results](migration/ex008-evidence.json),
and [application instructions](../ray-go/README.md). Eight native/race tests,
clean-copy boot/build, static Linux amd64/arm64 builds, repeated amd64 checksum,
module/vet checks and vulnerability scan passed. No Linux runtime/deployment or
formal resource comparison is claimed. G1 foundation acceptance is complete.
Safe stop: framework-only app builds; no Ray API or live-database access enabled.

### EX-009 — Configure isolated SQLite and health checks

Parents: G1, G2. Prerequisites: EX-008, EX-003. Effort: medium.
Status: ready for review. The user's EX-009 authorization adds canonical-fixture
per-connection/FK, rollback, contention and WAL experiments originally associated
with EX-014. This verifies raw SQLite behavior early, without closing EX-014 or G2
before their mapped/fresh-schema prerequisites. EX-008 supplied the foundation.
Objective/components: configure explicit test SQLite paths, pool bounds, busy
timeout, and health/readiness endpoints under `ray-go/config` and controllers.
Acceptance: per-connection foreign keys enforced; missing database/config produces
bounded readiness failure; startup never creates or migrates the live database.
Verification: G(TestSQLiteConfiguration), G(TestHealthReadiness); D.
Evidence: [SQLite report](migration/sqlite-verification.md) and
[results/source hashes](migration/ex009-evidence.json). Twelve native/race tests,
vet and CGO-free Linux cross-builds passed. Journal mode is preserved; pool 1/1,
busy timeout 1000ms and a two-second real DB-read probe remain proof defaults,
not representative workload tuning. No new memory measurement or gate is claimed.
Safe stop: health-only app runs against a scratch database.

### EX-010 — Map legacy user, group, and token storage

Parent: G2. Prerequisites: EX-009, EX-005. Effort: small.
Objective/components: map Django auth/user/group/token tables in `ray-go/` models
and repositories with explicit names/types.
Acceptance: IDs, memberships, active/staff flags, and token rows read unchanged;
no accidental timestamps, soft deletes, or automatic schema mutation.
Verification: G(TestLegacyIdentityMapping); D.
Evidence: [identity storage report](migration/identity-storage.md) and
[test/source hashes](migration/ex010-evidence.json). Eight explicit identity-table
mappings, a read-only Goravel store and credential redaction are verified against
canonical fixtures. Full native/race suites pass 14 named tests; vet and CGO-free
Linux all-package builds pass. Reads leave schema/data byte-identical. No native
token authentication, effective authorization or admin presentation is added.
Safe stop: tested read-only mapping; authentication not exposed yet.

### EX-011 — Map moments and access relationships

Parent: G2. Prerequisites: EX-010. Effort: medium.
Objective/components: map moments, persons, tags, access, friendships, comments,
reactions, and photos with explicit IDs, dates, nulls, and decimal handling.
Acceptance: fixture relationships round-trip through read queries without
truncation, implicit schema changes, or changed delete conventions.
Verification: G(TestMomentRelationshipMapping); D.
Evidence: [moment storage report](migration/moment-storage.md) and
[test/source hashes](migration/ex011-evidence.json). Eight raw mappings/read methods,
16 native/race tests, vet and CGO-free Linux all-package builds pass; private DB
remains byte-identical. PROV-001 records absent explicit/derived grant provenance;
no authorization, repair or delete behavior is implemented. G2 remains open.
Safe stop: mapping-only slice; no mutation endpoints or side effects.

### EX-012 — Map notification and device storage

Parent: G2. Prerequisites: EX-011. Effort: small.
Objective/components: map notification/dedupe and push-device tables, including
nullable relationships and enabled state, without sending notifications.
Acceptance: existing rows and fields read correctly; no credentials enter logs.
Verification: G(TestNotificationDeviceMapping); D.
Evidence: [notification/device storage report](migration/notification-storage.md)
and [verification hashes](migration/ex012-evidence.json). Two explicit tables, raw
recipient/device reads, credential redaction and byte-identical private DB verified.
Visibility, lifecycle, delivery and catalog target regressions remain separate.
Safe stop: remaining application tables mapped; outbound push still disabled.

### EX-013 — Establish existing and empty SQLite baselines

Parent: G2. Prerequisites: EX-012. Effort: medium.
Objective/components: add baseline migrations/schema checks for scratch copies
and fresh installations in `ray-go/database` and integration tests.
Acceptance: existing rows/IDs unchanged, fresh schema equivalent, constraints
and cascade/protect behavior verified; Django history is not blindly replayed.
Verification: G(TestExistingSQLiteBaseline), G(TestFreshSQLiteBaseline); D.
Safe stop: disposable databases pass; no live schema change.

### EX-014 — Verify SQLite connection and transaction behavior

Parent: G2. Prerequisites: EX-013. Effort: medium.
Status: pending. The user's EX-009 authorization already exercised raw canonical
SQLite per-connection integrity, contention, rollback and WAL snapshots. Reuse
those tests rather than recreate them; extend/review them against the completed
legacy/fresh schema mappings, deletion constraints and final journal policy before
closing G2. EX-009 does not waive EX-013 or the remaining acceptance criteria.
Objective/components: test configured pool/foreign-key/timeout behavior across
connections, chosen journal mode, rollback, and busy handling; record the choice.
Acceptance: tested per-connection integrity and bounded contention; WAL implications
for backups documented if selected; G2 acceptance evidence complete.
Verification: G(TestSQLiteConnectionIntegrity), G(TestSQLiteTransactions); D.
Safe stop: selected configuration verified; no production database operations.

### EX-015 — Verify existing-style mobile tokens

Parent: G3. Prerequisites: EX-007, EX-014. Effort: small.
Objective/components: add read-only `Authorization: Token …` middleware using
mapped synthetic legacy tokens, without token issuance or browser auth.
Acceptance: valid active user accepted; missing/invalid/revoked/inactive cases
match contracts; token values redacted.
Verification: G(TestLegacyTokenAuthentication); D.
Safe stop: token guard tested; no new authentication contract introduced.

### EX-016 — Implement read-only moment authorization

Parent: G3. Prerequisites: EX-015. Effort: medium.
Objective/components: implement query-scoped read access and `my_access` in
`ray-go/` services/repositories using existing access rows and author invariant.
Acceptance: the synthetic access matrix passes; unauthorized nested access is
excluded; derived access is not rewritten during reads.
Review [PROV-001](migration/moment-storage.md#prov-001--grant-provenance-is-not-stored):
raw access row existence does not establish valid permission or explicit origin.
Preserve distinct target expectations for stale/missing rows; do not infer origin
from current visibility or grantor.
Verification: G(TestMomentReadAccessMatrix); D.
Safe stop: pure read-access slice complete; no mutations.

### EX-017 — Implement the moments feed

Parent: G3. Prerequisites: EX-016. Effort: medium.
Objective/components: add `/api/moments/` GET and explicit response types with
ordering, nested metadata, counts, and compatible URLs/date/decimal/null fields.
Acceptance: fixtures match the contract for visible rows and denied identities;
read path has no notification or data-write side effects.
Verification: G(TestMomentsFeedContract); D.
Safe stop: feed GET works; write methods remain unavailable.

### EX-018 — Implement moment detail reads

Parent: G3. Prerequisites: EX-017. Effort: small.
Objective/components: add `/api/moments/{id}/` GET using the same authorized
query/serialization path as feed.
Acceptance: visible detail matches feed fields; unknown/forbidden IDs behave as
specified; nested references cannot reveal unrelated moments.
Verification: G(TestMomentDetailContract); D.
Safe stop: detail GET complete; no write endpoints exposed.

### EX-019 — Compare the Django and Go proof responses

Parent: G3. Prerequisites: EX-018, EX-005. Effort: medium.
Objective/components: create `scripts/migration/compare.py --suite proof` and
`docs/migration/proof-parity.md` against isolated instances of both apps.
Acceptance: feed/detail/auth-denial cases pass the full fixture matrix; normalize
only documented nondeterminism, not meaningful fields/order/access differences;
G3 is closed only when all required cases pass.
Verification: Proof; `python3 -m unittest discover -s scripts/migration/tests -p test_compare.py`; D.
Safe stop: proof parity evidence reviewed; temporary servers stopped.

### EX-020 — Measure proof memory against the Django baseline

Parent: E2. Prerequisites: EX-007, EX-019; same comparable measurement host.
Effort: small.
Objective/components: normal optimized Go build plus matched idle/feed resource
run; report whole-service results in `docs/migration/proof-memory.md`.
Acceptance: idle/sustained/peak/recovery and request outcomes compared with Django;
missing write/media/admin features noted; no race/profiler build comparison;
gap to 30 MiB and provisional revised budget reported without a hard threshold.
Verification: `python3 scripts/migration/resources.py measure --manifest docs/migration/resource-protocol.json --service ray-migration-go --label go-proof --output /tmp/ray-migration/go-proof`;
protocol validation, Proof, and D.
Safe stop: E2 comparison ready for review; no commitment to full implementation.

### EX-021 — Review the compatibility and memory checkpoint

Parent: P3. Prerequisites: EX-020. Effort: small.
Objective/components: record evidence, remaining uncertainty, actual session
effort/reuse, revised allowance, and continue/defer recommendation in the decision log.
Acceptance: no claim that a partial app guarantees full memory savings; next work
remains gated on the user's review and individual authorization.
Verification: D; cross-check EX-019/EX-020 reports and progress entries.
Safe stop: milestone review complete; later increments remain unauthorized.

## Identity, administration foundation, and domain writes

### EX-022 — Resolve administrative privilege and deletion policy

Parent: P3. Prerequisites: EX-021, EX-003. Effort: small.
Objective/components: record D2/D7 and password/session/token invalidation rules
in `docs/migration/decisions.md`, using the inventoried staff workflows.
Acceptance: staff versus privileged administration, last-admin protection,
deactivation/deletion effects, and privilege-change boundaries are explicit;
consequential choices have user resolution, not agent assumptions.
Verification: D; trace each decision to A1–A6 and relevant fixtures.
Safe stop: policies reviewable; no permissions or user records changed.

### EX-023 — Resolve identity-link and sharing corrections

Parent: P3. Prerequisites: EX-021. Effort: small.
Objective/components: resolve [PROV-001](migration/access-provenance.md), including
legacy reconstruction limits, preservation of legitimate custom grants, stale-access
handling and future provenance representation; record D4–D6 and fixture expectations for approved claiming,
old/new identity revocation, notification visibility, and omitted PATCH grants.
Acceptance: intentional corrections distinguished from parity, with resolved
human choices and negative-case expectations; no silent privacy changes. PROV-001
resolution and verification strategy must be approved before access reconciliation
or production access-data transformation; no automatic rebuild of all grants.
Verification: D; compare decision matrix with EX-005 fixtures and backlog.
Safe stop: corrected behavior specified before mutation implementation.

### EX-024 — Verify legacy passwords and active-user identity

Parent: I1. Prerequisites: EX-022, EX-023. Effort: small.
Objective/components: add legacy password verification through established
libraries and identity lookup in `ray-go/` authentication services.
Acceptance: valid/invalid stored-format fixtures and inactive users behave as
specified; password encoding retained, no password/token logging.
Verification: G(TestLegacyPasswordCompatibility); D.
Safe stop: credential verification service tested; no session or issuance API yet.

### EX-025 — Implement native token issuance and revocation

Parent: I1. Prerequisites: EX-024. Effort: medium.
Objective/components: implement `/api/auth/token/` and token revoke via identity
services, preserving existing-token reuse and response contracts.
Acceptance: issue/reuse/revoke/invalid-credential cases pass; previously stored
tokens remain valid until revoked; no forced JWT change.
Verification: G(TestNativeTokenLifecycle); D.
Safe stop: token lifecycle endpoints complete and independently tested.

### EX-026 — Implement registration and user identity responses

Parent: I1. Prerequisites: EX-025. Effort: medium.
Objective/components: add transactional account/profile creation, registration
flags/invite handling, token registration, and user/group response adapters.
Acceptance: duplicate/invite/validation failures leave no partial identity;
groups and linked profile defaults match contracts; I1 evidence complete.
Verification: G(TestRegistrationContract), G(TestUserIdentityContract); D.
Safe stop: native registration/identity slice complete; no browser login enabled.

### EX-027 — Implement browser CSRF and session foundation

Parent: I2. Prerequisites: EX-026. Effort: medium.
Objective/components: add session/CSRF middleware, cookie attributes, credentialed
CORS/origin rules, and `/api/auth/csrf/` compatibility in `ray-go/`.
Acceptance: trusted-origin flow works; missing/invalid CSRF denied; old Django
sessions do not authenticate; no compatibility decoder for old sessions.
Verification: G(TestBrowserCSRFContract); D.
Safe stop: protected session foundation tested without changing client transports.

### EX-028 — Complete browser sign-in, sign-out, and registration

Parent: I2. Prerequisites: EX-027. Effort: medium.
Objective/components: wire browser login/logout/register/me/users to established
identity services and verify with the existing web client.
Acceptance: fresh sign-in works, session rotation/logout behave correctly,
inactive users denied, mobile tokens unaffected, real-browser CSRF flow passes.
Verification: G(TestBrowserAuthenticationContract); W; manual sign-in/logout
on isolated services with commands/observations recorded.
Safe stop: I2 complete; no production session or routing changes.

### EX-029 — Build the protected admin shell and reusable UI primitives

Parent: A1. Prerequisites: EX-028, EX-022; D9 resolved separately. Effort: medium.
Objective/components: add preview-only admin routes, navigation, focused UI-test
script, and minimal reusable table/form/selector/action components in `ray-web/`.
Acceptance: no admin content before authorization; loading/denial/error states
tested; primitives stay local and usage-driven; no generic admin framework.
Verification: U(shell); W; D. Define/document the test runner and CASE interface.
Safe stop: shell uses explicit empty states; no fake successful writes or insecure fallback.

### EX-030 — Implement the server-side admin authorization boundary

Parent: A1. Prerequisites: EX-029, EX-022. Effort: small.
Objective/components: add session-authenticated staff/capability middleware and
identity endpoint for `/api/admin/`, wiring the shell to it.
Acceptance: anonymous/non-staff/inactive/demoted users denied on direct requests;
restricted staff cannot self-elevate; UI hiding is not the enforcement mechanism.
Verification: G(TestAdminAuthorizationBoundary); U(access); W; D.
Safe stop: authorized admin shell works; no administrative mutation APIs yet.

### EX-031 — Persist basic administrative change attribution

Parent: A3. Prerequisites: EX-030. Effort: small.
Objective/components: add minimal actor/action/target/time/change records and a
transactional service hook; preserve old Django log rows.
Acceptance: successful writes can commit with attribution; rolled-back writes
do not claim success; sensitive fields excluded; migration additive and tested.
Verification: G(TestAdminAttributionTransactions); D.
Safe stop: attribution foundation verified without enabling unaudited writes.

### EX-032 — Add basic operator access to change records

Parent: A3. Prerequisites: EX-031. Effort: small.
Objective/components: expose a limited authorized record view or read command
and document retention/access rules; avoid rich search/diff/export.
Acceptance: operators can inspect minimal attribution; restricted access and
redaction verified; A3 foundation complete.
Verification: G(TestAdminAttributionInspection); D; exercise the chosen read interface.
Safe stop: basic attribution usable; richer tooling remains A9.

### EX-033 — Implement administrative user listing and ordinary edits

Parent: A2. Prerequisites: EX-032, EX-022. Effort: medium.
Objective/components: add paginated/searchable user reads and approved ordinary
field/create/deactivate operations under admin services/endpoints.
Acceptance: validation, actor attribution, active-state changes, and server-side
capability checks pass; privileged fields cannot be mass-assigned.
Verification: G(TestAdminUserOperations); D.
Safe stop: tested user API slice; no unsupported privilege controls displayed.

### EX-034 — Add administrative user screens

Parent: A2. Prerequisites: EX-033. Effort: medium.
Objective/components: add user list/detail/create/edit/deactivate screens using
EX-029 primitives, with explicit action confirmations and server errors.
Acceptance: each implemented endpoint works end to end; denied actions stay
denied through direct requests; forms reflect capability boundaries.
Verification: U(users); W; G(TestAdminUserOperations); D.
Safe stop: ordinary user administration reviewable without group/password extensions.

### EX-035 — Implement privileged account and group actions

Parent: A2. Prerequisites: EX-034. Effort: medium.
Objective/components: add explicit group membership, privilege, and password
set/reset services/endpoints according to D2/D7; split by action if needed.
EX-003's existing token-administration requirements also belong to A2; split
token metadata/issuance/revocation into a separately bounded subincrement before
implementing that slice rather than folding it into one oversized session.
Acceptance: last-admin protection, staff restrictions, group compatibility,
credential redaction, attribution, and invalidation policy pass.
Verification: G(TestAdminPrivilegedAccountActions); D.
Safe stop: privileged APIs tested; no generic raw-user update bypass.

### EX-036 — Add privileged-account controls and close user administration

Parent: A2. Prerequisites: EX-035. Effort: medium.
Objective/components: add authorized group/password/privilege controls to user
screens, reusing selectors/actions and never displaying existing passwords.
Acceptance: all agreed A2 workflows usable; restricted-staff cases and changed
session/token state verified; basic attribution covers every action.
Verification: U(privileged-users); W; G(TestAdminPrivilegedAccountActions); D.
Safe stop: A2 complete; broader admin replacement remains unfinished.

### EX-037 — Implement atomic moment creation

Parent: C1. Prerequisites: EX-026, EX-023, resolved PROV-001. Effort: medium.
Objective/components: add moment creation service with tags, grants, validation,
and author-access invariant; no notification delivery yet.
Acceptance: each visibility mode produces expected access; invalid nested data
rolls back everything; fixture read behavior remains unchanged.
Verification: G(TestMomentCreationTransaction); D.
Safe stop: creation service tested; no incomplete public mutation route exposed.

### EX-038 — Implement moment updates and sharing replacement semantics

Parent: C1. Prerequisites: EX-037. Effort: medium.
Objective/components: implement partial/full update service with atomic tag/access
resynchronization, including omitted versus explicit sharing fields.
Acceptance: D6 behavior passes; no author-access loss or stale unauthorized
grants; failed relationship replacement rolls back.
Verification: G(TestMomentUpdateSharingTransaction); D.
Safe stop: mutation service coherent; unrelated endpoints untouched.

### EX-039 — Implement moment deletion and conversion

Parent: C1. Prerequisites: EX-038. Effort: medium.
Objective/components: add explicit delete and Looking Ahead conversion actions,
preserving original note and relation/deletion policy.
Acceptance: allowed transitions and failures match contracts; no partial
conversion or orphaned relational records; media cleanup policy is explicit.
Verification: G(TestMomentDeleteConvert); D.
Safe stop: actions tested at service boundary; no unsafe direct model writes.

### EX-040 — Expose and verify public moment mutations

Parent: C1. Prerequisites: EX-039. Effort: medium.
Objective/components: wire POST/PUT/PATCH/DELETE/convert HTTP adapters to the
completed services with contract validation/errors and authorization.
Acceptance: all C1 contracts and negative cases pass; no notification feature
advertised until N1; reads retain proof parity.
Verification: G(TestMomentMutationContracts); Proof; D.
Safe stop: C1 slice complete with its known notification integration pending N1.

### EX-041 — Implement person and profile public operations

Parent: C2. Prerequisites: EX-040, EX-023. Effort: medium.
Objective/components: implement person CRUD and own/visible-person profile
reads/edits using identity/profile services, initially excluding new claims.
Acceptance: shared records versus owner/creator editing rules match contracts;
unrelated profiles cannot be read through person IDs.
Verification: G(TestPersonProfileContracts); D.
Safe stop: tested person/profile paths; claiming remains explicitly unavailable.

### EX-042 — Implement approved claiming and administrative relinking service

Parent: C2. Prerequisites: EX-041. Effort: medium.
Objective/components: add D4-approved claim/link/relink and missing-profile
services with old/new derived-access reconciliation.
Acceptance: competing links cannot violate uniqueness; historical grants change
atomically for both identities; rejected claims grant nothing.
Verification: G(TestProfileLinkAccessTransaction); D.
Safe stop: C2 complete; only approved linking paths enabled.

### EX-043 — Implement friendship requests and acceptance

Parent: C3. Prerequisites: EX-040. Effort: medium.
Objective/components: add friend listing/request/accept, reciprocal acceptance,
and atomic friends-only historical-access resynchronization.
Acceptance: self/duplicate/invalid acceptance cases denied; both users' access
correct after acceptance; no push side effects until N1 integration.
Verification: G(TestFriendshipAcceptanceContracts); D.
Safe stop: acceptance slice tested; removal remains next increment.

### EX-044 — Implement friendship removal and access revocation

Parent: C3. Prerequisites: EX-043. Effort: small.
Objective/components: add removal service/endpoint and atomic two-sided access
revocation, retaining unrelated custom grants.
Acceptance: removed friends lose derived access; stale reads/partial updates
covered by tests; API failures match contract.
Verification: G(TestFriendshipRemovalAccess); D.
Safe stop: C3 complete; no admin raw-table friendship operations.

### EX-045 — Implement public comments

Parent: C4. Prerequisites: EX-040. Effort: medium.
Objective/components: add nested comment CRUD with moment visibility and
author/editor policies through shared services.
Acceptance: mismatched moment/comment IDs and unauthorized writes rejected;
access revocation removes nested access; counts and errors match contracts.
Verification: G(TestCommentContracts); D.
Safe stop: comment behavior verified; notification integration deferred to N1.

### EX-046 — Implement public reactions

Parent: C4. Prerequisites: EX-045. Effort: small.
Objective/components: add nested reaction list/create/retrieve/delete and duplicate
handling, preserving count/type/author response fields.
Acceptance: duplicate and cross-moment cases behave correctly; author/editor
deletion policy enforced; C4 evidence complete.
Verification: G(TestReactionContracts); D.
Safe stop: reactions tested independently; no unrelated moderation UI changes.

## Complete the administrative and media workflows

### EX-047 — Implement person/profile administration APIs

Parent: A4. Prerequisites: EX-036, EX-042. Effort: medium.
Objective/components: add staff search/edit/link/missing-profile and approved
delete/reassign actions using completed C2 services and attribution.
Acceptance: all A4 operations preserve uniqueness and old/new identity access;
privileged actions cannot bypass D4/D7.
Verification: G(TestAdminProfileOperations); D.
Safe stop: admin profile APIs verified; no partially working profile controls.

### EX-048 — Implement person/profile administrative screens

Parent: A4. Prerequisites: EX-047. Effort: medium.
Objective/components: add person lists/details and approved relationship actions
with clear consequences and reusable forms/selectors.
Acceptance: search, edits, linking, missing-profile action, and permitted destructive
actions usable; failures and denied controls covered; A4 complete.
Verification: U(profiles); W; G(TestAdminProfileOperations); D.
Safe stop: profile administration complete without raw access-row editing.

### EX-049 — Implement administrative moment APIs

Parent: A5. Prerequisites: EX-042, EX-032. Effort: medium.
Objective/components: expose authorized staff search/filter/edit/convert/tag/share
actions through C1/C2 services, with elevated policy separated from user ownership.
Acceptance: staff moderation works without personal access; ordinary users remain
denied; author and derived-access invariants and attribution preserved.
Verification: G(TestAdminMomentOperations); D.
Safe stop: administrative moment endpoints complete; no generic raw-field bypass.

### EX-050 — Implement administrative moment screens

Parent: A5. Prerequisites: EX-049. Effort: medium.
Objective/components: add list/detail/edit/conversion and sharing/tag selectors
with usable validation and confirmations in the existing React admin shell.
Acceptance: A5 workflows work end to end with capability-aware controls; failures
do not leave the UI falsely reporting a successful sharing change.
Verification: U(moments); W; G(TestAdminMomentOperations); D.
Safe stop: moment administration complete except photos handled separately by A7.

### EX-051 — Implement comment/reaction moderation APIs

Parent: A6. Prerequisites: EX-046, EX-032, EX-044. Effort: medium.
Objective/components: add explicit administrative inspection and supported
moderation actions using C4 services and basic attribution.
Acceptance: restricted/non-staff direct requests denied; dependent counts and
relationships remain valid; no silent bypass through nested IDs.
Verification: G(TestAdminContentModeration); D.
Safe stop: tested moderation APIs without unfinished UI actions.

### EX-052 — Implement comment/reaction moderation screens

Parent: A6. Prerequisites: EX-051. Effort: small.
Objective/components: add content inspection and permitted moderation actions to
admin screens using existing action/table primitives.
Acceptance: staff workflows show errors/confirmations correctly and produce
attributed changes; unsupported actions not offered.
Verification: U(moderation); W; G(TestAdminContentModeration); D.
Safe stop: content moderation complete; friendship administration remains separate.

### EX-053 — Implement friendship administrative actions

Parent: A6. Prerequisites: EX-052, EX-044. Effort: medium.
Objective/components: add one cohesive friendship inspection/action API and UI
using the C3 transition services; split API/UI into suffixed IDs if necessary.
Acceptance: authorized actions preserve status/uniqueness and two-sided access;
invalid transitions denied and attributed; A6 workflows complete.
Verification: G(TestAdminFriendshipActions); U(friendships); W; D.
Safe stop: friendship moderation functional; no direct friendship-row editing.

### EX-054 — Implement bounded local uploads and media reads

Parent: M1. Prerequisites: EX-040, EX-014. Effort: medium.
Objective/components: add multipart/local storage adapter, original-key reads,
file-byte and decoded-pixel validation, cancellation, and bounded upload concurrency.
Acceptance: existing local uploads readable; malformed/oversized/cancelled inputs
bounded and cleaned up; streaming used where practical without claiming decode streaming.
Verification: G(TestLocalMediaUploadContract); D.
Safe stop: local upload behavior tested; S3 and thumbnail work not implied complete.

### EX-055 — Implement private S3 compatibility

Parent: M1. Prerequisites: EX-054. Effort: medium.
Objective/components: add S3-compatible storage adapter with existing keys,
non-overwrite naming, signed URL settings, and bounded transfers.
Acceptance: synthetic old/new media reads/uploads pass against an isolated test
bucket or controlled adapter fixtures; never change public access on live storage.
Verification: G(TestPrivateS3MediaContract); record the isolated integration command
and host/bucket when available; D. Mark integration blocked if not run.
Safe stop: adapter evidence explicit; production bucket unchanged.

### EX-056 — Complete avatar and media lifecycle compatibility

Parent: M1. Prerequisites: EX-055, EX-042. Effort: medium.
Objective/components: wire avatar/photo create/update/delete URLs and shared-reference
cleanup policies to public services across both storage backends.
Acceptance: old media stays accessible; replacements cannot overwrite/delete an
unrelated reference; partial storage/DB failures have documented safe outcomes.
Verification: G(TestMediaLifecycleCompatibility); W; manual client fixture preview; D.
Safe stop: M1 complete; thumbnail processing still separate.

### EX-057 — Implement bounded thumbnail generation

Parent: M2. Prerequisites: EX-056. Effort: medium.
Objective/components: add image orientation/format/resize processing and strict
decode/queue concurrency bounds without an additional persistent service.
Acceptance: representative rotated/portrait/transparent/invalid images behave as
specified; dimensions/quality and failed-upload cleanup pass; memory fixtures ready.
Verification: G(TestThumbnailCompatibility), G(TestThumbnailConcurrencyBounds); D.
Safe stop: thumbnails work for supported fixtures; actual memory benefit still unmeasured.

### EX-058 — Implement solar calculation and timezone parity

Parent: M3. Prerequisites: EX-040, EX-005. Effort: medium.
Objective/components: select a maintained calculation implementation and validate
stored light times/date behavior against synthetic Astral reference results.
Acceptance: tolerance explicit; missing coordinates, polar days, DST, timezone,
and null behavior pass; invoked through the application mutation service.
Verification: G(TestSolarCalculationParity); D.
Safe stop: M3 complete; no changes to unrelated client calendar presentation.

### EX-059 — Implement photo administration APIs

Parent: A7. Prerequisites: EX-050, EX-057. Effort: medium.
Objective/components: expose administrative photo upload/replace/caption/order/delete
actions through the same bounded media services and attribution.
Acceptance: private previews work; staff permissions and storage lifecycle enforced;
failed reorder/update leaves consistent rows and files.
Verification: G(TestAdminPhotoOperations); D.
Safe stop: photo APIs complete; no unfinished upload widgets enabled.

### EX-060 — Implement photo administration screens

Parent: A7. Prerequisites: EX-059. Effort: medium.
Objective/components: add moment photo previews, upload/progress/errors, caption,
order, replacement, and delete controls to the existing admin UI.
Acceptance: all agreed A7 workflows usable with private/local fixture media;
validation/denied/error states handled and changes attributed.
Verification: U(photos); W; G(TestAdminPhotoOperations); D.
Safe stop: full required photo administration complete.

### EX-061 — Implement visible, deduplicated notifications

Parent: N1. Prerequisites: EX-042, EX-044, EX-046, EX-023. Effort: medium.
Objective/components: add recipient selection/deduplication and notification
creation integrated with committed domain actions, initially suppressing external delivery.
Acceptance: D5 visibility respected; mentions/friend events cannot leak hidden
content; rolled-back mutations create no successful side effects.
Verification: G(TestNotificationVisibilityDeduplication); D.
Safe stop: in-app notification rules tested; no push delivery claim yet.

### EX-062 — Implement bounded best-effort Expo push

Parent: N1. Prerequisites: EX-061. Effort: medium.
Objective/components: integrate Expo payload/deep links and bounded timeout/concurrency
with post-commit notification processing; use mock transport fixtures.
Acceptance: invalid devices disabled, failures/timeouts handled without corrupting
domain writes; no broker, retry worker, outbox, or durable delivery diagnostics added.
Verification: G(TestPushDeliveryBounds); D; no real notifications sent by tests.
Safe stop: baseline push integration complete without infrastructure expansion.

### EX-063 — Complete notification and device public contracts

Parent: N1. Prerequisites: EX-062. Effort: small.
Objective/components: wire notification list/unread/read-all and push-device
registration to completed services, including native deep-link response data.
Acceptance: existing public contracts, auth/visibility, device validation, and
enabled-state transitions pass; all N1 event integrations covered.
Verification: G(TestNotificationDeviceContracts); D.
Safe stop: N1 complete; new delivery features remain optional.

### EX-064 — Implement essential notification/device admin APIs

Parent: A8. Prerequisites: EX-063, EX-032. Effort: small.
Objective/components: add authorized notification/device inspection and device
disable actions with minimal redacted responses and attribution.
Acceptance: credentials excluded; staff can disable the intended device only;
no fabricated queued/delivery state where storage does not exist.
Verification: G(TestAdminNotificationDeviceOperations); D.
Safe stop: essential admin endpoints verified; diagnostics remain A10.

### EX-065 — Implement essential notification/device screens

Parent: A8. Prerequisites: EX-064. Effort: small.
Objective/components: add record lists/details and disable-device action to the
existing admin, reusing table/action components.
Acceptance: A8 workflows usable and audited; errors/denials covered; no rich
delivery history required; verify A1 primitive reuse across completed screens.
Verification: U(notifications-devices); W; G(TestAdminNotificationDeviceOperations); D.
Safe stop: A1–A8 required UI scope delivered, subject to integrated acceptance.

## Full resource-efficiency evidence

### EX-066 — Add development-only heap profiling

Parent: E4. Prerequisites: EX-008; EX-057/EX-063 for complete workload captures.
Effort: small.
Objective/components: add explicit development-only profiling opt-in and a short
synthetic heap-capture procedure; verify deployment defaults disable access.
Acceptance: enabled dev captures identify media/database/push allocations; normal
production config exposes no profiling listener/route; profiles stay out of git.
Verification: G(TestProfilingDisabledByDefault); capture a dev heap using the
documented isolated endpoint and inspect with
`go tool pprof -top /tmp/ray-migration/heap.pb.gz`; D.
Safe stop: E4 complete after workload captures; never leave a dev profiler publicly exposed.

### EX-067 — Extend the resource workload to the full application

Parent: E3. Prerequisites: EX-020, EX-028, EX-040, EX-042, EX-044, EX-046,
EX-058, EX-060, EX-063, EX-065. Effort: medium.
Objective/components: extend the existing resource manifest/harness with required
admin/public usage, upload/decode bursts, DB contention, push failures, and recovery.
Acceptance: workloads exercise bounded buffers/queues/connections and cancellation;
same supported scenarios can run against Django where applicable; no unbounded load.
Verification: resource manifest validation; G(TestThumbnailConcurrencyBounds),
G(TestPushDeliveryBounds); synthetic collector tests; D.
Safe stop: full workload defined/tested; no claims about unrun service measurements.

### EX-068 — Capture full-app memory, peaks, and recovery

Parent: E3. Prerequisites: EX-067; comparable isolated Linux host. Effort: small.
Objective/components: run the full resource protocol with normal build and report
all application processes, file/anonymous memory where available, and retained growth.
Acceptance: repeated idle/sustained/peak/recovery results with errors/throughput/
latency; image and DB costs explained; no omitted background service memory.
Verification: `python3 scripts/migration/resources.py measure --manifest docs/migration/resource-protocol.json --service ray-migration-go --label go-full --output /tmp/ray-migration/go-full`;
collector validation and D. Record the actual host and invocation.
Safe stop: E3 evidence complete; no premature GC or hard-limit change.

### EX-069 — Evaluate measured GC and memory-limit choices

Parent: E5. Prerequisites: EX-068, EX-066. Effort: medium.
Objective/components: compare default runtime behavior with a small justified set
of GC/runtime-budget options, recording CPU/latency and whole-service memory.
Acceptance: retain defaults if tuning has no benefit; account for SQLite/cgo/OS
headroom and image concurrency; no hard 30 MiB gate or heap-only success claim.
Verification: `python3 scripts/migration/resources.py measure --manifest docs/migration/resource-protocol.json --service ray-migration-go --label go-tuning-candidate --output /tmp/ray-migration/go-tuning-candidate`
with each candidate's explicit settings recorded; G(TestSQLiteConfiguration),
G(TestThumbnailConcurrencyBounds); report/protocol cross-check and D.
Safe stop: E5 settings decision documented and tested; no production limit applied.

## Integrated acceptance and separately authorized release

### EX-070 — Run complete public API differential verification

Parent: V1. Prerequisites: EX-069. Effort: medium.
Objective/components: extend the proof harness with the full public contract
inventory, including negative cases and intentional security corrections.
Acceptance: each route maps to an exercised case; errors, ordering, dates/nulls,
multipart, auth, and state transitions compared without masking differences.
Verification: Full; compare-harness unit checks; D.
Safe stop: public API parity report reviewed; no production routing switched.

### EX-071 — Verify web/mobile user journeys

Parent: V1. Prerequisites: EX-070. Effort: medium.
Objective/components: exercise existing clients against isolated Go backend for
registration, sign-in, uploads, sharing, friends, conversion, and notifications.
Acceptance: builds/typechecks/shared regression checks pass; real-browser and
native simulator/device observations recorded with platform/version and failures;
unavailable device checks marked blocked, never assumed successful.
Verification: W; Client; Full; documented browser/native journey checklist.
Safe stop: V1 evidence complete or explicit device blocker; no client contract redesign.

### EX-072 — Verify all required administrative workflows

Parent: V2. Prerequisites: EX-036, EX-048, EX-050, EX-053, EX-060, EX-065.
Effort: medium.
Objective/components: run the A1–A8 acceptance matrix with privileged/restricted
staff, non-staff, inactive, and demoted users, including direct API requests.
Acceptance: complete required UI/API workflows, side effects, attribution,
validation, and redaction pass; A9/A10 excluded from this gate.
Verification: `npm --prefix ray-web run test:admin`; W;
from `ray-go/`, `go test ./... -run '^TestAdmin' -count=1 -v`; D.
Safe stop: V2 report reviewable; failures block release instead of expanding scope.

### EX-073 — Run Go race detection

Parent: V3. Prerequisites: EX-069. Effort: small.
Objective/components: run race instrumentation on supported development/CI hosts
with tests exercising shared services and simultaneous requests.
Acceptance: actual commands/host/toolchain recorded; no race reports; unsupported
environment marked blocked; memory benchmarks do not use this instrumented binary.
Verification: from `ray-go/`, `go test -race ./... -count=1`; D.
Safe stop: race evidence captured; database atomicity remains a separate check.

### EX-074 — Verify database-level concurrent mutations

Parent: V3. Prerequisites: EX-073. Effort: medium.
Objective/components: add/run transaction integration cases for competing claims,
friend changes, sharing edits, and public/admin mutations under selected SQLite settings.
Acceptance: invariants survive contention without lost grants/revocations/partial
writes; bounded busy handling and all-connection foreign keys verified.
Verification: G(TestConcurrentDomainTransactions); from `ray-go/`,
`go test -race ./... -run '^TestConcurrentDomainTransactions$' -count=1 -v`; D.
Safe stop: V3 complete; discovered failures get a separately bounded fix increment.

### EX-075 — Prepare systemd/nginx deployment configuration

Parent: R1. Prerequisites: EX-069, EX-036, EX-063. Effort: medium.
Objective/components: prepare Go service/unit and nginx route changes under
`deploy/` and `nginx/`, retaining SQLite path and measured runtime settings.
Acceptance: readiness/reload/shutdown/restart, journald, ownership, and `/admin/`
handoff specified; no port/socket conflict; no extra persistent service assumed.
Verification: on isolated host, `systemd-analyze verify deploy/ray-go.service`;
`nginx -t -c /tmp/ray-migration/nginx-test.conf` using a self-contained test configuration;
normal-build boot/health/shutdown rehearsal and D. Record exact commands.
Safe stop: configuration verified in isolation; production units/nginx untouched.

### EX-076 — Implement operator recovery and bootstrap

Parent: R1. Prerequisites: EX-075, EX-036. Effort: small.
Objective/components: add documented bootstrap/recovery commands through approved
identity/admin services and test on disposable SQLite.
Acceptance: operators can restore authorized access without raw SQL or credential
logging; file permissions, recovery attribution, and invalidation policy verified.
Verification: G(TestOperatorRecovery); isolated documented command dry-run/execution; D.
Safe stop: R1 ready; no live privileged account created or changed.

### EX-077 — Rehearse consistent backup and restore

Parent: R2. Prerequisites: EX-071, EX-072, EX-074, EX-076. Effort: medium.
Objective/components: document and run isolated SQLite/media backup/restore,
including selected journal/WAL mode and access reconciliation checks.
Acceptance: IDs/constraints/media references restored consistently; old backup
restoration is not described as preserving later writes; timings recorded.
Verification: G(TestRestoredDatabaseIntegrity); documented isolated backup/restore
commands followed by Proof and representative media checks; D.
Safe stop: backups/restores proven on disposable data; no production maintenance yet.

### EX-078 — Rehearse cutover and post-write rollback

Parent: R2. Prerequisites: EX-077. Effort: medium.
Objective/components: run the controlled single-write-owner switch and reverse
switch in isolation; record maintenance/observation windows and rollback triggers.
Acceptance: Django can use compatible post-Go writes; additive auth/admin schema
handled; fresh browser login/mobile token continuity verified; full runbook measured.
Verification: isolated runbook commands; Full and administrative smoke checks
before/after reversal; D. Record any irreversible operation as a blocker.
Safe stop: R2 ready for human review; production cutover requires separate authorization.

### EX-079 — Execute the specifically authorized production cutover

Parent: R3. Prerequisites: EX-078 plus explicit production authorization and
approved runbook/window. Any access-data transformation also requires resolved
PROV-001 and approved isolated rehearsal evidence. Effort: medium.
Objective/components: execute only the rehearsed backup/stop/switch/start/smoke
procedure for systemd/nginx/SQLite and the admin route handoff.
Acceptance: one write owner, required smoke checks, resource sampling, and health
meet the approved criteria; execute the approved rollback on a trigger.
Verification: exact R2 runbook commands and post-switch public/admin probes;
`systemctl status ray` and `systemctl show ray -p MemoryCurrent -p MemoryPeak`
on Takin if the rehearsed unit retains that name. Record actual unit/commands.
Safe stop: production stable or rollback completed; observation interval tracked,
not synchronously waited out; no automatic Django removal.

### EX-080 — Review observed post-cutover memory and behavior

Parent: R4. Prerequisites: EX-079; sufficient observation under the approved
protocol, and authorization for any production measurement. Effort: small.
Objective/components: summarize normal operational idle/sustained/peak memory,
errors, latency, and media/admin activity against E5 rehearsal and initial Django baseline.
Acceptance: accounting windows/workloads comparable or limitations explicit;
material deviations resolved or recorded for review; 30 MiB remains provisional.
Verification: approved resource collection commands and
`systemctl show ray -p MemoryCurrent -p MemoryPeak` using the confirmed unit name;
cross-check stored series with report; D. No uncontrolled production load generation.
Safe stop: observation report reviewable; keep rollback assets until retirement approved.

### EX-081 — Retire the Django runtime after approved observation

Parent: R4. Prerequisites: EX-080, completed R2 observation window, required
acceptance evidence, and explicit retirement authorization. Effort: small.
Objective/components: disable/remove the agreed temporary Django runtime routing
and compatibility infrastructure; update operations documentation.
Acceptance: no required workflow depends on Django, admin and health remain
green, recovery/retention policy honored; preserve historical migrations/backups
as specified rather than deleting unrelated source or data.
Verification: approved retirement runbook; targeted public/admin smoke checks;
`systemctl is-active ray` using the confirmed unit name, `nginx -t`, and D.
Safe stop: R4 complete with coherent deployment and retained recovery evidence.

## Optional post-retirement increments

These are Follow-up classification only. They never block EX-079/EX-081 and
require individual authorization and a scoped estimate before implementation.

### EX-082 — Decide whether durable push delivery is justified

Parents: N2, P3 (optional update only). Prerequisites: EX-081. Effort: small.
Objective/components: assess actual delivery failures and stable Quickmill reuse,
recording reliability benefit and memory/operations cost in D8.
Acceptance: accept/defer/reject decision explicit; no new persistent service
without justification; P3 required decisions did not wait for this optional update.
Verification: D; trace actual failure evidence and measured resource cost assumptions.
Safe stop: decision only; if rejected/deferred, do not start EX-083/EX-084.

### EX-083 — Add an adopted transactional outbox

Parent: N2. Prerequisites: EX-082 with user adoption of the design. Effort: medium.
Objective/components: implement durable delivery intent and deduplication in
existing SQLite transactions using the accepted design; no separate service by default.
Acceptance: rollback/crash fixtures preserve intent consistency; bounded storage
and retention specified; feature isolated until a tested dispatcher exists.
Verification: G(TestPushOutboxTransactions); D.
Safe stop: outbox feature disabled pending dispatcher, or fully test-isolated;
baseline delivery unchanged and coherent.

### EX-084 — Add bounded retry dispatch and reliability evidence

Parent: N2. Prerequisites: EX-083. Effort: medium.
Objective/components: implement the approved dispatcher/worker with bounded
concurrency, retries, idempotency limits, retention, and shutdown behavior.
Acceptance: crash/retry cases pass without duplicate in-app records; measure
total additional service memory; do not imply exactly-once external push delivery.
Verification: G(TestPushRetryDispatch); approved resource collector scenario;
isolated lifecycle checks for any justified worker; D.
Safe stop: N2 complete only after evidence and separately authorized rollout;
no automatic production service creation.

### EX-085 — Add one bounded richer history workflow

Parent: A9. Prerequisites: EX-081, EX-032; separately agreed staff use case.
Effort: medium.
Objective/components: add the selected history search/detail/diff workflow to
existing authorized APIs/admin primitives, without bundling every possible export feature.
Acceptance: adopted A9 scope satisfied, redaction/visibility preserved; additional
requested history features receive suffixed increments rather than silent expansion.
Verification: G(TestAdminRichHistory); U(history); W; D.
Safe stop: one usable history workflow; no change to retirement criteria.

### EX-086 — Add durable delivery diagnostics

Parent: A10. Prerequisites: EX-084, EX-065. Effort: medium.
Objective/components: add bounded, authorized persisted-attempt/outcome APIs and
admin views using adopted N2 state; split API/UI if the slice exceeds a session.
Acceptance: distinguish queued/attempted/provider-accepted/failed without claiming
device delivery; diagnostics redacted; retention and query bounds verified.
Verification: G(TestAdminDeliveryDiagnostics); U(delivery); W; D.
Safe stop: A10 complete within separately accepted scope; rollout remains explicit.

## Parent coverage and closure checklist

This table is an index, not a replacement for parent acceptance. Ranges include
every ID in the range. Before checking a parent off, link the increment results
and confirm its backlog dependencies, including the decisions, are satisfied.

| Parent | Increment evidence |
| --- | --- |
| P1 | EX-002–EX-003 |
| P2 | EX-005 |
| P3 | EX-001, EX-004, EX-021–EX-023; review remaining required decisions at EX-070; EX-082 is an optional later update |
| P4 | EX-004 |
| G1 | EX-008–EX-009 |
| G2 | EX-009–EX-014 |
| G3 | EX-015–EX-019 |
| I1 | EX-024–EX-026 |
| I2 | EX-027–EX-028 |
| A1 | EX-029–EX-030, plus reuse evidence EX-065 |
| A2 | EX-033–EX-036 |
| A3 | EX-031–EX-032; verify coverage of later privileged writes at EX-072 |
| C1 | EX-037–EX-040; solar/media/notification integration checked at EX-070 |
| C2 | EX-041–EX-042 |
| C3 | EX-043–EX-044 |
| C4 | EX-045–EX-046 |
| A4 | EX-047–EX-048 |
| A5 | EX-049–EX-050 |
| A6 | EX-051–EX-053 |
| M1 | EX-054–EX-056 |
| M2 | EX-057 |
| M3 | EX-058 |
| A7 | EX-059–EX-060 |
| N1 | EX-061–EX-063 |
| A8 | EX-064–EX-065 |
| E1 | EX-006–EX-007 |
| E2 | EX-020 |
| E3 | EX-067–EX-068 |
| E4 | EX-066 |
| E5 | EX-069 |
| V1 | EX-070–EX-071 |
| V2 | EX-072 |
| V3 | EX-073–EX-074 |
| R1 | EX-075–EX-076 |
| R2 | EX-077–EX-078 |
| R3 | EX-079 |
| R4 | EX-080–EX-081 |
| N2 | EX-082–EX-084; Follow-up |
| A9 | EX-085; Follow-up |
| A10 | EX-086; Follow-up |

Milestone suites run at EX-019 (proof parity), EX-020 (proof memory),
EX-070–EX-074 (full client/admin/concurrency acceptance), and EX-078 (release
rehearsal). Between milestones run the selected card's tests and only broader
checks justified by touched shared components or a failure. Every successful
increment gets its own reviewed commit boundary; a workstream is not a session.
