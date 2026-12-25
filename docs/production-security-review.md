# Production security exposure review register

Opened 2026-12-23, EX-004. A scoped read-only production assessment was authorized
on 2026-12-25 and started as recorded below; exposure remains unresolved. No
production remediation, data repair, log cleanup or credential rotation has been
authorized or performed. Local reproductions use synthetic
data, isolated SQLite and mocked push. Severity below is a review priority,
conditional on real configuration, data and staff access; it is not a verified
production incident rating.

This register is independent of migration completion. Owner for all open entries:
**unassigned — human production/security owner needed**. A Go regression passing
does not close an existing Django exposure. Human review should prioritize access
revocation and credential visibility while Django remains operational.

Evidence: [API catalog](migration/api-contracts.json),
[API observations](migration/api-contract-observations.json),
[admin observations](migration/admin-contract-observations.json), and
[admin/deployment source inventory](migration/admin-contracts.md).
Case IDs below are stable cross-references; target tests and implementation
ownership are in the catalog. This register grants no additional authority.

| ID / review priority | Evidence and local conclusion | Production question / separately authorized follow-up | Migration treatment |
| --- | --- | --- | --- |
| PSR-001 / Critical | `DEFECT-PERSON-DELETE-ACCESS`: deleting a linked Person can leave derived access after the tag disappears; locally reproduced | Determine whether affected rows/users exist and still authorize access. Plan scoped reconciliation preserving explicit/unrelated grants | Transactional old/new access reconciliation; C2/A4 |
| PSR-002 / High | `DEFECT-CLAIM-IDENTITY`: unauthorized claims locally reproduced; existing-person claiming is suspended by deployed containment | Review historical links and establish verified identity linking; no historical compromise established | D4 policy decision and target regression; C2 |
| PSR-003 / High | `DEFECT-CLAIM-ATOMICITY`: failed validation persisted a claim; deployed containment blocks claims and validates new profiles before saving | Assess historical failed claims; corrective writes require a reviewed repair plan | Atomic service operation; C2 |
| PSR-004 / High | `DEFECT-NOTIFICATION-VISIBILITY`: recipient gets a reference to an inaccessible private moment; synthetic push mocked | Determine actual notification payload content, persisted rows, delivery configuration and recipients; no real delivery was demonstrated locally | Check recipient visibility; D5/N1 |
| PSR-005 / High | `ADMIN-VIEW-ONLY-PROFILE-ACTION`: view-only staff could invoke profile creation; permission containment deployed at `5aaccec` | Verify authenticated admin access; assess historical action use | Explicit action-level permission and shared domain services; A1/A2 |
| PSR-006 / High | `ADMIN-TOKEN-LIST-CREDENTIAL`: token keys were visible in admin; read-only inventory containment deployed at `caad49f` | Complete authenticated admin verification; assess historical screenshots, exports and access | Redact credentials, use safe references and explicit token permissions; A2 |
| PSR-007 / High | `ADMIN-TOKEN-REVOCATION`: deletion recorded raw keys; admin token deletion disabled and identifiable history hidden at `caad49f` | Verify authenticated views; assess historical readers, entries missing content type and backups; preserve evidence | Safe deletion attribution and redacted historical projection; A2/A3 |
| PSR-008 / High | `DEFECT-CUSTOM-PATCH`: editing tags while omitting custom access drops explicit grants; locally reproduced | Assess unintended sharing changes and user impact; no production state examined | Separate omitted/replacement semantics; D6/C1 |
| PSR-009 / Medium | `ADMIN-PROFILE-ACTION-ATTRIBUTION`: successful profile creation lacked a person-level LogEntry; attribution containment deployed at `5aaccec` | Establish alternative evidence for historical action attribution and review who could execute it | Atomic administrative attribution; A3 |
| PSR-010 / High, conditional | Inherited UserAdmin exposes privileged flags/groups/direct permissions without Ray-specific field policy; source inspected, no production privilege escalation attempted | Review actual staff permissions, editable fields and group composition; distinguish intended privileged administrators from restricted operators | D2/D7 explicit privilege boundaries, last-privileged-account protection; A1/A2 |
| PSR-011 / High | A friends-moment local media resource was reachable without authentication; the known origin route now returns 404/no-store after authorized containment | Complete post-deployment browser/mobile checks, assess other possible paths and historical exposure; previously cached copies cannot be recalled by this change | Preserve media compatibility while enforcing agreed access; deployment/media workstreams |
| PSR-012 / Medium | `DEFECT-LOGIN-NONOBJECT`, `DEFECT-DUPLICATE-TAGS`: malformed requests can return 500; local probes | Assess error payloads/availability impact under deployed settings; local results do not establish secret disclosure | Explicit validation and target tests; I1/C1 |
| PSR-013 / Medium, conditional | `DEFECT-AUTHOR-ACCESS-ROW`: synthetic missing ACL row can deny author access; deliberately inconsistent local state | Determine whether inconsistent production rows exist before considering repair | Explicit integrity expectations and regression; C1/G2 |
| PSR-014 / Conditional, priority pending policy | All authenticated users can list people and receive profile-photo URLs even where the more restricted person-profile endpoint denies access; deployed source matches isolated synthetic characterization | Decide whether profile photos are intended to be visible to all authenticated users; assess affected population and actual activity before treating as unauthorized disclosure | Align profile/media authorization with the approved policy |

