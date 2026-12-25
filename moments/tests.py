from django.contrib.auth import get_user_model
from unittest.mock import patch
from datetime import date
from django.test import override_settings
from rest_framework import status
from rest_framework.authtoken.models import Token
from rest_framework.test import APITestCase

from .access import sync_moment_access
from .models import Comment, Friendship, Moment, MomentAccess, MomentPerson, Notification, Person
from .notifications import _create_notification, _send_push, notify_friend_posted, notify_mentions
from .serializers import ProfileSerializer
from .user_profiles import ensure_linked_person_for_user


class NotificationPrivacyTests(APITestCase):
    def setUp(self):
        User = get_user_model()
        self.author = User.objects.create_user(username="author", password="password")
        self.recipient = User.objects.create_user(username="recipient", password="password")
        self.moment = Moment.objects.create(author=self.author, kind="other", date=date(2026, 1, 1), visibility_mode="private")
        self.client.force_authenticate(self.recipient)

    def grant(self):
        return MomentAccess.objects.create(moment=self.moment, user=self.recipient, access_level="view")

    def notification(self, **kwargs):
        values = dict(user=self.recipient, actor=self.author, type=Notification.TYPE_FRIEND_POSTED, moment=self.moment)
        values.update(kwargs)
        return Notification.objects.create(**values)

    def test_creation_and_push_use_moment_retrieval_access(self):
        with patch("moments.notifications.send_push_to_user") as push:
            _create_notification(user_id=self.recipient.id, actor_id=self.author.id, moment=self.moment, type=Notification.TYPE_FRIEND_POSTED)
            self.assertFalse(Notification.objects.exists())
            push.assert_not_called()
            grant = self.grant()
            _create_notification(user_id=self.recipient.id, actor_id=self.author.id, moment=self.moment, type=Notification.TYPE_FRIEND_POSTED)
            notification = Notification.objects.get()
            push.assert_called_once()
            push.reset_mock()
            grant.delete()
            _send_push(notification)
            push.assert_not_called()
            _create_notification(user_id=self.recipient.id, actor_id=self.author.id, type=Notification.TYPE_FRIEND_REQUEST_RECEIVED)
            self.assertEqual(Notification.objects.count(), 2)
            push.assert_called_once()

    def test_visibility_changes_counts_read_all_and_preserves_records(self):
        grant = self.grant()
        moment_notice = self.notification()
        ordinary_notice = self.notification(moment=None, type=Notification.TYPE_FRIEND_REQUEST_RECEIVED)
        first = self.client.get("/api/notifications/")
        self.assertEqual(first.status_code, 200)
        self.assertEqual(set(first.data), {"results", "unread_count"})
        self.assertTrue({"id", "type", "user", "actor", "actor_username", "actor_avatar", "moment", "comment", "friendship", "read_at", "created_at"}.issubset(first.data["results"][0]))
        self.assertEqual(first.data["unread_count"], 2)
        self.assertEqual({n["id"] for n in first.data["results"]}, {moment_notice.id, ordinary_notice.id})
        self.assertEqual(self.client.get(f"/api/moments/{self.moment.id}/").status_code, 200)
        grant.delete()
        self.assertEqual(self.client.get(f"/api/moments/{self.moment.id}/").status_code, 404)
        response = self.client.get("/api/notifications/")
        self.assertEqual(response.data["unread_count"], 1)
        self.assertEqual([n["id"] for n in response.data["results"]], [ordinary_notice.id])
        self.assertEqual(self.client.post("/api/notifications/read-all/").status_code, 204)
        ordinary_notice.refresh_from_db()
        moment_notice.refresh_from_db()
        self.assertIsNotNone(ordinary_notice.read_at)
        self.assertIsNone(moment_notice.read_at)
        self.grant()
        self.assertEqual(self.client.get("/api/notifications/").data["unread_count"], 1)
        self.assertEqual(Notification.objects.count(), 2)

    def test_filter_precedes_limit(self):
        ordinary = self.notification(moment=None, type=Notification.TYPE_FRIEND_REQUEST_RECEIVED)
        for _ in range(101):
            self.notification()
        response = self.client.get("/api/notifications/")
        self.assertEqual(response.status_code, 200)
        self.assertEqual([n["id"] for n in response.data["results"]], [ordinary.id])
        self.assertEqual(response.data["unread_count"], 1)

    def test_friend_post_and_mention_require_recipient_access(self):
        Friendship.objects.create(requester=self.author, addressee=self.recipient, status=Friendship.STATUS_ACCEPTED)
        comment = Comment.objects.create(moment=self.moment, author=self.author, text="Hello @recipient")
        with patch("moments.notifications.send_push_to_user") as push:
            notify_friend_posted(self.moment)
            notify_mentions(comment)
            self.assertEqual(Notification.objects.count(), 0)
            push.assert_not_called()
            self.grant()
            notify_friend_posted(self.moment)
            notify_mentions(comment)
            self.assertEqual(set(Notification.objects.values_list("type", flat=True)), {"friend_posted", "mentioned"})
            self.assertEqual(push.call_count, 2)

    def test_author_without_access_row_matches_retrieval(self):
        self.client.force_authenticate(self.author)
        notice = self.notification(user=self.author, actor=self.recipient)
        self.assertEqual(self.client.get(f"/api/moments/{self.moment.id}/").status_code, 404)
        self.assertEqual(self.client.get("/api/notifications/").data["results"], [])
        self.assertTrue(Notification.objects.filter(pk=notice.pk).exists())


