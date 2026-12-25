package identity_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"ray/ray-go/app/identity"
	"ray/ray-go/app/models"
	"ray/ray-go/app/observability"
	"ray/ray-go/app/runtime"
	"ray/ray-go/bootstrap"
	"ray/ray-go/config"
	"ray/ray-go/internal/testfixtures"
)

func TestLegacyIdentityMapping(t *testing.T) {
	t.Setenv("APP_KEY", strings.Repeat("k", 32))
	fixture := testfixtures.New(t)
	path := fixture.Copy(t)
	// The canonical users all have NULL last_login. Derive a private field
	// variant before the read-only baseline; do not alter the canonical bundle.
	dsn, err := runtime.DatabaseDSN(path, ".")
	if err != nil {
		t.Fatal(err)
	}
	variant, err := sql.Open("sqlite3", dsn)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := variant.Exec("UPDATE auth_user SET last_login=? WHERE id=102", "2026-12-23 12:34:56.123456"); err != nil {
		_ = variant.Close()
		t.Fatal(err)
	}
	if err := variant.Close(); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var frameworkLogs bytes.Buffer
	app, err := bootstrap.Boot(config.Settings{Environment: "testing", Key: strings.Repeat("k", 32), Database: path}, observability.New(&frameworkLogs), "test", "test")
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	store := identity.NewStore(app.Framework.MakeOrm())
	ctx := context.Background()
	user, err := store.UserByID(ctx, 101)
	if err != nil {
		t.Fatal(err)
	}
	if user.ID != 101 || user.Username != "fixture-author" || user.Email != "author@example.invalid" || user.FirstName != "" || user.LastName != "" || user.LastLogin != nil || !user.DateJoined.Equal(time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)) {
		t.Fatal("legacy user fields differ")
	}
	var password string
	if err := app.Health.Database.QueryRow("SELECT password FROM auth_user WHERE id=101").Scan(&password); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(password, "pbkdf2_sha256$") || user.Password.Reveal() != password {
		t.Fatal("stored password hash was changed")
	}
	viewer, err := store.UserByID(ctx, 102)
	if err != nil {
		t.Fatal(err)
	}
	if viewer.LastLogin == nil || !viewer.LastLogin.Equal(time.Date(2026, 12, 23, 12, 34, 56, 123456000, time.UTC)) {
		t.Fatal("nullable datetime/fractional UTC mapping changed")
	}
	token, err := store.TokenForUser(ctx, 101)
	if err != nil {
		t.Fatal(err)
	}
	if token.UserID != 101 || token.Key.Reveal() != fmt.Sprintf("%040x", 101) || !token.Created.Equal(user.DateJoined) {
		t.Fatal("legacy native token representation changed")
	}
	t.Run("independent identity flags without authentication filtering", func(t *testing.T) {
		for _, expected := range []struct {
			id                   int64
			active, staff, super bool
		}{
			{101, true, false, false}, {106, false, false, false}, {111, true, true, false},
			{114, true, true, true}, {115, true, false, false}, {116, false, true, false},
		} {
			value, err := store.UserByID(ctx, expected.id)
			if err != nil {
				t.Fatal(err)
			}
			if value.IsActive != expected.active || value.IsStaff != expected.staff || value.IsSuperuser != expected.super {
				t.Fatalf("independent flags for id %d", expected.id)
			}
			// Inactive accounts still have readable stored tokens. Their validity
			// is deliberately a later authentication-policy decision.
			if _, err := store.TokenForUser(ctx, expected.id); err != nil {
				t.Fatal(err)
			}
		}
	})
	t.Run("group and permission relationships", func(t *testing.T) {
		groups, err := store.GroupsForUser(ctx, 101)
		if err != nil {
			t.Fatal(err)
		}
		if len(groups) != 2 || groups[0].ID != 52 || groups[0].Name != "Fixture user editors" || groups[1].ID != 51 {
			t.Fatal("explicit group join/order differs")
		}
		viewer, err := store.GroupsForUser(ctx, 111)
		if err != nil || len(viewer) != 1 || viewer[0].ID != 51 {
			t.Fatal("restricted staff group mapping")
		}
		for _, id := range []int64{51, 52} {
			permissions, err := store.PermissionsForGroup(ctx, id)
			if err != nil {
				t.Fatal(err)
			}
			names := []string{}
			for _, permission := range permissions {
				names = append(names, permission.Codename)
				content, err := store.ContentTypeByID(ctx, permission.ContentTypeID)
				if err != nil {
					t.Fatal(err)
				}
				if content.AppLabel != "auth" || content.Model != "user" || permission.Name == "" {
					t.Fatal("permission namespace mapping")
				}
			}
			sort.Strings(names)
			expected := []string{"view_user"}
			if id == 52 {
				expected = []string{"change_user", "view_user"}
			}
			if !reflect.DeepEqual(names, expected) {
				t.Fatal("explicit group permissions differ")
			}
		}
		direct, err := store.DirectPermissionsForUser(ctx, 113)
		if err != nil {
			t.Fatal(err)
		}
		names := []string{}
		for _, permission := range direct {
			names = append(names, permission.Codename)
			content, err := store.ContentTypeByID(ctx, permission.ContentTypeID)
			if err != nil {
				t.Fatal(err)
			}
			if content.AppLabel != "authtoken" || content.Model != "tokenproxy" {
				t.Fatal("proxy permission namespace lost")
			}
		}
		sort.Strings(names)
		if !reflect.DeepEqual(names, []string{"delete_tokenproxy", "view_tokenproxy"}) {
			t.Fatal("direct token grants differ")
		}
		// No union of group grants, superuser expansion or inferred staff rights.
		for _, id := range []int64{101, 111, 114} {
			permissions, err := store.DirectPermissionsForUser(ctx, id)
			if err != nil || len(permissions) != 0 {
				t.Fatal("storage added effective permissions")
			}
		}
		var memberships []models.UserGroup
		var userPermissions []models.UserPermission
		var groupPermissions []models.GroupPermission
		query := app.Framework.MakeOrm().Query()
		if err := query.Get(&memberships); err != nil {
			t.Fatal(err)
		}
		if err := query.Get(&userPermissions); err != nil {
			t.Fatal(err)
		}
		if err := query.Get(&groupPermissions); err != nil {
			t.Fatal(err)
		}
		if len(memberships) != 4 || len(userPermissions) != 2 || len(groupPermissions) != 3 {
			t.Fatal("legacy join table mappings differ")
		}
		for _, row := range memberships {
			if row.ID <= 0 || row.UserID == 0 || row.GroupID == 0 {
				t.Fatal("join identifiers lost")
			}
		}
		pairs := map[[2]int64]bool{}
		for _, row := range memberships {
			pairs[[2]int64{row.UserID, row.GroupID}] = true
		}
		if !reflect.DeepEqual(pairs, map[[2]int64]bool{{101, 51}: true, {101, 52}: true, {111, 51}: true, {112, 52}: true}) {
			t.Fatal("membership foreign keys changed")
		}
		directIDs := map[int64]bool{}
		for _, permission := range direct {
			directIDs[permission.ID] = true
		}
		for _, row := range userPermissions {
			if row.ID <= 0 || row.UserID != 113 || !directIDs[row.PermissionID] {
				t.Fatal("direct grant identifiers lost")
			}
		}
		for _, row := range groupPermissions {
			if row.ID <= 0 || (row.GroupID != 51 && row.GroupID != 52) || row.PermissionID == 0 {
				t.Fatal("group grant identifiers lost")
			}
		}
	})
	t.Run("missing records and cancellation are not policies", func(t *testing.T) {
		if _, err := store.UserByID(ctx, 999999); !errors.Is(err, identity.ErrNotFound) {
			t.Fatalf("missing user: %v", err)
		}
		if _, err := store.TokenForUser(ctx, 119); !errors.Is(err, identity.ErrNotFound) {
			t.Fatalf("missing token: %v", err)
		}
		if _, err := store.ContentTypeByID(ctx, 999999); !errors.Is(err, identity.ErrNotFound) {
			t.Fatalf("missing content type: %v", err)
		}
		if groups, err := store.GroupsForUser(ctx, 999999); err != nil || len(groups) != 0 {
			t.Fatal("missing membership mapping")
		}
		cancelled, cancel := context.WithCancel(ctx)
		cancel()
		if _, err := store.UserByID(cancelled, 101); !errors.Is(err, context.Canceled) {
			t.Fatalf("cancelled storage read: %v", err)
		}
	})
	t.Run("credentials are redacted from ordinary output", func(t *testing.T) {
		var diagnostics bytes.Buffer
		for _, format := range []string{"%v", "%+v", "%#v"} {
			diagnostics.WriteString(fmt.Sprintf(format, user))
			diagnostics.WriteString(fmt.Sprintf(format, token))
		}
		for _, value := range []any{user, token, []models.User{*user}, []models.NativeToken{*token}} {
			encoded, err := json.Marshal(value)
			if err != nil {
				t.Fatal(err)
			}
			diagnostics.Write(encoded)
			slog.New(slog.NewJSONHandler(&diagnostics, nil)).Info("mapped_identity", "value", value)
		}
		for _, value := range []any{user, token} {
			encoded, err := xml.Marshal(value)
			if err != nil {
				t.Fatal(err)
			}
			diagnostics.Write(encoded)
		}
		log.New(&diagnostics, "", 0).Printf("user=%#v token=%+v", user, token)
		app.Framework.MakeLog().With(map[string]any{"user": user, "token": token}).Info("identity_read")
		for _, secret := range []string{password, token.Key.Reveal()} {
			if strings.Contains(diagnostics.String(), secret) || strings.Contains(frameworkLogs.String(), secret) {
				t.Fatal("mapped credential leaked")
			}
		}
	})
	if err := app.Close(); err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if sha256.Sum256(before) != sha256.Sum256(after) {
		t.Fatal("model registration/read changed schema or stored data")
	}
	if _, err := store.UserByID(ctx, 101); !errors.Is(err, identity.ErrRead) {
		t.Fatalf("storage failure was not sanitized: %v", err)
	}
}