## Review and closure record

All entries remain **open**; the partial production assessment below does not
establish or exclude historical unauthorized activity.
For each authorized investigation append date, named owner, environment/scope,
evidence location with restricted access where appropriate, affected population,
assessment and next action. Do not copy credentials or personal data here.

Close only with recorded production assessment and remediation verification,
explicit documented acceptance by the responsible owner, or evidence the finding
does not apply. Record rotation/repair decisions separately from code changes.
Keep original evidence restricted and redact user-facing history/exports; log
deletion is not a substitute for exposure assessment.

### 2026-12-25 — Initial read-only production assessment

Scope: user-authorized inspection of Ray's production host, deployed source,
service metadata, selected configuration and aggregate SQLite queries. Investigator:
Codex; accountable human production/security owner remains unassigned. SQLite
was opened with `mode=ro` and `query_only`; no account identifiers, credentials,
photo paths or private content were recorded. An unauthenticated GET and one HEAD
request were made; ordinary web-server access logging may record those requests.
No state-changing application requests or production changes were performed.

- **PSR-002/003:** The deployed `moments/views.py`, `moments/access.py`, and
  `config/urls.py` fingerprints match the local source underlying the reproduced
  claim defects. The Ray service was active; an unauthenticated GET to the
  profile route returned 403. This does not verify authenticated PATCH access,
  the code loaded by the running process, or historical activity. The database
  contained one unlinked person, zero unlinked people tagged in tagged-visibility
  moments, and zero active unlinked accounts at query time. These counts limit
  the currently observed opportunity; they can change and do not establish that
  past claims were authorized. Review deployment/runtime and restricted request
  and identity history if available. A narrow claim disablement or ownership
  verification needs separate authorization and must consider legitimate linking.
- **PSR-001:** Zero non-author access rows on tagged-visibility moments lacked
  a currently linked tagged person in the aggregate query. This is one indicator,
  not a full stale-access assessment: other visibility modes, explicit grants,
  historical changes and ambiguous provenance require separate examination.
  Do not reconcile or delete rows.
- **PSR-006/007/010:** One active staff account was also a superuser; 20 active
  token rows existed. Deployed admin source matched local source. These counts do
  not establish credential exposure, historical staff permissions, logs/backups,
  or effective restrictions. Review restricted admin and historical evidence;
  avoid recording tokens. Redaction or rotation requires a separately reviewed
  plan, accounting for client disruption and preservation of evidence.
- **PSR-011:** The enabled Ray nginx site file contained a `/media/` alias to
  local media, with no auth directive found in the inspected location fragment.
  One unauthenticated HEAD for a database-referenced private-moment photo returned
  404; the one private-moment photo record found had no matching local file. This
  does not establish effective loaded
  configuration, storage backend, or privacy of other media. There were 169
  moment-photo records. Verify effective nginx configuration and storage before
  assessing exposure; access control changes can break existing clients.
- **PSR-004 — immediate concern:** Deployed notification and view source matched
  local source. Of 1,679 notification rows, 73 referenced moments for which the
  recipient was neither the author nor currently held an access row, across 10
  recipient accounts; zero of those rows referenced a moment currently marked
  private. The local notification serializer includes the moment reference (its
  deployed fingerprint was not checked), and the matching deployed list view does
  not filter by moment visibility, although only the most recent
  100 rows per user are returned. The initial query did not establish whether a row
  was in that window (see follow-up below), whether access existed when created or viewed, or whether
  push was delivered. Treat current access and actual disclosure as separate
  questions. Stop for review and a separately authorized containment plan.
- **PSR-005/008/009/012/013:** Production behavior, affected population and
  historical activity remain unassessed. All proposed remediation remains
  separately authorizable; no finding is closed by these limited checks.

Evidence: the aggregate results and commands are retained in the assessment
session, not as a production data extract. No unauthorized moment access or
credential compromise was confirmed. The assessment is paused at the immediate
notification concern; remaining scope is incomplete. A possible narrow fix is
to filter inaccessible moment references on notification reads and prevent new
ineligible notifications, with visibility checked at read time. Assess the
effect on notification counts, legitimate previously accessible notifications,
push behavior and clients; test on isolated data before any separate deployment
authorization. Preserve existing records and evidence. Resume the review after
the concern and proposed containment are reviewed.

### 2026-12-25 — Targeted notification verification and patch preparation

The deployed `moments/serializers.py` fingerprint matched the local serializer.
An aggregate read-only window query found **72 of the 73** non-author rows within
the latest 100 notifications, across **nine** recipient accounts. The deployed
moment list/detail queryset requires an access row; the separate object helper
treats authors as having access even without one. No author notification was
missing its access row in the queried data. These are current-state observations:
they do not establish prior authorization or that a notification was viewed or
delivered. No production writes, deployment, or restart occurred.

An isolated worktree on branch `security/django-notification-privacy`, based on
deployed revision `39086a6`, contains an uncommitted containment patch and
synthetic tests. It shares the existing list/detail access-row policy, filters
before the 100-item limit, checks eligibility at creation and immediately before
push, and applies the same filter to unread count and read-all. It does not
delete notifications or change access rows. Thirteen Django tests passed with
push mocked, including five privacy tests. Six existing mobile feed tests passed;
the notification screen has not been exercised on a device. An initial mobile
test invocation failed because the new worktree lacked `node_modules`; rerunning
with the existing local dependencies passed. A race between the final access
check and external push delivery remains possible. Changes in unread/read-all
semantics and suppression of previously eligible notifications require review.
See the worktree's `NOTIFICATION-SECURITY-REVIEW.md` for verification and a
proposed rollback. Production deployment remains unauthorized. Other production
assessment work remains paused until this patch is reviewed.