class RegistrationTests(APITestCase):
    def test_web_registration_creates_linked_person_and_session(self):
        response = self.client.post(
            "/api/auth/register/",
            {
                "username": "newbie",
                "password": "pw12345",
                "display_name": "New Person",
                "email": "newbie@example.com",
            },
            format="json",
        )

        self.assertEqual(response.status_code, status.HTTP_201_CREATED)
        self.assertEqual(response.json()["username"], "newbie")

        User = get_user_model()
        user = User.objects.get(username="newbie")
        person = Person.objects.get(linked_user=user)
        self.assertEqual(person.created_by, user)
        self.assertEqual(person.name, "New Person")

        me = self.client.get("/api/auth/me/")
        self.assertEqual(me.status_code, status.HTTP_200_OK)
        self.assertEqual(me.data["username"], "newbie")

    def test_token_registration_creates_token_and_linked_person(self):
        response = self.client.post(
            "/api/auth/token/register/",
            {
                "username": "mobile",
                "password": "pw12345",
                "display_name": "Mobile Person",
            },
            format="json",
        )

        self.assertEqual(response.status_code, status.HTTP_201_CREATED)
        self.assertIn("token", response.data)

        User = get_user_model()
        user = User.objects.get(username="mobile")
        self.assertEqual(Person.objects.get(linked_user=user).name, "Mobile Person")

        self.client.credentials(HTTP_AUTHORIZATION=f"Token {response.data['token']}")
        me = self.client.get("/api/auth/me/")
        self.assertEqual(me.status_code, status.HTTP_200_OK)
        self.assertEqual(me.data["username"], "mobile")

    @override_settings(RAY_REGISTRATION_INVITE_CODE="join-ray")
    def test_registration_can_require_invite_code(self):
        response = self.client.post(
            "/api/auth/register/",
            {"username": "blocked", "password": "pw12345", "invite_code": "wrong"},
            format="json",
        )

        self.assertEqual(response.status_code, status.HTTP_400_BAD_REQUEST)
        self.assertIn("invite_code", response.json())

        allowed = self.client.post(
            "/api/auth/register/",
            {"username": "allowed", "password": "pw12345", "invite_code": "join-ray"},
            format="json",
        )
        self.assertEqual(allowed.status_code, status.HTTP_201_CREATED)


