# EX-003: administrative and deployment contracts

Status: inventory complete, ready for review. Source baseline: EX-002 commit
`b2f370f`. This completes P1's inventory together with the
[API contracts](api-contracts.md). It does not complete the administrative
replacement, correct Django, authorize deployment, or select an admin frontend.
**D9 remains deferred and does not block the compatibility/memory proof.**

## Evidence and limits

- Source inspected: [Ray admin](../../moments/admin.py),
  [access services](../../moments/access.py), [settings](../../config/settings.py),
  [systemd unit](../../deploy/ray.service),
  [nginx](../../nginx/nginx-production.conf),
  [rollback-only Supervisor](../../supervisorctl/supervisord.conf),
  [production environment example](../../deploy/production.env.example),
  [Taskfile](../../Taskfile.yml), and README deployment instructions.
- Installed-framework inspection: Django 5.2.13 / DRF 3.17.1 `AdminSite`,
  `ModelAdmin`, `UserAdmin`, `GroupAdmin`, and `TokenAdmin`. This verifies local
  defaults, not Takin package versions or actual staff privilege assignments.
- [Observed admin evidence](admin-contract-observations.json): four admission
  combinations, 40 model-permission combinations, and four isolated HTTP/state
  characterizations. Permission-method probes use a synthetic principal; they
  do not alone establish end-to-end HTTP authorization. The four HTTP cases use
  an actual migrated in-memory Django database and synthetic users/tokens.
- [Reproducible HTTP characterization](admin-contract-probes.py): temporary
  media, in-memory SQLite, no real browser/nginx/production access, no token
  values emitted. The test client bypasses browser login and CSRF checks for
  these permission/state cases; this is not a CSRF verification result.
  The original 53 public-API observations remain unchanged.

```sh
.venv/bin/python -B docs/migration/admin-contract-probes.py --output /tmp/ray-admin-behavior.json
```

No live service status, privilege list, external delivery, backups, certificate,
S3 configuration, or administrative usage frequency was inspected. Deployment
entries below distinguish repository configuration, user-verified facts, and
open operational evidence. No `systemctl`, nginx reload, live DB, or remediation
command was run.

## Current permission contract

The current admin uses Django browser sessions/login and CSRF, not DRF native
token headers as administrative authentication. The local admin admits only
active staff. Admission does not itself grant a
resource operation. Installed defaults check model-level `view/add/change/delete`
permissions; `change` also permits viewing. Group membership and direct user
grants both contribute; active superusers have broad model permissions. These
are not object-level moment-sharing policies. No Ray-specific object filter is
present in the inspected model-admin querysets to restrict staff to their own
moments. Normal public API permissions remain a separate boundary.

Permission namespaces include `auth.*_user`, `auth.*_group`,
`authtoken.*_tokenproxy`, and `moments.*_<model>`. The Go replacement must map
used grants deliberately under D2; copying names is not a substitute for policy.
The method evidence records exact installed codenames and checks for each model.
Bulk/custom actions require explicit server-side capabilities; UI hiding is
insufficient. D2/D7 still resolve who may assign groups/direct privileges,
deactivate users, change credentials, or perform destructive operations.

## Required workflows and implementation ownership

Each row is a capability contract, not a proposed admin API route or UI framework.
Search/list pagination belongs to administrative workflows even though the
public API is mostly unpaginated. Installed admin defaults use 100 rows per page;
that exact size is not a replacement acceptance requirement.