### 2026-12-25 — Deployment preflight, paused

User authorized controlled deployment following preflight, with rollback requiring
separate authorization. Final diff reviewed: changes cover notification access,
the shared moment-retrieval queryset, regression tests and review documentation;
no migration, schema change or access-data transformation is included. The full
available Django test suite ran in isolated in-memory SQLite: 13 tests passed,
with push transport mocked. The security branch was committed as `bfd12dc`
(`fix: restrict notifications to accessible moments`).

Production HEAD remained `39086a6f8eacb5bbf6d65bdc040016368377b56f`; the
four application/test paths were clean, and the parent commit object needed for
source recovery was present. An existing modified nginx repository file and
untracked `static/` were observed and left untouched. The production `deploy`
account has no noninteractive authorization for `systemctl reload ray`; the unit
reports reload capability, but the documented service reload cannot be executed
with the available privileges. The deployment was stopped before any production
source or service change. Exact separately authorized rollback is documented in
the security branch review file: verify the deployed security commit and parent,
`git revert --no-edit <security-commit>`, then `sudo systemctl reload ray` and
verify health. Rollback restores the defect. No post-deployment checks have run.
Resume only after a supported service-reload mechanism is available; remaining
read-only security assessment remains paused until successful deployment review.

Follow-up: the user suggested `supervisorctl restart`. Read-only Supervisor
status showed no Ray program; Ray remains active under systemd. Restarting a
Supervisor program would not reload the active Ray service and could affect an
unrelated application. No restart was performed; the reload blocker remains.

The reviewed security commit `bfd12dc5f5c759a9df03ea58e95668c2bd7f27f4` was
subsequently transferred from the separate security branch and fast-forwarded
into the production Django checkout after verifying its expected parent and clean
patch paths. Existing nginx and static-file changes remain untouched. The active
systemd service has not been reloaded; deployment verification is pending the
operator's reload and must not be reported as complete. No migrations or data
transformations were run. Rollback remains separately authorized.

### 2026-12-25 — Notification patch deployed and checked

The deploy account subsequently obtained permission and successfully ran
`sudo -n systemctl reload ray`. Production HEAD is
`bfd12dc5f5c759a9df03ea58e95668c2bd7f27f4`; systemd reported active/running.
Journal inspection found the reload signal and a worker boot, no traceback and no
priority-error entries in the inspected recent window. An unauthenticated HTTP
GET to the notification endpoint returned 403 as expected.

A separately initialized Django process using production settings and a SQLite
`query_only` connection invoked the authenticated notification view for all 21
active accounts. Its returned IDs and unread counts matched independent SQL
eligibility queries for each account; all 21 had visible notifications, with
1,489 eligible items across their response windows. It verified response keys and
rendering, without reporting account IDs or notification contents. This was an
in-process view check, not an authenticated HTTP test of the running worker or
native-client verification. A post-reload count found 1,679 notification rows,
matching the earlier count, and 1,858 access rows. The identical notification
count is not proof of row-by-row preservation; no prior access-row baseline or
full row snapshot was taken. No migrations, repairs or access reconciliation
were performed. The source diff does not modify those records during deployment.

The patch is deployed, with the authenticated HTTP and native-client checks still
outstanding. Historical notification disclosure remains unproven and PSR-004
remains open pending a full production assessment and owner review. Rollback
requires separate authorization and would restore the original defect. Other
read-only security assessment work may resume under the existing scope.

### Acceptance and continuing review

The user accepted deployment of containment at `bfd12dc` and authorized the
remaining read-only production assessment. **Containment is deployed;**
authenticated end-to-end HTTP and native-client verification remain outstanding,
and historical exposure has not been determined. PSR-004 remains open until
those questions receive the required assessment or owner acceptance. PROV-001
remains unresolved; this acceptance authorizes no access reconciliation, other
production patches, data changes or credential rotation.

### 2026-12-25 — Read-only identity and media assessment, paused

**PSR-002/003:** Read-only aggregate queries found 21 linked people, none
whose current creator differs from the linked account, no active account
without a link, and no unlinked person tagged in a tagged-visibility moment.
Creator identity does not establish who claimed a profile or whether a claim
was authorized. One readable nginx access-log file was scanned; no matching
profile PATCH requests were found in it. Its coverage, retention and logging
format were not established, so this is not evidence of no historical claims.
The deployed claim behavior remains vulnerable if preconditions recur. Recommend
a separately scoped ownership-verification or claim-disablement patch, with
legitimate linking and recovery considered; no change is authorized here.

**PSR-011 — immediate concern confirmed:** The production environment file
configures S3 storage. Of 169 moment-photo image records, one had a corresponding
file under the local media root. That file belongs to a friends-visibility moment.
An unauthenticated HTTPS HEAD request to its `/media/` URL returned **200**.
The file path, identity, response body and private content were not recorded;
no content was fetched. This demonstrates unauthenticated reachability of the
file's HTTP resource, not that anyone obtained its image, nor that the moment's
friends intended public access. The earlier failed private-photo HEAD concerned a
different record without a local file and did not establish general privacy.
The single discovered local file does not assess S3 objects, thumbnails, profile
photos, unreferenced files, caches, CDN behavior or historical requests.