class LinkedPersonProfileTests(APITestCase):
    def test_ensure_linked_person_creates_profile_for_user(self):
        User = get_user_model()
        user = User.objects.create_user(
            username="alice",
            password="pw12345",
            first_name="Alice",
            last_name="Wright",
        )

        person, created = ensure_linked_person_for_user(user)

        self.assertTrue(created)
        self.assertEqual(person.linked_user, user)
        self.assertEqual(person.created_by, user)
        self.assertEqual(person.name, "Alice Wright")

        same_person, created_again = ensure_linked_person_for_user(user)
        self.assertFalse(created_again)
        self.assertEqual(same_person, person)

    def test_ensure_linked_person_avoids_duplicate_names_for_same_creator(self):
        User = get_user_model()
        user = User.objects.create_user(
            username="alice",
            password="pw12345",
            first_name="Alice",
            last_name="Wright",
        )
        Person.objects.create(created_by=user, name="Alice Wright")

        person, created = ensure_linked_person_for_user(user)

        self.assertTrue(created)
        self.assertEqual(person.linked_user, user)
        self.assertEqual(person.created_by, user)
        self.assertEqual(person.name, "alice")

    def test_invalid_new_profile_does_not_create_link_or_change_access(self):
        user = get_user_model().objects.create_user(username="unlinked")
        self.client.force_authenticate(user)
        before_people = Person.objects.count()
        before_access = list(MomentAccess.objects.order_by("id").values_list())

        response = self.client.patch("/api/profile/me/", {"display_name": ""}, format="json")

        self.assertEqual(response.status_code, status.HTTP_400_BAD_REQUEST)
        self.assertEqual(Person.objects.count(), before_people)
        self.assertFalse(Person.objects.filter(linked_user=user).exists())
        self.assertEqual(list(MomentAccess.objects.order_by("id").values_list()), before_access)

    def test_new_profile_and_existing_profile_edit_work_without_access_changes(self):
        user = get_user_model().objects.create_user(username="unlinked")
        self.client.force_authenticate(user)
        before_access = list(MomentAccess.objects.order_by("id").values_list())

        response = self.client.patch("/api/profile/me/", {"display_name": "New name"}, format="json")
        self.assertEqual(response.status_code, status.HTTP_200_OK)
        person = Person.objects.get(linked_user=user)
        self.assertEqual(person.name, "New name")
        self.assertEqual(person.created_by, user)

        response = self.client.patch("/api/profile/me/", {"person_id": person.id, "display_name": "Edited"}, format="json")
        self.assertEqual(response.status_code, status.HTTP_200_OK)
        person.refresh_from_db()
        self.assertEqual(person.name, "Edited")
        invalid = self.client.patch("/api/profile/me/", {"display_name": ""}, format="json")
        self.assertEqual(invalid.status_code, status.HTTP_400_BAD_REQUEST)
        person.refresh_from_db()
        self.assertEqual(person.name, "Edited")
        self.assertEqual(list(MomentAccess.objects.order_by("id").values_list()), before_access)

    def test_failure_after_profile_save_rolls_back_identity_creation(self):
        user = get_user_model().objects.create_user(username="unlinked")
        self.client.force_authenticate(user)
        original_update = ProfileSerializer.update

        def save_then_fail(serializer, instance, data):
            original_update(serializer, instance, data)
            raise RuntimeError("synthetic failure")

        with patch.object(ProfileSerializer, "update", save_then_fail):
            with self.assertRaisesMessage(RuntimeError, "synthetic failure"):
                self.client.patch("/api/profile/me/", {"display_name": "New name"}, format="json")
        self.assertFalse(Person.objects.filter(linked_user=user).exists())


