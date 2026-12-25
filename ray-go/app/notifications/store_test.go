package notifications_test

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
	"strings"
	"sync/atomic"
	"testing"
	"time"

	sqlite "github.com/ncruces/go-sqlite3"
	driver "github.com/ncruces/go-sqlite3/driver"
	"ray/ray-go/app/notifications"
	"ray/ray-go/app/observability"
	"ray/ray-go/app/runtime"
	"ray/ray-go/bootstrap"
	"ray/ray-go/config"
	"ray/ray-go/internal/testfixtures"
)

func TestNotificationDeviceMapping(t *testing.T) {
	t.Setenv("APP_KEY", strings.Repeat("k", 32))
	fixture := testfixtures.New(t)
	path := fixture.Copy(t)
	dsn, err := runtime.DatabaseDSN(path, ".")
	if err != nil {
		t.Fatal(err)
	}
	setup, err := sql.Open("sqlite3", dsn)
	if err != nil {
		t.Fatal(err)
	}
	// Additional representation coverage belongs only to this private copy,
	// before its read-only baseline. The canonical bundle/oracles are unchanged.
	statements := []string{
		"INSERT INTO moments_notification(id,user_id,actor_id,moment_id,comment_id,friendship_id,type,dedupe_key,read_at,created_at) VALUES(803,102,107,NULL,NULL,401,'legacy-review','','2026-12-23 12:00:00.123456','2026-12-23 12:00:01.123456')",
		"INSERT INTO moments_notification(id,user_id,actor_id,moment_id,comment_id,friendship_id,type,dedupe_key,read_at,created_at) VALUES(804,102,107,NULL,NULL,NULL,'legacy-review','',NULL,'2026-12-23 12:00:01.123456')",
		"UPDATE moments_pushdevice SET last_seen_at='2026-12-23 12:00:01.123456' WHERE id=1201",
		"INSERT INTO moments_pushdevice(id,user_id,expo_push_token,platform,enabled,last_seen_at,created_at) VALUES(1202,102,'ExpoPushToken[synthetic-disabled-only]','android',0,'2026-12-23 12:00:01.123456','2026-12-23 12:00:00')",
		"INSERT INTO moments_pushdevice(id,user_id,expo_push_token,platform,enabled,last_seen_at,created_at) VALUES(1203,109,'synthetic-legacy-device-only','legacy-review',1,'2026-12-23 12:00:00','2026-12-23 12:00:00')",
	}
	for _, statement := range statements {
		if _, err := setup.Exec(statement); err != nil {
			_ = setup.Close()
			t.Fatal(err)
		}
	}
	if err := setup.Close(); err != nil {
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
	ctx := context.Background()
	store := notifications.NewStore(app.Framework.MakeOrm())
	var queries atomic.Int64
	conn, err := app.Health.Database.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	err = conn.Raw(func(value any) error {
		return value.(driver.Conn).Raw().Trace(sqlite.TRACE_STMT, func(_ sqlite.TraceEvent, _, _ any) error { queries.Add(1); return nil })
	})
	_ = conn.Close()
	if err != nil {
		t.Fatal(err)
	}
	oneQuery := func(t *testing.T, read func()) {
		t.Helper()
		before := queries.Load()
		read()
		if queries.Load()-before != 1 {
			t.Fatal("expected one explicit storage statement")
		}
	}
	now := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	t.Run("recipient ordering read state and dedupe", func(t *testing.T) {
		oneQuery(t, func() {
			rows, err := store.NotificationsForUser(ctx, 101)
			if err != nil {
				t.Fatal(err)
			}
			if len(rows) != 105 {
				t.Fatal("storage applied API cap or lost recipient rows")
			}
			unread := 0
			for i, row := range rows {
				id := int64(1004 - i)
				if row.ID != id || row.UserID != 101 || row.ActorID != 107 || row.MomentID == nil || *row.MomentID != 306 || row.CommentID != nil || row.FriendshipID != nil || row.Type != "friend_posted" || row.DedupeKey != fmt.Sprintf("fixture-%d", id-900) || !row.CreatedAt.Equal(now.Add(time.Duration((id-900)/2)*time.Second)) {
					t.Fatal("notification mapping/order changed")
				}
				if (id-900)%3 == 0 {
					if row.ReadAt == nil || !row.ReadAt.Equal(now) {
						t.Fatal("read timestamp lost")
					}
				} else {
					if row.ReadAt != nil {
						t.Fatal("unread state changed")
					}
					unread++
				}
			}
			if unread != 70 {
				t.Fatal("unread count changed")
			}
		})
		oneQuery(t, func() {
			rows, err := store.NotificationsForUser(ctx, 102)
			if err != nil {
				t.Fatal(err)
			}
			if len(rows) != 3 || rows[0].ID != 804 || rows[1].ID != 803 || rows[2].ID != 802 {
				t.Fatal("recipient/tie ordering changed")
			}
			if rows[0].MomentID != nil || rows[0].CommentID != nil || rows[0].FriendshipID != nil || rows[0].ReadAt != nil || rows[0].DedupeKey != "" || rows[0].Type != "legacy-review" {
				t.Fatal("nullable/blank/unknown notification fields changed")
			}
			if rows[1].FriendshipID == nil || *rows[1].FriendshipID != 401 || rows[1].ReadAt == nil || !rows[1].ReadAt.Equal(now.Add(123456*time.Microsecond)) || !rows[1].CreatedAt.Equal(now.Add(time.Second+123456*time.Microsecond)) {
				t.Fatal("friendship/fractional timestamp changed")
			}
			if rows[2].ActorID != 103 || rows[2].MomentID == nil || *rows[2].MomentID != 302 || rows[2].CommentID == nil || *rows[2].CommentID != 501 || rows[2].DedupeKey != "fixture-cascade-comment" {
				t.Fatal("comment notification references changed")
			}
		})
	})
	t.Run("inaccessible reference is raw storage not permission", func(t *testing.T) {
		oneQuery(t, func() {
			rows, err := store.NotificationsForUser(ctx, 107)
			if err != nil {
				t.Fatal(err)
			}
			// DEFECT-NOTIFICATION-VISIBILITY: canonical private moment 301 is
			// inaccessible to recipient 107. Storage neither grants nor redacts it.
			if len(rows) != 1 || rows[0].ID != 801 || rows[0].ActorID != 101 || rows[0].MomentID == nil || *rows[0].MomentID != 301 || rows[0].DedupeKey != "fixture-hidden-reference" {
				t.Fatal("historical inaccessible reference was lost or reinterpreted")
			}
		})
	})
	t.Run("device representations and credential protection", func(t *testing.T) {
		oneQuery(t, func() {
			rows, err := store.DevicesForUser(ctx, 102)
			if err != nil {
				t.Fatal(err)
			}
			if len(rows) != 2 || rows[0].ID != 1202 || rows[1].ID != 1201 || rows[0].UserID != 102 || rows[1].UserID != 102 || rows[0].Enabled || !rows[1].Enabled || rows[0].Platform != "android" || rows[1].Platform != "ios" {
				t.Fatal("device ownership/state/order changed")
			}
			secrets := []string{"ExpoPushToken[synthetic-disabled-only]", "ExponentPushToken[synthetic-ray-fixture-only]"}
			for i, row := range rows {
				if row.ExpoPushToken.Reveal() != secrets[i] || !row.CreatedAt.Equal(now) || !row.LastSeenAt.Equal(now.Add(time.Second+123456*time.Microsecond)) {
					t.Fatal("opaque token or device timestamp changed")
				}
				value, err := row.ExpoPushToken.Value()
				if err != nil || value != secrets[i] {
					t.Fatal("token SQL representation changed")
				}
			}
			var diagnostics bytes.Buffer
			for _, format := range []string{"%v", "%+v", "%#v", "%s", "%q", "%x", "%X"} {
				fmt.Fprintf(&diagnostics, format, rows)
				fmt.Fprintf(&diagnostics, format, &rows[0])
			}
			slog.New(slog.NewJSONHandler(&diagnostics, nil)).Info("device", "value", rows[0], "token", rows[1].ExpoPushToken)
			log.New(&diagnostics, "", 0).Printf("device=%+v", rows[1])
			encoded, err := json.Marshal(rows)
			if err != nil {
				t.Fatal(err)
			}
			diagnostics.Write(encoded)
			encoded, err = xml.Marshal(rows)
			if err != nil {
				t.Fatal(err)
			}
			diagnostics.Write(encoded)
			for _, secret := range secrets {
				if strings.Contains(diagnostics.String(), secret) || strings.Contains(frameworkLogs.String(), secret) {
					t.Fatal("push credential leaked into diagnostics")
				}
			}
			if !strings.Contains(diagnostics.String(), "[REDACTED]") {
				t.Fatal("redaction projection missing")
			}
		})
		rows, err := store.DevicesForUser(ctx, 109)
		if err != nil || len(rows) != 1 || rows[0].ID != 1203 || rows[0].Platform != "legacy-review" {
			t.Fatal("legacy platform representation lost")
		}
	})
	for _, id := range []int64{999999, 105} {
		rows, err := store.NotificationsForUser(ctx, id)
		if err != nil || rows == nil || len(rows) != 0 {
			t.Fatal("empty recipient result changed")
		}
		devices, err := store.DevicesForUser(ctx, id)
		if err != nil || devices == nil || len(devices) != 0 {
			t.Fatal("empty registration result changed")
		}
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := store.DevicesForUser(cancelled, 102); !errors.Is(err, context.Canceled) {
		t.Fatal("cancelled device read result")
	}
	if _, err := store.NotificationsForUser(cancelled, 102); !errors.Is(err, context.Canceled) {
		t.Fatal("cancelled notification read result")
	}
	if err := app.Close(); err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if sha256.Sum256(before) != sha256.Sum256(after) {
		t.Fatal("registration/read changed DB, read marks or device lifecycle state")
	}
	if _, err := store.DevicesForUser(ctx, 102); !errors.Is(err, notifications.ErrRead) {
		t.Fatal("raw device storage error escaped")
	}
	if _, err := store.NotificationsForUser(ctx, 102); !errors.Is(err, notifications.ErrRead) {
		t.Fatal("raw notification storage error escaped")
	}
	t.Log("two explicit mappings; recipient-scoped single-statement reads; push credentials redacted; database byte-identical")
}