Stop the assessment at this immediate concern. A separately authorized containment
plan should preserve evidence, establish whether local media URLs are still needed
by current clients, and block unauthenticated local-media access or restrict the
specific exposed resource after isolated validation. Assess nginx location and
storage behavior, cache invalidation, operational access and client breakage;
make no deletion, permission, nginx or service change without explicit approval.
Continue stale access, credential, admin and integrity review only after this
concern is reviewed. PROV-001 remains open; do not reconcile access records.

### 2026-12-25 — Targeted media assessment and containment preparation

The user accepted PSR-011 and authorized this read-only investigation and
isolated preparation, not deployment. The enabled nginx site resolves to
`/opt/ray/nginx/nginx-production.conf`; its existing local modification was
preserved. The `/media/` block uses the local alias without an auth directive.
The previously identified friends-moment resource returned an unauthenticated
HEAD 200 with public caching and a 30-day max-age. Historical retrieval and
downstream/client cache contents remain unknown.

The media-root inventory found two regular files, no symlinks and no walk errors:
one corresponds to a moment-photo image and the other did not match the
inspected database image/thumbnail/profile fields. Of the database fields, 169
images, 146 nonempty thumbnails and five profile photos had no stored absolute
URL values. All 320 generated absolute signed storage URLs under the current
environment configuration. Bounded authenticated HEAD checks found all 320
distinct referenced objects in S3, including the one local referenced image.
The one readable nginx access-log file contained zero matching `/media/`
requests despite the known probe; its coverage and format are insufficient to
establish usage. Other consumers and the unmatched local file remain unknown.
Reading the running master's environment was denied, so parity between its
environment and the current environment file was not established.

S3 configuration enables query-string signing with a one-hour lifetime. For one
sample each of image, thumbnail and profile photo, unsigned and expired signed
HEAD requests returned 403 and valid signed HEAD returned 200. These are sample
observations, not a bucket-wide privacy proof. The app's credentials could not
read bucket policy status, bucket ACL, public-access-block configuration or the
sampled object ACLs. A suitably authorized read-only bucket-policy review is
still needed. Signed URLs can be reused while valid.

**Operator verification, 2026-12-25:** The user reports checking the AWS console:
Block all public access is enabled; Object Ownership is Bucket owner enforced;
ACL-based access is disabled; and no public or authenticated-users group ACL
permissions are present. These are operator-reported console observations, not
independently verified by this assessment. No AWS configuration was changed.
They do not by themselves establish the contents of the bucket policy or the
application's authorization policy for issuing signed URLs. Application IAM
permissions must not be expanded solely for this review.

An independent uncommitted worktree `security/django-media-containment`, based
on deployed `bfd12dc`, contains a review-only candidate replacing `/media/` with
404/no-store and a detailed operational impact and rollback plan. Web and mobile
URL functions passed synthetic cases for signed URLs, relative local media and
missing values. The candidate location matched a synthetic configuration that
passed nginx syntax validation from an anonymous in-memory file; no nginx service
was started or modified. An initial `/dev/stdin` validation failed because the
stream could not be reread; the seekable in-memory retry passed. Runtime nginx
testing against synthetic files remains outstanding because a local nginx binary
and usable isolated Podman VM were unavailable. No device/browser test was run.

Conclusion: disabling local serving is supported by the current field URL and S3
sample evidence but compatibility is **not established**. Older cached URLs,
unmatched files, live worker storage configuration, CDN and
client behavior still need review. The review draft documents a narrowly scoped
replacement, pre-deployment backup and exact separately authorized rollback.
No file was removed, and no production configuration, object, data, permissions
or service was changed. PROV-001 remains unresolved.

### 2026-12-25 — Operator AWS verification and URL-issuance review

The operator confirmed the AWS console settings recorded above; no AWS settings
were changed. A further read-only `GetBucketPolicy` call using existing app
credentials returned access denied. The policy and effective cross-account,
access-point and conditional grants remain unassessed. Do not expand application
IAM permissions for this review. An already-authorized owner may review the
policy and report only the relevant access conclusions, without copying policy
secrets or object URLs into this register.

Production fingerprints for the auth-user endpoint, storage backend, permission
classes and serializers match the reviewed security worktree. Synthetic
in-memory Django tests using mocked signed storage URLs established:

- The moment list/detail and nested photo endpoints require a moment access row
  before issuing photo/thumbnail URLs; after the row is removed, those endpoints
  no longer return them. Existing signed URLs are bearer URLs and can remain
  usable until their expiry. This does not correct stale access rows or resolve
  PROV-001, and it is not an authenticated production HTTP test.
- `/api/people/` returns a signed profile-photo URL to an authenticated reader
  without a friendship, while `/api/profile/people/{id}/` denies that same
  synthetic reader. Whether this broader people-list visibility is intended is
  unresolved; it does not establish a production incident. Tracked as PSR-014.
- `/api/auth/users/` returns raw profile-photo storage keys, not signed URLs.
  Aggregate production data contains five active linked profiles with photos;
  all five keys have the `people/` prefix and none the `/media/` prefix. The
  reviewed web and mobile URL helpers turn a synthetic key of this form into an
  origin-relative `/people/...` URL, not a signed S3 URL. Whether these avatars
  currently render in deployed clients has not been tested. The previous 320
  generated signed URLs were storage-level checks, not proof that every endpoint
  returns a signed URL. This finding must be considered in local-media and
  client compatibility review; no application change has been authorized.

