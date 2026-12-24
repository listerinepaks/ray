# EX-002: Ray API contract inventory

Status: EX-002 approved and committed as `b2f370f`; EX-003 adds the
[administrative/deployment inventory](admin-contracts.md) and explicit defect
regression ownership. No Goravel implementation or production
change is included. Admin frontend/shared-framework selection remains deferred
under D9 and is independent of the compatibility proof.

## Evidence and artifacts

Inspected Ray application source at `aa57d17` (the approved EX-001 commit), with
local Django **5.2.13** and DRF **3.17.1**. Dependency ranges in `pyproject.toml`
are not a production lockfile. Local observations do not certify Takin's exact
installed versions or environment settings.

- [Machine-readable inventory](api-contracts.json): 32 canonical public/auxiliary
  route groups, methods/success statuses, 13 serializer field maps, router format
  aliases, deletion relations, registered admin models, 20 source fingerprints,
  and the original **79 compatibility cases** (53 observed, 26 pending
  verification). EX-003 extends the catalog to **89 cases**, adding four observed
  admin workflows and six required admin regression specifications.
- [Observed responses](api-contract-observations.json): synthetic requests,
  statuses, body types, selected headers, cookie attributes, and state effects.
  Eight observations characterize existing defects; they are not migration
  acceptance assertions. IDs and generated timestamps are evidence, not fixed
  fixture values to copy into a new test suite.
- [Reproducible characterization](api-contract-probes.py): runs exclusively on
  in-memory SQLite with temporary media, synthetic identities, disabled Sentry,
  and mocked push. It does not implement EX-005's reusable fixture generator or
  EX-019's differential runner. It intentionally checks current Django behavior,
  including defects; never point its defect expectations at Goravel as goldens.

Reproduce from the repository root:

```sh
.venv/bin/python -B docs/migration/api-contract-probes.py --output /tmp/ray-api-observations.json
```

The probe runs migrations only against `:memory:` and uses Django's test client,
not a network server. No live database is read, copied, or migrated. It records no
raw token/session/CSRF values. It does not exercise real browser cookie policies,
S3, Expo, nginx, concurrency, or resource efficiency. Those remain separate checks.

Evidence labels in the JSON are deliberately independent of migration disposition:

| Label | Meaning |
| --- | --- |
| `observed` | Executed in the isolated local characterization; not production traffic |
| `verified_source` | Direct application source or installed framework/configuration inspection |
| `inferred` | Expected from composed framework/source behavior; a fixture must still exercise it |
| `unresolved` | Policy, deployment configuration, or an unverified branch remains open |

`preserve` cases are candidate compatibility requirements. Version 2 separates
`legacy_expectation` from `target_expectation` for every confirmed defect and
links each to a named, not-yet-implemented Go regression and owning task.
Intentional corrections can have a concrete target status or an unresolved
wire detail under D4/D9; a null status is not a wildcard passing expectation.
A status-only match is insufficient: bodies, headers, permissions,
relation changes, and transaction outcomes also matter.

## Route and response map

The JSON `endpoints` array is the full canonical inventory. This table groups it
for review; successful statuses are source-verified unless an observed case
exists. Failure/permission cases are specified separately below. Every path has
a trailing slash unless noted.

