#!/usr/bin/env python3
"""Generate, verify and reset EX-005 synthetic compatibility bundles offline.

No live settings/database is loaded. All writes are confined to a new or marked
bundle beneath an allowlisted scratch root. See docs/migration/fixtures.md.
"""

import argparse
from contextlib import ExitStack, closing
import hashlib
import importlib.metadata
import json
import os
from pathlib import Path
import re
import shutil
import socket
import sqlite3
import sys
import tempfile
from unittest.mock import patch

ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(Path(__file__).resolve().parent))
sys.path.insert(0, str(ROOT))
import fixture_data as data

CATALOG = ROOT / "docs/migration/api-contracts.json"
SPEC = Path(__file__).with_name("case-fixtures.json")
MAGIC = "ray-synthetic-compatibility-v1"
COPIES = ("django", "goravel")


class FixtureError(Exception):
    pass


def require(condition, message):
    if not condition:
        raise FixtureError(message)


def json_bytes(value):
    return (json.dumps(value, sort_keys=True, indent=2, ensure_ascii=False) + "\n").encode()


def write_json(path, value):
    path.write_bytes(json_bytes(value))


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def safe_path(value):
    raw = Path(os.path.abspath(value))
    # Resolve OS aliases (/tmp -> /private/tmp on macOS), but refuse user links.
    allowed = ((Path(tempfile.gettempdir()) / "ray-migration").resolve(),
               (Path("/tmp") / "ray-migration").resolve(),
               (ROOT / ".migration-artifacts").resolve())
    resolved = raw.resolve()
    anchor = next((p for p in allowed if resolved.is_relative_to(p) and resolved != p), None)
    require(anchor is not None, "Target must be a child of /tmp/ray-migration, the OS temp ray-migration root, or .migration-artifacts")
    # The allowlisted roots themselves must not be aliases to somewhere else.
    for original in (Path(tempfile.gettempdir()) / "ray-migration", Path("/tmp/ray-migration"), ROOT / ".migration-artifacts"):
        require(not original.is_symlink(), "Scratch root must not be a symlink")
    # Walk lexical components as well: a link pointing INTO the allowlist is unsafe too.
    for part in (raw, *raw.parents):
        if part in {Path('/tmp'), Path('/var'), Path('/var/folders')}:
            continue
        require(not part.is_symlink(), f"Symlink target component refused: {part.name}")
    return resolved


def files_under(directory):
    require(directory.is_dir() and not directory.is_symlink(), "Missing or linked fixture directory")
    result = {}
    for path in sorted(directory.rglob("*")):
        require(not path.is_symlink(), "Symlinks are not permitted in fixture bundles")
        if path.is_file():
            require(path.stat().st_nlink == 1, "Hard-linked fixture file refused")
            result[path.relative_to(directory).as_posix()] = digest(path)
        else:
            require(path.is_dir(), "Non-regular fixture entry refused")
    return result


def quote(name):
    return '"' + name.replace('"', '""') + '"'


def read_db(path):
    require(path.is_file() and not path.is_symlink() and path.stat().st_nlink == 1, "Unsafe/missing SQLite file")
    return sqlite3.connect(path.as_uri() + "?mode=ro", uri=True)


def database_inventory(path):
    with closing(read_db(path)) as db:
        require(db.execute("PRAGMA integrity_check").fetchall() == [("ok",)], "SQLite integrity_check failed")
        require(not db.execute("PRAGMA foreign_key_check").fetchall(), "SQLite foreign_key_check failed")
        schema = db.execute("SELECT type,name,tbl_name,sql FROM sqlite_master ORDER BY type,name").fetchall()
        tables = {}
        for (name,) in db.execute("SELECT name FROM sqlite_master WHERE type='table' ORDER BY name"):
            rows = db.execute("SELECT * FROM " + quote(name)).fetchall()
            serialized = sorted(json.dumps(row, ensure_ascii=False, separators=(',', ':')) for row in rows)
            tables[name] = {"rows": len(rows), "sha256": hashlib.sha256("\n".join(serialized).encode()).hexdigest()}
        return {"schema_sha256": hashlib.sha256(json_bytes(schema)).hexdigest(), "tables": tables}


