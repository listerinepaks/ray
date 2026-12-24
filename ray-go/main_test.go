package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	_ "github.com/ncruces/go-sqlite3/driver"
)

func TestProcessBootHealthAndSIGTERM(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "ray-go")
	build := exec.Command(filepath.Join(goruntime.GOROOT(), "bin/go"), "build", "-mod=readonly", "-trimpath", "-buildvcs=false", "-o", binary, ".")
	build.Env = append(os.Environ(), "CGO_ENABLED=0", "GOTOOLCHAIN=local")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v %s", err, output)
	}
	root := filepath.Join(os.TempDir(), "ray-migration")
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	scratch, err := os.MkdirTemp(root, "scaffold-process-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(scratch)
	path := filepath.Join(scratch, "scratch.sqlite3")
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("CREATE TABLE fixture(id INTEGER PRIMARY KEY)"); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()
	for _, test := range []struct {
		name, path string
		ready      int
	}{{"empty", "", 503}, {"sqlite", path, 200}} {
		t.Run(test.name, func(t *testing.T) {
			listener, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			port := listener.Addr().(*net.TCPAddr).Port
			_ = listener.Close()
			var output bytes.Buffer
			cmd := exec.Command(binary)
			cmd.Dir = t.TempDir()
			cmd.Stdout = &output
			cmd.Stderr = &output
			cmd.Env = append(os.Environ(), "APP_ENV=testing", "APP_DEBUG=false", "APP_KEY="+strings.Repeat("k", 32),
				"APP_HOST=127.0.0.1", fmt.Sprintf("APP_PORT=%d", port), "DB_DATABASE="+test.path, "RAY_SHUTDOWN_TIMEOUT=2s")
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			done := make(chan error, 1)
			go func() { done <- cmd.Wait() }()
			defer func() { _ = cmd.Process.Kill() }()
			client := &http.Client{Timeout: time.Second}
			url := fmt.Sprintf("http://127.0.0.1:%d", port)
			live := false
			deadline := time.Now().Add(10 * time.Second)
			for time.Now().Before(deadline) {
				response, err := client.Get(url + "/health/live")
				if err == nil {
					live = response.StatusCode == 200
					_, _ = io.Copy(io.Discard, response.Body)
					_ = response.Body.Close()
					if live {
						break
					}
				}
				select {
				case err := <-done:
					t.Fatalf("early exit: %v %s", err, output.String())
				default:
				}
				time.Sleep(20 * time.Millisecond)
			}
			if !live {
				t.Fatal("boot health deadline")
			}
			response, err := client.Get(url + "/health/ready")
			if err != nil {
				t.Fatal(err)
			}
			_, _ = io.Copy(io.Discard, response.Body)
			_ = response.Body.Close()
			if response.StatusCode != test.ready || response.Header.Get("Set-Cookie") != "" {
				t.Fatalf("readiness: %d", response.StatusCode)
			}
			client.CloseIdleConnections()
			if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
				t.Fatal(err)
			}
			select {
			case err := <-done:
				if err != nil {
					t.Fatalf("shutdown: %v %s", err, output.String())
				}
			case <-time.After(4 * time.Second):
				t.Fatal("SIGTERM shutdown deadline")
			}
			for _, line := range strings.Split(strings.TrimSpace(output.String()), "\n") {
				if !json.Valid([]byte(line)) {
					t.Fatalf("non-JSON process output: %q", line)
				}
			}
			if !strings.Contains(output.String(), `"msg":"server_stopped"`) {
				t.Fatalf("missing shutdown record: %s", output.String())
			}
		})
	}
}
