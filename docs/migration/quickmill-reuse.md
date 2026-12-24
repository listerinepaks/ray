# EX-001: verified Quickmill conventions for Ray

Status: inventory complete; ready for review. No Ray runtime code was added.
Parent: P3. Inspected: 2026-12-23. Only EX-001 was authorized.

## Source and verification boundary

Quickmill is [listerinepaks/espressiot-control][repo]; its root README identifies
the Quickmill Macchina Controller project. The Goravel application is
`server-go/`. Source references below are pinned to commit
`4504e295538bac5d4d270add80e16d6c9a47d621` (2026-12-23 UTC), rather than a moving
branch. The repository tree was returned without truncation and contains
`server-go/go.sum`. No `AGENTS.md` was present in that snapshot.

The local `/Users/jwright/Documents/GitHub/espressiot-control` checkout contained
only an initial README at `280a2ff`, so it was not used as the migration reference
and was not updated. The connected GitHub source supplied the inventory.

This increment verified implementation and test source. It did not clone/build
Quickmill, run its tests, connect to either application's database, contact
production, or reproduce its measurements. Test presence and historical pass
reports below are not fresh test results. The user reports Quickmill substantially
complete and apparently stable; runtime stability was not independently certified.

## Versions and application structure

| Item | Verified source fact | Ray implication |
| --- | --- | --- |
| Module | `quickmill/server-go` | Use a Ray-specific module inside `ray-go/`; do not import the application wholesale |
| Language directive | `go 1.26.0` | Check available toolchain and dependency requirements at EX-004/EX-008 |
| Framework / Gin | Both `v1.18.1` | Concrete reference versions, not a claim they are latest or approved for Ray |
| Database provider | `github.com/goravel/postgres v1.18.0` | Replace with an explicitly selected SQLite provider; no PostgreSQL requirement |
| ORM / tests | `gorm.io/gorm v1.31.2`, `testify v1.11.1` | Prefer the proven test/mapping patterns; pin Ray's actual graph and checksums |
| Layout | `main.go`, `bootstrap/`, `config/`, `routes/`, `app/`, `tests/` | Familiar foundation without a cross-application framework project |

Evidence: [module manifest][mod], [bootstrap builder][boot],
[provider registration][providers], [entrypoint][main]. Quickmill calls itself
Goravel Lite in its [README][readme]. Its package inventory includes dependencies
required by selected providers; a small feature set does not imply a tiny linked
binary. The version/pin choice for Ray is finalized at EX-004 after reviewing the
selected framework/SQLite compatibility and dependency security status. In
particular, Quickmill's README documents an unresolved OpenTelemetry log-SDK
advisory/upgrade constraint; do not treat its dependency graph as a security
approval or copy it without review.

## Reuse inventory

“Reuse” here means adopt a verified pattern or adapt a focused implementation
with Ray-specific tests. No code or new shared library was copied in EX-001.

