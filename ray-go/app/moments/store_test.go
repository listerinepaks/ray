package moments_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"os"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	sqlite "github.com/ncruces/go-sqlite3"
	driver "github.com/ncruces/go-sqlite3/driver"
	"ray/ray-go/app/moments"
	"ray/ray-go/app/observability"
	"ray/ray-go/app/runtime"
	"ray/ray-go/bootstrap"
	"ray/ray-go/config"
	"ray/ray-go/internal/testfixtures"
)

func TestMomentRelationshipMapping(t *testing.T) {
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
	// Derive only known-defect/field-representation variants on this private
	// copy, before the read-only baseline. Canonical data/oracles are untouched.
	statements := []string{
		"UPDATE moments_person SET linked_user_id=NULL WHERE id=203",           // nullable-link field coverage
		"DELETE FROM moments_momentaccess WHERE moment_id=302 AND user_id=102", // DEFECT-CUSTOM-PATCH
		"UPDATE moments_momentaccess SET granted_by_id=NULL WHERE moment_id=302 AND user_id=103",
		"DELETE FROM moments_momentperson WHERE moment_id=309 AND person_id=207", // DEFECT-PERSON-DELETE-ACCESS
		"DELETE FROM moments_person WHERE id=207",
		"UPDATE moments_person SET linked_user_id=109 WHERE id=205", // DEFECT-CLAIM-IDENTITY
		"INSERT INTO moments_momentaccess(id,moment_id,user_id,access_level,granted_by_id,created_at) VALUES(900001,308,109,'comment',101,'2026-12-23 12:00:00')",
		"UPDATE moments_person SET linked_user_id=110 WHERE id=206", // DEFECT-CLAIM-ATOMICITY
		"UPDATE moments_moment SET visibility_mode='legacy-review' WHERE id=312",
		"UPDATE moments_momentaccess SET access_level='legacy-review' WHERE moment_id=305 AND user_id=104",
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
	var logs bytes.Buffer
	app, err := bootstrap.Boot(config.Settings{Environment: "testing", Key: strings.Repeat("k", 32), Database: path}, observability.New(&logs), "test", "test")
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	store := moments.NewStore(app.Framework.MakeOrm())
	ctx := context.Background()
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
		if delta := queries.Load() - before; delta != 1 {
			t.Fatalf("expected one explicit storage query, got %d", delta)
		}
	}
	now := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	t.Run("moment scalar fields and visibility labels", func(t *testing.T) {
		oneQuery(t, func() {
			value, err := store.MomentByID(ctx, 302)
			if err != nil {
				t.Fatal(err)
			}
			if value.ID != 302 || value.AuthorID != 101 || value.MomentType != "past" || value.Kind != "other" || value.Date != "2026-12-20" || value.VisibilityMode != "custom" {
				t.Fatal("moment identifiers/labels/date changed")
			}
			if value.Latitude == nil || *value.Latitude != "41.123456" || value.Longitude == nil || *value.Longitude != "-87.123456" {
				t.Fatal("decimal precision or nullability changed")
			}
			if value.ObservedAt == nil || !value.ObservedAt.Equal(now) || value.CalculatedLightAt == nil || !value.CalculatedLightAt.Equal(now.Add(-time.Hour)) || !value.CreatedAt.Equal(now) || !value.UpdatedAt.Equal(now) {
				t.Fatal("moment timestamps changed")
			}
			if value.Title != "Fixture custom" || value.BibleVerse != "Synthetic fixture text" || value.LocationName != "Synthetic shore" || value.Reflection != "" || value.OriginalLookingAheadNote != "" {
				t.Fatal("moment text fields changed")
			}
		})
		for id, label := range map[int64]string{301: "private", 303: "tagged", 304: "friends", 312: "legacy-review"} {
			oneQuery(t, func() {
				value, err := store.MomentByID(ctx, id)
				if err != nil || value.VisibilityMode != label {
					t.Fatalf("visibility %d: %v", id, err)
				}
			})
		}
		value, err := store.MomentByID(ctx, 301)
		if err != nil {
			t.Fatal(err)
		}
		if value.Latitude != nil || value.Longitude != nil || value.ObservedAt != nil || value.CalculatedLightAt != nil {
			t.Fatal("nullable moment field became zero/default")
		}
		future, err := store.MomentByID(ctx, 305)
		if err != nil {
			t.Fatal(err)
		}
		if future.Date != "2026-12-24" || future.MomentType != "looking_ahead" || future.Kind != "sunset" || future.Reflection != "Keep this original note" || future.OriginalLookingAheadNote != "" {
			t.Fatal("storage converted/recalculated looking-ahead data")
		}
	})
	t.Run("people and tags are explicit reads", func(t *testing.T) {
		oneQuery(t, func() {
			person, err := store.PersonByID(ctx, 201)
			if err != nil {
				t.Fatal(err)
			}
			if person.ID != 201 || person.CreatedByID != 101 || person.LinkedUserID == nil || *person.LinkedUserID != 102 || person.Name != "Viewer" || person.ProfilePhoto != "people/fixture-profile.jpg" || person.Note != "Synthetic profile" || !person.CreatedAt.Equal(now) {
				t.Fatal("person fields changed")
			}
		})
		oneQuery(t, func() {
			person, err := store.PersonByID(ctx, 203)
			if err != nil {
				t.Fatal(err)
			}
			if person.LinkedUserID != nil || person.ProfilePhoto != "" || person.Note != "" {
				t.Fatal("unlinked person NULL/blank values changed")
			}
		})
		oneQuery(t, func() {
			tags, err := store.TagsForMoment(ctx, 303)
			if err != nil {
				t.Fatal(err)
			}
			if len(tags) != 1 || tags[0].ID != 212 || tags[0].MomentID != 303 || tags[0].PersonID != 201 || tags[0].Role != "present" {
				t.Fatal("tag identifiers/cardinality changed")
			}
		})
	})
	t.Run("custom and derived rows are raw records not permissions", func(t *testing.T) {
		for _, test := range []struct {
			id     int64
			levels map[int64]string
		}{
			{302, map[int64]string{101: "edit", 103: "comment", 104: "edit", 106: "view", 107: "view"}},
			{303, map[int64]string{101: "edit", 102: "comment"}},
			{304, map[int64]string{101: "edit", 107: "comment"}},
		} {
			oneQuery(t, func() {
				rows, err := store.StoredAccessForMoment(ctx, test.id)
				if err != nil {
					t.Fatal(err)
				}
				actual := map[int64]string{}
				for _, row := range rows {
					if row.ID <= 0 || row.MomentID != test.id || !row.CreatedAt.Equal(now) {
						t.Fatal("stored access metadata lost")
					}
					actual[row.UserID] = row.AccessLevel
					if test.id == 302 && row.UserID == 103 {
						if row.GrantedByID != nil {
							t.Fatal("nullable grantor lost")
						}
					} else if row.GrantedByID == nil || *row.GrantedByID != 101 {
						t.Fatal("grantor changed")
					}
				}
				if !reflect.DeepEqual(actual, test.levels) {
					t.Fatal("storage filtered, fabricated, or changed access rows")
				}
			})
		}
		rows, err := store.StoredAccessForMoment(ctx, 305)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, row := range rows {
			if row.UserID == 104 {
				found = row.AccessLevel == "legacy-review"
			}
		}
		if !found {
			t.Fatal("unrecognized legacy access label was validated/coerced by storage")
		}
	})
	t.Run("known defect states remain readable without reconciliation", func(t *testing.T) {
		// DEFECT-AUTHOR-ACCESS-ROW: no automatic author edit row synthesis.
		moment, err := store.MomentByID(ctx, 307)
		if err != nil || moment.AuthorID != 101 {
			t.Fatal("canonical author lost")
		}
		rows, err := store.StoredAccessForMoment(ctx, 307)
		if err != nil || len(rows) != 0 {
			t.Fatal("missing author ACL row was repaired")
		}
		// DEFECT-PERSON-DELETE-ACCESS: tag/person gone, stale access still exists.
		if _, err := store.PersonByID(ctx, 207); !errors.Is(err, moments.ErrNotFound) {
			t.Fatal("deleted person was restored")
		}
		tags, err := store.TagsForMoment(ctx, 309)
		if err != nil || len(tags) != 0 {
			t.Fatal("deleted tag was restored")
		}
		rows, err = store.StoredAccessForMoment(ctx, 309)
		if err != nil {
			t.Fatal(err)
		}
		stale := false
		for _, row := range rows {
			if row.UserID == 104 && row.AccessLevel == "comment" {
				stale = true
			}
		}
		if !stale {
			t.Fatal("storage silently removed stale access")
		}
		// Claiming defects: read persisted links/rows, never approve/unlink them.
		for personID, userID := range map[int64]int64{205: 109, 206: 110} {
			value, err := store.PersonByID(ctx, personID)
			if err != nil || value.LinkedUserID == nil || *value.LinkedUserID != userID {
				t.Fatal("legacy claim link reinterpreted")
			}
		}
		rows, err = store.StoredAccessForMoment(ctx, 308)
		if err != nil {
			t.Fatal(err)
		}
		claimed := false
		for _, row := range rows {
			if row.ID == 900001 && row.UserID == 109 {
				claimed = true
			}
		}
		if !claimed {
			t.Fatal("stored claim access row suppressed")
		}
	})
	t.Run("friendship and nested resource cardinality", func(t *testing.T) {
		oneQuery(t, func() {
			rows, err := store.FriendshipsForUser(ctx, 101)
			if err != nil {
				t.Fatal(err)
			}
			if len(rows) != 3 || rows[0].ID != 401 || rows[0].RequesterID != 101 || rows[0].AddresseeID != 107 || rows[0].Status != "accepted" || rows[0].AcceptedAt == nil || !rows[0].AcceptedAt.Equal(now) {
				t.Fatal("accepted friendship fields lost")
			}
			if rows[1].ID != 402 || rows[1].Status != "pending" || rows[1].AcceptedAt != nil || rows[2].ID != 403 || rows[2].RequesterID != 105 || rows[2].AddresseeID != 101 {
				t.Fatal("pending/incoming relationship filtered")
			}
		})
		oneQuery(t, func() {
			rows, err := store.CommentsForMoment(ctx, 302)
			if err != nil {
				t.Fatal(err)
			}
			if len(rows) != 2 || rows[0].ID != 501 || rows[0].AuthorID != 103 || rows[0].MomentID != 302 || rows[0].Text != "Synthetic comment 501" || !rows[0].CreatedAt.Equal(now) || !rows[0].UpdatedAt.Equal(now) || rows[1].ID != 502 {
				t.Fatal("comment mapping/order changed")
			}
		})
		oneQuery(t, func() {
			rows, err := store.ReactionsForMoment(ctx, 302)
			if err != nil {
				t.Fatal(err)
			}
			if len(rows) != 2 || rows[0].ID != 601 || rows[0].UserID != 103 || rows[0].MomentID != 302 || rows[0].Type != "heart" || !rows[0].CreatedAt.Equal(now) || rows[1].ID != 602 || rows[1].Type != "glow" {
				t.Fatal("reaction mapping changed")
			}
		})
		oneQuery(t, func() {
			rows, err := store.PhotosForMoment(ctx, 302)
			if err != nil {
				t.Fatal(err)
			}
			if len(rows) != 2 || rows[0].ID != 701 || rows[1].ID != 702 || rows[0].MomentID != 302 || rows[0].SortOrder != 0 || rows[0].Image != "moments/fixture-original.jpg" || rows[0].Thumbnail != "moments/thumbnails/fixture-original.jpg" || rows[0].Caption != "Synthetic photo" || !rows[0].CreatedAt.Equal(now) {
				t.Fatal("photo mapping/order/media keys changed")
			}
		})
		// No hidden-resource policy in storage: even a private parent is a raw read.
		photos, err := store.PhotosForMoment(ctx, 301)
		if err != nil || len(photos) != 1 || photos[0].ID != 703 {
			t.Fatal("storage applied parent authorization")
		}
	})
	if _, err := store.MomentByID(ctx, 999999); !errors.Is(err, moments.ErrNotFound) {
		t.Fatal("missing moment result")
	}
	if values, err := store.StoredAccessForMoment(ctx, 999999); err != nil || len(values) != 0 {
		t.Fatal("missing rows result")
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := store.MomentByID(cancelled, 302); !errors.Is(err, context.Canceled) {
		t.Fatal("cancelled storage read result")
	}
	if err := app.Close(); err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if sha256.Sum256(before) != sha256.Sum256(after) {
		t.Fatal("model registration/read changed database/schema or reconciled legacy state")
	}
	if _, err := store.MomentByID(ctx, 302); !errors.Is(err, moments.ErrRead) {
		t.Fatal("raw storage failure escaped")
	}
	t.Logf("eight tables mapped; one statement per explicit relationship read; no read-side mutation")
}
