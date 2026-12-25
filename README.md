# Ray

Django + DRF API for sunrise and sunset moments, plus a small Vite + React app (`ray-web`).

The proposed [Goravel migration implementation plan](docs/goravel-migration-plan.md)
includes release classifications, task dependencies, memory-efficiency measurements,
and the required admin replacement (frontend/shared toolkit deferred). The planned
backend lives in `ray-go/`; SQLite, systemd, and nginx are retained. EX-001's
[Quickmill source inventory](docs/migration/quickmill-reuse.md) is committed;
EX-002's [API contract inventory](docs/migration/api-contracts.md) is committed;
EX-003's [administrative/deployment contracts](docs/migration/admin-contracts.md)
are committed, as are EX-004's [implementation conventions](docs/migration/implementation-conventions.md)
and [dependency decisions](docs/migration/decisions.md). EX-005's
[synthetic compatibility fixtures](docs/migration/fixtures.md) are committed.
EX-008's health-only [Goravel backend](ray-go/README.md) and
[verification report](docs/migration/scaffold.md) are committed. EX-009's
[canonical SQLite and health verification](docs/migration/sqlite-verification.md)
is committed. EX-010's [legacy identity storage mapping](docs/migration/identity-storage.md)
is committed. EX-011’s [moment/relationship storage mappings](docs/migration/moment-storage.md)
are committed. EX-012’s [notification/device storage](docs/migration/notification-storage.md)
is ready for review; authentication and domain APIs are not enabled yet.
Existing-system risks have a separate [production security review register](docs/production-security-review.md);
production exposure remains unassessed. Ray domain functionality is not yet implemented.
Use the companion [execution increments](docs/goravel-execution-plan.md) and
[progress log](docs/goravel-progress.md) to authorize and resume one bounded session
at a time.

## API setup

```bash
python -m venv .venv
source .venv/bin/activate
pip install -e .
python manage.py migrate
python manage.py createsuperuser
python manage.py runserver
```

Session and basic auth are enabled. For browser clients on another origin (e.g. the Vite dev server), CORS and `CSRF_TRUSTED_ORIGINS` are configured for `http://localhost:5173` and `http://127.0.0.1:5173`.

Uploads use the local filesystem by default (`./media`). To switch photo storage to a private S3-compatible bucket, install the production extras and set `DJANGO_STORAGE_BACKEND=s3` plus the `AWS_*` variables shown in `.env.example`.

## Web app (`ray-web`)

```bash
cd ray-web
npm install
npm run dev
```

The app uses **session auth**: sign in on the page (POST `/api/auth/login/` with CSRF), or use Django admin on the same host — same cookie. Override the API base with `VITE_API_URL` if needed (otherwise the hostname matches this page + port 8000).

**Routes:** `/` timeline; `/moments/new` create moment; `/moments/:id` entry. Static hosting needs `index.html` for client-side routes (e.g. nginx `try_files $uri /index.html`).

## API

**Auth (JSON, session cookie)**

- `GET` `/api/auth/csrf/` — sets `csrftoken` cookie (call before `POST` from the browser)
- `POST` `/api/auth/login/` — body `{"username","password"}`, header `X-CSRFToken` when required
- `POST` `/api/auth/register/` — body `{"username","password","display_name","email"?,"invite_code"?}`, creates the user and linked profile, then starts a session
- `POST` `/api/auth/token/register/` — native registration; returns `{ "token", "id", "username", "email" }`
- `POST` `/api/auth/logout/`
- `GET` `/api/auth/me/` — `401` if anonymous
- `GET` `/api/auth/users/` — `{ "users": [ { "id", "username" }, ... ] }` for custom sharing pickers (small deployments)
- `GET`, `PATCH` `/api/profile/me/` — the signed-in user’s linked person/profile (`display_name`, `bio`, optional `avatar`)

Set `RAY_REGISTRATION_ENABLED=0` to disable account creation. Set `RAY_REGISTRATION_INVITE_CODE` to require that code from web/mobile signup.

