from django.contrib import admin
from django.contrib.auth import get_user_model
from django.contrib.auth.admin import UserAdmin as BaseUserAdmin
from django.contrib.admin.sites import NotRegistered
from django.core.exceptions import PermissionDenied
from django.db import transaction
from rest_framework.authtoken.admin import TokenAdmin as BaseTokenAdmin
from rest_framework.authtoken.models import Token, TokenProxy

from .models import Comment, Friendship, Moment, MomentAccess, MomentPerson, MomentPhoto, Person, Reaction
from .user_profiles import ensure_linked_person_for_user


User = get_user_model()


class SafeTokenAdmin(BaseTokenAdmin):
    """Allow inventory without exposing the token key in pages or URLs."""

    list_display = ("user", "created")
    list_display_links = None
    actions = None

    def has_view_permission(self, request, obj=None):
        return obj is None and super().has_view_permission(request, obj)

    def has_add_permission(self, request):
        return False

    def has_change_permission(self, request, obj=None):
        return False

    def has_delete_permission(self, request, obj=None):
        return False


admin.site.unregister(TokenProxy)
admin.site.register(TokenProxy, SafeTokenAdmin)
# Existing token log entries can contain raw keys; retain them in the database
# but do not render their representations or URLs in the admin activity feed.
admin.site.index_template = "moments/admin/index.html"


class PersonProfileInline(admin.StackedInline):
    model = Person
    fk_name = "linked_user"
    fields = ("name", "note", "profile_photo", "created_by", "created_at")
    readonly_fields = ("created_by", "created_at")
    can_delete = False
    max_num = 1
    show_change_link = True

    def get_extra(self, request, obj=None, **kwargs):
        if obj is None:
            return 0
        return 0 if Person.objects.filter(linked_user=obj).exists() else 1


@admin.action(permissions=["create_profiles"], description="Create linked person profiles for selected users")
@transaction.atomic
def create_missing_person_profiles(modeladmin, request, queryset):
    if not modeladmin.has_create_profiles_permission(request):
        raise PermissionDenied
    users = list(queryset)
    if any(not modeladmin.has_change_permission(request, user) for user in users):
        raise PermissionDenied
    created = 0
    for user in users:
        person, was_created = ensure_linked_person_for_user(user)
        if was_created:
            admin.site.get_model_admin(Person).log_addition(request, person, "Created linked person profile.")
            created += 1
    modeladmin.message_user(
        request,
        f"Created {created} linked person profile{'s' if created != 1 else ''}.",
    )


try:
    admin.site.unregister(User)
except NotRegistered:
    pass


@admin.register(User)
class RayUserAdmin(BaseUserAdmin):
    inlines = [PersonProfileInline]
    actions = [create_missing_person_profiles]

    def has_create_profiles_permission(self, request):
        return self.has_change_permission(request) and request.user.has_perm("moments.add_person")

    def get_deleted_objects(self, objs, request):
        # Django's cascade confirmation renders Token.__str__(), which is its key.
        user_ids = [obj.pk for obj in objs]
        keys = tuple(Token.objects.filter(user_id__in=user_ids).values_list("key", flat=True))
        deleted, counts, perms, protected = super().get_deleted_objects(objs, request)

        def redact(value):
            if isinstance(value, (list, tuple)):
                return [redact(item) for item in value]
            for key in keys:
                value = str(value).replace(key, "[authentication token]")
            return value

        return redact(deleted), counts, perms, redact(protected)

    def get_queryset(self, request):
        return super().get_queryset(request).select_related("person_links")

    @admin.display(description="Person", ordering="person_links__name")
    def linked_person(self, obj):
        try:
            return obj.person_links.name
        except Person.DoesNotExist:
            return "-"

    def get_list_display(self, request):
        display = list(super().get_list_display(request))
        if "linked_person" not in display:
            display.append("linked_person")
        return display

    @transaction.atomic
    def save_formset(self, request, form, formset, change):
        if formset.model is Person:
            instances = formset.save(commit=False)
            for obj in instances:
                creating = obj._state.adding
                permission = "moments.add_person" if creating else "moments.change_person"
                if not request.user.has_perm(permission):
                    raise PermissionDenied
                obj.linked_user = form.instance
                if obj.created_by_id is None:
                    obj.created_by = form.instance
                obj.save()
                if creating:
                    admin.site.get_model_admin(Person).log_addition(request, obj, "Created linked person profile.")
            formset.save_m2m()
            return
        super().save_formset(request, form, formset, change)

    @transaction.atomic
    def save_related(self, request, form, formsets, change):
        super().save_related(request, form, formsets, change)
        if request.user.has_perm("moments.add_person"):
            person, created = ensure_linked_person_for_user(form.instance)
            if created:
                admin.site.get_model_admin(Person).log_addition(request, person, "Created linked person profile.")


@admin.register(Person)
class PersonAdmin(admin.ModelAdmin):
    list_display = ("id", "name", "created_by", "linked_user", "created_at")
    list_filter = ("created_at",)
    search_fields = ("name", "linked_user__username", "linked_user__email")


class MomentPhotoInline(admin.TabularInline):
    model = MomentPhoto
    extra = 0


class MomentPersonInline(admin.TabularInline):
    model = MomentPerson
    extra = 0


class MomentAccessInline(admin.TabularInline):
    model = MomentAccess
    extra = 0


@admin.register(Moment)
class MomentAdmin(admin.ModelAdmin):
    list_display = ("id", "moment_type", "kind", "date", "author", "visibility_mode", "created_at")
    list_filter = ("moment_type", "kind", "visibility_mode")
    search_fields = ("title", "bible_verse", "reflection", "location_name")
    inlines = [MomentPhotoInline, MomentPersonInline, MomentAccessInline]


@admin.register(Comment)
class CommentAdmin(admin.ModelAdmin):
    list_display = ("id", "moment", "author", "created_at")


@admin.register(Reaction)
class ReactionAdmin(admin.ModelAdmin):
    list_display = ("id", "moment", "user", "type", "created_at")


@admin.register(Friendship)
class FriendshipAdmin(admin.ModelAdmin):
    list_display = ("id", "requester", "addressee", "status", "created_at", "accepted_at")
    list_filter = ("status",)