| Surface | Methods and successful shape/status | Contract detail |
| --- | --- | --- |
| `/api/auth/csrf/` | GET 200 `{detail:"ok"}` | Sets `csrftoken`; plain Django view |
| `/api/auth/login/` | POST 200 `Me` | Browser username/password JSON, session and CSRF lifecycle |
| `/api/auth/register/` | POST 201 `Me` | Creates user/profile and browser session |
| `/api/auth/logout/` | POST 200 `{detail:"ok"}` | Browser session logout, not token revocation |
| `/api/auth/me/` | GET 200 `Me` | Explicit session/token only |
| `/api/auth/users/` | GET 200 `{users:SharingUser[]}` | Active users ordered username, capped 500 |
| `/api/auth/token/` | POST 200 `{token,...Me}` | Reuses existing native token; does not rotate despite comment |
| `/api/auth/token/register/` | POST 201 `{token,...Me}` | Native registration with linked profile |
| `/api/auth/token/revoke/` | POST 200 `{detail:"ok"}` | Deletes caller's token; session may remain |
| `/api/profile/me/` | GET/PATCH 200 `Profile` | JSON/form/multipart; profile claim/link implications |
| `/api/profile/people/{person_id}/` | GET 200 `PersonProfile` | Self, accepted friend, or shared tagged-moment access; otherwise 404 |
| `/api/friends/` | GET 200 three named arrays | `accepted`, `pending_incoming`, `pending_outgoing`; no explicit sort |
| `/api/friends/requests/` | POST 201 new / 200 reciprocal acceptance | Request body `user_id`; not a friendship ID |
| `/api/friends/requests/{friendship_id}/accept/` | POST 200 `Friendship` | Addressee only; duplicate accepted request is 400 |
| `/api/friends/{user_id}/` | DELETE 204, empty | Other user's ID; rebuilds both users' friends-derived access |
| `/api/notifications/` | GET 200 `{results,unread_count}` | Latest 100 by `-created_at,-id`; count includes all unread |
| `/api/notifications/read-all/` | POST 204, empty | All caller notifications, not only first 100 |
| `/api/push/register/` | POST 204, empty | `expo_push_token`, `platform`; enables/updates existing registration |
| `/api/moments/` | GET 200 `Moment[]`; POST 201 `Moment` | Unpaginated; creation writes tags/access atomically then notifies |
| `/api/moments/{moment_id}/` | GET/PUT/PATCH 200; DELETE 204 | Filtered visibility first; mutations require edit |
| `/api/moments/{moment_id}/convert/` | POST 200 `Moment` | Looking Ahead to past; requires edit; preserves original note |
| `/api/people/` | GET 200 `Person[]`; POST 201 `Person` | All canonical people shared across authenticated users |
| `/api/people/{person_id}/` | GET/PUT/PATCH 200; DELETE 204 | Edits/deletion limited to creator or linked user |
| `.../moments/{id}/comments/` | GET 200 array; POST 201 | Parent-scoped; create requires comment/edit |
| `.../comments/{comment_id}/` | GET/PUT/PATCH 200; DELETE 204 | Comment author or moment editor may mutate, with current parent visibility |
| `.../moments/{id}/reactions/` | GET 200 array; POST 201 | One reaction of each type per user/moment |
| `.../reactions/{reaction_id}/` | GET 200; DELETE 204 | No PUT/PATCH; reacting user or editor may delete |
| `.../moments/{id}/photos/` | GET 200 array; POST 201 | Read requires visible parent; edit required to upload |
| `.../photos/{photo_id}/` | GET/PUT/PATCH 200; DELETE 204 | Image/caption/order edits require edit access |
| `/api/` | GET 200 router links | DefaultRouter root; not a client product feature |
| Django `/` and debug Sentry route | HTML landing / flagged diagnostic | nginx serves SPA at `/`; Sentry route is 404 when disabled and deliberately errors when enabled |

`...` means `/api`, not a different API prefix. Source:
[routing](../../config/urls.py), [auth](../../config/auth_views.py),
[resource views](../../moments/views.py), [auxiliary views](../../config/views.py).
`/admin/` is a Django resolver with its own generated forms/actions, inventoried
as workflows below rather than treated as a public JSON API. Debug-only media
routes and nginx static/media/SPA ownership are environment-specific surfaces.

## Authentication and errors

**Browser (verified source and observed).** The client fetches a CSRF cookie,
reads it from `document.cookie`, includes credentials, and submits `X-CSRFToken`
on unsafe requests. Login/register/logout are plain Django JSON handlers guarded
by CSRF middleware. Missing CSRF produces HTML 403, not a DRF field-error object.
Invalid credentials return JSON 400. Successful identity responses are
`{id:integer,username:string,email:string,groups:string[]}`, with groups sorted
by name. Browser login rotates the CSRF token/session; read the current cookie
after login. Fresh sign-in at cutover remains the migration direction.

