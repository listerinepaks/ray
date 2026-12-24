// Package testfixtures builds canonical synthetic databases for Go integration
// tests. It is never imported by the application entrypoint.
package testfixtures

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

type Bundle struct{ root, repository string }

// New requires the existing Django fixture tool/dependencies, never production
// settings or a pre-existing user database. Failure is a test failure, not a skip.
func New(t testing.TB) *Bundle {
	t.Helper()
	repository, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(repository, "scripts/migration/fixtures.py")); err == nil {
			break
		}
		parent := filepath.Dir(repository)
		if parent == repository {
			t.Fatal("canonical fixture generator not found; run tests in the Ray checkout")
		}
		repository = parent
	}
	scratch := filepath.Join(os.TempDir(), "ray-migration")
	if err := os.MkdirAll(scratch, 0700); err != nil {
		t.Fatal(err)
	}
	root, err := os.MkdirTemp(scratch, "go-sqlite-fixtures-")
	if err != nil {
		t.Fatal(err)
	}
	bundle := &Bundle{root: root, repository: repository}
	t.Cleanup(func() { _ = os.RemoveAll(root) })
	bundle.command(t, "--output", filepath.Join(root, "bundle"))
	t.Cleanup(func() { bundle.command(t, "--check", filepath.Join(root, "bundle")) })
	return bundle
}

func (b *Bundle) command(t testing.TB, args ...string) {
	t.Helper()
	python := filepath.Join(b.repository, ".venv/bin/python")
	if _, err := os.Stat(python); err != nil {
		python, err = exec.LookPath("python3")
		if err != nil {
			t.Fatal("Python 3 with Ray's Django dependencies is required")
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, python, append([]string{"-B", filepath.Join(b.repository, "scripts/migration/fixtures.py")}, args...)...)
	command.Dir = b.repository
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("canonical fixture tool failed: %v\n%s", err, output)
	}
}

// Copy makes a private, closed-file copy of the immutable DELETE-journal seed.
// WAL/live database copying is deliberately not implemented by this test helper.
func (b *Bundle) Copy(t testing.TB) string {
	t.Helper()
	directory, err := os.MkdirTemp(b.root, "case-")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(directory, "db.sqlite3")
	contents, err := os.ReadFile(filepath.Join(b.root, "bundle/seed/db.sqlite3"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, contents, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}
