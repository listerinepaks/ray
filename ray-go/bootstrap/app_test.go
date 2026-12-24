package bootstrap

import (
	"bytes"
	"database/sql"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	http "github.com/goravel/framework/contracts/http"

	_ "github.com/ncruces/go-sqlite3/driver"
	"ray/ray-go/app/observability"
	"ray/ray-go/config"
)

func TestSQLiteScaffoldHealthAndProviders(t *testing.T) {
	t.Setenv("APP_KEY", strings.Repeat("k", 32))
	root := filepath.Join(os.TempDir(), "ray-migration")
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	directory, err := os.MkdirTemp(root, "scaffold-test-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(directory)
	path := filepath.Join(directory, "scratch.sqlite3")
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec("CREATE TABLE fixture (id INTEGER PRIMARY KEY)"); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()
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
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("scaffold changed database bytes")
	}
	actual := []string{}
	for _, provider := range Providers() {
		actual = append(actual, reflect.TypeOf(provider).String())
	}
	if len(actual) != 7 {
		t.Fatal(actual)
	}
}
