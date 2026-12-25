# EX-010 legacy identity storage mapping

2026-12-24. Ready for review, uncommitted. EX-009 was approved and committed as
`02a0c50`. Only read-only identity persistence is implemented here; no login,
token validation/revocation, authorization decision, browser session, admin
presentation or production operation is added. Existing mobile credentials and
password hashes are read unchanged, not reissued, rehashed or rotated.

## Explicit mappings

[Identity models](../../ray-go/app/models/identity.go) declare every table and
column name. IDs use signed `int64` to match SQLite INTEGER storage; each numeric
primary key explicitly disables ORM-generated IDs. There is no embedded
`gorm.Model`, soft deletion, Go-managed timestamp, implicit many-to-many table,
model hook or startup schema migration. GORM parses model metadata when queries
are used; no registration/provider that creates tables is needed or added.

| Model / table | Storage contract |
| --- | --- |
| `User` / `auth_user` | `id`, opaque `password`, nullable `last_login`, separate `is_superuser`, `is_staff`, `is_active`, username/name/email fields and existing `date_joined` |
| `Group` / `auth_group` | Existing group `id` and `name` |
| `Permission` / `auth_permission` | Existing `id`, `content_type_id`, `codename`, `name`; no permission-prefix inference |
| `ContentType` / `django_content_type` | `id`, `app_label`, `model`, including the `authtoken.tokenproxy` permission namespace |
| `UserGroup` / `auth_user_groups` | Existing row `id`, `user_id`, `group_id` |
| `UserPermission` / `auth_user_user_permissions` | Existing row `id`, `user_id`, `permission_id` |
| `GroupPermission` / `auth_group_permissions` | Existing row `id`, `group_id`, `permission_id` |
| `NativeToken` / `authtoken_token` | Opaque `key` primary key, existing `created` datetime and unique `user_id` relationship; no invented token ID/expiry/JWT |

Relationships are represented by explicit foreign-key fields/join records and
queries, not implicit ORM association naming. Existing database uniqueness/FK
constraints remain authoritative; they are not recreated from Go tags.
`LastLogin` is `*time.Time` so SQL NULL remains distinct from a zero timestamp.
Other legacy datetimes use `time.Time`, with the approved SQLite datetime
decoder. Flags use independent booleans with no Go default that substitutes true
for a stored false. No storage read interprets staff/superuser flags as rights.

## Read store and policy boundary

[identity.Store](../../ray-go/app/identity/store.go) accepts the existing Goravel
ORM dependency and a caller context for every read. It has only six operations:
`UserByID`, `TokenForUser`, `GroupsForUser`, `DirectPermissionsForUser`,
`PermissionsForGroup` and `ContentTypeByID`. Join conditions/selected columns are
explicit and caller values are bound parameters. Lists have deterministic order;
missing associations return empty lists, while missing single records return
`ErrNotFound`. Other storage failures return a safe `ErrRead`; cancellation is
preserved. Raw query text, bound values and driver errors are not returned.

The store returns persisted state without filtering active users, validating
passwords/tokens, expanding superuser privileges, unioning effective permissions
or making administrative decisions. A missing stored token is not recreated.
No global facade is accessed from the store; no controller or route consumes it
yet. Future services must own policy and any consistent multi-read transaction;
these independent read methods do not promise an atomic authorization snapshot.
EX-015 remains the native authentication proof, with its existing prerequisites.

## Credential handling

[Credential](../../ray-go/app/models/credential.go) is an opaque storage value
used for both password hashes and native keys. Its scanner and SQL value method
preserve exact string bytes without algorithm validation, normalization or
conversion. It accepts driver strings/byte buffers, copies buffers, and rejects
NULL/non-string types without exposing the supplied value. No password verifier
or cryptographic algorithm is implemented in this increment.

Password/key model fields are omitted from JSON and XML. The credential value
itself redacts ordinary `fmt` formats, JSON/text/XML marshaling and slog output;
implicit JSON/text decoding is rejected. Gob encoding fails rather than exposing
private credential state. Tests cover direct values, pointers, enclosing mapped
records, slices, standard logging and the configured framework log channel.

`Reveal()` and `driver.Valuer.Value()` are intentional raw handoffs for credential
processing/database I/O. Do not log/serialize their results. These controls guard
ordinary accidental disclosure, not explicit raw access, unsafe/reflection
inspection, process-memory access or unrelated PII. Storage models remain **not
HTTP DTOs**, even with credential fields excluded. Shared package extraction is
not attempted; this is application-local functionality with two concrete uses.

## Verification

[TestLegacyIdentityMapping](../../ray-go/app/identity/store_test.go) generates a
fresh EX-005 canonical bundle and boots the actual Goravel/SQLite providers on a
private copy. The canonical users all have NULL `last_login`, so one derived-copy
field is assigned a fractional non-NULL datetime before the read-only baseline.
The canonical seed and independent baseline copies are never modified.

Tests verify IDs and all user field categories, unchanged password/token bytes,
UTC/fractional/null timestamps, false/true flag combinations, group memberships,
join-row IDs/FKs, group/direct grants and content-type namespaces. Inactive
accounts' tokens remain readable as stored data; superuser/direct-grant reads
receive no implicit permission expansion. Missing rows, cancellation, closed-pool
errors and credential redaction are covered. After metadata parsing and every
read, the database file hash is byte-identical to the pre-boot baseline, covering
schema and stored values together. Fixture cleanup also verifies pristine seeds.

The [credential unit test](../../ray-go/app/models/credential_test.go) checks exact
SQL representations, buffer ownership, invalid input rejection, supported
diagnostic/serialization paths and refusal of implicit credential decoding.

Commands from `ray-go/`, using the pinned Go 1.27.5 SDK and the temporary caches
recorded in prior increments:

```sh
CGO_ENABLED=0 go test -mod=readonly ./... -count=1 -v
CGO_ENABLED=1 go test -race -mod=readonly ./... -count=1 -v
go vet ./...
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -mod=readonly ./...
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -mod=readonly ./...
```

Results: **14 named top-level tests** passed in each full native/race suite,
including `TestLegacyIdentityMapping` and `TestCredentialStorageAndRedaction`;
vet and both CGO-free Linux all-package builds passed. Linux execution is still
unverified. [Machine-readable evidence](ex010-evidence.json) records exact tested
source/unchanged-policy hashes and test-log digests. The original fixture bundle
also passed its pristine check.

No dependency, provisional SQLite configuration, health behavior, Django source,
catalog case, deployment file or memory baseline changed. No new vulnerability
scan or resource measurement is claimed. The 30 MiB aspiration is not an
acceptance threshold. Pool throughput under representative concurrency and
comparable Linux service memory remain outstanding.

G2 remains open for EX-011–014 and the mapped/fresh-schema/deletion acceptance
work. EX-006 and EX-007 remain required before EX-015; authentication semantics
are not proved by these storage tests. D9 stays deferred. Next: EX-011 (medium),
moment and access relationship mappings. Stop at this review checkpoint.
