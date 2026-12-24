import json
import os
from pathlib import Path
import shutil
import sqlite3
import subprocess
import sys
import tempfile
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import fixtures


class FixtureBundleTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        parent = Path(tempfile.gettempdir()) / 'ray-migration'
        parent.mkdir(exist_ok=True)
        cls.scratch = tempfile.TemporaryDirectory(prefix='ex005-tests-', dir=parent)
        cls.base = Path(cls.scratch.name)
        cls.bundle = cls.base / 'bundle'
        cls.run_cli('--output', cls.bundle)

    @classmethod
    def tearDownClass(cls):
        cls.scratch.cleanup()

    @staticmethod
    def run_cli(*args, success=True, env=None):
        result = subprocess.run([sys.executable, '-B', str(fixtures.ROOT / 'scripts/migration/fixtures.py'),
                                 *map(str, args)], capture_output=True, text=True, env=env)
        if (result.returncode == 0) != success:
            raise AssertionError(result.stdout + result.stderr)
        return result

    def test_catalog_bindings_and_dual_oracles(self):
        cases = json.loads((self.bundle / 'cases.json').read_text())
        catalog = json.loads(fixtures.CATALOG.read_text())
        self.assertEqual({c['case_id'] for c in cases}, {c['id'] for c in catalog['cases']})
        self.assertEqual(len(cases), 89)
        defects = [c for c in cases if c['case_id'].startswith('DEFECT-')]
        self.assertEqual(len(defects), 8)
        for case in defects:
            self.assertNotEqual(case['legacy_expectation'], case['target_expectation'])
            self.assertEqual(case['regression_test']['status'], 'specified_not_implemented')
        self.assertEqual(len(json.loads((self.bundle / 'access-matrix.json').read_text())), 240)
        mapped = {c['case_id']: c['fixture'] for c in cases}
        self.assertEqual(mapped['HEAD-FEED']['request']['method'], 'HEAD')
        self.assertEqual(mapped['TOKEN-REVOKED']['request']['method'], 'GET')
        self.assertEqual(mapped['DETAIL-VIEW']['request']['path'], '/api/moments/302/')

    def test_generation_is_repeatable_and_ignores_live_environment(self):
        other = self.base / 'repeat'
        env = dict(os.environ, DJANGO_SETTINGS_MODULE='does.not.exist', SENTRY_DSN='invalid-do-not-contact',
                   DJANGO_STORAGE_BACKEND='s3', AWS_STORAGE_BUCKET_NAME='never-contact', DJANGO_SECRET_KEY='')
        self.run_cli('--output', other, env=env)
        first = json.loads((self.bundle / 'bundle.json').read_text())
        second = json.loads((other / 'bundle.json').read_text())
        self.assertEqual(first, second)
        self.run_cli('--output', other, success=False)  # No overwrite without reset.

    def test_independent_copies_and_targeted_reset(self):
        baseline = fixtures.database_inventory(self.bundle / 'seed/db.sqlite3')
        for copy, title in [('django', 'Django mutation'), ('goravel', 'Go mutation')]:
            with sqlite3.connect(self.bundle / copy / 'db.sqlite3') as db:
                db.execute('UPDATE moments_moment SET title=? WHERE id=302', (title,))
            (self.bundle / copy / 'media/uploads/invalid.jpg').write_text(title)
        try:
            self.run_cli('--check', self.bundle, success=False)
            self.run_cli('--check', self.bundle, '--seed-only')
            self.assertEqual(fixtures.database_inventory(self.bundle / 'seed/db.sqlite3'), baseline)
            self.run_cli('--reset', self.bundle, '--copy', 'django')
            self.assertEqual(fixtures.database_inventory(self.bundle / 'django/db.sqlite3'), baseline)
            self.assertNotEqual(fixtures.database_inventory(self.bundle / 'goravel/db.sqlite3'), baseline)
        finally:
            self.run_cli('--reset', self.bundle)
        self.run_cli('--check', self.bundle)

    def test_schema_constraints_and_legacy_representations(self):
        path = self.bundle / 'django/db.sqlite3'
        with sqlite3.connect(path) as db:
            db.execute('PRAGMA foreign_keys=ON')
            self.assertEqual(db.execute('PRAGMA foreign_key_check').fetchall(), [])
            self.assertEqual(db.execute('SELECT count(*) FROM django_migrations').fetchone()[0], 31)
            self.assertEqual(db.execute('SELECT observed_at,latitude,typeof(latitude) FROM moments_moment WHERE id=302').fetchone(),
                             ('2026-12-23 12:00:00', 41.123456, 'real'))
            self.assertEqual(db.execute('SELECT observed_at,latitude FROM moments_moment WHERE id=301').fetchone(), (None, None))
            for sql in (
                "INSERT INTO moments_momentperson(moment_id,person_id,role) VALUES(999999,201,'present')",
                "INSERT INTO moments_momentperson(moment_id,person_id,role) VALUES(302,201,'present')",
                "INSERT INTO moments_friendship(requester_id,addressee_id,status,created_at) VALUES(101,101,'pending','2026-12-23')",
                "INSERT INTO moments_friendship(requester_id,addressee_id,status,created_at) VALUES(107,101,'pending','2026-12-23')",
            ):
                with self.assertRaises(sqlite3.IntegrityError):
                    db.execute(sql)
                    db.commit()  # Django SQLite foreign keys are initially deferred.
                db.rollback()

    def test_media_are_synthetic_and_orientation_is_observable(self):
        from PIL import Image
        media = self.bundle / 'seed/media'
        with Image.open(media / 'moments/fixture-rotated.jpg') as image:
            self.assertEqual(image.getexif()[274], 6)
            self.assertEqual(image.size, (24, 12))
        with Image.open(media / 'moments/thumbnails/fixture-rotated.jpg') as image:
            self.assertEqual(image.size, (12, 24))
        with self.assertRaises(Image.DecompressionBombError):
            Image.open(media / 'uploads/oversized.png')

    def test_refuses_unsafe_paths_aliases_and_unmarked_reset(self):
        for path in [fixtures.ROOT, fixtures.ROOT / 'db.sqlite3', Path('/opt/ray/db.sqlite3'), self.base.parent]:
            with self.subTest(path=path):
                if path == self.base.parent:  # Allowed scratch child, but unmarked.
                    self.run_cli('--reset', path, success=False)
                else:
                    self.run_cli('--output', path, success=False)
        unmarked = self.base / 'unmarked'
        unmarked.mkdir()
        sentinel = unmarked / 'keep.txt'
        sentinel.write_text('keep')
        self.run_cli('--reset', unmarked, success=False)
        self.assertEqual(sentinel.read_text(), 'keep')
        link = self.base / 'alias'
        link.symlink_to(self.bundle, target_is_directory=True)
        self.run_cli('--reset', link, success=False)
        link.unlink()

    def test_refuses_linked_files_changed_seed_and_active_journals(self):
        media = self.bundle / 'django/media/uploads/invalid.jpg'
        original = media.read_bytes()
        media.unlink()
        media.symlink_to(self.bundle / 'seed/media/uploads/invalid.jpg')
        self.run_cli('--reset', self.bundle, success=False)
        media.unlink()
        os.link(self.bundle / 'seed/media/uploads/invalid.jpg', media)
        self.run_cli('--reset', self.bundle, success=False)
        media.unlink()
        media.write_bytes(original)
        seed = self.bundle / 'seed/media/uploads/invalid.jpg'
        seed.write_bytes(b'changed')
        self.run_cli('--reset', self.bundle, success=False)
        seed.write_bytes(original)
        journal = self.bundle / 'django/db.sqlite3-wal'
        journal.write_bytes(b'synthetic-active-journal-sentinel')
        self.run_cli('--reset', self.bundle, success=False)
        journal.unlink()
        self.run_cli('--check', self.bundle)

    def test_refuses_changed_source_manifest_and_traversal(self):
        path = self.bundle / 'bundle.json'
        original = path.read_bytes()
        record = json.loads(original)
        try:
            record['immutable_files']['../db.sqlite3'] = 'not-a-real-digest'
            path.write_text(json.dumps(record))
            result = self.run_cli('--check', self.bundle, success=False)
            self.assertIn('Unsafe immutable manifest path', result.stderr)
            record = json.loads(original)
            record['source_sha256']['scripts/migration/fixtures.py'] = 'old-generator'
            path.write_text(json.dumps(record))
            result = self.run_cli('--reset', self.bundle, success=False)
            self.assertIn('source/catalog changed', result.stderr)
        finally:
            path.write_bytes(original)

    def test_django_fixture_relationships_and_confirmed_defects(self):
        result = subprocess.run([sys.executable, '-B', str(Path(__file__).with_name('check_django_fixtures.py')),
                                 str(self.bundle)], capture_output=True, text=True)
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        self.assertIn('"legacy_detail_matrix": 240', result.stdout)


if __name__ == '__main__':
    unittest.main()
