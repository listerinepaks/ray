# EX-005 synthetic compatibility fixtures

Status: ready for review, 2026-12-24. Parent P2. No Goravel scaffolding or
production operation is included. The existing [89-case catalog](api-contracts.json)
defines scope; fixture preparation does not resolve pending product/security
policies or certify all 89 behaviors. D9 remains deferred.

## Generate, verify and reset

From the repository root with the existing Python dependencies installed:

```sh
.venv/bin/python -B scripts/migration/fixtures.py --output /tmp/ray-migration/fixtures
.venv/bin/python -B scripts/migration/fixtures.py --check /tmp/ray-migration/fixtures
.venv/bin/python -B -m unittest discover -s scripts/migration/tests -p test_fixtures.py -v
```

Generation refuses an existing output. Repeating generation into a different new
directory produces the same manifest, database bytes and media on the verified
dependency/toolchain versions. Stable identifiers and logical table/schema
digests are the portable comparison surface; byte identity is not promised across
different SQLite, Django or Pillow versions. Generation records their versions
and source hashes, not a wall-clock timestamp or absolute artifact paths.

```sh
# Offline operations: stop both test servers/writers first.
.venv/bin/python -B scripts/migration/fixtures.py --reset /tmp/ray-migration/fixtures --copy django
.venv/bin/python -B scripts/migration/fixtures.py --reset /tmp/ray-migration/fixtures --copy goravel
.venv/bin/python -B scripts/migration/fixtures.py --reset /tmp/ray-migration/fixtures
.venv/bin/python -B scripts/migration/fixtures.py --check /tmp/ray-migration/fixtures
# After intentional client mutations, check the seed/metadata without demanding pristine copies:
.venv/bin/python -B scripts/migration/fixtures.py --check /tmp/ray-migration/fixtures --seed-only
```

Reset restores database **and media** from the seed, with independent files for
each client. It validates the seed before replacing anything, rejects SQLite
sidecars and unexpected copy contents, and prepares a replacement before moving
the old copy. Stop writers even if no journal exists; journal absence does not
prove a service is stopped. A multi-copy reset is not one cross-directory atomic
operation: after interruption, rerun offline reset and pristine verification.

Allowed roots are children of `/tmp/ray-migration/`, the operating system temp
directory's `ray-migration/`, and ignored `.migration-artifacts/` in this checkout.
The roots themselves, arbitrary directories and production paths are refused.
Reset requires the bundle marker and rejects symlinks, hard links, changed
seed/source/metadata and unsafe manifest paths. These are accident-prevention
guards for local test artifacts, not protection against a hostile local process
that can race filesystem operations or rewrite the entire manifest.

No environment-selected Django settings, `.env`, production DB, Sentry, S3 or
push configuration is loaded. A minimal local `settings.configure` setup uses
the existing Django apps and SQLite migrations; socket connections are blocked
during building. No server/listener is started. Do not deploy these artifacts:
all passwords, session secrets, emails, native keys and Expo-shaped tokens are
public synthetic test values. Logs/output report counts and safe paths, not
credentials. Fresh browser sessions are established by later harnesses; no
Django session translation is specified.

## Bundle contract

| Artifact | Use |
| --- | --- |
| `bundle.json` | Marker, generator/catalog/migration source fingerprints, dependency versions, immutable file hashes, schema/table digests |
| `seed/db.sqlite3`, `seed/media/` | Immutable baseline; never point a running server at these |
| `django/db.sqlite3`, `django/media/` | Writable Django copy |
| `goravel/db.sqlite3`, `goravel/media/` | Writable Go copy, independent of Django and seed |
| `identities.json` | Named stable IDs and synthetic authentication inputs |
| `cases.json` | Exactly 89 catalog IDs with resolved fixture bindings, setup/variants and distinct legacy/target expectations |
| `access-matrix.json` | 240 moment/principal detail-access rows, with legacy/target differences explicit |

The schema is created by the repository's existing Django migrations, including
auth, content types, sessions, token proxy metadata, history, indexes and
constraints. There are no fixture-only schema tables or schema rewrites. Fixed
UTC clock `2026-12-23T12:00:00Z`, deterministic salts, explicit IDs and explicit
token keys remove runtime randomness. Bulk moment creation deliberately bypasses
solar recomputation and notification effects, preserving specified nullable and
calculated fields. Ordinary application mutation paths are unchanged.

Fixture writes are the documented service-bypass exception. Grants come from an
independent explicit specification rather than calling the access reconciliation
function under test. SQL values retain Django representations: booleans as
SQLite values, nullable fields, naive UTC database datetime text, numeric decimal
affinity, legacy media keys, PBKDF2 password strings and DRF token rows. Serializer
tests must still expect decimal strings on the wire. Legacy Django deletion uses
its collector: do not infer equivalent raw-SQL cascades from FK integrity alone.

## Named data and relationships

