# Production security exposure review register

Opened 2026-12-23, EX-004. **Production exposure is unassessed for every entry.**
No production inspection, remediation, data repair, log cleanup or credential
rotation has been authorized or performed. Local reproductions use synthetic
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
| PSR-002 / High | `DEFECT-CLAIM-IDENTITY`: an authenticated unlinked account can claim an unlinked person ID and gain historical access; locally reproduced | Assess reachable claim route, identity ownership controls and affected links; decide intended approval/verification policy | D4 policy decision and target regression; C2 |
| PSR-003 / High | `DEFECT-CLAIM-ATOMICITY`: failed validation returns 400 after persisting a claim; locally reproduced | Assess failed claim attempts and unintended links/grants; corrective writes require a reviewed repair plan | Atomic service operation; C2 |
| PSR-004 / High | `DEFECT-NOTIFICATION-VISIBILITY`: recipient gets a reference to an inaccessible private moment; synthetic push mocked | Determine actual notification payload content, persisted rows, delivery configuration and recipients; no real delivery was demonstrated locally | Check recipient visibility; D5/N1 |
| PSR-005 / High | `ADMIN-VIEW-ONLY-PROFILE-ACTION`: staff with only `auth.view_user` can POST the profile-creation action; locally reproduced | Determine whether such staff exist and can reach admin, and whether the action was used | Explicit action-level permission and shared domain services; A1/A2 |
| PSR-006 / High | `ADMIN-TOKEN-LIST-CREDENTIAL`: full token keys visible in the admin list; locally reproduced | Identify who could view lists/details, screenshots or exports. Assess credential access beyond intended operators | Redact credentials, use safe references and explicit token permissions; A2 |
| PSR-007 / High | `ADMIN-TOKEN-REVOCATION`: deleting a token succeeds but retains its raw key in LogEntry.object_repr; locally reproduced | Assess historical log readers, exports/backups and whether exposed keys are still usable elsewhere. Plan scoped rotation/revocation if warranted; do not erase evidence or rotate without authority | Safe deletion attribution and redacted historical projection; A2/A3 |
| PSR-008 / High | `DEFECT-CUSTOM-PATCH`: editing tags while omitting custom access drops explicit grants; locally reproduced | Assess unintended sharing changes and user impact; no production state examined | Separate omitted/replacement semantics; D6/C1 |
| PSR-009 / Medium | `ADMIN-PROFILE-ACTION-ATTRIBUTION`: successful profile creation emits no admin LogEntry; locally reproduced | Establish alternative evidence for historical action attribution and review who could execute it | Atomic administrative attribution; A3 |
| PSR-010 / High, conditional | Inherited UserAdmin exposes privileged flags/groups/direct permissions without Ray-specific field policy; source inspected, no production privilege escalation attempted | Review actual staff permissions, editable fields and group composition; distinguish intended privileged administrators from restricted operators | D2/D7 explicit privilege boundaries, last-privileged-account protection; A1/A2 |
| PSR-011 / High, conditional | Repository nginx configuration has a public `/media/` alias; source inspection only | Determine deployed nginx/storage configuration and intended photo privacy. Public-file exposure has not been verified | Preserve media compatibility while enforcing agreed access; deployment/media workstreams |
| PSR-012 / Medium | `DEFECT-LOGIN-NONOBJECT`, `DEFECT-DUPLICATE-TAGS`: malformed requests can return 500; local probes | Assess error payloads/availability impact under deployed settings; local results do not establish secret disclosure | Explicit validation and target tests; I1/C1 |
| PSR-013 / Medium, conditional | `DEFECT-AUTHOR-ACCESS-ROW`: synthetic missing ACL row can deny author access; deliberately inconsistent local state | Determine whether inconsistent production rows exist before considering repair | Explicit integrity expectations and regression; C1/G2 |

## Review and closure record

All entries are **open: local evidence recorded, production exposure unknown**.
For each authorized investigation append date, named owner, environment/scope,
evidence location with restricted access where appropriate, affected population,
assessment and next action. Do not copy credentials or personal data here.

Close only with recorded production assessment and remediation verification,
explicit documented acceptance by the responsible owner, or evidence the finding
does not apply. Record rotation/repair decisions separately from code changes.
Keep original evidence restricted and redact user-facing history/exports; log
deletion is not a substitute for exposure assessment.