Four synthetic authorization tests, including anonymous denial, and the synthetic web/mobile URL-helper
checks passed. The candidate local-media containment remains uncommitted and
undeployed, with isolated nginx runtime and device/browser checks outstanding.

### 2026-12-25 — Accepted S3 findings and separate media work items

The user accepted the S3 investigation findings. Bucket policy review remains
open for an authorized AWS console session; no application IAM expansion is
authorized. The operator-reported public-access block and ownership settings
above do not replace review of conditional, cross-account and access-point grants.

**Local-media containment (PSR-011):** An isolated nginx 1.24.0 executable was
built under a temporary local directory, matching production's nginx version but
not its operating system or complete module build. The candidate ran on a local
test port with synthetic media. GET and HEAD requests to local media paths
returned 404 with `no-store`, including with a competing image-regex location;
an unrelated synthetic object remained reachable. The first sandboxed attempt
could not bind localhost; the approved isolated retry passed. This is not a test
of the deployed nginx config or a browser/device journey. The candidate remains
uncommitted and undeployed; cached URLs, the unmatched local file and deployed
client compatibility remain review items.

**Profile-photo visibility (PSR-014):** This is an unresolved product visibility
decision, not a confirmed vulnerability. Directory-level identity information
and avatars used for finding or sharing with people may have one audience;
detailed profile fields and their media may have a narrower one; protected
moment text, originals and thumbnails require the moment's authorization.
The observed differences between the people list and detailed-profile route do
not establish the intended product policy or historical unauthorized access.

**Media URL compatibility (COMPAT-MEDIA-001):** The sharing-user API emits a
raw profile-photo storage key instead of a fetchable URL. The reviewed web and
mobile friend screens use this field for candidate avatars and turn synthetic
`people/...` keys into origin-relative paths. HEAD requests to the five current
active-profile raw paths returned `200 text/html`, not image content. Synthetic
tests rendering the actual web and mobile friend-screen components confirmed
that raw keys are used as image sources and that absolute signed URLs pass
through unchanged. This establishes the response/consumer mismatch for the
inspected code and paths; it does not demonstrate what a particular deployed
browser or native device displayed, nor cover cached or older client versions.
The appropriate proposed server contract is a fetchable, policy-authorized URL
(for example, a signed HTTPS S3 URL) or null, never a bare key. Any fix needs
its own review and authorization.

The existing migration workstreams now reference
[media security and URL requirements](migration/media-security-requirements.md),
including the directory/profile/moment distinction and intentional correction of
raw-key compatibility. This does not change or authorize the current increment.
PROV-001 remains unresolved. No production configuration, data, service or IAM
policy was changed during this follow-up.

### 2026-12-25 — Operator native testing and export observation

The user reports performing manual native testing on their production account
covering moment photographs, thumbnails, profile photographs, full-size photos,
friend selection and sharing screens. This is operator-performed pre-deployment
coverage, not an independently observed test; the report does not explicitly
state a pass/fail result for each screen. It predates local-media containment and
therefore does not establish post-containment behavior. Browser compatibility
and a repeat of the mobile checks after an authorized deployment remain pending.

The operator also reported a photo-sharing export of approximately 35 MB. This
is a separate performance observation, not a confirmed security defect or a
blocker added to containment. Source inspection and possible future behavior are
recorded in [media optimization review](media-optimization-review.md): the
inspected native moment-share screen captures a composited temporary PNG rather
than directly exporting the original file. The specific 35 MB output has not
been independently examined or linked to that exact code path. No media or
sharing change is authorized by this record.

Read-only preflight rechecked production HEAD `bfd12dc`, active nginx and Ray,
and the unchanged enabled-site fingerprint recorded above. The site file and
directory are writable by deploy and nginx test/reload are permitted. The earlier
proposed `/var/backups` plus `sudo cp` rollback is not executable by deploy:
the directory is unwritable and sudo cp is not permitted. The containment review
draft now specifies a private backup directory under the writable nginx directory,
fingerprint and metadata checks, and a concrete separately authorized rollback;
the proposed backup path did not exist at this check. Nothing was backed up or
changed in production. Recheck permissions, fingerprints and backup-path absence
immediately before any deployment. Browser testing, historical caches, the
unmatched local file and operator confirmation of individual mobile outcomes
remain outstanding; repeat mobile tests after any authorized containment.

### Local-media containment implementation prepared

The independent `security/django-media-containment` worktree now also contains
an uncommitted, reviewable diff in the tracked nginx site file: it replaces
the local `/media/` alias with 404 and `Cache-Control: no-store`. A static
comparison found the location identical to the candidate that passed the earlier
isolated nginx runtime test. The current synthetic web/mobile URL checks and
four in-memory Django URL-authorization tests passed. An approval request to
rerun the isolated nginx runtime test after this diff was rejected, with no
reason supplied; the revised test itself was not run. Production was not
modified. Existing deployment, browser, cache, file-ownership and rollback
review requirements remain; release requires separate authorization.

### 2026-12-25 — Final containment preparation