| Records | Purpose |
| --- | --- |
| Users 101–119 | Author, view/comment/edit recipients, outsider, inactive account, accepted/pending friends, two claimants, restricted staff, token operator, superuser, demoted/inactive staff, two missing-profile targets, account without a token |
| Groups 51/52 | Separate user-view/user-change grants and membership; token operator has direct token-proxy permissions; ordinary author has groups without staff admission |
| People 201–207 | Linked profiles, unlinked claim targets, deletion target, nullable photo/note fields |
| Moments 301–312 | All four sharing modes, looking-ahead conversion, historical friend's content, missing author ACL row, claim/delete access scenarios and exact feed-order ties |
| Friendships 401–403 | Accepted unordered pair, outgoing pending request, opposite request for reciprocal acceptance |
| Comments 501–503, reactions 601/602, photos 701–703 | Nested parent mismatch, duplicate reaction, photo sorting and relational deletion coverage |
| Notifications 801/802 and 900–1004 | Inaccessible historical reference, nested cascade, 105-row cap with 70 unread and timestamp ties |
| Device 1201, historical log 1301 | Ownership reassignment, credential redaction/revocation and history exposure using synthetic values only |

The normal tagged/friends/custom grants and author edit grants are precomputed.
Friend removal must revoke both directions while preserving unrelated custom
access; person deletion must preserve the editor's unrelated explicit custom
grant. `missing_author_acl` intentionally lacks its author grant but has valid
foreign keys. Notification 801 deliberately references private content for an
unauthorized friend; history 1301 deliberately contains a synthetic credential.
These are labeled legacy defect fixtures, not endorsed baseline invariants.

Media is generated locally: tiny marked JPEGs, EXIF orientation 6 plus an
orientation-correct thumbnail, a private moment original, profile image, RGBA PNG,
invalid JPEG bytes and a huge-dimension PNG header that triggers Pillow's
decompression guard without allocating a huge bitmap. No external image or real
photo is used. The oversized header is not a server memory benchmark and does
not decide product byte/pixel limits.

## Catalog bindings and differential use

[case-fixtures.json](../../scripts/migration/case-fixtures.json) explicitly lists
all 89 IDs. Adding/removing a catalog case fails generation until its mapping is
reviewed. Placeholders resolve through `identities.json`; historical numeric IDs
in EX-002 observations must not be replayed as current fixture IDs. Each case or
variant starts from a reset copy, preventing token revocation, permission changes,
deletions and claims from contaminating later cases.

All eight `DEFECT-*` cases and the admin findings retain catalog legacy/target
oracles and named target regression ownership. Unresolved target status/policy
values remain explicit, not passing wildcards. Workflow-only admin cases describe
actors, resources and invariants without inventing a D9 URL/frontend contract.
The catalog itself and original probe/observation artifacts are unchanged.

`cases.json` is a **fixture manifest, not a general executable scenario language**.
Direct requests, variant bodies, clock/origin/configuration settings and named
workflow setup inform the later differential harness and target tests. Cases
needing fresh browser CSRF/session flows, group-grant changes, notification
service invocation or a real client/storage harness require that harness; no
generated case is marked as an executed compatibility pass. Clock variants cover
the catalog's Chicago midnight/DST cases by clock injection, never changing a
machine clock. Configured origin/registration variants use isolated settings.

For EX-019 and later, start each backend against **its own** DB and media root,
with outbound push mocked/disabled and the same injected clock. Preserve the
seed; never share a writable DB or media directory. Compare intended response and
persisted state after each operation. The independent copies make it possible
for Django to demonstrate a defect while Go satisfies the corrected target.

## Verification and limits

Nine unittest methods verify generation/repeatability, ignored ambient production
configuration, copy independence, targeted/full reset, path/link/journal/source
guards, catalog mapping, SQLite schema constraints and raw legacy values, media
orientation/decompression guard, and current-Django fixture preconditions.

The isolated Django checker exercises the 240-entry legacy detail-access matrix,
exact feed ties, decimal wire values/counts, notification cap, all eight confirmed
API defects and four observed administrative findings. Changes run in rolled-back
transactions, and the bundle is rechecked afterward. The account deliberately
without a token uses documented Basic authentication for the generic detail
matrix; token lifecycle cases separately require token-only denial. Target
permissions are expected data, not an implemented Go pass.

SQLite integrity/foreign-key checks pass; constraint tests attempt real invalid
FK, duplicate tag, self-friend and reversed unordered-friend inserts and reach
commit because Django's FKs are initially deferred. The local environment is
Django 5.2.13, DRF 3.17.1, Pillow 12.2.0, SQLite 3.54.1. This does not certify
Takin's versions or the selected Go driver's embedded SQLite 3.53.4.

Not run: all 89 runtime behaviors, Go target regressions, a differential server
runner, real browser/mobile UI, external push/S3/nginx, concurrent server writes,
Linux/Takin deployment, or memory workloads. Those remain with their owning
increments; no production finding is closed by these fixture checks. No
performance claim follows from this small correctness dataset. EX-006 defines
the representative resource protocol; larger measured datasets must retain its
controlled workload specification rather than silently changing this fixture.
