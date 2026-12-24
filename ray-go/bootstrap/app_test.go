package bootstrap

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	http "github.com/goravel/framework/contracts/http"

	orm "github.com/goravel/framework/contracts/database/orm"
	sqlite "github.com/ncruces/go-sqlite3"
	"ray/ray-go/app/observability"
	"ray/ray-go/config"
	"ray/ray-go/internal/testfixtures"
)

func TestSQLiteConfiguration(t *testing.T) {
	t.Setenv("APP_KEY", strings.Repeat("k", 32))
	fixture := testfixtures.New(t)
	path := fixture.Copy(t)
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var logs bytes.Buffer
	app, err := Boot(config.Settings{Environment: "testing", Key: strings.Repeat("k", 32), Database: path}, observability.New(&logs), "test", "test-commit")
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	app.Framework.MakeRoute().Get("/internal-test/panic", func(ctx http.Context) http.Response { panic("secret-sentinel") })
	for _, test := range []struct {
		path   string
		status int
	}{{"/health/live", 200}, {"/health/ready", 200}, {"/api/moments/", 404}, {"/internal-test/panic", 500}} {
		response := httptest.NewRecorder()
		app.Handler.ServeHTTP(response, httptest.NewRequest("GET", test.path, nil))
		if response.Code != test.status || response.Header().Get("Set-Cookie") != "" {
			t.Fatalf("%s: %d %s", test.path, response.Code, response.Body.String())
		}
	}
	for _, key := range []string{"goravel.session", "goravel.queue", "goravel.grpc", "goravel.cache"} {
		if slices.Contains(app.Framework.Bindings(), any(key)) {
			t.Errorf("unneeded binding: %s", key)
		}
	}
	var fk, timeout int
	if err := app.Health.Database.QueryRow("PRAGMA foreign_keys").Scan(&fk); err != nil {
		t.Fatal(err)
	}
	if err := app.Health.Database.QueryRow("PRAGMA busy_timeout").Scan(&timeout); err != nil {
		t.Fatal(err)
	}
	if fk != 1 || timeout != 1000 || app.Health.Database.Stats().MaxOpenConnections != 1 {
		t.Fatalf("configuration: %d %d", fk, timeout)
	}
	afterBoot, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(before, afterBoot) {
		t.Fatalf("startup/health changed canonical bytes: %v", err)
	}
	canonical, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatal(err)
	}
	if app.Framework.MakeOrm().DatabaseName() != canonical {
		t.Fatalf("database identity must be canonical filename: %q", app.Framework.MakeOrm().DatabaseName())
	}
	t.Run("Django schema and legacy values", func(t *testing.T) {
		var username, password string
		var active bool
		var migrations int
		if err := app.Health.Database.QueryRow("SELECT username,password,is_active FROM auth_user WHERE id=101").Scan(&username, &password, &active); err != nil {
			t.Fatal(err)
		}
		if username != "fixture-author" || !active || !strings.HasPrefix(password, "pbkdf2_sha256$") {
			t.Fatal("legacy identity representation changed")
		}
		if err := app.Health.Database.QueryRow("SELECT count(*) FROM django_migrations").Scan(&migrations); err != nil || migrations != 31 {
			t.Fatalf("migration history: %d %v", migrations, err)
		}
		var observed time.Time
		var latitude float64
		var empty sql.NullTime
		if err := app.Health.Database.QueryRow("SELECT observed_at,latitude FROM moments_moment WHERE id=302").Scan(&observed, &latitude); err != nil {
			t.Fatal(err)
		}
		if !observed.Equal(time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)) || latitude != 41.123456 {
			t.Fatal("legacy datetime/decimal decode")
		}
		if err := app.Health.Database.QueryRow("SELECT observed_at FROM moments_moment WHERE id=301").Scan(&empty); err != nil || empty.Valid {
			t.Fatal("legacy null decode")
		}
	})
	t.Run("every connection and replacement enforces pragmas", func(t *testing.T) {
		db := app.Health.Database
		db.SetMaxOpenConns(2)
		db.SetMaxIdleConns(2)
		defer db.SetMaxOpenConns(1)
		defer db.SetMaxIdleConns(1)
		first, err := db.Conn(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		defer first.Close()
		second, err := db.Conn(context.Background())
		if err != nil {
			_ = first.Close()
			t.Fatal(err)
		}
		defer second.Close()
		for _, conn := range []*sql.Conn{first, second} {
			var fk, busy int
			if err := conn.QueryRowContext(context.Background(), "PRAGMA foreign_keys").Scan(&fk); err != nil {
				t.Fatal(err)
			}
			if err := conn.QueryRowContext(context.Background(), "PRAGMA busy_timeout").Scan(&busy); err != nil {
				t.Fatal(err)
			}
			if fk != 1 || busy != 1000 {
				t.Fatalf("connection pragmas %d %d", fk, busy)
			}
			tx, err := conn.BeginTx(context.Background(), nil)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := tx.Exec("INSERT INTO moments_momentperson(id,moment_id,person_id,role) VALUES(900001,301,999999,'present')"); err != nil {
				_ = tx.Rollback()
				t.Fatalf("Django FK should defer until commit: %v", err)
			}
			if err := tx.Commit(); !errors.Is(err, sqlite.CONSTRAINT_FOREIGNKEY) {
				t.Fatalf("deferred FK commit: %v", err)
			}
			var count int
			if err := conn.QueryRowContext(context.Background(), "SELECT count(*) FROM moments_momentperson WHERE id=900001").Scan(&count); err != nil || count != 0 {
				t.Fatalf("failed commit leaked: %d %v", count, err)
			}
		}
		// Zero idle connections deterministically forces new physical connections.
		db.SetMaxIdleConns(0)
		_ = first.Close()
		_ = second.Close()
		if db.Stats().OpenConnections != 0 {
			t.Fatal("connections not released")
		}
		db.SetMaxIdleConns(1)
		if err := db.QueryRow("PRAGMA foreign_keys").Scan(&fk); err != nil || fk != 1 {
			t.Fatal("replacement connection lost FK enforcement")
		}
		if err := db.QueryRow("PRAGMA busy_timeout").Scan(&timeout); err != nil || timeout != 1000 {
			t.Fatal("replacement connection lost timeout")
		}
	})
	t.Run("Goravel transaction atomicity and commit failure", func(t *testing.T) {
		original := "Fixture custom"
		for _, outcome := range []string{"callback error", "panic", "deferred FK commit"} {
			sentinel := errors.New("synthetic transaction rollback")
			err := app.Framework.MakeOrm().Transaction(func(tx orm.Query) error {
				if _, err := tx.Exec("UPDATE moments_moment SET title=? WHERE id=302", "temporary transaction value"); err != nil {
					return err
				}
				if outcome == "panic" {
					panic("synthetic transaction rollback")
				}
				if outcome == "deferred FK commit" {
					_, err := tx.Exec("INSERT INTO moments_momentperson(id,moment_id,person_id,role) VALUES(900001,301,999999,'present')")
					return err
				}
				return sentinel
			})
			if err == nil {
				t.Fatalf("%s unexpectedly committed", outcome)
			}
			if outcome == "callback error" && !errors.Is(err, sentinel) {
				t.Fatal(err)
			}
			if outcome == "deferred FK commit" && !errors.Is(err, sqlite.CONSTRAINT_FOREIGNKEY) {
				t.Fatal(err)
			}
			var title string
			if err := app.Health.Database.QueryRow("SELECT title FROM moments_moment WHERE id=302").Scan(&title); err != nil || title != original {
				t.Fatalf("rollback state: %q %v", title, err)
			}
		}
		if err := app.Framework.MakeOrm().Transaction(func(tx orm.Query) error {
			_, err := tx.Exec("UPDATE moments_moment SET title=? WHERE id=302", original)
			return err
		}); err != nil {
			t.Fatalf("pool unusable after failure: %v", err)
		}
	})
	// Framework/ORM log messages and bound values must not bypass safe logging.
	app.Framework.MakeLog().With(map[string]any{"token": "secret-sentinel"}).Error("secret-sentinel")
	if strings.Contains(logs.String(), "secret-sentinel") {
		t.Fatal("framework log leak")
	}
	if err := app.Health.Database.Close(); err != nil {
		t.Fatal(err)
	}
	result := httptest.NewRecorder()
	app.Handler.ServeHTTP(result, httptest.NewRequest("GET", "/health/ready", nil))
	if result.Code != 503 || strings.Contains(result.Body.String(), path) {
		t.Fatal("failed readiness leaked details or returned success")
	}
	// Transaction tests above make deliberate scratch writes. Canonical seed and
	// independent Django/Go baseline copies are checked by the fixture helper.
	actual := []string{}
	for _, provider := range Providers() {
		actual = append(actual, reflect.TypeOf(provider).String())
	}
	if len(actual) != 7 {
		t.Fatal(actual)
	}
}