**Native (verified source and observed).** The client sends `Accept:
application/json` and `Authorization: Token <opaque key>`; JSON mutations add a
content type, uploads leave multipart boundaries to the transport. Login and
registration deliberately omit existing authorization headers. Existing-token
lookup checks active users; token login uses `get_or_create`, while revoke
deletes the row. Do not substitute JWT or rotate tokens silently.

**Framework behavior (observed).** Defaults are session, then token, then Basic.
`auth/me` and `auth/users` override this to session then token. A valid browser
session wins over a supplied token. Basic works on generic moment endpoints but
not `auth/me`. DRF executes authentication even on token endpoints marked
`AllowAny`: a logged-in browser POST without CSRF is denied, and a stale token
can prevent the view running. Basic authentication's future scope is unresolved.

**403 versus 401 (observed contract/client mismatch).** Anonymous, invalid,
malformed, inactive, and revoked-token probes returned JSON 403 without a
`WWW-Authenticate` header because the first configured authenticator is Session.
Both clients' `fetchMe` currently treat only 401 as anonymous. README's 401
description is not observed wire behavior. Decide whether to preserve the wire
status and accommodate it in clients or deliberately change the contract. Do not
convert every 403 to 401: real authorization and CSRF denials are distinct.

Error forms to preserve or explicitly resolve:

- DRF permission/missing-object errors generally use `{detail:string}`; exact
  object-not-found text depends on the model/view and installed framework.
- Field validation uses `{field:[messages]}`; object validation can use
  `non_field_errors`. Nested list validation can contain arrays/maps per element.
- Plain registration can use `{detail:[message]}` for registration disabled and
  `{invite_code:[message]}` for a bad invite. Do not flatten these into one shape.
- DRF malformed JSON is 400; unsupported media type 415; unsupported allowed-path
  method 405 with `Allow`. Accept negotiation can select HTML or reject a renderer;
  HTML renderer/406 edge cases still need fixture verification.
- Empty 204 responses have no JSON body and may have no `Content-Type`; clients
  must not parse them as JSON. HEAD has no response body.
- Server-side 500s from bad input in the defect register are not requirements.
  Exception stack traces and raw credentials must not become compatibility output.

Sources: [settings](../../config/settings.py), [web transport](../../ray-web/src/api.ts),
[native transport](../../ray-mobile/lib/api.ts), and observed case IDs `AUTH-*`,
`BROWSER-*`, `TOKEN-*`, `METHOD-DENIED`, `MALFORMED-JSON`, `BODY-UNSUPPORTED`.

## Serialization, validation, and implicit framework surfaces

The JSON `serializer_fields` map records concrete required/read-only/write-only,
null/blank/default/choice/length/precision metadata from the installed serializers.
It is not a generated OpenAPI assertion that all runtime fields were exercised.
Use it to build fixtures; confirm custom method fields and validation in
[serializers.py](../../moments/serializers.py) and [models.py](../../moments/models.py).

- `Moment` includes author metadata, `moment_type`, countdown, kind/date/light
  times, text/location fields, original Looking Ahead note, visibility, nested
  photos/tags/access, current access, comment/reaction counts, and timestamps.
  Input `people` and `access` are write-only. `author`, calculated light time,
  original note, IDs, counts and timestamps are server-controlled. Client-supplied
  read-only author is ignored, not a means to transfer ownership (observed).
- Latitude/longitude are decimal **strings or null**, precision 9/6; observed
  `"41.123456"`, `"-87.123456"`. Dates are `YYYY-MM-DD`; datetimes use ISO 8601,
  rendered with the active Django timezone (Chicago offsets in these probes).
  Do not emit numeric coordinates or turn empty strings into null everywhere.
- Empty media fields serialize as null. Author avatar resolves an object key
  through storage and normally builds an absolute URL for local storage.
  Sharing-user `avatar` returns the raw stored key; friendship/notification avatar
  methods use storage URLs and can be relative locally. These are not uniform.
