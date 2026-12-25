# Django notification privacy containment — review draft

Branch `security/django-notification-privacy`, based on production source revision
`39086a6f8eacb5bbf6d65bdc040016368377b56f`. No deployment is authorized. The
separate production-security register in the main worktree records aggregate
production findings; this branch contains no production data.

Moment feed/detail access requires a `MomentAccess` row. The shared
`moments_visible_to` queryset preserves that existing behavior, including its
distinction from the author exception in `get_moment_access_level`. Notifications
with no moment remain eligible. Moment-related notifications are filtered using
the shared queryset before the 100-item cap, and the same filter controls unread
counts and read-all. Hidden notifications remain in storage and become visible
again if access is restored. Creation and the final push step each check the
same retrieval policy. This change neither modifies access rows nor deletes
historical notifications.

Verification on isolated in-memory SQLite: all 13 Django `moments` tests passed,
including five notification privacy tests, with push transport mocked throughout.
The tests cover filtered pagination, permission revocation and restoration,
unread/read-all, author without ACL, friend posts, mentions, and push denial.
The existing mobile feed test file passed six tests using dependencies in the
main checkout (`NODE_PATH=/Users/jwright/Code/ray/ray-mobile/node_modules node
--test ray-mobile/tests/moment-feed.test.cjs`). The first invocation without
`NODE_PATH` failed because this worktree has no installed TypeScript. Client
source inspection shows the response keys and item shape are unchanged; the
mobile notification screen and native push were not exercised on a device.
`git diff --check` passed.

Risks: hidden notifications no longer contribute to unread count and are not
marked read; they may reappear if access returns. Filtering may suppress author
notifications where an author access row is missing, matching current moment
retrieval. Existing stale access rows remain effective. A revocation can race
the final check and external push delivery; already delivered push cannot be
recalled. Filtering can introduce extra database work; production performance
and deployed dependency compatibility remain unverified. No claim is made
about historical eligibility or delivery. No production assessment or patch
review is complete merely because these tests passed.

Proposed separately authorized deployment: review this diff and production
state, run the relevant tests on an isolated representative environment, and
use the approved operational deployment and verification procedure. Preserve
the current deployed artifact and notification data. Monitor normal application
health and the notification contract; do not inspect private content in logs.

Rollback procedure, requiring separate authorization: in `/opt/ray`, verify that
the deployed security commit is the expected commit and its parent is
`39086a6f8eacb5bbf6d65bdc040016368377b56f`; inspect the worktree and preserve
unrelated changes. Run `git revert --no-edit <security-commit>` to restore the
reviewed source as a new commit, then `sudo systemctl reload ray`. Verify
`systemctl is-active ray`, the service journal and the notification endpoint.
The parent commit object has been verified present on the production host. No
schema or data rollback is needed. Reverting restores the notification privacy
defect; choose and approve alternative containment before doing so. Do not use
this procedure until the security commit is actually deployed.