| ID / source | Current capability | Required replacement / parent tasks |
| --- | --- | --- |
| ADM-01 / AdminSite and ModelAdmin | Active-staff admission; resource permissions, read versus write and delete confirmation | A1: deny anonymous/nonstaff/inactive/demoted users and unauthorized direct requests; explicit custom-action rights; D2 policy |
| ADM-02 / RayUserAdmin + UserAdmin | Create/edit user; usable-password/password changes; active/staff/superuser flags; groups/direct permissions; name/email search; permission filters; dynamic linked-person column | A2/I1/I2: preserve identity/group contracts, credential lifecycle, chosen invalidation policy, and recovery; prevent unauthorized self-elevation and last-admin loss |
| ADM-03 / GroupAdmin | Group CRUD, permission selector, group name search, bulk deletion | A2: manage names/membership/grants with explicit assignment boundaries, immediate effective-access changes, validation, and attribution; no unreviewed broad privilege delegation |
| ADM-04 / DRF TokenAdmin | Raw token key/user/created list; username search; created-date filter; user-ordered results; individual token create/change/delete forms | A2/I1/A3: metadata reads redact stored keys; explicit issuance and revocation capabilities, nonsecret identifiers, bounded searches, and credential-free attribution; browser session effects are separate D7 policy |
| ADM-05 / PersonProfileInline and custom user action | One linked-person inline per user; name/note/photo editing; creator/date read-only; inline deletion disabled; create-missing-profiles batch action; user save ensures profile exists | A4/C2/A3: constrained linking/relinking and batch creation via transactional services, explicit mutation permission, per-target results and attribution; D4 approval rules |
| ADM-06 / PersonAdmin | Shared people search by name/linked username/email, creation-date filter, profile/link/creator editing and deletion | A4/C2: approved field/identity/deletion actions, uniqueness, and atomic access revocation/reconciliation; preserve unrelated valid grants |
| ADM-07 / MomentAdmin | Search title/verse/reflection/location, filters type/kind/visibility, moment edits, photo/tag/access inlines | A5/C1/C2: elevated staff moderation through domain services; enforce author and derived-access invariants; review derived grants, not arbitrary contradictory row edits |
| ADM-08 / MomentPhotoInline | Upload/replace/caption/order/delete inline media | A7/M1/M2: preview private/local media, bounded processing and cleanup, correct thumbnails; file and DB failures handled independently |
| ADM-09 / CommentAdmin and ReactionAdmin | Inspect/edit/delete content through model forms, including edits narrower public reaction routes do not offer | A6/C4: define approved moderation transitions; update relationships/counts and attribution; no unreviewed raw FK reassignment |
| ADM-10 / FriendshipAdmin | List/filter status and edit related users/status; inherited delete/bulk-delete | A6/C3: explicit validated transitions and two-sided historical access resynchronization in the same transaction |
| ADM-11 / Installed change history | Standard add/change/delete forms generate Django LogEntry records; custom action does not do so automatically | A3: actor/action/target/time and safe relevant changes committed consistently; operator inspection; redact historical credential-bearing representations; rich history remains A9 |
| ADM-12 / Agreed additions, not registered today | Notification and push-device screens absent from current admin registration | A8/N1: notification/device inspection and device disabling with redaction/attribution; persisted delivery diagnostics remain A10, not a retirement gate |

Eight standalone models are registered: Group, TokenProxy, User, Person, Moment,
Comment, Reaction, Friendship. Photos/tags/access are inline resources, not
standalone registrations. Inspect `models[].display` in the evidence for dynamic
columns: UserAdmin adds `linked_person` at runtime.

The installed DRF TokenAdmin has `actions=None`: **there is no token bulk action**.
Its object routes map **user ID to token**, not a token value in the URL; fields
allow selecting the user, and individual delete maps back to the real token row.
Do not infer capabilities from generic ModelAdmin defaults. Individual revocation
was observed to delete the token; test future revocation with a fresh token-only
client so a valid browser session cannot conceal token invalidation.

## Credential and attribution requirements for a reusable toolkit

These are framework-independent requirements for D9's later evaluation, not a
decision to build a generic metadata-driven admin framework:

- Separate admission, resource/field rights, and per-action capabilities. Test
  direct requests, stale sessions after privilege changes, and batch selections.
- Represent relations by safe identifiers and labels with constrained selection;
  keep identity linking, sharing, and friendship transitions in domain services.
- Group management must distinguish viewing, membership changes, permission
  assignment, and privilege delegation. A general `change_user` capability is
  not sufficient justification to grant superuser or arbitrarily powerful groups.
