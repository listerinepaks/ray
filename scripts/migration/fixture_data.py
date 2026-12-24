"""Synthetic EX-005 records. No production data, storage or delivery calls."""

from datetime import date, datetime, timedelta, timezone
from decimal import Decimal
from pathlib import Path
import struct
import zlib

NOW = datetime(2026, 12, 23, 12, tzinfo=timezone.utc)
PASSWORD = "ray-fixture-only-password"
USER_NAMES = (
    "author", "viewer", "commenter", "editor", "outsider", "inactive",
    "friend", "pending", "claimant", "failed_claimant", "staff_viewer",
    "staff_editor", "token_operator", "superuser", "demoted", "inactive_staff",
    "admin_target", "admin_target_two", "no_token",
)
USER_IDS = {name: 101 + i for i, name in enumerate(USER_NAMES)}
PEOPLE = {
    "viewer": (201, "Viewer", "viewer"),
    "author": (202, "Author", "author"),
    "commenter": (203, "Commenter", "commenter"),
    "friend": (204, "Friend", "friend"),
    "unlinked": (205, "Unlinked", None),
    "invalid_claim": (206, "Invalid claim", None),
    "delete_link": (207, "Delete linked editor", "editor"),
}
MOMENT_IDS = dict(zip(
    ("private", "custom", "tagged", "friends", "lookahead", "friend_history",
     "missing_author_acl", "claim_tagged", "delete_tagged", "tie_low", "tie_high",
     "tie_null"), range(301, 313), strict=True))


def identities():
    return {
        "users": {name: {"id": pk, "username": "fixture-" + name,
                         "token": f"{pk:040x}" if name != "no_token" else None}
                  for name, pk in USER_IDS.items()},
        "people": {name: {"id": value[0]} for name, value in PEOPLE.items()},
        "moments": {name: {"id": pk} for name, pk in MOMENT_IDS.items()},
        "friendships": {"accepted": {"id": 401}, "pending_outgoing": {"id": 402},
                        "reciprocal": {"id": 403}},
        "comments": {"custom": {"id": 501}, "editor": {"id": 502}, "private": {"id": 503}},
        "reactions": {"heart": {"id": 601}, "glow": {"id": 602}},
        "photos": {"custom": {"id": 701}, "second": {"id": 702}, "private": {"id": 703}},
        "notifications": {"hidden_reference": {"id": 801}},
        "push_devices": {"viewer": {"id": 1201}},
        "logs": {"historical_token": {"id": 1301}},
    }


def expected_grants():
    """Independent data specification, deliberately not sync_moment_access()."""
    grants = {name: {"author": "edit"} for name in MOMENT_IDS}
    grants["custom"].update(viewer="view", commenter="comment", editor="edit", inactive="view", friend="view")
    grants["tagged"].update(viewer="comment")
    grants["friends"].update(friend="comment")
    grants["lookahead"].update(viewer="view", editor="edit")
    grants["friend_history"] = {"friend": "edit", "author": "comment"}
    grants["missing_author_acl"] = {}
    grants["delete_tagged"].update(editor="comment")
    return grants


def access_matrix():
    grants = expected_grants()
    matrix = []
    for moment, rows in grants.items():
        author = "friend" if moment == "friend_history" else "author"
        for user in ("anonymous", *USER_NAMES):
            active = user not in {"anonymous", "inactive", "inactive_staff"}
            legacy = rows.get(user) if active else None
            target = "edit" if active and user == author else legacy
            matrix.append({
                "moment": moment, "user": user,
                "legacy_level": legacy, "target_level": target,
                "legacy_detail_visible": legacy is not None,
                "target_detail_visible": target is not None,
                "target_can_comment": target in {"comment", "edit"},
                "target_can_edit": target == "edit",
                "intentional_difference": "DEFECT-AUTHOR-ACCESS-ROW" if target != legacy else None,
            })
    return matrix