def source_hashes():
    paths = [CATALOG, SPEC, Path(__file__).resolve(), Path(data.__file__).resolve(),
             ROOT / "moments/models.py", *sorted((ROOT / "moments/migrations").glob("*.py"))]
    return {str(p.relative_to(ROOT)): digest(p) for p in paths}


def configure_django(database, media):
    # settings.configure deliberately avoids config.settings, .env and inherited
    # DJANGO_SETTINGS_MODULE/Sentry/storage configuration entirely.
    from django.conf import settings
    require(not settings.configured, "Fixture Django settings must start in a fresh process")
    settings.configure(
        SECRET_KEY="synthetic-fixture-secret-never-deploy", DEBUG=False,
        DATABASES={"default": {"ENGINE": "django.db.backends.sqlite3", "NAME": str(database)}},
        INSTALLED_APPS=["django.contrib.admin", "django.contrib.auth", "django.contrib.contenttypes",
                        "django.contrib.sessions", "django.contrib.messages", "django.contrib.staticfiles",
                        "corsheaders", "rest_framework", "rest_framework.authtoken", "moments"],
        DEFAULT_AUTO_FIELD="django.db.models.BigAutoField", USE_TZ=True, TIME_ZONE="America/Chicago",
        ROOT_URLCONF="config.urls", ALLOWED_HOSTS=["testserver", "localhost", "127.0.0.1"],
        MIDDLEWARE=["django.contrib.sessions.middleware.SessionMiddleware", "django.middleware.common.CommonMiddleware",
                    "django.middleware.csrf.CsrfViewMiddleware", "django.contrib.auth.middleware.AuthenticationMiddleware",
                    "django.contrib.messages.middleware.MessageMiddleware"],
        TEMPLATES=[{"BACKEND": "django.template.backends.django.DjangoTemplates", "APP_DIRS": True,
                    "OPTIONS": {"context_processors": ["django.template.context_processors.request",
                        "django.contrib.auth.context_processors.auth", "django.contrib.messages.context_processors.messages"]}}],
        MEDIA_ROOT=str(media), MEDIA_URL="/media/", STATIC_URL="/static/",
        STORAGES={"default": {"BACKEND": "django.core.files.storage.FileSystemStorage"},
                  "staticfiles": {"BACKEND": "django.contrib.staticfiles.storage.StaticFilesStorage"}},
        LOGGING={"version": 1, "disable_existing_loggers": True, "handlers": {"null": {"class": "logging.NullHandler"}},
                 "root": {"handlers": ["null"]}},
        REST_FRAMEWORK={"DEFAULT_AUTHENTICATION_CLASSES": ["rest_framework.authentication.SessionAuthentication",
            "rest_framework.authentication.TokenAuthentication", "rest_framework.authentication.BasicAuthentication"],
            "DEFAULT_PERMISSION_CLASSES": ["rest_framework.permissions.IsAuthenticated"]},
        SESSION_COOKIE_SECURE=True, CSRF_COOKIE_SECURE=True,
        RAY_REGISTRATION_ENABLED=True, RAY_REGISTRATION_INVITE_CODE="", SENTRY_TRIGGER_ENABLED=False,
    )
    import django
    django.setup()


def case_manifest():
    catalog = json.loads(CATALOG.read_text())
    specs = json.loads(SPEC.read_text())
    require(set(specs) == {c["id"] for c in catalog["cases"]}, "Fixture mappings must match the catalog exactly")
    ids = data.identities()

    def resolve(value):
        if isinstance(value, list):
            return [resolve(v) for v in value]
        if isinstance(value, dict):
            return {k: resolve(v) for k, v in value.items()}
        if not isinstance(value, str):
            return value
        def lookup(match):
            part = ids
            for name in match.group(1).split('.'):
                part = part[name]
            require(part is not None, "Cannot interpolate a missing credential")
            return str(part)
        if re.fullmatch(r"\{[a-z_]+\.[a-z_]+\.id\}", value):
            return int(re.sub(r"\{([^{}]+)\}", lookup, value))
        return re.sub(r"\{([^{}]+)\}", lookup, value)

    result = []
    for case in catalog["cases"]:
        spec = resolve(specs[case["id"]])
        require(spec.get("actor") in {*data.USER_NAMES, "anonymous", "browser_author"}, "Unknown fixture actor")
        legacy = case.get("legacy_expectation", {
            "evidence": case["evidence"], "http_status": case.get("current_status"),
            "observation_ref": case.get("observation_ref"), "assertions": case["assertions"]})
        target = case.get("target_expectation", {
            "http_status": case.get("target_status"), "assertions": case["assertions"],
            "disposition": case["migration_disposition"]})
        result.append({"case_id": case["id"], "fixture": spec,
                       "legacy_expectation": legacy, "target_expectation": target,
                       "regression_test": case.get("regression_test"),
                       "execution_status": "fixture_prepared_not_executed"})
    return result