- Token list/detail/history/search/export/error paths must not expose stored
  keys. A deliberate authorized issuance/handoff is a separately bounded action,
  not a permanent reveal control. No keys in URLs, action metadata, or logs.
- Revocation must invalidate subsequent native token-only requests, retain
  unrelated credentials unless policy says otherwise, and record who revoked
  which nonsecret target. Do not log the revoked secret as its object label.
- Preserve existing audit data under restricted access, but sanitize credential-
  bearing historical object representations when presenting them. Do not silently
  delete forensic records or treat their raw display as compatibility parity.
- Custom/bulk mutations need the same permission, transaction, validation, and
  attribution rules as single-record operations. Record each successful target
  and clearly report rollback/partial-failure policy; never log a failed write as
  successful. Do not infer automatic action logging from standard form behavior.
- Reusable table/filter/form/selector/confirmation/history components are useful
  only where demonstrated workflows justify them; server policy stays independent
  of frontend choice. D9 will evaluate alternatives after the proof.

Named target regression specifications are in the version-2
[compatibility catalog](api-contracts.json): `ADMIN-*` and each original
`DEFECT-*` case include task ownership and planned Go test names. The catalog now
contains 89 cases: original 79 plus ten admin cases. Tests are **specified, not
implemented**; no Go test has passed yet.

## Deployment contract

| ID / evidence | Current contract | Migration/review obligation |
| --- | --- | --- |
| DEP-01 / user verification + settings | SQLite at `/opt/ray/db.sqlite3`; no engine migration | G2: configure absolute isolated fixture paths for proof; production path later explicit, never a new `ray-go/db.sqlite3` due to changed working directory |
| DEP-02 / systemd unit + user baseline | `/opt/ray/venv/bin/gunicorn config.wsgi:application`, one `gthread` worker, two threads; working directory `/opt/ray`; user `deploy`, group `www-data` | G1/R1: one Go application service with compatible ownership; no added broker/worker/container requirement; choose correct Go readiness/service type rather than blindly copying `Type=notify` |
| DEP-03 / unit | Unix socket `/opt/ray/run/django.sock`, `UMask=0007`; README specifies setgid run directory and mode-660 socket | R1: avoid listener conflicts; preserve nginx access; use isolated listener for proof and deliberate upstream handoff at cutover |
| DEP-04 / unit + README | `EnvironmentFile=/opt/ray/.env`, KEY=value; journal stdout/stderr; on-failure restart after five seconds; SIGTERM stop window 40 seconds | R1: bounded shutdown and correct restart/readiness semantics, environment loading and logging; no production secrets read for inventory |
| DEP-05 / README and Taskfile | Current reload sends SIGHUP, drains old worker, does not re-read environment; restart required after env change | R1/R2: specify Go reload/restart procedure rather than assuming Gunicorn signals apply; account for temporary worker overlap in baseline peaks |
| DEP-06 / nginx | HTTPS, HTTP redirect, `/api/` and `/admin/` upstream; forwarded host/client/protocol; 25M request-body limit and configured response buffers | R1/V1: preserve client origin/trusted-proxy behavior and multipart/error boundaries; validate on isolated Linux before changing host config |
| DEP-07 / nginx | `/` SPA fallback; `/assets/` immutable; `/static/` admin assets; local `/media/` cached public alias | R1/M1/D9: preserve static ownership and existing object keys; admin handoff deferred; assess media privacy independently of API ACLs |
| DEP-08 / settings and env example | Local media by default; private S3 optional; server/frontend origins, secure cookies, registration flags configurable | M1/I2: verify actual production storage/expiry separately; preserve browser/native contracts and fresh browser sign-in; no active Django-session translation |
| DEP-09 / backup instructions, not live verification | README requests a database backup before upgrades; exact production backup/journal/restore protocol is unverified | R2: consistent SQLite and media snapshot, including WAL/checkpoint implications, restore and integrity rehearsal; raw copy of a live DB is not an established safe procedure |
| DEP-10 / Supervisor file + README | Previous two-worker service retained for rollback, include removed and `autostart=false`; same socket as systemd | R2: never enable both managers; current Supervisor rollback is not a complete Go/data rollback plan; rehearse compatible post-Go writes and code/schema ownership |
| DEP-11 / user measurements | MemoryCurrent 77,963,264 bytes; MemoryPeak 79,544,320 bytes; workload/window unknown | E1/E2/E3/E5: compare whole-service idle/sustained/peak/recovery under matched workloads; 30 MiB provisional, not a hard gate |
| DEP-12 / no current application health route | nginx fallback would serve SPA at `/health` under the supplied template | G2/R1: proof health checks must reach the app listener; decide internal/public routing later; SPA HTTP 200 is not database readiness |