def media_files(root):
    from PIL import Image, ImageOps
    root = Path(root)
    for name, color, size, orientation in (
        ("moments/fixture-original.jpg", (160, 20, 30), (24, 12), None),
        ("moments/fixture-rotated.jpg", (20, 30, 160), (24, 12), 6),
        ("moments/fixture-private.jpg", (30, 160, 20), (12, 12), None),
        ("people/fixture-profile.jpg", (120, 80, 20), (10, 10), None),
    ):
        path = root / name
        path.parent.mkdir(parents=True, exist_ok=True)
        image = Image.new("RGB", size, color)
        # Asymmetric mark makes EXIF orientation observable.
        image.putpixel((0, 0), (255, 255, 255))
        exif = Image.Exif()
        if orientation:
            exif[274] = orientation
        image.save(path, format="JPEG", quality=85, exif=exif)
        if name.startswith("moments/"):
            with Image.open(path) as original:
                thumbnail = ImageOps.exif_transpose(original)
                thumbnail.thumbnail((600, 600))
                dest = root / "moments/thumbnails" / path.name
                dest.parent.mkdir(parents=True, exist_ok=True)
                thumbnail.save(dest, format="JPEG", quality=85)
    uploads = root / "uploads"
    uploads.mkdir()
    Image.new("RGBA", (16, 8), (20, 80, 120, 128)).save(uploads / "alpha.png")
    (uploads / "invalid.jpg").write_bytes(b"synthetic invalid image; not JPEG\n")
    # A huge dimension header, not a huge allocated image; exercises Pillow's guard.
    header = struct.pack(">IIBBBBB", 100000, 100000, 8, 2, 0, 0, 0)
    chunk = b"IHDR" + header
    (uploads / "oversized.png").write_bytes(
        b"\x89PNG\r\n\x1a\n" + struct.pack(">I", len(header)) + chunk
        + struct.pack(">I", zlib.crc32(chunk))
        + b"\x00\x00\x00\x00IEND\xaeB`\x82")


