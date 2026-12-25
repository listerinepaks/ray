from types import SimpleNamespace
from unittest.mock import Mock, patch

from django.contrib import admin
from django.contrib.admin.models import ADDITION, LogEntry
from django.contrib.auth import get_user_model
from django.contrib.auth.models import Permission
from django.contrib.contenttypes.models import ContentType
from django.core.exceptions import PermissionDenied
from django.test import RequestFactory, TestCase
from django.urls import reverse

from .admin import RayUserAdmin, create_missing_person_profiles
from .models import Person


class PersonAdminPermissionTests(TestCase):
    def setUp(self):
        user_model = get_user_model()
        self.actor = user_model.objects.create_user(username="operator", password="password", is_staff=True)
        self.target = user_model.objects.create_user(username="target", password="password")
        self.person = Person.objects.create(created_by=self.target, name="Existing")
        self.client.force_login(self.actor)
        self.user_admin = admin.site.get_model_admin(user_model)

    def grant(self, *permissions):
        for app, codename in permissions:
            self.actor.user_permissions.add(Permission.objects.get(content_type__app_label=app, codename=codename))
        self.actor = get_user_model().objects.get(pk=self.actor.pk)
        self.client.force_login(self.actor)

    def request(self):
        request = RequestFactory().post("/")
        request.user = self.actor
        return request

    def assert_person_addition_logged(self, person):
        content_type = ContentType.objects.get_for_model(Person)
        self.assertTrue(LogEntry.objects.filter(user=self.actor, content_type=content_type,
                                               object_id=str(person.pk), action_flag=ADDITION).exists())

    def test_view_only_staff_cannot_create_or_modify_person_or_use_profile_action(self):
        self.grant(("auth", "view_user"), ("moments", "view_person"))
        action = self.client.post(reverse("admin:auth_user_changelist"),
                                  {"action": "create_missing_person_profiles", "_selected_action": [self.target.pk]})
        self.assertEqual(action.status_code, 200)
        self.assertFalse(Person.objects.filter(linked_user=self.target).exists())
        with self.assertRaises(PermissionDenied):
            create_missing_person_profiles(self.user_admin, self.request(), get_user_model().objects.filter(pk=self.target.pk))
        self.assertEqual(self.client.post(reverse("admin:moments_person_add"), {"name": "Unauthorized"}).status_code, 403)
        self.assertEqual(self.client.post(reverse("admin:moments_person_change", args=[self.person.pk]),
                                          {"name": "Unauthorized"}).status_code, 403)
        self.assertEqual(self.client.post(reverse("admin:auth_user_change", args=[self.target.pk]),
                                          {"username": "Unauthorized"}).status_code, 403)
        self.target.refresh_from_db()
        self.assertEqual(self.target.username, "target")
        self.person.refresh_from_db()
        self.assertEqual(self.person.name, "Existing")

    def test_action_requires_both_user_change_and_person_add_permissions(self):
        self.grant(("auth", "change_user"))
        with self.assertRaises(PermissionDenied):
            create_missing_person_profiles(self.user_admin, self.request(), get_user_model().objects.filter(pk=self.target.pk))
        self.assertFalse(Person.objects.filter(linked_user=self.target).exists())
        self.grant(("moments", "add_person"))
        response = self.client.post(reverse("admin:auth_user_changelist"),
                                    {"action": "create_missing_person_profiles", "_selected_action": [self.target.pk]})
        self.assertEqual(response.status_code, 302)
        person = Person.objects.get(linked_user=self.target)
        self.assertEqual(person.created_by, self.target)
        self.assert_person_addition_logged(person)

    def test_person_add_without_user_change_cannot_run_profile_action(self):
        self.grant(("moments", "add_person"))
        with self.assertRaises(PermissionDenied):
            create_missing_person_profiles(self.user_admin, self.request(), get_user_model().objects.filter(pk=self.target.pk))
        self.assertFalse(Person.objects.filter(linked_user=self.target).exists())

    def test_authorized_direct_person_creation_is_attributed(self):
        self.grant(("moments", "add_person"))
        response = self.client.post(reverse("admin:moments_person_add"),
                                    {"name": "Standalone", "created_by": self.actor.pk, "note": ""})
        self.assertEqual(response.status_code, 302)
        person = Person.objects.get(name="Standalone")
        self.assertEqual(person.created_by, self.actor)
        self.assert_person_addition_logged(person)

    def test_action_rolls_back_creation_if_audit_fails(self):
        self.grant(("auth", "change_user"), ("moments", "add_person"))
        with patch.object(admin.site.get_model_admin(Person), "log_addition", side_effect=RuntimeError("audit failed")):
            with self.assertRaises(RuntimeError):
                create_missing_person_profiles(self.user_admin, self.request(), get_user_model().objects.filter(pk=self.target.pk))
        self.assertFalse(Person.objects.filter(linked_user=self.target).exists())

    def test_implicit_creation_requires_person_permission_and_is_attributed(self):
        form = SimpleNamespace(instance=self.target)
        with patch("django.contrib.auth.admin.UserAdmin.save_related"):
            self.user_admin.save_related(self.request(), form, [], True)
            self.assertFalse(Person.objects.filter(linked_user=self.target).exists())
            self.grant(("moments", "add_person"))
            self.user_admin.save_related(self.request(), form, [], True)
        person = Person.objects.get(linked_user=self.target)
        self.assertEqual(person.created_by, self.target)
        self.assert_person_addition_logged(person)

    def test_inline_creation_and_modification_require_permissions_and_creation_is_attributed(self):
        form = SimpleNamespace(instance=self.target)
        new_person = Person(name="Inline")
        formset = SimpleNamespace(model=Person, save=Mock(return_value=[new_person]), save_m2m=Mock())
        with self.assertRaises(PermissionDenied):
            self.user_admin.save_formset(self.request(), form, formset, True)
        self.assertFalse(Person.objects.filter(name="Inline").exists())
        self.grant(("moments", "add_person"))
        self.user_admin.save_formset(self.request(), form, formset, True)
        self.assert_person_addition_logged(new_person)
        self.person.name = "Modified"
        formset = SimpleNamespace(model=Person, save=Mock(return_value=[self.person]), save_m2m=Mock())
        with self.assertRaises(PermissionDenied):
            self.user_admin.save_formset(self.request(), form, formset, True)
        self.person.refresh_from_db()
        self.assertEqual(self.person.name, "Existing")
        self.grant(("moments", "change_person"))
        new_person.name = "Authorized update"
        formset = SimpleNamespace(model=Person, save=Mock(return_value=[new_person]), save_m2m=Mock())
        self.user_admin.save_formset(self.request(), form, formset, True)
        new_person.refresh_from_db()
        self.assertEqual(new_person.name, "Authorized update")

    def test_inline_creation_rolls_back_if_audit_fails(self):
        self.grant(("moments", "add_person"))
        form = SimpleNamespace(instance=self.target)
        formset = SimpleNamespace(model=Person, save=Mock(return_value=[Person(name="Inline")]), save_m2m=Mock())
        with patch.object(admin.site.get_model_admin(Person), "log_addition", side_effect=RuntimeError("audit failed")):
            with self.assertRaises(RuntimeError):
                self.user_admin.save_formset(self.request(), form, formset, True)
        self.assertFalse(Person.objects.filter(linked_user=self.target).exists())