class FriendshipAndAccessTests(APITestCase):
    def setUp(self):
        User = get_user_model()
        self.author = User.objects.create_user(username="author", password="pw12345")
        self.wife = User.objects.create_user(username="wife", password="pw12345")
        self.daughter = User.objects.create_user(username="daughter", password="pw12345")

    def test_unapproved_claim_preserves_person_and_tagged_access(self):
        wife_person = Person.objects.create(created_by=self.author, name="Wife")
        daughter_person = Person.objects.create(
            created_by=self.author,
            name="Daughter",
            linked_user=self.daughter,
        )
        moment = Moment.objects.create(
            author=self.author,
            kind=Moment.KIND_SUNRISE,
            date="2026-04-22",
            visibility_mode=Moment.VISIBILITY_TAGGED,
            title="Family sunrise",
        )
        MomentPerson.objects.create(moment=moment, person=wife_person)
        MomentPerson.objects.create(moment=moment, person=daughter_person)
        sync_moment_access(moment)
        before_access = list(MomentAccess.objects.order_by("id").values_list())

        self.client.force_authenticate(self.wife)
        pre = self.client.get("/api/moments/")
        self.assertEqual(pre.status_code, status.HTTP_200_OK)
        self.assertEqual(len(pre.data), 0)

        claim = self.client.patch("/api/profile/me/", {"person_id": wife_person.id}, format="json")
        self.assertEqual(claim.status_code, status.HTTP_400_BAD_REQUEST)
        wife_person.refresh_from_db()
        self.assertIsNone(wife_person.linked_user_id)
        self.assertFalse(Person.objects.filter(linked_user=self.wife).exists())
        self.assertEqual(list(MomentAccess.objects.order_by("id").values_list()), before_access)

        post = self.client.get("/api/moments/")
        self.assertEqual(post.status_code, status.HTTP_200_OK)
        self.assertEqual(len(post.data), 0)

    def test_rejected_claim_with_invalid_profile_data_has_no_side_effects(self):
        person = Person.objects.create(created_by=self.author, name="Unlinked person")
        before_access = list(MomentAccess.objects.order_by("id").values_list())
        self.client.force_authenticate(self.wife)

        response = self.client.patch(
            "/api/profile/me/", {"person_id": person.id, "display_name": ""}, format="json"
        )

        self.assertEqual(response.status_code, status.HTTP_400_BAD_REQUEST)
        person.refresh_from_db()
        self.assertIsNone(person.linked_user_id)
        self.assertEqual(person.name, "Unlinked person")
        self.assertFalse(Person.objects.filter(linked_user=self.wife).exists())
        self.assertEqual(list(MomentAccess.objects.order_by("id").values_list()), before_access)

    def test_claim_is_denied_even_for_a_person_created_by_requesting_user(self):
        person = Person.objects.create(created_by=self.wife, name="Someone else")
        self.client.force_authenticate(self.wife)

        response = self.client.patch("/api/profile/me/", {"person_id": person.id}, format="multipart")

        self.assertEqual(response.status_code, status.HTTP_400_BAD_REQUEST)
        self.assertIn("temporarily unavailable", str(response.data["person_id"][0]))
        self.assertIn("Contact the Ray administrator", str(response.data["person_id"][0]))
        person.refresh_from_db()
        self.assertIsNone(person.linked_user_id)
        self.assertFalse(Person.objects.filter(linked_user=self.wife).exists())

    def test_token_authenticated_claims_have_uniform_denial(self):
        person = Person.objects.create(created_by=self.author, name="Unlinked person")
        token = Token.objects.create(user=self.wife)
        self.client.credentials(HTTP_AUTHORIZATION=f"Token {token.key}")

        existing = self.client.patch("/api/profile/me/", {"person_id": person.id}, format="json")
        missing = self.client.patch("/api/profile/me/", {"person_id": person.id + 10000}, format="json")

        self.assertEqual(existing.status_code, status.HTTP_400_BAD_REQUEST)
        self.assertEqual(missing.status_code, status.HTTP_400_BAD_REQUEST)
        self.assertEqual(existing.data, missing.data)
        person.refresh_from_db()
        self.assertIsNone(person.linked_user_id)
        self.assertFalse(Person.objects.filter(linked_user=self.wife).exists())

    def test_linked_user_cannot_replace_profile_with_another(self):
        own = Person.objects.create(created_by=self.wife, name="Own profile", linked_user=self.wife)
        other = Person.objects.create(created_by=self.author, name="Unlinked person")
        self.client.force_authenticate(self.wife)

        response = self.client.patch(
            "/api/profile/me/", {"person_id": other.id, "display_name": "Changed"}, format="json"
        )

        self.assertEqual(response.status_code, status.HTTP_400_BAD_REQUEST)
        own.refresh_from_db()
        other.refresh_from_db()
        self.assertEqual(own.name, "Own profile")
        self.assertIsNone(other.linked_user_id)

    def test_friend_request_accept_and_friends_visibility(self):
        self.client.force_authenticate(self.author)
        req = self.client.post("/api/friends/requests/", {"user_id": self.wife.id}, format="json")
        self.assertEqual(req.status_code, status.HTTP_201_CREATED)

        self.client.force_authenticate(self.wife)
        listing = self.client.get("/api/friends/")
        self.assertEqual(listing.status_code, status.HTTP_200_OK)
        self.assertEqual(len(listing.data["pending_incoming"]), 1)

        friendship_id = listing.data["pending_incoming"][0]["id"]
        accept = self.client.post(f"/api/friends/requests/{friendship_id}/accept/", format="json")
        self.assertEqual(accept.status_code, status.HTTP_200_OK)
        self.assertEqual(accept.data["status"], Friendship.STATUS_ACCEPTED)

        self.client.force_authenticate(self.author)
        friends_moment = Moment.objects.create(
            author=self.author,
            kind=Moment.KIND_SUNSET,
            date="2026-04-22",
            visibility_mode=Moment.VISIBILITY_FRIENDS,
            title="Friends-only sunset",
        )
        sync_moment_access(friends_moment)

        self.client.force_authenticate(self.wife)
        before_remove = self.client.get("/api/moments/")
        self.assertEqual(before_remove.status_code, status.HTTP_200_OK)
        self.assertEqual([m["id"] for m in before_remove.data], [friends_moment.id])

        remove = self.client.delete(f"/api/friends/{self.author.id}/")
        self.assertEqual(remove.status_code, status.HTTP_204_NO_CONTENT)

        after_remove = self.client.get("/api/moments/")
        self.assertEqual(after_remove.status_code, status.HTTP_200_OK)
        self.assertEqual(len(after_remove.data), 0)

    def test_friend_accept_backfills_friends_moments_created_before_friendship(self):
        """Friends visibility is enforced via MomentAccess; accepting friendship must resync."""
        self.client.force_authenticate(self.author)
        friends_moment = Moment.objects.create(
            author=self.author,
            kind=Moment.KIND_SUNRISE,
            date="2026-04-22",
            visibility_mode=Moment.VISIBILITY_FRIENDS,
            title="Already friends-only",
        )
        sync_moment_access(friends_moment)

        self.client.force_authenticate(self.wife)
        self.assertEqual(len(self.client.get("/api/moments/").data), 0)

        self.client.force_authenticate(self.author)
        self.client.post("/api/friends/requests/", {"user_id": self.wife.id}, format="json")
        self.client.force_authenticate(self.wife)
        listing = self.client.get("/api/friends/")
        friendship_id = listing.data["pending_incoming"][0]["id"]
        accept = self.client.post(f"/api/friends/requests/{friendship_id}/accept/", format="json")
        self.assertEqual(accept.status_code, status.HTTP_200_OK)

        self.client.force_authenticate(self.wife)
        after = self.client.get("/api/moments/")
        self.assertEqual(after.status_code, status.HTTP_200_OK)
        self.assertEqual([m["id"] for m in after.data], [friends_moment.id])