def build_seed(seed):
    seed.mkdir()
    media = seed / "media"
    media.mkdir()
    configure_django(seed / "db.sqlite3", media)
    from django.core.management import call_command
    from django.db import connection
    with ExitStack() as stack:
        stack.enter_context(patch("django.utils.timezone.now", return_value=data.NOW))
        stack.enter_context(patch.object(socket.socket, "connect", side_effect=FixtureError("Network forbidden in fixture generation")))
        stack.enter_context(patch("socket.create_connection", side_effect=FixtureError("Network forbidden in fixture generation")))
        call_command("migrate", verbosity=0, interactive=False)
        data.populate()
        data.media_files(media)
        connection.close()
    # Compact after the connection is closed; do not invent or modify the schema.
    with closing(sqlite3.connect(seed / "db.sqlite3")) as db:
        db.execute("VACUUM")


def clone(seed, destination):
    destination.mkdir()
    with closing(read_db(seed / "db.sqlite3")) as source:
        with closing(sqlite3.connect(destination / "db.sqlite3")) as target:
            source.backup(target)
    shutil.copytree(seed / "media", destination / "media")


def load_bundle(root):
    require(root.is_dir(), "Fixture bundle does not exist")
    files_under(root)  # Reject aliases before opening any files or modifying copies.
    marker = root / "bundle.json"
    require(marker.is_file(), "Unmarked directory refused")
    record = json.loads(marker.read_text())
    require(record.get("kind") == MAGIC, "Unknown fixture bundle marker")
    require(record["source_sha256"] == source_hashes(), "Fixture source/catalog changed; generate a new bundle")
    expected = record["immutable_files"]
    metadata = {"identities.json", "access-matrix.json", "cases.json"}
    require(set(p.name for p in root.iterdir()) == metadata | {"bundle.json", "seed", *COPIES}, "Unexpected bundle layout")
    require(isinstance(expected, dict) and metadata.issubset(expected), "Incomplete immutable manifest")
    for name in expected:
        path = Path(name)
        require(not path.is_absolute() and '..' not in path.parts
                and (name in metadata or path.parts[0] == 'seed'), "Unsafe immutable manifest path")
    expected_seed = {name.removeprefix("seed/"): value for name, value in expected.items() if name.startswith("seed/")}
    require(files_under(root / "seed") == expected_seed, "Seed files differ from manifest")
    actual = {p: digest(root / p) for p in expected if (root / p).is_file()}
    require(actual == expected, "Immutable fixture metadata/seed changed")
    require(database_inventory(root / "seed/db.sqlite3") == record["database"], "Seed database differs")
    return record


def check(root, seed_only=False):
    record = load_bundle(root)
    require(case_manifest() == json.loads((root / "cases.json").read_text()), "Case mapping differs")
    if not seed_only:
        for name in COPIES:
            require(database_inventory(root / name / "db.sqlite3") == record["database"], f"{name} database changed; reset before pristine check")
            require(files_under(root / name / "media") == record["media"], f"{name} media changed")
    verify_relations(root / "seed/db.sqlite3")
    return record