Deployment template values are repository facts, not proof the currently loaded
host configuration matches them. The user verified the SQLite path and supplied
memory readings; current package versions, loaded unit/nginx, staff grants,
filesystem permissions, backups, and S3 usage still need appropriate operational
verification in their authorized increments.

## Production remediation review

**Human review is warranted now; do not wait for the Go migration to assess
exposure.** Priorities below reflect impact and the user's direction, not a
verified production incident. No production inspection, fixes, credential
revocations, relationship repairs, or configuration changes were performed.

| Finding / evidence | Review priority | Owner assessment needed before deciding separate remediation |
| --- | --- | --- |
| Stale derived access after Person deletion / EX-002 observed | Critical | Determine whether relevant production deletions/relinks occurred and grants remain; define intended sharing before reconciliation; preserve unrelated grants |
| Unapproved Person claiming and mutation persisting after 400 / EX-002 observed | High | Assess registration exposure, ability to reach unlinked profiles, and unintended links/access; decide approval mechanism and transactional fix |
| Lost custom grants / EX-002 observed | High | Assess affected edits and expected recipients; avoid reconstructing intended grants without evidence |
| Private-moment references in friend notifications / EX-002 observed | High | Assess current recipient/visibility policy, historical rows and push exposure; application tests alone do not establish external delivery |
| Viewer-only missing-profile action performs writes / EX-003 observed | High if restricted staff exist | Review actual `auth.view_user` grants and custom-action access; no evidence which production staff have them |
| User privilege assignment / installed forms source | High if user/group administration is delegated | Review `change_user`, group and direct grants; current forms expose powerful fields without Ray-specific field-level restrictions; no production escalation was attempted |
| Full token keys in admin list and deletion-log object representation / EX-003 observed | High if viewers/log readers are not credential operators | Assess who can view TokenProxy/admin logs; protect history and any exports; raw legacy log preservation is not permission to reveal secrets in a new UI |
| Missing custom-action attribution / EX-003 observed | Medium | Determine audit gaps; standard form logs do not establish action history |
| Direct local media alias / repository config only | High if media is intended private | Verify actual storage and access policy; do not assume private S3 is enabled or that current API permissions protect direct media URLs |

Any Django remediation requires separate authorization. A future fix should keep
the recorded legacy evidence, add its corrective regression, and update current
observations with a revision reference; do not rewrite history to hide divergence.

## Legacy versus target regression ownership

The compatibility catalog now carries `legacy_expectation`, `target_expectation`,
and a named `regression_test` for every original confirmed defect. State
assertions distinguish corrections even when both versions return the same HTTP
status (for example a successful PATCH or deletion). Tests are associated with
existing tasks C1/C2/G3/N1/I2 and specific execution increments.

D4's proof/approval mechanism and exact denial status remain open; denying an
unapproved claim and leaving state unchanged are required. Admin wire statuses
remain open under D9, while credential redaction, capability checks, revocation,
and attribution invariants are mandatory. Unresolved wire details are explicit
closure blockers, not wildcard passing assertions. Original characterizations
are retained and must not be reused as defective Go goldens.

EX-003 review checkpoint: inventory and regression ownership complete. P1 may be
closed as inventory-only. Next EX-004 (small): record scoped implementation
conventions and dependency choices using EX-001–EX-003 evidence, preserving D9.
No EX-004 work or Goravel scaffold is authorized by this increment.