**Photos (multipart, edit access on the moment)**

- `GET`, `POST` `/api/moments/{moment_id}/photos/`
- `GET`, `PUT`, `PATCH`, `DELETE` `/api/moments/{moment_id}/photos/{id}/` — `POST` sends `image` (file), optional `caption`, `sort_order`

**Moments & people**

- `GET`, `POST` `/api/moments/`
- `GET`, `PUT`, `PATCH`, `DELETE` `/api/moments/{id}/`
- `GET`, `POST` `/api/people/` — shared canonical people
- `GET`, `PUT`, `PATCH`, `DELETE` `/api/people/{id}/`

**Comments & reactions** (nested under a moment; require access on that moment)

- `GET`, `POST` `/api/moments/{moment_id}/comments/`
- `GET`, `PUT`, `PATCH`, `DELETE` `/api/moments/{moment_id}/comments/{id}/`
- `GET`, `POST` `/api/moments/{moment_id}/reactions/`
- `GET`, `DELETE` `/api/moments/{moment_id}/reactions/{id}/`

**Permissions**

- Listing a moment requires any row in `MomentAccess` for you (or authorship, represented as edit access).
- Updating or deleting a moment requires **edit** access on that moment.
- People are shared records. Any signed-in user can list them; edits are limited to the linked user or original creator.
- Creating comments and reactions requires **comment** or **edit** access. Editing or deleting a comment is allowed for the comment author or anyone with edit on the moment. Deleting a reaction is allowed for the reacting user or anyone with edit on the moment.

Moment responses include `my_access` (`view`, `comment`, `edit`, or `null`) for the current user.

## Production — `ray.wright5.us`

Deploy tree assumed: **`/opt/ray`**. Gunicorn runs from **`deploy/ray.service`** (systemd, one worker, two threads). The virtualenv on the server is **`/opt/ray/venv`**. Local development above uses `.venv`; production commands and the unit use `venv`. `supervisorctl/supervisord.conf` is the previous two-worker process. It is not loaded: the symlink into Supervisor's include directory was removed.

### One-time server setup

1. **DNS**: Point `ray.wright5.us` at the server (`A` / `AAAA`).

2. **Directories** (as root or deploy user):

   ```bash
   sudo mkdir -p /opt/ray/run /opt/ray/media /opt/ray/static /var/log/ray
   sudo chown -R deploy:www-data /opt/ray /var/log/ray   # replace deploy with your app user
   ```

3. **Code**: Clone or rsync this repo to `/opt/ray`, then:

   ```bash
   cd /opt/ray
   python3.12 -m venv venv
   source venv/bin/activate
   pip install -U pip
   pip install -e ".[prod]"
   ```

4. **Environment**: Copy `deploy/production.env.example` to e.g. `/opt/ray/.env`, set **`DJANGO_SECRET_KEY`** (long random string; do not commit it), and keep **`DJANGO_DEBUG=0`**. Load it wherever you start Gunicorn, for example:

   ```bash
   set -a && source /opt/ray/.env && set +a
   python manage.py migrate
   python manage.py collectstatic --noinput
   python manage.py createsuperuser   # optional, for admin + first logins
   python manage.py check --deploy
   ```

5. **TLS**: Issue certificates (e.g. Certbot). The sample nginx config redirects HTTP → HTTPS and expects certs under `/etc/letsencrypt/live/ray.wright5.us/`. Until certs exist, you can serve only `:80` with a temporary server block or use Certbot’s standalone/webroot flow.

6. **Nginx**: Copy or include `nginx/nginx-production.conf` (e.g. `/etc/nginx/sites-available/ray` → `sites-enabled`). Reload: `sudo nginx -t && sudo systemctl reload nginx`.

   - **`/`** → static SPA from `/opt/ray/ray-web/dist` (`try_files` → `index.html` for client routes).
   - **`/api/`**, **`/admin/`** → Gunicorn via unix socket.
   - **`/static/`**, **`/media/`** → Django `collectstatic` output and user uploads when using local filesystem media.