- Profile response uses `person_id`, `display_name`, `bio`, `avatar`, account data
  and moment counts. Unlinked profile returns `person_id`/`created_at` null.
  PersonProfile can return null username/email for unlinked people; the shared
  TypeScript type says string, an unresolved type/behavior mismatch.
- POST moment requires `kind` and `date`; defaults include past and tagged
  visibility, empty text and optional coordinates. People/access are optional.
  Explicit empty tagged/custom lists are rejected in some paths while omission
  may produce author-only access. Capture omission, null, empty, and default as
  separate cases; do not infer mandatory photos from mobile UI rules.
- `people` items accept `person_id` and optional `role:"present"`; `access` items
  accept `user_id` and `view|comment|edit`. Tag lookup uses globally shared people,
  despite an error message saying “for this author.” No robust FK validation for
  all access-user inputs is supplied by plain integer fields.
- PUT uses full serializer required-field behavior; PATCH is partial. Most
  CharFields trim whitespace; decimals and choices use DRF validation. Unknown
  fields are normally ignored by Serializer input traversal (inferred); test it
  explicitly alongside observed read-only-field behavior.
- Looking Ahead creation rejects dates before Chicago's current day. Countdown
  is null for past entries, otherwise `A moment to remember`, `Tonight`, `Today`,
  `Tomorrow`, or `In N days`. Freeze date/time in fixtures, including DST boundaries.
  Conversion requires looking_ahead and edit; direct type changes are rejected.
  Existing method-level guards may run before custom error branches, so source
  strings alone are insufficient error goldens.
- Solar times are recomputed in `Moment.save()`; missing coordinates/library or
  calculation failure returns null. Local observed nulls are not proof that
  non-null coordinate cases should always return null in production or Go.

All ordinary list endpoints are unpaginated arrays unless explicitly wrapped
above. No DRF pagination or filter backend is configured. `page`, `limit`, and
`ordering` query parameters did not change the observed feed. Client acceptance
of a `{results:...}` alternative does not establish that the server paginates.

Ordering is meaningful: moments `-date,-observed_at,-created_at,-id`; people
`name,id`; photos `sort_order,id`; comments and reactions `created_at,id`;
notifications `-created_at,-id`. Ties/null ordering need SQLite fixtures.
Friendship grouping has no explicit order: do not impose one as a regression rule.

The DefaultRouter also generates format-suffix aliases for moments/people and
their actions; `/api/moments.json` was observed working. Manually declared nested
routes do not acquire these aliases. Router object IDs use a regex, while nested
IDs use Django integer converters. Authenticated HEAD/OPTIONS feed probes pass;
plain `require_GET`/`require_POST` views have different method behavior.
Missing-slash GET was observed as a 301 redirect. Unsafe missing-slash requests
depend on CommonMiddleware/DEBUG and require an explicit decision/test rather
than assuming every API failure is JSON. Full router patterns are in the JSON.

## Permissions, transitions, and deletion

Intended access, based on [access.py](../../moments/access.py) and
[permissions.py](../../moments/permissions.py):

| Actor/current moment access | Read | Comment/react | Change/delete moment or photo |
| --- | --- | --- | --- |
| Author | Yes, intended edit invariant | Yes | Yes |
| Explicit view | Yes | No | No |
| Explicit comment | Yes | Yes | No |
| Explicit edit | Yes | Yes | Yes |
| Unrelated/missing access | No | No | No |

Being staff does not bypass ordinary API access. Administrative elevation will
be explicit, not inferred from this table. Comment authors/reacting users may
mutate their own nested content while retaining moment visibility; editors may
moderate others' content. Query scoping prevents cross-parent ID substitution.

Derived sharing starts with author edit. Private grants no additional access;
tagged grants comment to linked tagged users; friends grants comment to accepted
friends; custom uses explicit grants (author cannot be downgraded). Tag changes,
profile linking, friendship acceptance, and removal must maintain these rows.
Acceptance backfills existing friends-only moments; friendship removal rebuilds
both sides. Not all current mutation paths maintain these invariants correctly.

Observed nested behavior is inconsistent: hidden or missing-parent comments
list returns `200 []`, while photos list returns 403; mismatched comment detail
returns 404. This denies content but needs a deliberate compatibility decision.
Do not normalize the difference silently or infer existence from response body.