The prepared nginx site's media location exactly matches the previously
runtime-tested candidate after accounting for indentation. The site diff has one
hunk only: replace the local `/media/` alias with 404 and `no-store`. A further
isolated runtime-test request was rejected and remains **not run**, not a test
failure. No attempt was made to bypass that decision.

Read-only production checks found the enabled site still points to
`/opt/ray/nginx/nginx-production.conf`, with fingerprint
`684438bd99da4e9ef775b725e0b7eb9af7277e58f429bb5f27a3d52cc9aaaff4`;
the deployed media block matches the reviewed pre-change block. Production
`nginx -t` passed for the **current, unchanged** configuration. This does not
validate the not-yet-applied change; after any separately authorized edit, the
complete production configuration must pass `nginx -t` immediately before a
reload. The deployment account owns the site file, belongs to its group, can
write the file and backup parent, and can reload nginx. The proposed private
backup path was absent. Extended ACLs were not checked. The separate worktree's
review draft records backup checks and exact separately authorized rollback.

One unmatched local file remains preserved and its purpose is unknown. Browser
compatibility remains unverified beyond synthetic URL-helper checks; mobile
coverage was reported before containment, with post-containment checks pending.
Existing downstream/client caches may retain the previously public resource for
the observed 30-day cache lifetime. No deployment, backup, reload, permission
change or file deletion occurred. Separate production authorization is required.

### 2026-12-25 — Authorized containment deployment, browser check pending

The user authorized controlled local-media containment, contingent on a live
browser check before changing nginx. Browser automation could not access the
Chrome session, so that prerequisite remains pending. Production HEAD remained
`bfd12dc5f5c759a9df03ea58e95668c2bd7f27f4`, the enabled site resolved to
`/opt/ray/nginx/nginx-production.conf`, and its fingerprint remained
`684438bd99da4e9ef775b725e0b7eb9af7277e58f429bb5f27a3d52cc9aaaff4`.
Both Ray and nginx reported active; deployment account permissions for the
nginx validation and reload were confirmed.

Created `/opt/ray/nginx/.ray-media-containment-backup/nginx-production.conf`
inside a mode-0700 directory. Its content fingerprint matched the original,
and owner, group, mode and modification time matched. This is the authorized
configuration backup, not a media or database copy. No active configuration,
database record, media file, or service was changed. The browser check must
complete before applying the reviewed location change; the complete modified
configuration must pass `nginx -t` before reload. If validation fails the user
authorized restoring the backup and stopping; user also authorized rollback if
legitimate application functionality is disrupted. Previously cached public
copies cannot be recalled by this nginx change.

### 2026-12-25 — Local-media containment deployed; client checks pending

The operator reported that the pre-deployment browser timeline, thumbnail,
full-size photo and profile photo displayed normally. The deployed media block
was verified to match the previously tested candidate; only that block was
changed. Configuration owner, group, mode and extended attributes match the
verified backup. The candidate fingerprint is
`4d9361edfef411dd0d1cf5e37beb345fb5ec04c0088af6db415795979676ee50`.
The complete modified nginx configuration passed `nginx -t` twice, including
immediately before the authorized graceful reload. Nginx remained active.

The previously exposed local URL returned **404** with `Cache-Control:
no-store` to an unauthenticated HEAD request. The application root returned
200; unauthenticated auth-me and notification API HEAD requests returned 403.
Three representative valid signed S3 HEAD requests returned 200. No image body
was fetched. A read-only all-table row-content hash comparison matched the
pre-deployment snapshot; local-media metadata matched and both files remained.
The file check used metadata, not a byte-for-byte media-content comparison. No
database mutation, media write, S3 setting change or access reconciliation was
performed by the deployment.

The nginx and Ray systemd journals had zero priority-error lines in the checked
recent window; the separate nginx error file was not readable by the available
account, so that log was not verified. The user was asked to verify browser and
native media behavior after reload; results are pending. PSR-011 remains open
for those checks, other paths and historical exposure. This change contains
future origin requests to the known route; it cannot recall previously cached
copies. The private configuration backup remains available for the user's
authorized rollback if legitimate functionality is disrupted.

**Operator post-deployment verification:** The user reports that the browser
timeline, thumbnail, full-size moment photo and profile photo all displayed
normally after reload. The user also reports that native moment photos,
thumbnails, full-size photos and profile photos displayed normally. These are
operator-reported checks, not independently observed device sessions. The
known origin exposure is contained; PSR-011 remains open for historical access,
previously cached copies and any other media paths. The separate nginx error
file remains unreadable to the available account. The user reported no
legitimate disruption, so no rollback was performed.
After these operator checks, a second read-only count found zero priority-error
lines in the recent nginx and Ray systemd journals. The separate nginx error
file remained unverified.

**User acceptance:** The deployed local-media containment is accepted and the
confirmed active exposure at the known `/media/` origin route is closed. This
does not close the historical-exposure, previously cached-copy, other-path or S3
bucket-policy questions; those remain documented and do not block the separately
scoped identity-claim fix. No further local-media testing is requested.

The reviewed local-media location change and its isolated evidence were
committed independently as `8010252` on `security/django-media-containment`.
The production nginx file contains additional pre-existing local changes and
was changed by the reviewed location edit, not replaced with the branch file;
production Django HEAD remains `bfd12dc`. The notification fix is committed
separately at `bfd12dc`.

