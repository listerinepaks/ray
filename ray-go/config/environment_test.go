package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfigurationRejectsUnsafeInputs(t *testing.T) {
	base := map[string]string{"APP_KEY": strings.Repeat("k", 32)}
	for _, test := range []struct{ name, key, value string }{
		{"production", "APP_ENV", "production"}, {"public bind", "APP_HOST", "0.0.0.0"},
		{"bad key", "APP_KEY", "secret-sentinel"}, {"debug", "APP_DEBUG", "true"},
		{"port", "APP_PORT", "70000"}, {"drain", "RAY_SHUTDOWN_TIMEOUT", "0s"},
	} {
		t.Run(test.name, func(t *testing.T) {
			values := map[string]string{}
			for k, v := range base {
				values[k] = v
			}
			values[test.key] = test.value
			_, err := Read(func(key string) string { return values[key] })
			if err == nil || strings.Contains(err.Error(), test.value) {
				t.Fatalf("unsafe config accepted or echoed: %v", err)
			}
		})
	}
	settings, err := Read(func(key string) string { return base[key] })
	if err != nil || settings.Address != "127.0.0.1:8092" {
		t.Fatalf("defaults: %#v %v", settings, err)
	}
}

func TestEnvironmentPrecedenceAndSafeErrors(t *testing.T) {
	t.Setenv("RAY_ENV_TEST_EXTERNAL", "process")
	for _, key := range []string{"RAY_ENV_TEST_FIRST", "RAY_ENV_TEST_SECOND"} {
		previous, existed := os.LookupEnv(key)
		_ = os.Unsetenv(key)
		t.Cleanup(func() {
			if existed {
				_ = os.Setenv(key, previous)
			} else {
				_ = os.Unsetenv(key)
			}
		})
	}
	directory := t.TempDir()
	first := filepath.Join(directory, "first")
	second := filepath.Join(directory, "second")
	_ = os.WriteFile(first, []byte("RAY_ENV_TEST_EXTERNAL=file\nRAY_ENV_TEST_FIRST=first\n"), 0600)
	_ = os.WriteFile(second, []byte("RAY_ENV_TEST_FIRST=second\nRAY_ENV_TEST_SECOND=second\n"), 0600)
	if err := LoadEnvFiles(first, second, filepath.Join(directory, "missing")); err != nil {
		t.Fatal(err)
	}
	if os.Getenv("RAY_ENV_TEST_EXTERNAL") != "process" || os.Getenv("RAY_ENV_TEST_FIRST") != "first" || os.Getenv("RAY_ENV_TEST_SECOND") != "second" {
		t.Fatal("precedence changed")
	}
	_ = os.WriteFile(first, []byte("secret-sentinel invalid assignment"), 0600)
	if err := LoadEnvFiles(first); err == nil || strings.Contains(err.Error(), "sentinel") {
		t.Fatalf("parser leak: %v", err)
	}
}