7. **Gunicorn**: Install the systemd unit (see **Install systemd** below) and start `ray.service`. The unit runs `/opt/ray/venv/bin/gunicorn` as `deploy`:`www-data`, one worker and two threads, on `unix:/opt/ray/run/django.sock`.

8. **Frontend build** (on the server or CI; copy `dist/` to the server):

   ```bash
   cd /opt/ray/ray-web
   npm ci
   npm run build
   ```

   With nginx as above, the built files belong at **`/opt/ray/ray-web/dist`**. No `VITE_API_URL` is required if the site and API share **https://ray.wright5.us** (the app uses `window.location.origin` in production).

9. **SQLite**: Retain `/opt/ray/db.sqlite3` (verified from the deployed configuration).
   Take a consistent SQLite backup and media snapshot before upgrades, using a
   procedure appropriate to the active journal/WAL mode. A raw file copy while
   writes are in progress is not an established backup procedure. Restore and
   integrity verification are required migration rehearsals; no database-engine
   change is part of the Goravel migration.

### Private S3 media storage

If you want uploaded photos in a private S3-compatible bucket instead of `/opt/ray/media`:

```bash
cd /opt/ray
source venv/bin/activate
pip install -e ".[prod]"
set -a && source /opt/ray/.env && set +a
python manage.py check
```

Set these env vars in `/opt/ray/.env`:

```bash
DJANGO_STORAGE_BACKEND=s3
AWS_STORAGE_BUCKET_NAME=ray-media
AWS_ACCESS_KEY_ID=...
AWS_SECRET_ACCESS_KEY=...
AWS_S3_REGION_NAME=us-east-1
```

Optional for S3-compatible providers:

```bash
AWS_S3_ENDPOINT_URL=https://<provider-endpoint>
AWS_S3_CUSTOM_DOMAIN=<cdn-or-custom-hostname>
AWS_QUERYSTRING_EXPIRE=3600
AWS_S3_VERIFY=1
```

Recommended bucket posture:

- Block all public access.
- Keep object ACLs disabled.
- Enable bucket encryption.
- Enable versioning if you want recovery from deletes or overwrites.

With `DJANGO_STORAGE_BACKEND=s3`, uploaded photos still use the same `people/` and `moments/` prefixes from the Django models; you do not need to create folders in the bucket first.

### Deploy / upgrade (repeat)

```bash
cd /opt/ray && git pull   # or deploy artifact
source venv/bin/activate
set -a && source /opt/ray/.env && set +a
pip install -e ".[prod]"
python manage.py migrate
python manage.py collectstatic --noinput
cd ray-web && npm ci && npm run build && cd ..
sudo systemctl reload ray
sudo nginx -t && sudo systemctl reload nginx
```

`systemctl reload ray` sends SIGHUP. Gunicorn boots a new worker and drains the old one. It does not re-read `/opt/ray/.env`. After an env change, use `sudo systemctl restart ray`.

`task deploy:upgrade` on the server runs the same steps and calls `/opt/ray/venv/bin` explicitly.

### Mobile testers (Expo)

Point the app at production:

```bash
EXPO_PUBLIC_API_URL=https://ray.wright5.us
```

Build a dev client or use Expo Go with that env (see `ray-mobile` / `app.json`). Session vs token: the mobile app uses the **token** auth path against the same API base.

### Unix socket / 502 from nginx