| Area | Verified pattern | Reuse disposition |
| --- | --- | --- |
| Boot and providers | Explicit `Providers()` list and builder wiring; provider tests reject unused gRPC/queue/mail/Redis/WebSocket registrations | Adopt explicit registration and tests; select only proof dependencies and their required bindings |
| Service boundaries | Auth has narrow Store/Exchange/Session interfaces, Goravel adapters, and memory-backed unit-test stores | Adopt small testable boundaries where behavior warrants them; strip espresso-specific operations rather than generalizing them |
| Legacy schema | Explicit `TableName()` and column tags; no embedded soft-delete model; no automatic schema migration in application startup | Adopt mapping discipline and schema-preservation checks; Ray still needs its planned SQLite baseline/fresh-install path |
| Native tokens | Lookup of existing DRF `authtoken_token` rows and active `auth_user`; token parsing separated from password/session behavior | Adapt this slice first in EX-010/EX-015; verify Ray's own statuses and authentication precedence |
| Browser sessions | New file-backed Goravel sessions use `sessionid`; Django session rows are deliberately unmapped | Supports the settled fresh-sign-in direction; session backend selection can remain independent of the read-only token proof |
| Health | Database ping bounded to two seconds; health returns status/build identity; middleware avoids creating sessions for probes | Adopt bounded, stateless health checks and behavior tests, adapted to SQLite |
| Database isolation | Startup target guard rejects unintended database/host combinations before boot | Adopt fail-closed isolation intent; redesign for SQLite paths, symlinks/URIs, mode, and scratch fixtures |
| Connections | One idle/two open PostgreSQL connections, explicit idle/lifetime bounds | Reuse the practice of bounded pools and evidence; do not copy counts or lifetimes as SQLite correctness guarantees |
| Tests | Unit fakes, file-session expiry, provider/runtime guards, tagged integration tests, isolated schema snapshots, optional Django comparison | Reuse layered verification and negative cases; require SQLite integration tests, not just in-memory fakes |
| Build | Linux builds use `-trimpath`, version/commit ldflags, checksums, and architecture-specific artifacts | Adopt reproducible identity and artifact verification; decide cgo from Ray's SQLite/image dependencies |
| Operations | systemd unit, writable-state separation, restricted permissions, memory accounting, graceful-stop configuration | Adapt later to Ray's existing unit/nginx path; no deployment changes in this increment |
| Resource evidence | Foundation/HTTP/database/full-app footprints and Linux PSS/RSS/anonymous/file measurements | Reuse diagnostic attribution; retain Ray's complete-service accounting as the comparison metric |

Implementation evidence: [providers][providers], [provider tests][provider-tests],
[auth interfaces][auth-store], [auth adapters][auth-handlers],
[auth services][auth-service], [legacy models][models], [token store][auth-gorm],
[session config][session], [health report][health], [stateless middleware][stateless],
[target guard][guard], [database config][database], [build script][build],
[systemd unit][unit], [measurement script][measure].

## Compatibility limits and required adaptations

1. **SQLite remains an unproven integration in this reference.** Quickmill's
   provider, DSN, integration harness, advisory locks, and deployment dependency
   are PostgreSQL-specific. Do not copy its server dependency, SQL, locks, or
   `CGO_ENABLED=0` build setting as Ray requirements. EX-009–EX-014 must verify
   SQLite foreign keys on every connection, pool/transaction/busy behavior,
   journal choice, schema baselines, and protected fixture paths.
2. **Reuse authentication mechanics, not Quickmill's HTTP contract.** Its routes
   start `/api/v1/auth/`; Ray uses `/api/auth/`. Quickmill's CSRF response includes
   `csrfToken`, while Ray currently returns `{"detail":"ok"}` and sets the cookie.
   Quickmill credential failure uses 401 with its own error text; Ray's explicit
   login/token credential-failure responses use 400. Quickmill's current-user
   service tries token auth first; Ray configures session before token. Ray has a
   separate `/api/auth/token/revoke/` path, profile registration, and client group
   fields. EX-002 must capture Ray behavior before these adapters are ported.
   Sources: [Quickmill handlers][auth-handlers], [current-user service][auth-service],
   [Ray auth views](../../config/auth_views.py),
   [Ray routing](../../config/urls.py), [Ray settings](../../config/settings.py).
3. **No session work is needed for the initial native-token proof.** Quickmill
   installs session middleware globally, excluding health. Ray's read-only proof
   should register only its required bindings. Browser compatibility remains I2,
   and the eventual admin architecture must not become a proof dependency.
4. **No shared admin framework has been established.** Quickmill's Vue/native
   clients and auth code provide no inspected generic admin toolkit. Ray's
   required administrative replacement and basic attribution remain in scope;
   frontend and shared framework selection are deferred to a separate evaluation
   (D9), before A1/EX-029. No reusable package is justified solely by resemblance.
5. **Tests must verify behavior, not only configuration strings.** Quickmill
   includes real HTTP integration cases but gates them behind an integration
   build tag and environment flag. A default `go test ./...` does not establish
   those cases passed. Preserve that distinction in progress evidence; required
   Ray fixture tests should not silently skip. Review the selected framework's
   response-abort and session behavior with real requests.

Evidence: [HTTP integration tests][integration], [unit auth tests][auth-tests],
[file-session test][session-tests], [provider tests][provider-tests],
[panic behavior tests][panic-tests], [runtime audit commands][audit].