def verify_relations(path):
    with closing(read_db(path)) as db:
        actual = list(db.execute("SELECT moment_id,user_id,access_level FROM moments_momentaccess ORDER BY moment_id,user_id"))
        expected = sorted((data.MOMENT_IDS[m], data.USER_IDS[u], level)
                          for m, grants in data.expected_grants().items() for u, level in grants.items())
        require(actual == expected, "Stored grants differ from independent access specification")
        require(db.execute("SELECT count(*) FROM moments_notification WHERE user_id=101 AND read_at IS NULL").fetchone()[0] == 70, "Notification cap fixture differs")
        require(db.execute("SELECT count(*) FROM moments_person WHERE linked_user_id IN (117,118)").fetchone()[0] == 0, "Admin targets must lack profiles")


def generate(root):
    root = safe_path(root)
    require(not root.exists(), "Output exists; use --reset for marked copies or choose a new output")
    root.parent.mkdir(parents=True, exist_ok=True)
    stage = Path(tempfile.mkdtemp(prefix=".ray-fixture-build-", dir=root.parent))
    try:
        build_seed(stage / "seed")
        write_json(stage / "identities.json", {"synthetic_only": True, "password": data.PASSWORD, **data.identities()})
        write_json(stage / "access-matrix.json", data.access_matrix())
        write_json(stage / "cases.json", case_manifest())
        for name in COPIES:
            clone(stage / "seed", stage / name)
        immutable = {str(p.relative_to(stage)): digest(p) for p in sorted(stage.rglob("*"))
                     if p.is_file() and (p.is_relative_to(stage / "seed") or p.parent == stage)}
        write_json(stage / "bundle.json", {
            "kind": MAGIC, "synthetic_only": True, "clock_utc": data.NOW.isoformat(),
            "source_sha256": source_hashes(), "immutable_files": immutable,
            "database": database_inventory(stage / "seed/db.sqlite3"),
            "media": files_under(stage / "seed/media"),
            "versions": {"django": importlib.metadata.version("django"),
                         "drf": importlib.metadata.version("djangorestframework"),
                         "pillow": importlib.metadata.version("pillow"), "sqlite": sqlite3.sqlite_version},
        })
        check(stage)
        stage.rename(root)
    finally:
        if stage.exists():
            shutil.rmtree(stage)  # Only this process's freshly allocated staging directory.


def reset(root, selection):
    root = safe_path(root)
    check(root, seed_only=True)
    selected = COPIES if selection == "all" else (selection,)
    for name in selected:
        dest = root / name
        # Do not replace a database with active-looking journal state.
        require(not any(dest.glob("db.sqlite3-*")), "Stop writers and close SQLite journals before reset")
        require(set(p.name for p in dest.iterdir()) == {"db.sqlite3", "media"}, "Unexpected files in copy; reset refused")
    for name in selected:
        stage = Path(tempfile.mkdtemp(prefix=".reset-", dir=root))
        try:
            clone(root / "seed", stage / "copy")
            # Preserve the old copy until the prepared replacement is in place.
            # These paths are fixed children of the validated marked bundle.
            (root / name).rename(stage / "old")
            try:
                (stage / "copy").rename(root / name)
            except OSError:
                (stage / "old").rename(root / name)
                raise
        finally:
            shutil.rmtree(stage)
    check(root, seed_only=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    action = parser.add_mutually_exclusive_group(required=True)
    action.add_argument("--output", metavar="BUNDLE", help="Generate new scratch bundle")
    action.add_argument("--check", metavar="BUNDLE", help="Verify pristine copies, or seed with --seed-only")
    action.add_argument("--reset", metavar="BUNDLE", help="Offline reset of marked database/media copies")
    parser.add_argument("--copy", choices=(*COPIES, "all"), default="all")
    parser.add_argument("--seed-only", action="store_true")
    args = parser.parse_args()
    try:
        require(not args.seed_only or args.check, "--seed-only requires --check")
        root = safe_path(args.output or args.check or args.reset)
        if args.output:
            generate(root)
        elif args.check:
            check(root, args.seed_only)
        else:
            reset(root, args.copy)
        print(json.dumps({"result": "PASS", "bundle": str(root), "cases": len(case_manifest()),
                          "scope": "synthetic fixture preparation/integrity only; not API parity"}))
    except (FixtureError, OSError, ValueError, KeyError, sqlite3.Error) as error:
        print(f"Fixture error: {error}", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