Read-only comparison of the preserved pre-containment backup with the committed
site found that the earlier local nginx changes disabled HTTP/2 on the HTTPS
listeners and changed accepted TLS protocols from TLS 1.2 and 1.3 to TLS 1.2
only. The original lines were left as comments; the comments and repository
history inspected did not state whether these changes addressed a vulnerability
or a compatibility issue. The media deployment preserved them. Their rationale
and appropriate future TLS policy remain unassessed; no reversal is authorized.

### Identity-claim containment prepared for review

The separate uncommitted `security/django-identity-claim` worktree contains a
narrow public profile PATCH change addressing PSR-002 and PSR-003. It rejects
all claims of existing person records until a verified linking policy exists,
validates new self-profile data before saving and encloses the operation in a
database transaction. It does not reconcile or modify historical access grants.
Legitimate self-claims are temporarily blocked, and current client screens still
offer the action and receive an error; support and onboarding consequences need
review. Existing signed-in users may edit their linked profile as before.

The complete isolated Django suite passed 20 tests with push mocked, including
the adapted existing claim regression, state-preservation checks and a simulated
post-save rollback. Browser/native claim flows, concurrent mutations and deployed
behavior were not tested. This is a proposed change only; no production access,
deployment or identity repair was performed during preparation. PSR-002 and
PSR-003 remain open. PROV-001 remains unresolved.

### Shared nginx HTTPS protocol baseline

The operator authorized a separate shared nginx protocol update after review.
Before that update, Ray and Quickmill negotiated TLS 1.2 and HTTP/1.1; TLS 1.3
was rejected. Public connections to `www.researchthink.com` and
`researchthink.com` negotiated TLS 1.2 or 1.3 with HTTP/2 at their public
endpoint, while direct origin checks negotiated TLS 1.2 with HTTP/1.1 and
rejected TLS 1.3. Direct origin checks for all three Research Think hostnames
rejected TLS 1.0 and 1.1. The earlier successful TLS 1.0 and 1.1 checks for
`www.researchthink.com` reached the public endpoint, not the nginx origin;
they do not establish origin support. The protocol between the proxy and origin
was not determined. The origin's inherited configuration still listed the two
obsolete versions. The update does not modify proxy configuration.

On 2026-12-25 the operator installed the approved shared configuration and the
three tracked site files were updated on top of their existing local changes.
Private, verified backups were created before modification. The complete
configuration passed `nginx -t`, nginx was gracefully reloaded, and it remained
active. Ray and Quickmill public and origin handshakes verified TLS 1.2 and 1.3
with both HTTP/2 and HTTP/1.1; their root endpoints returned HTTP 200. The
Research Think public apex and www endpoints negotiated both TLS versions and
HTTP versions with verified certificates; their root endpoints returned 200
and 301 respectively. Origin handshakes negotiated both TLS and HTTP versions,
but certificate verification failed: the Research Think apex and www origin
certificates could not be verified to a trusted issuer, while the direct
research.wright5.us certificate was expired. Origin header-only requests with
certificate verification disabled returned 200 for the apex and 301 for the
other two hosts. These insecure diagnostic checks do not establish certificate
trust or proxy-to-origin security. The diff did not alter certificate directives;
the baseline did not verify the origin certificates, so when the certificate
issues arose is unknown. No certificate or proxy configuration was changed.
Recent nginx and Ray journals contained no priority-error entries. The operator
reported that Ray browser and native functionality, Quickmill and Research
Think worked after the reload. Certificate investigation is separate from this
deployment and requires attention.

### Research Think origin reachability review

The operator supplied UFW status showing inbound 443 allowed from anywhere on
IPv4 and IPv6; narrower source-specific allow rules do not restrict that broad
allow. This does not establish the absence of a separate cloud or upstream
firewall. The active Research Think nginx site has no general proxy-source
restriction or authentication directive in its site configuration; its
`deny all` is scoped to hidden-file paths. It sets cache directives for static,
media and application locations. A previous loopback check reached the origin,
but the external direct-origin test was rejected by the execution approval
system and was not performed. Consequently external bypass, cloud-firewall
behavior, and the proxy's actual security and caching features remain
unverified at that time. No access-control, firewall or proxy changes were made.

On retry, an external header-only HTTPS request directed to the origin IPv4
address with the Research Think hostname succeeded: the apex returned HTTP 200
and www returned 301 from nginx. These requests bypassed the public Cloudflare
endpoint, which returned 200 and 301 respectively. Direct origin certificate
verification was disabled for this diagnostic because of the previously observed
trust failure; the test establishes reachability, not a trusted TLS connection.
The apex response through Cloudflare showed `cf-cache-status: DYNAMIC` and
`Cache-Control: no-store, no-cache, must-revalidate`; the origin returned the
same cache policy. This single response does not establish other cache behavior
or which proxy security features are configured. Any protections enforced only
at the proxy can be bypassed by directly reachable origin requests. The direct
research.wright5.us hostname failed public certificate verification; its origin
returned a redirect when verification was disabled. No restrictions were added.

**Operator acceptance:** The origin-reachability finding is accepted. Consider
hostname-specific Cloudflare origin access restrictions for the proxied Research
Think hostnames as a future improvement, with appropriate authentication and
certificate validation reviewed as part of any proposal. Preserve direct access
to Ray, Quickmill and `research.wright5.us`. No access restrictions or firewall
changes are authorized or implemented as part of this review. The separate
approved nginx protocol update was already deployed and verified as recorded
above; no further protocol change is pending.

