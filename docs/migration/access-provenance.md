# PROV-001 — Access provenance (unresolved architectural issue)

Status: **open; resolution required before access reconciliation or any production
access-data transformation**. Recorded from EX-011; gate made explicit in EX-012
following user direction. This is not permission to inspect or change production.

## Evidence and consequences

[EX-011 storage evidence](moment-storage.md#prov-001--grant-provenance-is-not-stored)
shows that `moments_momentaccess` mixes explicit grants and materialized
relationship-derived grants without an origin field or explicit-grant ledger.
`granted_by_id` and present visibility are insufficient evidence of historical
intent. Existing relationships can establish some currently derivable access,
but cannot by themselves prove that every other row is stale or illegitimate.
Whether additional existing data permits reliable reconstruction remains unknown.
No production exposure, data sample or reconstruction capability has been verified.

Blindly rebuilding all rows risks losing legitimate custom grants. Blindly
preserving rows risks retaining stale derived access. Raw `StoredMomentAccess`
therefore deliberately carries neither authorization nor provenance semantics.

## Required resolution and ownership

EX-023 (P3) owns the reviewable decision, with C1/C2/A4 implementing the chosen
sharing/reconciliation design and R2/R3 owning rehearsal/cutover evidence. Relate
the resolution to D4 (identity links), D6 (sharing updates), D7 (admin deletion),
and the catalog's separate legacy/target expectations. No design is chosen here.

Before closing the issue, document and verify:

1. How legitimate custom grants survive updates, relationship changes and any
   access-data conversion; what evidence establishes explicit intent.
2. How stale derived access is identified and revoked without deleting legitimate
   grants; how ambiguous existing rows are handled, including human decisions.
3. Which provenance can be reconstructed from existing relationships/data, with
   demonstrable limits and negative cases; do not equate derivability with origin.
4. Whether future records require an added source field, separate grant table or
   another justified design. Compare correctness, mixed sources, revocation,
   migration compatibility, rollback and operational costs before selecting it.
5. An isolated, repeatable validation/rehearsal plan preserving identifiers and
   data integrity, with explicit expected grant/revocation differences and safe
   rollback behavior. Schema or production transformations need their own scoped
   authorization; resolving this document alone does not authorize execution.

Evidence must cover legitimate custom grants, stale relationship grants, mixed
or ambiguous records, omitted sharing data and failed transactions. Record the
approved handling and traceable regression tests before enabling reconciliation.
Do not silently use a visibility/grantor heuristic or rebuild all access rows.

## Gates and current scope

- EX-023 must resolve this issue before reconciliation work, including EX-037–042
  and relationship/admin operations that regenerate derived access, proceeds.
- Any access-data repair/transformation for production is blocked until this
  resolution, isolated rehearsal and specific production authorization exist.
- EX-013/014 may establish compatible schema baselines without transforming
  legacy access data or preselecting a provenance extension.
- EX-016 must implement the approved read contract and account for stale records;
  it cannot treat raw row existence or notification references as permission.
- Storage mapping, notification/device reads and the unchanged resource gates
  remain independently useful. D9 and delivery modernization remain deferred.

Resolution evidence: **none yet**. Reconstruction feasibility and future schema
choice remain unresolved. This issue does not change production-security finding
exposure status or authorize a Django fix.