The JSON `django_model_on_delete` records all application FK policies. Important
consequences: moment deletion cascades photos/tags/access/comments/reactions and
related notifications; deleting a person cascades tag rows; deleting a moment
author is protected. User deletion cascades various owned rows, nulls linked
people and `granted_by` where applicable, but is blocked by authored moments.
These are Django deletion-collector rules, **not a guarantee of equivalent SQL
ON DELETE behavior** when a Go ORM deletes rows. Database integrity and storage
cleanup are separate: no inspected delete hook removes image objects or
resynchronizes moment access after a Person delete.

Creation/update of moment/tag/access is atomic in the serializer. Registration
of user/profile is atomic; native token creation follows it. Profile claiming
and friendship deletion/resynchronization have incomplete transaction boundaries.
External push is best effort in request processing; real network delivery was
mocked here. Concurrency and failure injection remain future required tests.

## Defect and unresolved-policy register

Observed defects are **not** approved legacy behavior. Record intended corrective
assertions for EX-005 and resolve consequential policy under P3 before migrating
the affected feature. No defect was fixed in EX-002.

| Case / evidence | Current behavior | Intended migration treatment / decision |
| --- | --- | --- |
| `DEFECT-CUSTOM-PATCH` observed | Tags-only PATCH on custom-sharing moment drops omitted explicit grants | Preserve omitted grants; explicit replacement separate, D6/C1 |
| `DEFECT-CLAIM-IDENTITY` observed | Unlinked authenticated user claims arbitrary unlinked Person ID and gains old tagged access | Approved/verified identity linking policy, D4/C2; no blind parity |
| `DEFECT-CLAIM-ATOMICITY` observed | Claim persists even though invalid display name yields 400 | No state/access change on failed validation; atomic link/profile operation, C2 |
| `DEFECT-PERSON-DELETE-ACCESS` observed | Deleting linked person removes tags but leaves derived grants | Reconcile grants transactionally on deletion/relink, C2/D7 |
| `DEFECT-NOTIFICATION-VISIBILITY` observed | Accepted friend receives notification referencing a private moment they cannot read | Recipient eligibility follows visibility; D5/N1 |
| `DEFECT-AUTHOR-ACCESS-ROW` observed with inconsistent synthetic state | Author gets 404 without a materialized access row despite helper granting author edit | Ensure author-access invariant; decide repair/query behavior, G2/G3/C1 |
| `DEFECT-LOGIN-NONOBJECT` observed | Valid JSON array on plain login yields HTML 500 | Reject non-object input cleanly; do not preserve server error |
| `DEFECT-DUPLICATE-TAGS` observed | Duplicate tag IDs yield HTML 500; transaction does roll back | Validation error/dedup policy, with no partial data; C1 |
| `CLIENT-AUTH-FAILURE` observed server/source client | Clients expect 401 for anonymous `me`, backend returns 403 | Resolve endpoint-specific contract/client handling without weakening permissions |
| `PHOTO-REPLACE` verified source/inferred effect | Image update does not rerun create-only thumbnail generation | Verify stale-thumbnail behavior; correct media replacement lifecycle, M1/M2 |
| `VALIDATION-RELATIONS` inferred | Missing access users and races may surface unhandled integrity errors | Validate identifiers and handle conflicts; transaction/concurrency tests |
| Admin tag/grant/friend edits verified source/inferred effect | Default admin model/formset writes do not call API access synchronization | Replacement admin must use domain services; maintain invariants, independent of frontend |
| `PUSH-OWNERSHIP` verified source, policy unresolved | Existing Expo token can be reassigned to requesting account | Verify ownership/threat model; avoid leaking token values |
| `MEDIA-ACCESS` verified nginx config, live behavior unresolved | Local `/media/` is directly served; private S3 returns signed URLs | Decide intended media privacy; API authorization alone does not restrict direct file fetches |