## Memory findings: useful evidence, not a Ray forecast

Quickmill's [recorded memory results][readme-memory] distinguish non-production
ARM64 Podman runs from the later Takin AMD64 sample:

| Historical Quickmill sample | Metric and result | Limitation |
| --- | --- | --- |
| Early full skeleton, database up | 33.9 MiB PSS | Short ARM64 Podman run; not Takin, not Ray |
| Later Takin, about 19 hours idle | 60,976 KiB PSS (about 59.5 MiB), including 15,192 KiB anonymous and 45,784 KiB file-backed | Different application and process-level PSS accounting |

These results make binary/provider footprint and measurement environment worth
tracking. They neither prove nor rule out Ray's provisional 30 MiB idle target.
Ray's user-supplied 74.35 MiB `MemoryCurrent` is systemd service accounting, not
PSS: subtracting Quickmill PSS from it would not measure a valid saving.

Quickmill's measurement script samples the launched process after settling; it
does not supply Ray's required complete-service time series, sustained/upload
peak tests, or accounting for every child/service. Adapt its `/proc` diagnostics
as optional evidence under E1's controlled protocol. Keep EX-007 and EX-020 on
the same comparable Linux environment, use normal builds, and record workload,
cache state, warm-up, uptime, and peak window. Avoid tuning GC or registering
extra providers before evidence supports doing so.

## Stable source versus deployment claims

The [Phase 7 runbook][phase7] records a 2026-12-13 production cutover to Go with
Django stopped and retained for rollback, while the general server README still
describes Django as production and cutover as future work. This is a documentation
consistency limit, not proof the implementation is unstable. Treat the pinned
source/tests as reusable evidence and the runbook as a historical deployment
report; do not infer current host state or repeat its production procedures.

The [Phase 6 report][phase6] records integration race checks but also identifies
skipped sustained staging load and known best-effort notification limits. None
were rerun here. There is no reliable migration-velocity estimate in this source
inventory; do not derive one from the number of commits or completed phases.

## D1 outcome and review checkpoint

D1's reusable-reference selection is recorded: use this pinned Quickmill Goravel
Lite/Gin implementation for explicit boot wiring, legacy mapping/token lookup,
stateless health, isolation guards, and layered tests. Adapt rather than import
its application or introduce a shared service/framework. Its PostgreSQL driver,
scheduler, machine telemetry, APNs integration, and Vue UI are not Ray proof
dependencies. Final Ray dependency pins/SQLite provider remain EX-004/EX-008
work; their compatibility/security must be verified before use.

The user's latest direction leaves admin frontend/shared-framework selection
open (D9). That does not block EX-002 or the native-token/read-only memory proof.
No prerequisite is waived for the proof and no additional persistent service is
proposed. P3 remains open for the rest of its decisions.

EX-001 verification completed: immutable source references checked against the
retrieved tree and file contents; local Ray contract differences cross-checked
with `rg`; Markdown links/whitespace checked at handoff. No Go/Django runtime
tests or memory measurements were run in this source-inventory increment.

Stop here for review. Next: EX-002 (medium), Ray's public API contract inventory.
Suggested commit message: `docs(ray): inventory Quickmill conventions for Goravel proof`.

