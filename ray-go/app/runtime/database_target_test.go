package runtime

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	_ "github.com/ncruces/go-sqlite3/driver"
)

func scratchDatabase(t *testing.T) string {
	t.Helper()
	root := filepath.Join(os.TempDir(), "ray-migration")
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	directory, err := os.MkdirTemp(root, "ray-go-test-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(directory) })
	path := filepath.Join(directory, "scratch.sqlite3")
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec("CREATE TABLE fixture(id INTEGER PRIMARY KEY)"); err != nil {
		t.Fatal(err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestDatabaseIsolation(t *testing.T) {
	path := scratchDatabase(t)
	working := t.TempDir()
	dsn, err := DatabaseDSN(path, working)
	if err != nil || !strings.Contains(dsn, "mode=rw") {
		t.Fatalf("valid scratch: %s %v", dsn, err)
	}
	if _, err = DatabaseDSN("file://"+path+"?mode=rw", working); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(filepath.Dir(path), "alias.sqlite3")
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}
	parentLink := filepath.Join(filepath.Dir(path), "parent-alias")
	if err := os.Symlink(filepath.Dir(path), parentLink); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(filepath.Dir(path), "missing.sqlite3")
	fifo := filepath.Join(filepath.Dir(path), "fifo.sqlite3")
	if err := syscall.Mkfifo(fifo, 0600); err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"/opt/ray/db.sqlite3", "../db.sqlite3", ":memory:", missing, link, fifo,
		filepath.Join(parentLink, filepath.Base(path)), "file://remote" + path, "file:" + path + "?mode=rwc",
		"file:" + path + "?_pragma=foreign_keys(0)", "file:" + path + "?mode=rw&mode=rw"} {
		if _, err := DatabaseDSN(value, working); err == nil {
			t.Errorf("unsafe target accepted: %s", value)
		}
	}
	if _, err := os.Stat(missing); !os.IsNotExist(err) {
		t.Fatal("missing file created")
	}
	for _, name := range []string{"seed", "django"} {
		directory := filepath.Join(filepath.Dir(path), name)
		if err := os.Mkdir(directory, 0700); err != nil {
			t.Fatal(err)
		}
		contents, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		copy := filepath.Join(directory, "db.sqlite3")
		if err := os.WriteFile(copy, contents, 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := DatabaseDSN(copy, working); err == nil {
			t.Fatalf("protected fixture copy accepted: %s", name)
		}
	}
	hardlink := filepath.Join(filepath.Dir(path), "hard.sqlite3")
	if err := os.Link(path, hardlink); err != nil {
		t.Fatal(err)
	}
	if _, err := DatabaseDSN(path, working); err == nil {
		t.Fatal("hardlinked target accepted")
	}
}