def populate():
    from django.contrib.auth import get_user_model
    from django.contrib.auth.hashers import make_password
    from django.contrib.auth.models import Group, Permission
    from django.contrib.admin.models import LogEntry, DELETION
    from django.contrib.contenttypes.models import ContentType
    from rest_framework.authtoken.models import Token
    from moments.models import (
        Person, Moment, MomentPerson, MomentAccess, Friendship, Comment,
        Reaction, MomentPhoto, Notification, PushDevice,
    )
    User = get_user_model()
    password = make_password(PASSWORD, salt="rayfixtureEX005fixedsalt", hasher="pbkdf2_sha256")
    users = {}
    for name, pk in USER_IDS.items():
        users[name] = User.objects.create(
            id=pk, username="fixture-" + name, email=name + "@example.invalid",
            password=password, date_joined=NOW, last_login=None,
            is_active=name not in {"inactive", "inactive_staff"},
            is_staff=name in {"staff_viewer", "staff_editor", "token_operator", "superuser", "inactive_staff"},
            is_superuser=name == "superuser",
        )
        if name != "no_token":
            Token.objects.create(user=users[name], key=f"{pk:040x}")
    viewer = Group.objects.create(id=51, name="Fixture user viewers")
    editor = Group.objects.create(id=52, name="Fixture user editors")
    viewer.permissions.add(Permission.objects.get(content_type__app_label="auth", codename="view_user"))
    editor.permissions.add(*Permission.objects.filter(content_type__app_label="auth", codename__in=["view_user", "change_user"]))
    users["staff_viewer"].groups.add(viewer)
    users["staff_editor"].groups.add(editor)
    users["author"].groups.add(editor, viewer)  # names must serialize in sorted order
    users["token_operator"].user_permissions.add(*Permission.objects.filter(
        content_type__app_label="authtoken", codename__in=["view_tokenproxy", "delete_tokenproxy"]))
    for name, (pk, label, linked) in PEOPLE.items():
        Person.objects.create(id=pk, created_by=users["author"], name=label,
                              linked_user=users[linked] if linked else None,
                              note="Synthetic profile" if name == "viewer" else "",
                              profile_photo="people/fixture-profile.jpg" if name == "viewer" else "")
    moments = []
    for name, pk in MOMENT_IDS.items():
        extras = {}
        visibility = name if name in {"private", "custom", "tagged", "friends"} else "private"
        if name in {"claim_tagged", "delete_tagged"}:
            visibility = "tagged"
        if name == "custom":
            extras.update(latitude=Decimal("41.123456"), longitude=Decimal("-87.123456"),
                          observed_at=NOW, calculated_light_at=NOW - timedelta(hours=1),
                          location_name="Synthetic shore", bible_verse="Synthetic fixture text")
        if name == "lookahead":
            visibility = "custom"
            extras.update(moment_type="looking_ahead", reflection="Keep this original note")
        if name == "friend_history":
            visibility = "friends"
        if name in {"tie_low", "tie_high"}:
            extras["observed_at"] = NOW
        moments.append(Moment(id=pk, author=users["friend" if name == "friend_history" else "author"],
                              kind="sunset" if name == "lookahead" else "other",
                              date=date(2026, 12, 24) if name == "lookahead" else date(2026, 12, 20),
                              title="Fixture " + name, visibility_mode=visibility, **extras))
    # Bulk creation preserves deliberately specified nullable/calculated legacy fields.
    # No solar/domain mutation or notification function runs in this data builder.
    Moment.objects.bulk_create(moments)
    for pk, moment, person in ((211, "custom", "viewer"), (212, "tagged", "viewer"),
                               (213, "claim_tagged", "unlinked"), (214, "delete_tagged", "delete_link")):
        MomentPerson.objects.create(id=pk, moment_id=MOMENT_IDS[moment], person_id=PEOPLE[person][0])
    pk = 1501
    for moment, grants in expected_grants().items():
        for user, level in grants.items():
            MomentAccess.objects.create(id=pk, moment_id=MOMENT_IDS[moment], user=users[user],
                                        access_level=level, granted_by=users["author"])
            pk += 1
    for pk, requester, addressee, status in (
        (401, "author", "friend", "accepted"), (402, "author", "pending", "pending"),
        (403, "outsider", "author", "pending"),
    ):
        Friendship.objects.create(id=pk, requester=users[requester], addressee=users[addressee],
                                  status=status, accepted_at=NOW if status == "accepted" else None)
    for pk, moment, author in ((501, "custom", "commenter"), (502, "custom", "editor"), (503, "private", "author")):
        Comment.objects.create(id=pk, moment_id=MOMENT_IDS[moment], author=users[author], text=f"Synthetic comment {pk}")
    for pk, user, kind in ((601, "commenter", "heart"), (602, "editor", "glow")):
        Reaction.objects.create(id=pk, moment_id=MOMENT_IDS["custom"], user=users[user], type=kind)
    for pk, moment, image in ((701, "custom", "original"), (702, "custom", "rotated"), (703, "private", "private")):
        filename = f"fixture-{image}.jpg"
        MomentPhoto.objects.create(id=pk, moment_id=MOMENT_IDS[moment], image="moments/" + filename,
                                   thumbnail="moments/thumbnails/" + filename, caption="Synthetic photo", sort_order=0)
    # Deliberately unsafe historical row for the list-redaction branch of the known defect.
    Notification.objects.create(id=801, user=users["friend"], actor=users["author"],
                                moment_id=MOMENT_IDS["private"], type="friend_posted", dedupe_key="fixture-hidden-reference")
    Notification.objects.create(id=802, user=users["viewer"], actor=users["commenter"],
                                moment_id=MOMENT_IDS["custom"], comment_id=501,
                                type="moment_commented", dedupe_key="fixture-cascade-comment")
    for i in range(105):
        Notification.objects.create(id=900+i, user=users["author"], actor=users["friend"],
                                    moment_id=MOMENT_IDS["friend_history"], type="friend_posted",
                                    dedupe_key=f"fixture-{i}", read_at=NOW if i % 3 == 0 else None)
    PushDevice.objects.create(id=1201, user=users["viewer"],
                              expo_push_token="ExponentPushToken[synthetic-ray-fixture-only]", platform="ios")
    LogEntry.objects.create(id=1301, action_time=NOW, user=users["superuser"],
                            content_type=ContentType.objects.get(app_label="authtoken", model="tokenproxy"),
                            object_id=str(USER_IDS["no_token"]), object_repr=f"{USER_IDS['no_token']:040x}",
                            action_flag=DELETION, change_message="Synthetic historical credential exposure")
    # Make the cap ordering deterministic and observable, including equal-time ID ties.
    for i in range(105):
        Notification.objects.filter(id=900+i).update(created_at=NOW + timedelta(seconds=i // 2))
