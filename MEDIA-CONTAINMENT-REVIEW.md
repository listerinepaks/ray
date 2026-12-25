# Local media containment: review draft

This independent worktree is based on Django commit `bfd12dc`. The contained
media location was separately authorized, deployed and accepted; the live
nginx file also contains pre-existing changes outside this Git diff. This commit
must not be treated as the live server's complete configuration. The authoritative
production assessment remains in `docs/production-security-review.md` in the main
worktree. No further production change is authorized by this document.

The candidate `nginx/media-containment-candidate.conf` and the site change in
`nginx/nginx-production.conf` replace the existing `/media/` location
with a 404 and `Cache-Control: no-store`. A static check confirmed the tracked
site's location matches the previously runtime-tested candidate. Its `^~`
prefix prevents another regex location from overriding the denial. It protects
the local nginx route only; it does not revoke already cached files, change S3
policies, or address other nginx locations, direct storage endpoints or signed URL
sharing. Confirm no other media route serves the same files before rollout.

Production evidence on 2026-12-25: configuration in the current environment
selects S3 and signs URLs for one hour. All 169 image, 146 nonempty thumbnail,
and five profile-photo database values generated absolute signed URLs; no
generation failed. Authenticated, bounded HEAD checks found all 320 distinct
referenced objects in S3, including the one database-referenced local image.
These are storage-level URL checks; the sharing-user API instead returns raw
profile-photo storage keys. Five active linked profiles have photo keys, all
with a `people/` prefix. Synthetic web/mobile friend-screen tests confirm these
keys become origin-relative `/people/...` image sources; HEAD requests to all
five current paths returned `200 text/html`, not images. Actual browser/native
display and cached or older client behavior remain unverified.
Three sampled S3 keys (one per media type) produced 403 for unsigned HEAD, 200
for valid signed HEAD and 403 for expired signed HEAD. Bucket policy status,
bucket ACL, public access block and sampled object ACL were not readable with the
application's credentials. Those samples do not prove all objects private.
The operator reports Block all public access enabled, Bucket owner enforced,
ACL-based access disabled and no public or authenticated-users group ACL grants.
`GetBucketPolicy` using existing application credentials returned access denied;
no application IAM permission was changed.

The enabled Ray site points to `/opt/ray/nginx/nginx-production.conf`, whose
fingerprint at inspection was
`684438bd99da4e9ef775b725e0b7eb9af7277e58f429bb5f27a3d52cc9aaaff4`.
Its `/media/` block serves the local alias without an auth directive. A HEAD to
a friends-moment photo returned 200, with public caching and a 30-day max-age.
One additional local regular file did not match inspected DB media fields; its
purpose is unknown. The readable access-log sample had zero `/media/` matches
and demonstrably did not account for the recent HEAD; it cannot establish usage.
The running master's storage environment could not be read due to permission
denial, so parity with the current environment file remains unverified. CDN,
browser and native caches and historical requests are not established.

Client source and synthetic tests show web and mobile preserve signed absolute
URLs but also support relative `/media/` URLs. Blocking the latter could break
old clients, persisted URLs, use of unmatched files or local storage fallback.
Present record URL generation and S3 existence checks reduce that risk;
they do not establish that every client uses
fresh URLs. Do not deploy solely on these observations. Obtain owner review of
legacy consumers, bucket-policy evidence and a representative end-to-end test.

Verification: `NODE_PATH=/Users/jwright/Code/ray/ray-mobile/node_modules node
scripts/security/test-media-url.cjs` passed signed, relative, and missing synthetic
URL cases against the actual web and mobile URL functions. An nginx `-t` check of
`scripts/security/synthetic-nginx.conf`, passed via an anonymous in-memory file
to the installed nginx binary, passed without starting a production service or
modifying production configuration. The first stdin-only check failed because
nginx read the non-seekable stream twice. Subsequently, the same nginx version
as production (1.24.0) was built locally for macOS in a temporary directory.
`scripts/security/test-nginx-media.py` passed actual GET/HEAD checks against
synthetic media, a competing regex location, and an unrelated object on a local
port. This was not the production OS or full nginx module configuration. The
actual web and mobile friend-screen components passed synthetic raw-key and
signed-URL rendering tests. The operator later reported pre-deployment native
testing covering photos, thumbnails, profiles, full-size viewing, friend
selection and sharing; individual pass/fail outcomes were not explicitly stated.
The operator's native checks must be repeated after any authorized containment.
No browser test or post-containment native test has been reported.
After the tracked site diff was prepared, a request to rerun the isolated nginx
runtime test was rejected; no reason was supplied. The previous runtime test
exercised the matching candidate, but the revised test that checks both files
has not run: this is a verification limitation, not a test failure. An exact
text comparison (apart from indentation) subsequently confirmed that the
prepared site location is the same as the previously tested candidate. The
synthetic URL-helper checks and four isolated Django tests did
pass again. This is not a deployment or a production nginx test.
Four additional synthetic Django tests passed: anonymous media-URL API requests
are denied; moment-photo URL issuance tracks
moment access-row changes; a general people list returns a profile-photo URL to
an authenticated nonfriend while the restricted profile endpoint denies access;
and the sharing-user list returns a raw storage key. The intended breadth of
profile-photo visibility remains a policy question. Already issued signed URLs
may remain usable until expiry even after access is revoked.

The authorized deployment preserved the exact existing site configuration in a
private backup, replaced only its media location, validated the complete modified
configuration with `nginx -t`, and gracefully reloaded nginx. The known exposed
URL returned 404 with no-store. The operator reported normal browser and native
media behavior afterward; the application service and S3 configuration were not
changed. The modified site fingerprint at deployment was
`4d9361edfef411dd0d1cf5e37beb345fb5ec04c0088af6db415795979676ee50`.
Previously cached copies cannot be recalled by this change.

Preflight on 2026-12-25 found the enabled site and its directory writable by the
deployment account, nginx validation/reload permitted, `/var/backups` unwritable,
and `sudo cp` unavailable. The earlier `/var/backups` procedure is therefore not
executable with this account. The candidate path below did not exist at preflight;
it must be rechecked immediately before any separately authorized deployment.
The site is a regular file owned by the deployment account with a group of which
it is a member; extended ACLs were not checked. The deployed media block matches
the reviewed original and the pre-change site fingerprint remains
`684438bd99da4e9ef775b725e0b7eb9af7277e58f429bb5f27a3d52cc9aaaff4`.
Production `nginx -t` passed on the unchanged configuration; it does not validate
the pending edit. After any authorized edit, the complete configuration must pass
`sudo nginx -t` immediately before reloading nginx.

The verified backup exists at
`/opt/ray/nginx/.ray-media-containment-backup/nginx-production.conf` in a private
directory. Its content, ownership, group, mode and modification time matched
the pre-deployment file. No media files were deleted.

Exact rollback, requiring separate authorization: verify no unrelated nginx edits
occurred since containment, the current file matches the recorded deployed
fingerprint, and the backup fingerprint matches the pre-deployment config. Then
as deploy run `cp -p /opt/ray/nginx/.ray-media-containment-backup/nginx-production.conf /opt/ray/nginx/nginx-production.conf`,
`sudo nginx -t`, and `sudo systemctl reload nginx`, stopping and reporting any
failure. Check nginx health and the approved client flow after reload. Restoring
the original location re-exposes local files; choose alternate containment before
rollback. No rollback has been executed. Do not delete local files or invalidate
caches without a separately approved plan.
