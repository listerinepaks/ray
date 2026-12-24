"""EX-003 current-admin characterization, including known security gaps.

This is not a Go acceptance suite. No production database or remote service is
used. Token values are synthetic and excluded from all output; only booleans
record whether current admin pages/history expose them.
"""

def main():
    import os
    os.environ.update(DJANGO_SETTINGS_MODULE='config.settings', DJANGO_DEBUG='0', DJANGO_SECRET_KEY='synthetic-admin-inventory-only', SENTRY_DSN='', DJANGO_STORAGE_BACKEND='', SENTRY_TRIGGER_ENABLED='0')
    import sys
    from pathlib import Path
    import argparse
    parser = argparse.ArgumentParser(description='EX-003 isolated Django admin characterization; in-memory database only.')
    parser.add_argument('--output', default='/tmp/ray-admin-behavior.json')
    args = parser.parse_args()
    sys.path.insert(0, str(Path(__file__).resolve().parents[2]))
    import json, tempfile
    from pathlib import Path
    from django.conf import settings
    settings.DATABASES = {'default': {'ENGINE': 'django.db.backends.sqlite3', 'NAME': ':memory:'}}
    settings.ALLOWED_HOSTS = ['testserver']
    settings.LOGGING = {'version': 1, 'disable_existing_loggers': True}
    import django
    django.setup()
    from django.core.management import call_command
    from django.test import Client
    from django.contrib.auth import get_user_model
    from django.contrib.auth.models import Permission
    from django.contrib.admin.models import LogEntry
    from rest_framework.authtoken.models import Token
    from moments.models import Person

    def inspect_resource_permissions():
        from types import SimpleNamespace
        from django.contrib import admin

        class Principal:
            def __init__(self, active=True, staff=True, permissions=()):
                self.is_active = active
                self.is_staff = staff
                self.is_superuser = False
                self.permissions = set(permissions)

            def has_perm(self, permission):
                return permission in self.permissions

        inventory = {'admission': [], 'models': []}
        for active, staff_flag in [(False, False), (False, True), (True, False), (True, True)]:
            request = SimpleNamespace(user=Principal(active, staff_flag), GET={})
            allowed = admin.site.has_permission(request)
            assert allowed == (active and staff_flag)
            inventory['admission'].append({'active': active, 'staff': staff_flag, 'allowed': allowed})
        for model, model_admin in admin.site._registry.items():
            app, name = model._meta.app_label, model._meta.model_name
            all_permissions = {f'{app}.{op}_{name}' for op in ('view', 'add', 'change', 'delete')}
            request = SimpleNamespace(user=Principal(permissions=all_permissions), GET={})
            row = {
                'model': model._meta.label,
                'model_name': name,
                'permission_prefix': app + '.',
                'display': list(model_admin.get_list_display(request)),
                'search_fields': list(model_admin.search_fields),
                'filters': list(model_admin.list_filter),
                'actions': list(model_admin.get_actions(request)),
                'fields': model_admin.fields,
                'readonly_fields': list(model_admin.readonly_fields),
                'list_per_page': model_admin.list_per_page,
                'inlines': [inline.__name__ for inline in model_admin.inlines],
                'permission_probes': [],
            }
            for grant in (None, 'view', 'change', 'add', 'delete'):
                permissions = [] if grant is None else [f'{app}.{grant}_{name}']
                request = SimpleNamespace(user=Principal(permissions=permissions), GET={})
                observed = {
                    'grant': grant,
                    'view': model_admin.has_view_permission(request),
                    'add': model_admin.has_add_permission(request),
                    'change': model_admin.has_change_permission(request),
                    'delete': model_admin.has_delete_permission(request),
                    'actions': list(model_admin.get_actions(request)),
                }
                assert observed['view'] == (grant in ('view', 'change'))
                for operation in ('add', 'change', 'delete'):
                    assert observed[operation] == (grant == operation)
                if name == 'tokenproxy':
                    assert observed['actions'] == []
                else:
                    assert ('delete_selected' in observed['actions']) == (grant == 'delete')
                if model._meta.label == 'auth.User':
                    # Characterize the current gap, not the required target policy.
                    assert 'create_missing_person_profiles' in observed['actions']
                row['permission_probes'].append(observed)
            inventory['models'].append(row)
        return inventory
    with tempfile.TemporaryDirectory(prefix='ray-admin-inventory-') as media:
        settings.MEDIA_ROOT = media
        call_command('migrate', verbosity=0, interactive=False)
        User = get_user_model()
        staff = User.objects.create(username='inventory-staff', is_active=True, is_staff=True)
        target = User.objects.create(username='inventory-target')
        staff.user_permissions.add(Permission.objects.get(content_type__app_label='auth', codename='view_user'))
        client = Client()
        client.force_login(staff)
        response = client.post('/admin/auth/user/', {'action': 'create_missing_person_profiles', '_selected_action': [str(target.pk)], 'index': '0'}, secure=True)
        result = {'behavior': []}
        result['behavior'].append({'case_id': 'ADMIN-VIEW-ONLY-PROFILE-ACTION', 'status': response.status_code, 'precondition': 'active staff with auth.view_user only; target has no linked Person', 'profile_created': Person.objects.filter(linked_user=target).exists(), 'change_permission': staff.has_perm('auth.change_user'), 'change_log_count': LogEntry.objects.count()})
        assert response.status_code == 302 and result['behavior'][-1]['profile_created'] and (not result['behavior'][-1]['change_permission'])
        assert LogEntry.objects.count() == 0
        second = User.objects.create(username='inventory-second')
        staff.user_permissions.add(Permission.objects.get(content_type__app_label='auth', codename='change_user'))
        response = client.post('/admin/auth/user/', {'action': 'create_missing_person_profiles', '_selected_action': [str(second.pk)], 'index': '0'}, secure=True)
        result['behavior'].append({'case_id': 'ADMIN-PROFILE-ACTION-ATTRIBUTION', 'status': response.status_code, 'precondition': 'staff with auth.view_user and auth.change_user; second target has no linked Person', 'profile_created': Person.objects.filter(linked_user=second).exists(), 'change_log_count': LogEntry.objects.count()})
        assert response.status_code == 302 and result['behavior'][-1]['profile_created'] and (LogEntry.objects.count() == 0)
        token = Token.objects.create(user=target)
        token_key = token.key
        staff.user_permissions.add(Permission.objects.get(content_type__app_label='authtoken', codename='view_tokenproxy'))
        response = client.get('/admin/authtoken/tokenproxy/', secure=True)
        result['behavior'].append({'case_id': 'ADMIN-TOKEN-LIST-CREDENTIAL', 'status': response.status_code, 'precondition': 'staff has authtoken.view_tokenproxy', 'contains_full_token': token_key in response.content.decode()})
        assert response.status_code == 200 and result['behavior'][-1]['contains_full_token']
        staff.user_permissions.add(Permission.objects.get(content_type__app_label='authtoken', codename='delete_tokenproxy'))
        response = client.post(f'/admin/authtoken/tokenproxy/{target.pk}/delete/', {'post': 'yes'}, secure=True)
        result['behavior'].append({'case_id': 'ADMIN-TOKEN-REVOCATION', 'status': response.status_code, 'precondition': 'staff has authtoken.delete_tokenproxy; path uses user id', 'token_exists_after': Token.objects.filter(user=target).exists(), 'log_includes_token': LogEntry.objects.filter(object_repr__contains=token_key).exists()})
        assert response.status_code == 302 and (not result['behavior'][-1]['token_exists_after'])
        assert result['behavior'][-1]['log_includes_token']
        result['environment'] = {'database': ':memory:', 'media': 'temporary', 'client': 'Django test client, HTTPS flag; no real browser or nginx', 'production_access': False, 'sentry': 'disabled', 'tokens': 'synthetic values omitted from output'}
        import subprocess
        result.update({
            'schema_version': 1,
            'source_revision': subprocess.check_output(['git', 'rev-parse', 'HEAD'], text=True).strip(),
            'frameworks': {'django': django.get_version(), 'drf': __import__('rest_framework').VERSION},
            'method_probes': inspect_resource_permissions(),
            'source_scope': 'Local installed admin method probes and four isolated HTTP/state cases; no production assessment.',
        })
        Path(args.output).write_text(json.dumps(result, indent=2) + '\n')
        print(json.dumps({'result': 'PASS: current admin characterization, not target acceptance', 'observed_cases': len(result['behavior']), 'permission_method_combinations': 44, 'output': args.output}, indent=2))


if __name__ == "__main__":
    main()
