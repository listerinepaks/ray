from datetime import date
from unittest.mock import patch

from django.contrib.auth import get_user_model
from django.core.files.storage import default_storage
from rest_framework.test import APITestCase

from moments.models import Moment, MomentAccess, MomentPhoto, Person


class SignedURLAuthorizationTests(APITestCase):
    def setUp(self):
        User = get_user_model()
        self.author = User.objects.create_user(username="synthetic-author")
        self.reader = User.objects.create_user(username="synthetic-reader")
        self.person = Person.objects.create(
            created_by=self.author,
            linked_user=self.author,
            name="Synthetic author",
            profile_photo="people/synthetic-avatar.jpg",
        )
        self.moment = Moment.objects.create(
            author=self.author,
            kind="other",
            date=date(2026, 1, 1),
            visibility_mode="private",
        )
        MomentPhoto.objects.create(
            moment=self.moment,
            image="moments/synthetic-image.jpg",
            thumbnail="moments/thumbnails/synthetic-thumb.jpg",
        )
        self.storage = patch.object(
            default_storage,
            "url",
            side_effect=lambda name: f"https://storage.invalid/{name}?X-Amz-Signature=synthetic",
        )
        self.storage.start()
        self.addCleanup(self.storage.stop)
        self.client.force_authenticate(self.reader)

    def test_moment_photos_require_access_and_stop_issuing_after_revocation(self):
        detail_url = f"/api/moments/{self.moment.id}/"
        photo_url = f"/api/moments/{self.moment.id}/photos/"
        self.assertEqual(self.client.get(detail_url).status_code, 404)
        self.assertIn(self.client.get(photo_url).status_code, (403, 404))
        self.assertEqual(self.client.get("/api/moments/").data, [])
        grant = MomentAccess.objects.create(moment=self.moment, user=self.reader, access_level="view")
        detail = self.client.get(detail_url)
        self.assertEqual(detail.status_code, 200)
        self.assertIn("X-Amz-Signature=synthetic", detail.data["photos"][0]["image"])
        self.assertIn("X-Amz-Signature=synthetic", detail.data["photos"][0]["thumbnail"])
        photos = self.client.get(photo_url)
        self.assertEqual(photos.status_code, 200)
        self.assertEqual(len(photos.data), 1)
        grant.delete()
        self.assertEqual(self.client.get(detail_url).status_code, 404)
        self.assertIn(self.client.get(photo_url).status_code, (403, 404))

    def test_people_list_exposes_profile_photo_without_friendship(self):
        self.assertEqual(self.client.get(f"/api/profile/people/{self.person.id}/").status_code, 404)
        people = self.client.get("/api/people/")
        self.assertEqual(people.status_code, 200)
        person = next(row for row in people.data if row["id"] == self.person.id)
        self.assertIn("X-Amz-Signature=synthetic", person["profile_photo"])

    def test_sharing_users_returns_raw_profile_key(self):
        users = self.client.get("/api/auth/users/")
        self.assertEqual(users.status_code, 200)
        row = next(row for row in users.data["users"] if row["id"] == self.author.id)
        self.assertEqual(row["avatar"], "people/synthetic-avatar.jpg")

    def test_anonymous_requests_cannot_obtain_api_media_urls(self):
        self.client.force_authenticate(user=None)
        for url in ("/api/people/", "/api/auth/users/", "/api/moments/", f"/api/moments/{self.moment.id}/photos/"):
            self.assertIn(self.client.get(url).status_code, (401, 403))