- **Config**: Nginx must proxy via an `upstream` block pointing at `unix:/opt/ray/run/django.sock` (see `nginx/nginx-production.conf`; the upstream is named `ray_gunicorn` so it does not collide with other Django sites on the same server). A bare `proxy_pass http://unix:/path.sock` without the correct form often fails.
- **Run dir**: `sudo mkdir -p /opt/ray/run && sudo chown deploy:www-data /opt/ray/run && sudo chmod 2775 /opt/ray/run` so Gunicorn (as `deploy`) can create the socket and nginx (`www-data`) can connect. The **`2`** in `2775` is **setgid**: new files in that directory (including `django.sock`) get group **`www-data`**. The unit also sets `Group=www-data` and `UMask=0007`, so a healthy socket is `deploy:www-data` mode `660`. If the socket shows **`deploy:deploy`**, fix the directory, remove `django.sock`, and `sudo systemctl restart ray`.
- **Stale socket**: If Gunicorn died and the next start reports the address is in use, remove `django.sock` and `sudo systemctl restart ray`.
- **Logs**: `journalctl -u ray -f` for Gunicorn and Django. Nginx errors stay in `sudo tail /var/log/nginx/error.log`. Lines from before the cutover remain in `/var/log/ray/gunicorn.err.log` and `/var/log/ray/gunicorn.out.log`; those files are not updated once `ray.service` is running.

**`No such file or directory` on `django.sock`** — the socket is only created when Gunicorn starts and binds. Nginx is not the fix; Ray’s Gunicorn process is failing or not running.

1. The unit uses **`config.wsgi:application`** and **`WorkingDirectory=/opt/ray`**.
2. The binary is **`/opt/ray/venv/bin/gunicorn`**.
3. Read **`journalctl -u ray -n 100 --no-pager`** for Django import errors or a missing `DJANGO_SECRET_KEY`. `/opt/ray/.env` must be `KEY=value` lines. systemd does not accept an `export` prefix or shell substitution.
4. Manual test as `deploy` (stop `ray` first: `sudo systemctl stop ray`):  
   `sudo -u deploy bash -lc 'cd /opt/ray && set -a && . /opt/ray/.env && set +a && exec /opt/ray/venv/bin/gunicorn config.wsgi:application --bind unix:/opt/ray/run/django.sock --umask 007 --workers 1 --threads 2 --worker-class gthread'`  
   Then `ls -l /opt/ray/run/django.sock`. Stop that process before `sudo systemctl start ray`.

### Install systemd

`ray` is not in the running Supervisor config. Other Supervisor programs stay as they are. Confirm that, and confirm no old Ray Gunicorn is still bound to the socket:

```bash
sudo supervisorctl status
ps -o pid,ppid,user,cmd -C gunicorn | grep /opt/ray || true
```

`supervisorctl status` should not list `ray`. If a Ray Gunicorn tree is still running, often reparented to PID 1 after the include was removed, stop that master before starting the unit. Then:

```bash
sudo cp /opt/ray/deploy/ray.service /etc/systemd/system/ray.service
sudo systemctl daemon-reload
sudo systemctl enable --now ray
systemctl status ray
ls -l /opt/ray/run/django.sock
```

`active (running)` and a `deploy:www-data` socket mean nginx can use the upstream.

### Rollback to Supervisor

`supervisorctl/supervisord.conf` is the previous program: `/opt/ray/venv/bin/gunicorn`, **two workers**, two threads. Supervisor will not see it until the include symlink is restored. Do that only while `ray.service` is stopped.

```bash
sudo systemctl disable --now ray
ps -o pid,ppid,user,cmd -C gunicorn | grep /opt/ray || true
sudo ln -s /opt/ray/supervisorctl/supervisord.conf /etc/supervisor/conf.d/ray.conf
sudo supervisorctl reread
sudo supervisorctl update
sudo supervisorctl start ray
sudo supervisorctl status ray
ls -l /opt/ray/run/django.sock
```

Confirm no Ray Gunicorn remains before `supervisorctl start`. `autostart=false` in that file, so a restored link does not start Ray on boot while systemd is the production process. `supervisorctl start ray` still starts it for rollback. Logs return to `/var/log/ray/gunicorn.err.log` and `/var/log/ray/gunicorn.out.log`.

To return to systemd: `sudo supervisorctl stop ray`, remove `/etc/supervisor/conf.d/ray.conf`, `sudo supervisorctl reread && sudo supervisorctl update`, then `sudo systemctl enable --now ray`.