Additional unresolved branches: profile email exposure to friends/shared viewers;
registration password policy (`AUTH_PASSWORD_VALIDATORS=[]`); declared profile
name/bio fields lacking model-length validators; registration-name races;
non-object registration input; actual S3 settings/expiry; real image formats and
limits; complete delete cleanup; renderer/OPTIONS scope; current installed Takin
versions; whether Basic auth or format aliases have non-client consumers.

## Existing administrative workflow census (framework independent)

Verified registrations include **eight** models, including framework-provided
Group and DRF TokenProxy administration that is not declared in Ray's own admin
file. UI form submissions were not exercised in this increment. EX-003 should
extend this census with deployment/workflow usage evidence, not rediscover it.

| Existing surface | Current workflow / migration requirement |
| --- | --- |
| Users (`RayUserAdmin`) | Inherited create/edit/password forms, active/staff/superuser flags, groups/direct permissions; search and filters; linked-person column/inline; create-missing-profiles action |
| Groups (Django registration) | Group CRUD and permission assignment; preserve group names consumed by clients |
| Tokens (DRF `TokenProxy`) | Token/user/created listing, user search and created filter; individual forms/deletion, not bulk actions (`actions=None`); current object lookup uses user ID; define safe replacement issuance/revocation/redaction policy |
| People | Search name/linked username/email; edit name/note/photo/link/creator; creation-date filter |
| Moments | Type/kind/date/author/visibility list, filters, text search; photo/tag/access inline editing |
| Comments/reactions | List/detail/edit/delete through registered model admin, beyond the narrower public reaction API |
| Friendships | Status filter; relationship/status administration through model forms |
| Common admin behavior | Staff/active admission plus model permissions; object history/change attribution; pagination, form errors, delete confirmation and bulk actions (framework behavior, not a new frontend commitment) |

Photo/tag/access are inline capabilities, not standalone registered admin models.
Notification/push-device screens are agreed replacement additions, not currently
registered admin surfaces. Preserve basic existing change logs; richer history
and durable delivery diagnostics remain follow-ups. Direct-token display and raw
derived-grant editing are current capabilities to review for safe replacement,
not requirements to expose secrets or permit inconsistent state.

Potential reusable toolkit requirements are list/search/filter/pagination,
permission-aware actions, constrained relation selectors, file previews/uploads,
field/nested validation, confirmation of consequential changes, and basic actor
attribution. API/domain policies should support them independently of UI choice.
No frontend, schema-driven framework, shared package, or admin metadata protocol
is selected by this census. D9 remains deferred.

## Handoff to fixtures and differential testing

Use `cases[].id` as stable test names. The inventory's raw observations are a
sequential characterization run with synthetic numeric IDs; EX-005 must construct
independent named fixtures and explicit setup/teardown for each case. Do not
replay a sequence containing a known defect as a desired Goravel workflow.

For each executable case, bind actor/auth mode, named records, request body and
headers, then assert HTTP status/body/headers and database/storage side effects.
Freeze clock where needed. Use exact ordered-array assertions only for documented
ordering; compare friendship groups as sets until order is specified. Compare
permission and privacy denials as carefully as successful reads/writes.

`proof_case_ids` selects the early authentication/feed/detail candidates. Add the
full visibility and tie-order matrices before G3 closes; observed one-row feeds
are insufficient proof of complete ordering. `target_status: null` means an
unresolved wire detail, not “ignore this case.” Required state/security assertions
still apply; resolve exact public statuses and the eventual admin contract before
closing the owning task. Negative cases must never be silently skipped.

Pending cases cover friend transitions/backfill/revocation, registration/invites,
conversion/calendar edges, real uploads/replacement/deletion, notification caps,
push ownership, CORS, relational validation, and client auth-status handling.
No proof milestone, full compatibility suite, fixture generator, or resource
measurement has been completed by this inventory.

EX-002's 53 isolated observations remain unchanged. EX-003 completes the workflow
and deployment inventory in [admin contracts](admin-contracts.md), flags immediate
human review, and specifies target regressions without implementing Go tests or
changing Django. EX-005 implements reusable fixtures after its prerequisites;
do not scaffold `ray-go/` before EX-008 is authorized.
