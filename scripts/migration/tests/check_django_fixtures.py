"""Internal EX-005 fixture validation; not the EX-019 differential runner."""

from contextlib import ExitStack
import base64
import json
from pathlib import Path
import socket
import sys
from unittest.mock import patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import fixtures
import fixture_data as data


def main():
    root = fixtures.safe_path(sys.argv[1])
    fixtures.check(root)
    fixtures.configure_django(root / "django/db.sqlite3", root / "django/media")
    from django.contrib.auth import get_user_model
    from django.contrib.auth.hashers import check_password
    from django.contrib.admin.models import LogEntry
    from django.db import connection, transaction
    from django.test import Client
    from moments.models import Moment, MomentAccess, MomentPerson, Person, Notification
    from moments.notifications import notify_friend_posted
    from rest_framework.authtoken.models import Token

    users = {name: get_user_model().objects.get(pk=pk) for name, pk in data.USER_IDS.items()}
    assert check_password(data.PASSWORD, users["author"].password)
    cases = {c["case_id"]: c for c in json.loads((root / "cases.json").read_text())}
    clients = {name: Client(raise_request_exception=False, HTTP_AUTHORIZATION=f"Token {pk:040x}")
               for name, pk in data.USER_IDS.items()}
    clients["anonymous"] = Client(raise_request_exception=False)
    # The no-token identity remains usable through the documented generic Basic
    # transport; token issuance/revocation cases separately require token denial.
    basic = base64.b64encode(f"fixture-no_token:{data.PASSWORD}".encode()).decode()
    clients["no_token"] = Client(raise_request_exception=False, HTTP_AUTHORIZATION="Basic " + basic)
    matrix = json.loads((root / "access-matrix.json").read_text())
    with ExitStack() as stack:
        stack.enter_context(patch("django.utils.timezone.now", return_value=data.NOW))
        stack.enter_context(patch.object(socket.socket, "connect", side_effect=AssertionError("Network forbidden")))
        stack.enter_context(patch("socket.create_connection", side_effect=AssertionError("Network forbidden")))
        push = stack.enter_context(patch("moments.notifications._send_push"))
        for row in matrix:
            response = clients[row["user"]].get(f"/api/moments/{data.MOMENT_IDS[row['moment']]}/", secure=True)
            expected = 200 if row["legacy_detail_visible"] else (
                403 if row["user"] in {"anonymous", "inactive", "inactive_staff"} else 404)
            assert response.status_code == expected, (row, response.status_code)
            if expected == 200:
                assert response.json()["my_access"] == row["legacy_level"], row
        feed = clients["author"].get('/api/moments/', secure=True).json()
        assert [m["id"] for m in feed] == cases["ORDER-TIES"]["fixture"]["expected_order"]["legacy"]
        custom = next(m for m in feed if m["id"] == 302)
        assert custom["latitude"] == "41.123456" and custom["longitude"] == "-87.123456"
        assert custom["comments_count"] == 2 and custom["reactions_count"] == 2
        caps = clients["author"].get('/api/notifications/', secure=True).json()
        assert len(caps['results']) == 100 and caps['unread_count'] == 70
        assert caps['results'][0]['id'] == 1004 and caps['results'][-1]['id'] == 905
        # Each operation gets the same initial fixture, with rollback even after 500s.
        defect_ids = [name for name in cases if name.startswith('DEFECT-')]
        for case_id in defect_ids:
            spec = cases[case_id]["fixture"]
            with transaction.atomic():
                before_count = Moment.objects.count()
                request = spec["request"]
                kwargs = {"secure": True}
                if request["method"] != "GET":
                    kwargs.update(data=json.dumps(request.get("json", {})), content_type="application/json")
                if "raw_body" in spec:
                    kwargs["data"] = spec["raw_body"]
                response = getattr(clients[spec['actor']], request["method"].lower())(request["path"], **kwargs)
                assert response.status_code == cases[case_id]['legacy_expectation']['http_status'], (case_id, response.status_code)
                if case_id == 'DEFECT-CUSTOM-PATCH':
                    assert not MomentAccess.objects.filter(moment_id=302, user_id=102).exists()
                elif case_id == 'DEFECT-CLAIM-IDENTITY':
                    assert Person.objects.get(pk=205).linked_user_id == 109
                    assert MomentAccess.objects.filter(moment_id=308, user_id=109).exists()
                elif case_id == 'DEFECT-CLAIM-ATOMICITY':
                    assert Person.objects.get(pk=206).linked_user_id == 110
                elif case_id == 'DEFECT-PERSON-DELETE-ACCESS':
                    assert not MomentPerson.objects.filter(moment_id=309).exists()
                    assert MomentAccess.objects.filter(moment_id=309, user_id=104).exists()
                    assert MomentAccess.objects.filter(moment_id=302, user_id=104).exists()
                elif case_id == 'DEFECT-NOTIFICATION-VISIBILITY':
                    assert any(n['moment'] == 301 for n in response.json()['results'])
                    assert clients['friend'].get('/api/moments/301/', secure=True).status_code == 404
                    Notification.objects.filter(pk=801).delete()
                    push.reset_mock()
                    notify_friend_posted(Moment.objects.get(pk=301))
                    assert Notification.objects.filter(user_id=107, moment_id=301).exists()
                    assert push.called  # Captured, never delivered.
                elif case_id == 'DEFECT-DUPLICATE-TAGS':
                    assert Moment.objects.count() == before_count
                elif case_id == 'DEFECT-LOGIN-NONOBJECT':
                    assert not response.cookies
                transaction.set_rollback(True)
        for case_id in ('ADMIN-VIEW-ONLY-PROFILE-ACTION', 'ADMIN-PROFILE-ACTION-ATTRIBUTION',
                        'ADMIN-TOKEN-LIST-CREDENTIAL', 'ADMIN-TOKEN-REVOCATION'):
            with transaction.atomic():
                spec = cases[case_id]['fixture']
                client = Client()
                client.force_login(users[spec['actor']])
                before_logs = LogEntry.objects.count()
                if 'PROFILE-ACTION' in case_id:
                    target = spec['selected_user_ids'][0]
                    response = client.post('/admin/auth/user/', {'action': 'create_missing_person_profiles',
                        '_selected_action': [str(target)], 'index': '0'}, secure=True)
                    assert Person.objects.filter(linked_user_id=target).exists()
                    assert LogEntry.objects.count() == before_logs
                elif case_id == 'ADMIN-TOKEN-LIST-CREDENTIAL':
                    response = client.get('/admin/authtoken/tokenproxy/', secure=True)
                    assert f'{102:040x}' in response.content.decode()
                else:
                    response = client.post('/admin/authtoken/tokenproxy/102/delete/', {'post': 'yes'}, secure=True)
                    assert not Token.objects.filter(user_id=102).exists()
                    assert LogEntry.objects.filter(object_repr=f'{102:040x}').exists()
                assert response.status_code == cases[case_id]['legacy_expectation']['http_status'], case_id
                transaction.set_rollback(True)
    connection.close()
    fixtures.check(root)
    print(json.dumps({'result': 'PASS', 'legacy_detail_matrix': len(matrix),
                      'legacy_defects': len(defect_ids), 'legacy_admin_cases': 4,
                      'scope': 'fixture validation only; no target regressions or full API parity executed'}))


if __name__ == '__main__':
    main()
