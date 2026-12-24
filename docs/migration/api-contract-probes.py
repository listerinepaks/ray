"""EX-002 characterization evidence, not migration acceptance.

Current defects are deliberately recorded, never endorsed as Go requirements.
The CLI hard-codes in-memory SQLite, temporary media, synthetic identities,
disabled Sentry, and mocked push. EX-005 supplies canonical reusable fixtures.
"""

def main():
    import os
    os.environ.update(DJANGO_SETTINGS_MODULE='config.settings', DJANGO_DEBUG='0', DJANGO_SECRET_KEY='synthetic-inventory-only-not-for-deployment', SENTRY_DSN='', SENTRY_TRIGGER_ENABLED='0', DJANGO_STORAGE_BACKEND='', RAY_REGISTRATION_ENABLED='1', RAY_REGISTRATION_INVITE_CODE='')
    import sys
    from pathlib import Path
    import argparse
    parser = argparse.ArgumentParser(description='Characterize the current Django API using only in-memory SQLite and temporary media; no production access.')
    parser.add_argument('--output', default='/tmp/ray-api-observations.json')
    args = parser.parse_args()
    sys.path.insert(0, str(Path(__file__).resolve().parents[2]))
    import json, tempfile, subprocess
    from unittest.mock import patch
    from contextlib import ExitStack
    from django.conf import settings
    settings.DATABASES = {'default': {'ENGINE': 'django.db.backends.sqlite3', 'NAME': ':memory:'}}
    settings.ALLOWED_HOSTS = ['testserver']
    settings.LOGGING = {'version': 1, 'disable_existing_loggers': True}
    import django
    django.setup()
    from django.core.management import call_command
    from django.test import Client
    from django.contrib.auth import get_user_model
    from rest_framework.authtoken.models import Token
    from moments.models import Moment, Person, MomentPerson, MomentAccess, Notification, Friendship
    from moments.access import sync_moment_access
    rows = []

    def clean(value):
        if isinstance(value, dict):
            return {k: '<synthetic-token-redacted>' if k == 'token' else clean(v) for k, v in value.items()}
        if isinstance(value, list):
            return [clean(v) for v in value]
        return value

    def capture(case, response, expected, **extra):
        if not response.content:
            body = None
        else:
            try:
                body = clean(response.json())
            except ValueError:
                body = {'body_format': 'html' if 'html' in response.get('Content-Type', '') else 'other'}
        row = {'case_id': case, 'status': response.status_code, 'content_type': response.get('Content-Type'), 'body': body, 'headers': {k: response[k] for k in ['Location', 'Allow', 'WWW-Authenticate'] if k in response}, 'cookie_attributes': {k: {a: v[a] for a in ['secure', 'httponly', 'samesite', 'path']} for k, v in response.cookies.items()}, 'request': {'method': response.wsgi_request.method, 'path': response.wsgi_request.path, 'query': response.wsgi_request.META.get('QUERY_STRING', '')}, **extra}
        rows.append(row)
        assert response.status_code == expected, (case, row)
        return body

    def get(client, path, **kw):
        return client.get(path, secure=True, **kw)

    def post(client, path, data=None, **kw):
        return client.post(path, data=json.dumps(data or {}), content_type='application/json', secure=True, **kw)

    def patch_json(client, path, data):
        return client.patch(path, data=json.dumps(data), content_type='application/json', secure=True)
    with tempfile.TemporaryDirectory(prefix='ray-inventory-') as media, ExitStack() as stack:
        settings.MEDIA_ROOT = media
        settings.STORAGES = {'default': {'BACKEND': 'django.core.files.storage.FileSystemStorage'}, 'staticfiles': {'BACKEND': 'django.contrib.staticfiles.storage.StaticFilesStorage'}}
        stack.enter_context(patch('moments.notifications._send_push'))
        stack.enter_context(patch('moments.push.urlopen', side_effect=AssertionError('network forbidden')))
        call_command('migrate', verbosity=0, interactive=False)
        User = get_user_model()
        users = {n: User.objects.create(username=n, email=n + '@example.invalid') for n in ['author', 'viewer', 'commenter', 'editor', 'outsider']}
        author = users['author']
        author.set_password('inventory-only-password')
        author.save()
        tokens = {n: Token.objects.create(user=u).key for n, u in users.items()}
        clients = {n: Client(HTTP_AUTHORIZATION='Token ' + tokens[n]) for n in users}
        anon = Client()
        private = Moment.objects.create(author=author, kind='other', date='2026-12-23', visibility_mode='private', title='private')
        sync_moment_access(private)
        shared = Moment.objects.create(author=author, kind='sunrise', date='2026-12-23', visibility_mode='custom', title='shared', latitude='41.123456', longitude='-87.123456')
        sync_moment_access(shared, [{'user_id': users[n].id, 'access_level': l} for n, l in [('viewer', 'view'), ('commenter', 'comment'), ('editor', 'edit')]])
        capture('AUTH-ANON', get(anon, '/api/moments/'), 403)
        capture('AUTH-BAD-TOKEN', get(Client(HTTP_AUTHORIZATION='Token invalid'), '/api/auth/me/'), 403)
        capture('AUTH-MALFORMED-TOKEN', get(Client(HTTP_AUTHORIZATION='Token'), '/api/auth/me/'), 403)
        capture('AUTH-TOKEN', get(clients['viewer'], '/api/auth/me/'), 200)
        users['viewer'].is_active = False
        users['viewer'].save()
        capture('AUTH-INACTIVE', get(clients['viewer'], '/api/auth/me/'), 403)
        users['viewer'].is_active = True
        users['viewer'].save()
        capture('FEED-SHAPE', get(clients['viewer'], '/api/moments/'), 200)
        capture('FEED-QUERY', get(clients['viewer'], '/api/moments/?page=2&limit=1&ordering=id'), 200)
        capture('DETAIL-HIDDEN', get(clients['viewer'], f'/api/moments/{private.id}/'), 404)
        capture('DETAIL-MISSING', get(clients['author'], '/api/moments/999999/'), 404)
        capture('DETAIL-VIEW', get(clients['viewer'], f'/api/moments/{shared.id}/'), 200)
        capture('WRITE-VIEW-DENIED', patch_json(clients['viewer'], f'/api/moments/{shared.id}/', {'title': 'forbidden'}), 403)
        capture('COMMENT-VIEW-DENIED', post(clients['viewer'], f'/api/moments/{shared.id}/comments/', {'text': 'forbidden'}), 403)
        comment = capture('COMMENT-CREATE', post(clients['commenter'], f'/api/moments/{shared.id}/comments/', {'text': 'hello'}), 201)
        capture('NESTED-MISMATCH', get(clients['author'], f"/api/moments/{private.id}/comments/{comment['id']}/"), 404)
        capture('NESTED-HIDDEN-COMMENTS', get(clients['viewer'], f'/api/moments/{private.id}/comments/'), 200)
        capture('NESTED-MISSING-COMMENTS', get(clients['author'], '/api/moments/999999/comments/'), 200)
        capture('NESTED-HIDDEN-PHOTOS', get(clients['viewer'], f'/api/moments/{private.id}/photos/'), 403)
        capture('REACTION-CREATE', post(clients['commenter'], f'/api/moments/{shared.id}/reactions/', {'type': 'heart'}), 201)
        capture('REACTION-DUPLICATE', post(clients['commenter'], f'/api/moments/{shared.id}/reactions/', {'type': 'heart'}), 400)
        capture('METHOD-DENIED', clients['author'].put(f'/api/moments/{shared.id}/reactions/1/', data='{}', content_type='application/json', secure=True), 405)
        capture('FORMAT-SUFFIX', get(clients['viewer'], '/api/moments.json'), 200)
        capture('SLASH-REDIRECT', get(clients['viewer'], '/api/moments'), 301)
        capture('EMPTY-PHOTO', post(clients['author'], f'/api/moments/{shared.id}/photos/'), 400)
        capture('EMPTY-MOMENT', post(clients['author'], '/api/moments/'), 400)
        capture('MALFORMED-JSON', clients['author'].post('/api/moments/', data='{', content_type='application/json', secure=True), 400)
        capture('BODY-UNSUPPORTED', clients['author'].post('/api/moments/', data='x', content_type='text/plain', secure=True), 415)
        capture('HEAD-FEED', clients['viewer'].head('/api/moments/', secure=True), 200)
        capture('OPTIONS-FEED', clients['viewer'].options('/api/moments/', secure=True), 200)
        browser = Client(enforce_csrf_checks=True)
        capture('BROWSER-CSRF-DENIED', post(browser, '/api/auth/login/', {'username': 'author', 'password': 'inventory-only-password'}), 403)
        capture('BROWSER-CSRF', get(browser, '/api/auth/csrf/'), 200)
        csrf = browser.cookies['csrftoken'].value
        capture('BROWSER-LOGIN', post(browser, '/api/auth/login/', {'username': 'author', 'password': 'inventory-only-password'}, HTTP_X_CSRFTOKEN=csrf, HTTP_ORIGIN='https://testserver'), 200)
        capture('AUTH-SESSION-PRECEDENCE', get(browser, '/api/auth/me/', HTTP_AUTHORIZATION='Token ' + tokens['outsider']), 200)
        capture('AUTH-LOGIN-BAD', post(Client(), '/api/auth/token/', {'username': 'author', 'password': 'wrong'}), 400)
        reused_token_response = post(Client(), '/api/auth/token/', {'username': 'author', 'password': 'inventory-only-password'})
        assert reused_token_response.json()['token'] == tokens['author']
        capture('TOKEN-REUSE', reused_token_response, 200)
        capture('AUTH-ALLOWANY-SESSION-CSRF', post(browser, '/api/auth/token/', {'username': 'author', 'password': 'inventory-only-password'}), 403)
        import base64
        basic = 'Basic ' + base64.b64encode(b'author:inventory-only-password').decode()
        capture('AUTH-BASIC-GLOBAL', get(Client(HTTP_AUTHORIZATION=basic), '/api/moments/'), 200)
        capture('AUTH-BASIC-ME', get(Client(HTTP_AUTHORIZATION=basic), '/api/auth/me/'), 403)
        capture('READONLY-IGNORED', post(clients['author'], '/api/moments/', {'kind': 'other', 'date': '2026-12-23', 'visibility_mode': 'private', 'author': users['outsider'].id}), 201)
        before = MomentAccess.objects.filter(moment=shared, user=users['viewer']).exists()
        person = Person.objects.create(created_by=author, name='Unlinked')
        capture('DEFECT-CUSTOM-PATCH', patch_json(clients['author'], f'/api/moments/{shared.id}/', {'people': [{'person_id': person.id}]}), 200, access_existed_before=before)
        rows[-1]['access_exists_after'] = MomentAccess.objects.filter(moment=shared, user=users['viewer']).exists()
        tagged = Moment.objects.create(author=author, kind='other', date='2026-12-23', visibility_mode='tagged')
        MomentPerson.objects.create(moment=tagged, person=person)
        sync_moment_access(tagged)
        capture('DEFECT-CLAIM-IDENTITY', patch_json(clients['outsider'], '/api/profile/me/', {'person_id': person.id}), 200)
        rows[-1]['gained_tagged_access'] = MomentAccess.objects.filter(moment=tagged, user=users['outsider']).exists()
        badperson = Person.objects.create(created_by=author, name='InvalidClaim')
        newuser = User.objects.create(username='failed-profile')
        newtoken = Token.objects.create(user=newuser).key
        capture('DEFECT-CLAIM-ATOMICITY', patch_json(Client(HTTP_AUTHORIZATION='Token ' + newtoken), '/api/profile/me/', {'person_id': badperson.id, 'display_name': ''}), 400)
        badperson.refresh_from_db()
        rows[-1]['linked_despite_error'] = badperson.linked_user_id == newuser.id
        orphan = Moment.objects.create(author=author, kind='other', date='2026-12-23', visibility_mode='private')
        capture('DEFECT-AUTHOR-ACCESS-ROW', get(clients['author'], f'/api/moments/{orphan.id}/'), 404)
        linked = Person.objects.create(created_by=author, name='DeleteMe', linked_user=users['viewer'])
        stale = Moment.objects.create(author=author, kind='other', date='2026-12-23', visibility_mode='tagged')
        MomentPerson.objects.create(moment=stale, person=linked)
        sync_moment_access(stale)
        capture('DEFECT-PERSON-DELETE-ACCESS', clients['author'].delete(f'/api/people/{linked.id}/', secure=True), 204)
        rows[-1]['tag_deleted'] = not MomentPerson.objects.filter(moment=stale).exists()
        rows[-1]['derived_access_retained'] = MomentAccess.objects.filter(moment=stale, user=users['viewer']).exists()
        Friendship.objects.create(requester=author, addressee=users['viewer'], status='accepted')
        from moments.notifications import notify_friend_posted
        notify_friend_posted(private)
        capture('DEFECT-NOTIFICATION-VISIBILITY', get(clients['viewer'], '/api/notifications/'), 200)
        rows[-1]['notified_about_hidden_moment'] = Notification.objects.filter(user=users['viewer'], moment=private).exists()
        rows[-1]['can_read_referenced_moment'] = get(clients['viewer'], f'/api/moments/{private.id}/').status_code == 200
        capture('DEFECT-LOGIN-NONOBJECT', Client(raise_request_exception=False).post('/api/auth/login/', data='[]', content_type='application/json', secure=True), 500)
        old_count = Moment.objects.count()
        capture('DEFECT-DUPLICATE-TAGS', post(Client(raise_request_exception=False, HTTP_AUTHORIZATION='Token ' + tokens['author']), '/api/moments/', {'kind': 'other', 'date': '2026-12-23', 'visibility_mode': 'tagged', 'people': [{'person_id': person.id}, {'person_id': person.id}]}), 500)
        rows[-1]['moment_count_unchanged'] = Moment.objects.count() == old_count
        capture('NOTIFICATION-LIST', get(clients['author'], '/api/notifications/'), 200)
        capture('NOTIFICATION-READALL', post(clients['author'], '/api/notifications/read-all/'), 204)
        capture('PROFILE-UNLINKED', get(clients['viewer'], '/api/profile/me/'), 200)
        capture('SHARING-USERS', get(clients['author'], '/api/auth/users/'), 200)
        capture('API-ROOT', get(clients['author'], '/api/'), 200)
        capture('TOKEN-REVOKE', post(clients['viewer'], '/api/auth/token/revoke/'), 200)
        capture('TOKEN-REVOKED', get(clients['viewer'], '/api/auth/me/'), 403)
    by_id = {row['case_id']: row for row in rows}
    assert by_id['AUTH-SESSION-PRECEDENCE']['body']['username'] == 'author'
    assert by_id['READONLY-IGNORED']['body']['author'] == author.id
    assert by_id['FEED-SHAPE']['body'][0]['latitude'] == '41.123456'
    assert by_id['FEED-SHAPE']['body'] == by_id['FEED-QUERY']['body']
    assert by_id['DEFECT-CUSTOM-PATCH']['access_existed_before'] is True
    assert by_id['DEFECT-CUSTOM-PATCH']['access_exists_after'] is False
    assert by_id['DEFECT-CLAIM-IDENTITY']['gained_tagged_access'] is True
    assert by_id['DEFECT-CLAIM-ATOMICITY']['linked_despite_error'] is True
    assert by_id['DEFECT-PERSON-DELETE-ACCESS']['tag_deleted'] is True
    assert by_id['DEFECT-PERSON-DELETE-ACCESS']['derived_access_retained'] is True
    assert by_id['DEFECT-NOTIFICATION-VISIBILITY']['notified_about_hidden_moment'] is True
    assert by_id['DEFECT-NOTIFICATION-VISIBILITY']['can_read_referenced_moment'] is False
    assert by_id['DEFECT-DUPLICATE-TAGS']['moment_count_unchanged'] is True
    out = {'scope': 'EX-002 isolated local behavioral probes, not the EX-005 reusable fixture implementation', 'frameworks': {'django': django.get_version(), 'drf': __import__('rest_framework').VERSION}, 'environment': {'database': ':memory:', 'debug': False, 'scheme': 'https', 'host': 'testserver', 'storage': 'temporary local directory', 'sentry': 'disabled', 'push': 'mocked; network transport forbidden', 'production_access': False}, 'source_revision': subprocess.check_output(['git', 'rev-parse', 'HEAD'], text=True).strip(), 'observations': rows}
    Path(args.output).write_text(json.dumps(out, indent=2, default=str) + '\n')
    print(json.dumps({'observed_cases': len(rows), 'historical_defect_cases': sum((r['case_id'].startswith('DEFECT') for r in rows)), 'output': args.output, 'result': 'PASS: current Django characterization, not migration acceptance'}, indent=2))


if __name__ == "__main__":
    main()