[repo]: https://github.com/listerinepaks/espressiot-control/tree/4504e295538bac5d4d270add80e16d6c9a47d621
[mod]: https://github.com/listerinepaks/espressiot-control/blob/4504e295538bac5d4d270add80e16d6c9a47d621/server-go/go.mod#L1
[readme]: https://github.com/listerinepaks/espressiot-control/blob/4504e295538bac5d4d270add80e16d6c9a47d621/server-go/README.md#L13
[boot]: https://github.com/listerinepaks/espressiot-control/blob/4504e295538bac5d4d270add80e16d6c9a47d621/server-go/bootstrap/app.go#L21
[providers]: https://github.com/listerinepaks/espressiot-control/blob/4504e295538bac5d4d270add80e16d6c9a47d621/server-go/bootstrap/providers.go#L22
[provider-tests]: https://github.com/listerinepaks/espressiot-control/blob/4504e295538bac5d4d270add80e16d6c9a47d621/server-go/bootstrap/providers_test.go#L11
[main]: https://github.com/listerinepaks/espressiot-control/blob/4504e295538bac5d4d270add80e16d6c9a47d621/server-go/main.go#L19
[models]: https://github.com/listerinepaks/espressiot-control/blob/4504e295538bac5d4d270add80e16d6c9a47d621/server-go/app/schema/models.go#L5
[auth-store]: https://github.com/listerinepaks/espressiot-control/blob/4504e295538bac5d4d270add80e16d6c9a47d621/server-go/app/auth/store.go#L26
[auth-handlers]: https://github.com/listerinepaks/espressiot-control/blob/4504e295538bac5d4d270add80e16d6c9a47d621/server-go/app/auth/handlers.go#L26
[auth-service]: https://github.com/listerinepaks/espressiot-control/blob/4504e295538bac5d4d270add80e16d6c9a47d621/server-go/app/auth/service.go#L157
[auth-gorm]: https://github.com/listerinepaks/espressiot-control/blob/4504e295538bac5d4d270add80e16d6c9a47d621/server-go/app/auth/gorm_store.go#L20
[session]: https://github.com/listerinepaks/espressiot-control/blob/4504e295538bac5d4d270add80e16d6c9a47d621/server-go/config/session.go#L20
[health]: https://github.com/listerinepaks/espressiot-control/blob/4504e295538bac5d4d270add80e16d6c9a47d621/server-go/app/health/status.go#L30
[stateless]: https://github.com/listerinepaks/espressiot-control/blob/4504e295538bac5d4d270add80e16d6c9a47d621/server-go/app/http/middleware/stateless_health.go#L11
[guard]: https://github.com/listerinepaks/espressiot-control/blob/4504e295538bac5d4d270add80e16d6c9a47d621/server-go/app/runtime/guard.go#L56
[database]: https://github.com/listerinepaks/espressiot-control/blob/4504e295538bac5d4d270add80e16d6c9a47d621/server-go/config/database.go#L12
[integration]: https://github.com/listerinepaks/espressiot-control/blob/4504e295538bac5d4d270add80e16d6c9a47d621/server-go/tests/integration/auth_http_test.go#L1
[auth-tests]: https://github.com/listerinepaks/espressiot-control/blob/4504e295538bac5d4d270add80e16d6c9a47d621/server-go/app/auth/service_test.go#L12
[session-tests]: https://github.com/listerinepaks/espressiot-control/blob/4504e295538bac5d4d270add80e16d6c9a47d621/server-go/app/auth/session_file_test.go#L12
[panic-tests]: https://github.com/listerinepaks/espressiot-control/blob/4504e295538bac5d4d270add80e16d6c9a47d621/server-go/app/http/middleware/recover_panic_test.go#L22
[audit]: https://github.com/listerinepaks/espressiot-control/blob/4504e295538bac5d4d270add80e16d6c9a47d621/server-go/scripts/audit-runtime.sh#L8
[build]: https://github.com/listerinepaks/espressiot-control/blob/4504e295538bac5d4d270add80e16d6c9a47d621/server-go/scripts/build-linux.sh#L11
[measure]: https://github.com/listerinepaks/espressiot-control/blob/4504e295538bac5d4d270add80e16d6c9a47d621/server-go/scripts/measure-linux-pss.sh#L27
[unit]: https://github.com/listerinepaks/espressiot-control/blob/4504e295538bac5d4d270add80e16d6c9a47d621/server-go/deploy/quickmill-go.service#L1
[readme-memory]: https://github.com/listerinepaks/espressiot-control/blob/4504e295538bac5d4d270add80e16d6c9a47d621/server-go/README.md#L151
[phase6]: https://github.com/listerinepaks/espressiot-control/blob/4504e295538bac5d4d270add80e16d6c9a47d621/server-go/deploy/PHASE6.md#L73
[phase7]: https://github.com/listerinepaks/espressiot-control/blob/4504e295538bac5d4d270add80e16d6c9a47d621/server-go/deploy/PHASE7.md#L51
