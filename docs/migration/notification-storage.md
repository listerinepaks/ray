# EX-012 — Notification/device storage

Completed 2026-12-25; ready for review, uncommitted. Approved EX-011 was committed
as `6c20995` (`feat(ray): map moment and access relationship storage`). No later
increment is authorized. Django and production were not modified/accessed.

## Storage implementation

[Explicit models](../../ray-go/app/models/notifications.go) map the canonical
Django SQLite schema; [store](../../ray-go/app/notifications/store.go) supplies
two raw, recipient/user-scoped reads. No associations, implicit eager loading,
automatic timestamps, migrations or write operations are introduced.

| Record | Table | Preserved representation |
| --- | --- | --- |
| StoredNotification | `moments_notification` | ID, recipient `user_id`, actor, nullable moment/comment/friendship IDs, raw type, dedupe key, nullable read timestamp, created timestamp |
| PushDevice | `moments_pushdevice` | ID, owner `user_id`, opaque Expo token, raw platform, enabled boolean, last-seen and created timestamps |

Dedupe state is a column of the notification table, not a separate table. Empty
keys, unknown type/platform labels, read/unread state, nullable references and
fractional timestamps are retained. Device token bytes are not validated,
normalized, rotated or reassigned. Model IDs are explicit int64; foreign keys
are scalar, with no policy attached.

`NotificationsForUser` orders by created_at DESC then id DESC. It returns all
stored rows for that recipient without the API's cap, redaction or unread filter.
`DevicesForUser` orders by last_seen_at DESC then id DESC and includes disabled
registrations. Both tested reads issue exactly one traced SQLite statement.
Neither updates read marks, last-seen timestamps or ownership. Empty lists are
non-nil; cancellation is preserved and storage errors are reduced to a safe code.

[Credential](../../ray-go/app/models/credential.go) is reused for push tokens.
Tests verify exact original bytes via deliberate Reveal/SQL-value handoffs while
ordinary nested model formatting, JSON/XML, standard logging, slog and framework
logs do not expose the sentinel tokens. The wrapper is accidental-disclosure
protection, not encryption; do not log Reveal() or SQL driver values. Models are
not response DTOs. Future endpoints, errors and admin interfaces need their own
credential-projection checks.

Existing database constraints remain untouched: notification recipient differs
from actor, nonempty dedupe keys are unique per recipient/type, push tokens are
unique, and foreign keys remain enforced. No Go delete behavior is implemented;
Django deletion semantics and fresh-schema acceptance remain EX-013/014 and the
owning domain increments.

## Inaccessible references and architectural gate

Canonical notification 801 references private moment 301 for recipient 107, who
cannot access it. Storage preserves the raw reference without granting access or
applying visibility/redaction policy. This test characterizes a stored defect
state; it does not claim the future notification-visibility target regression
passes. Visibility remains N1/D5; delivery and device lifecycle remain separate.
No outbound provider, sender, scheduler, queue or background service is enabled.
Delivery modernization remains deferred under D8 and existing compatibility
requirements remain intact.

[PROV-001](access-provenance.md) is now an explicit unresolved architectural issue
and gate. EX-023 must resolve custom-grant preservation, stale derived access,
reconstruction limits and future provenance representation before reconciliation
or production access-data transformation. No provenance inference, repair,
automatic rebuild or schema change was attempted. D9 remains deferred.

## Verification

[TestNotificationDeviceMapping](../../ray-go/app/notifications/store_test.go)
uses a fresh private canonical fixture copy. Before taking the read-only baseline,
local variants add friendship/all-null references, duplicate empty dedupe keys,
unknown labels, fractional timestamps, disabled Android and another owner's
registration. The existing iOS token and inaccessible notification stay intact.
No fixture generator, original 89-case catalog or target expectations changed.

Coverage includes 105 ordered notifications, timestamp ties and 70 unread rows;
recipient isolation; all nullable relationships; comment/friendship references;
disabled devices; both token spellings; timestamp ties and credential diagnostics.
A full file hash before ORM boot and after reads/shutdown proves byte-identical
schema/data, including unchanged read marks and device state. Canonical seed
cleanup and the original EX-005 bundle check pass.

From `ray-go/`, Go 1.27.5 with GOTOOLCHAIN=local and the existing temporary
GOCACHE/GOMODCACHE/GOPATH:

- Targeted `CGO_ENABLED=0 go test -mod=readonly ./app/notifications ./app/models
  -count=1 -v`: passed. The first iteration rejected descending-column syntax;
  the store was corrected to the pinned provider's OrderByDesc API before passing.
- `CGO_ENABLED=0 go test -mod=readonly ./... -count=1 -v`: 17 named tests passed.
- `CGO_ENABLED=1 go test -race -mod=readonly ./... -count=1 -v`: same 17 passed.
- Initial full-suite sandbox runs could not bind existing temporary loopback
  listeners; both suites were rerun successfully with the required permission.
- `go vet ./...`: passed.
- `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -mod=readonly ./...` and
  arm64 equivalent: passed; cross-compilation is not Linux execution.
- From repository root, `.venv/bin/python -B scripts/migration/fixtures.py --check
  /tmp/ray-migration/ex005-review-20261224`: passed.

[Machine evidence](ex012-evidence.json) records commands, results, log/source
hashes and unchanged baseline hashes. No new vulnerability scan or memory
measurement. Pool 1/1, busy timeout 1000ms, inherited journal settings and
EX-006/007 gates before EX-015 remain unchanged; G2/EX-014, Linux runtime and
comparable resource verification remain open. No additional persistent service.

Safe stop: raw storage only, no domain HTTP/push enabled. Suggested commit:
`feat(ray): map notification and device storage with token redaction`.
Next after approval: EX-013 existing/empty SQLite baselines (medium), without
access-data transformation or preselecting a provenance extension.