**Operator closure:** The nginx protocol update is complete and verified;
hostname-specific Cloudflare origin restrictions are deferred. This closure
does not resolve the separately recorded Research Think certificate findings.

### Identity-claim containment deployment

The operator accepted temporarily suspending legitimate existing-person claims
and authorized deployment. Security commit `c43abc0` was fast-forwarded from
`bfd12dc` and Ray was gracefully reloaded. No migrations, identity repairs or
access-data reconciliation were performed; the existing nginx configuration
and unrelated local files were preserved. The error tells users claiming an
existing profile is temporarily unavailable and to contact the Ray administrator
for help; it does not recommend creating a duplicate profile.

Before deployment, the complete Django suite passed 20 tests against synthetic
in-memory SQLite data with push mocked, including linked-profile edits,
new-profile creation, rejected claims and failure rollback. After deployment,
Ray was active, the root returned 200, the unauthenticated profile endpoint
returned 403, and recent Ray journal priority-error count was zero. These are
health checks, not production exercises of identity-changing endpoints. The
operator subsequently reported that signed-in browser and mobile access worked,
including opening an existing profile, and that an edit to the already-linked
profile saved successfully. New-profile creation and rejected claims were not
exercised in production. Historical unauthorized claims have not been established
or ruled out. Secure identity linking and recovery remain required in migration
backlog C2, subject to unresolved PROV-001.

**Operator acceptance:** The deployment at `c43abc0` is complete. The isolated
regression results and reported post-deployment checks are sufficient for this
checkpoint; no further production identity tests are required.

### Token administration containment prepared

The separate `security/django-token-admin` worktree contains an undeployed
candidate for PSR-006/007. It shows token owners and creation dates without
keys, disables token creation and revocation through Django administration,
redacts token values from user-deletion confirmations, and omits token-related
historical entries from the admin activity feed without deleting evidence.
Existing tokens and mobile sessions are unchanged. Historical database rows,
backups and exports may still contain keys; this candidate does not cleanse
them. Entries whose content type is missing cannot reliably be identified as
token entries by the feed filter and require separate assessment.

The complete Django suite passed 24 tests with synthetic data, in-memory SQLite
and push delivery mocked. The new tests cover token list and detail access,
single and bulk user-deletion confirmations, and retention without display of
synthetic historical token log entries. No token-admin change has been deployed;
admin token creation and revocation becoming unavailable is a review decision.

### Token administration containment deployment

The operator approved the operational tradeoff and deployment. Security commit
`caad49f` was fast-forwarded from `c43abc0`, then Ray was gracefully reloaded.
No migration, token rotation, revocation, or historical-log cleanup was run.
A read-only fingerprint of the token records matched before and after the
deployment. Ray remained active, its root returned 200, the unauthenticated
admin endpoint redirected to login, and the recent Ray journal had no priority
errors. The operator confirmed that the authenticated token list shows owners
and creation dates without token values, that a user-deletion confirmation did
not display a token value, and that the native mobile app remained signed in and
worked after reload. The operator's result for the identifiable token entries in
the recent-activity area was not explicit; live activity-feed verification
remains unconfirmed. The 24 isolated tests cover the synthetic admin behavior
and token-record preservation.
Historical entries without content types, retained rows and backups remain
separate exposure questions; no claim is made that historical secrets were
removed.

**Operator acceptance:** Token-admin containment at `caad49f` is complete and
no further live testing is requested. The unverified live activity-feed check,
historical entries with missing content types, and possible prior exposure in
records, backups and exports remain documented limitations.

### Person administration permission and attribution review

The separate `security/django-person-admin` worktree contains an undeployed
candidate for PSR-005 and PSR-009. The bulk profile-creation action requires
both user-change and person-add permission, including per-user authorization,
and records each created person in the administrator audit log. User-admin
inline and implicit creation also require appropriate person permissions and
record the acting administrator when a person is created. `created_by` retains
its existing owner semantics; the separate audit entry identifies the actor.
Creation and attribution are transactional. Direct Person admin retains Django's
existing model permissions and standard creation audit.

The complete isolated Django suite passed 31 tests before the final inline
transaction safeguard. After that change, all eight focused person-admin
permission, attribution and rollback tests passed. No production behavior,
records or permissions were changed; the candidate is pending review. Staff
who may change users but lack person-add permission will no longer cause
implicit profile creation when saving a user.

**Deployment:** The operator approved the final patch. The full isolated Django
suite passed 32 tests after the transaction safeguard, with in-memory SQLite and
push mocked. Security commit `5aaccec` was fast-forwarded from `caad49f` and
Ray was gracefully reloaded. The service remained active, the root returned 200,
the unauthenticated admin endpoint redirected to login, and recent Ray journal
priority-error count was zero. Read-only fingerprints of pre-existing person
ownership and historical admin audit entries matched before and after deployment.
The unrelated nginx changes and other local files were preserved. The operator
confirmed that the signed-in admin dashboard, user list and person list loaded
normally; no production person records were created or edited for this check.
Historical authorization and attribution questions remain separate.

**Operator closure:** The person-admin checkpoint at `5aaccec` and immediate
Django administration containment are complete. Historical authorization and
attribution findings remain open for separate assessment; no additional Django
security changes are planned absent a new material production vulnerability.
Stale grants and PROV-001 remain unresolved and must not be reconciled blindly.
