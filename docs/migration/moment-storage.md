# EX-011 — Moment and access relationship storage

Completed 2026-12-25; ready for review, uncommitted. EX-010 was committed as
`a980055`. This increment implements raw storage reads only. No HTTP domain
endpoint, authorization decision, access reconciliation or mutation is enabled.

## Explicit mappings and read boundaries

[Models](../../ray-go/app/models/moments.go) preserve scalar foreign keys and
legacy names. [Store](../../ray-go/app/moments/store.go) performs explicit reads.

| Model | Existing table | Relationships / read ordering |
| --- | --- | --- |
| Moment | `moments_moment` | Author ID; direct ID lookup |
| Person | `moments_person` | Creator ID, nullable linked user; direct ID lookup |
| MomentPerson | `moments_momentperson` | Moment/person pair, role; ID order |
| StoredMomentAccess | `moments_momentaccess` | Moment/user, nullable grantor; ID order |
| Friendship | `moments_friendship` | Requester/addressee, raw status; either direction, ID order |
| Comment | `moments_comment` | Moment/author; created time then ID |
| Reaction | `moments_reaction` | Moment/user/type; ID order |
| MomentPhoto | `moments_momentphoto` | Moment, original/thumbnail keys; sort order then ID |

Identifiers and join IDs are explicit int64 values. No ORM associations,
automatic timestamps, soft deletion, hooks, eager loading or migrations are
introduced. Each tested read executes exactly one SQLite statement, verified by
an execution trace rather than an assumption about the query builder. Reads are
not scoped to a requesting user; callers must later use an authorization service.
Unknown visibility/access/status labels remain strings. Missing records, context
cancellation and storage failures return safe errors without SQL or row contents.

[Scalar adapters](../../ray-go/app/models/moment_values.go) keep calendar dates
separate from instants, with no timezone conversion. Coordinates use six-place
decimal strings instead of retaining binary floats in models. SQLite NUMERIC
values may already be integers/floats; original lexical spelling cannot be
recovered. Extra precision or malformed values fail explicitly without silent
rounding; geographic range validation remains outside storage. Nullable times,
coordinates, linked users and grantors remain nullable. Blank legacy text and
media keys remain unchanged. These records are not HTTP DTOs.

Existing constraints are neither recreated nor changed. Django's deletion
collector semantics differ from the SQLite foreign keys' NO ACTION behavior:
Moment.author is PROTECT; Person.linked_user and Access.granted_by use SET_NULL;
other mapped relationships generally use Django CASCADE. No Go deletion behavior
is implemented. Fresh-schema/constraint acceptance remains EX-013/014, and
transactional mutation semantics remain with the owning C1/C2 and related tasks.

## PROV-001 — Grant provenance is not stored

The existing `moments_momentaccess` table holds custom grants and materialized
author/tag/friend access in the same representation. There is no origin column
or separate explicit-grant ledger. `granted_by_id` is populated for both explicit
and derived rows; current visibility cannot establish origin after stale access
or mode changes. Evidence: legacy `moments/models.py` access model and
`moments/access.py` grant synchronization, plus the canonical fixture schema.

Consequently `StoredMomentAccess` deliberately means an untrusted stored row.
Its existence is neither proof of a valid permission nor proof of an explicit
grant. Missing author rows are not synthesized; stale rows are not repaired.
No provenance flag, heuristic classification or schema change is added.

C1/C2/A4 must resolve preservation of explicit intent versus derived state under
D4/D6/D7 before implementing their mutations/reconciliation. EX-016 must account
for these limitations when enforcing the target read contract; it must not simply
interpret every stored row as a valid permission. The eventual provenance design
remains open. This is a local storage finding, not verified production exposure.
D9 and all existing gates remain unchanged.

## Fixture coverage and verification

[TestMomentRelationshipMapping](../../ray-go/app/moments/store_test.go) boots the
real pinned ORM against a private canonical fixture copy. Before the immutable
read baseline, isolated variants reproduce lost custom grants, stale access after
person deletion, identity relinking, failed-validation claims and missing author
access. They also cover a NULL grantor/linked user and unexpected stored labels.
These are storage-state checks, not newly executed legacy HTTP probes or passed
target authorization regressions. The original 89-case catalog, dual legacy/target
expectations and generator remain unchanged.

Tests verify IDs, dates, timestamps, decimal coordinates, blanks, nullable values,
relationship cardinality, friendship direction/status, ordered nested resources
and media keys. A full database byte comparison before ORM boot and after reads
and shutdown confirms schema and data remain unchanged. Seed cleanup verifies
canonical fixture integrity independently.

Executed from `ray-go/` using Go 1.27.5 and the existing temporary module/build
caches, with `GOTOOLCHAIN=local`:

- `CGO_ENABLED=0 go test -mod=readonly ./... -count=1 -v`: 16 named tests passed.
- `CGO_ENABLED=1 go test -race -mod=readonly ./... -count=1 -v`: same 16 passed.
- After the final test-only nullable-person extension, the targeted
  `./app/moments -run '^TestMomentRelationshipMapping$' -count=1 -v` test was
  rerun successfully in both modes (with `-race` for the latter).
- `go vet ./...`: passed.
- `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -mod=readonly ./...` and
  the equivalent arm64 build: passed. Cross-compilation is not Linux execution.
- `.venv/bin/python -B scripts/migration/fixtures.py --check
  /tmp/ray-migration/ex005-review-20261224` from the repository root: passed.

[Machine evidence](ex011-evidence.json) records source and local log hashes.
No new vulnerability scan or memory measurement occurred. SQLite pool 1/1,
1000ms busy timeout and inherited journal settings remain provisional. EX-006/007
remain gates before EX-015; G2/EX-014, Linux runtime and comparable resource
verification remain outstanding. Django and production were not modified/accessed.

Safe stop: tested raw mappings, no domain API exposed. Suggested commit:
`feat(ray): map moment and access relationship storage`. Next, only upon approval:
EX-012 notification/device mappings (small).
