from django.contrib.admin.models import DELETION, LogEntry
from django.contrib.auth import get_user_model
from django.contrib.contenttypes.models import ContentType
from django.test import TestCase
from django.urls import reverse
from rest_framework.authtoken.models import Token, TokenProxy


class TokenAdminPrivacyTests(TestCase):
    def setUp(self):
        self.admin = get_user_model().objects.create_superuser(username="admin", password="password")
        self.owner = get_user_model().objects.create_user(username="owner", password="password")
        self.token = Token.objects.create(user=self.owner)
        self.client.force_login(self.admin)

    def test_inventory_never_displays_key_and_detail_or_delete_is_denied(self):
        response = self.client.get(reverse("admin:authtoken_tokenproxy_changelist"))
        self.assertEqual(response.status_code, 200)
        self.assertContains(response, "owner")
        self.assertNotContains(response, self.token.key)
        for suffix in ("change", "delete"):
            url = reverse("admin:authtoken_tokenproxy_" + suffix, args=[self.owner.pk])
            for method in (self.client.get, self.client.post):
                response = method(url)
                self.assertIn(response.status_code, (403, 404, 405))
                self.assertNotContains(response, self.token.key, status_code=response.status_code)
        self.assertTrue(Token.objects.filter(pk=self.token.key).exists())

    def test_historical_token_log_is_preserved_but_not_rendered(self):
        entries = []
        for model in (Token, TokenProxy):
            content_type = ContentType.objects.get_for_model(model, for_concrete_model=False)
            entries.append(LogEntry.objects.create(user=self.admin, content_type=content_type,
                                                   object_id=self.token.key, object_repr=self.token.key,
                                                   action_flag=DELETION))
        user_type = ContentType.objects.get_for_model(get_user_model())
        LogEntry.objects.create(user=self.admin, content_type=user_type, object_id=str(self.owner.pk),
                                object_repr="ordinary activity", action_flag=DELETION)
        response = self.client.get(reverse("admin:index"))
        self.assertEqual(response.status_code, 200)
        self.assertNotContains(response, self.token.key)
        self.assertContains(response, "ordinary activity")
        for entry in entries:
            entry.refresh_from_db()
            self.assertEqual(entry.object_repr, self.token.key)
            self.assertEqual(entry.object_id, self.token.key)

    def test_user_delete_confirmation_redacts_cascaded_token(self):
        response = self.client.get(reverse("admin:auth_user_delete", args=[self.owner.pk]))
        self.assertEqual(response.status_code, 200)
        self.assertNotContains(response, self.token.key)
        self.assertContains(response, "[authentication token]")
        self.assertTrue(Token.objects.filter(pk=self.token.key).exists())

    def test_bulk_user_delete_confirmation_redacts_cascaded_token(self):
        response = self.client.post(reverse("admin:auth_user_changelist"),
                                    {"action": "delete_selected", "_selected_action": [self.owner.pk]})
        self.assertEqual(response.status_code, 200)
        self.assertNotContains(response, self.token.key)
        self.assertContains(response, "[authentication token]")
        self.assertTrue(Token.objects.filter(pk=self.token.key).exists())
