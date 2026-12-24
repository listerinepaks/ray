package config

import (
	"errors"
	"net"
	"os"
	"strconv"
	"time"

	"github.com/subosito/gotenv"
)

// Settings contains validated deployment inputs, never arbitrary facade config.
type Settings struct {
	Environment     string
	Address         string
	Key             string
	Database        string
	ShutdownTimeout time.Duration
}

// LoadEnvFiles follows Quickmill precedence: process > .env > config/.env.
// Errors deliberately omit file contents and parser messages, which may contain secrets.
func LoadEnvFiles(paths ...string) error {
	for _, path := range paths {
		if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
			continue
		} else if err != nil {
			return errors.New("environment_file_unreadable")
		}
		values, err := gotenv.Read(path)
		if err != nil {
			return errors.New("environment_file_invalid")
		}
		for key, value := range values {
			if _, exists := os.LookupEnv(key); !exists {
				if err := os.Setenv(key, value); err != nil {
					return errors.New("environment_value_invalid")
				}
			}
		}
	}
	return nil
}

func Read(getenv func(string) string) (Settings, error) {
	env := getenv("APP_ENV")
	if env == "" {
		env = "local"
	}
	if env != "local" && env != "testing" {
		return Settings{}, errors.New("environment_not_authorized")
	}
	debug := getenv("APP_DEBUG")
	if debug != "" && debug != "false" && debug != "0" {
		return Settings{}, errors.New("debug_not_supported")
	}
	host := getenv("APP_HOST")
	if host == "" {
		host = "127.0.0.1"
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return Settings{}, errors.New("listener_must_be_loopback")
	}
	port := getenv("APP_PORT")
	if port == "" {
		port = "8092"
	}
	number, err := strconv.Atoi(port)
	if err != nil || number < 1 || number > 65535 {
		return Settings{}, errors.New("port_invalid")
	}
	key := getenv("APP_KEY")
	if len(key) != 32 {
		return Settings{}, errors.New("app_key_must_be_32_bytes")
	}
	timeout := 5 * time.Second
	if value := getenv("RAY_SHUTDOWN_TIMEOUT"); value != "" {
		timeout, err = time.ParseDuration(value)
		if err != nil || timeout < time.Second || timeout > 30*time.Second {
			return Settings{}, errors.New("shutdown_timeout_invalid")
		}
	}
	return Settings{Environment: env, Address: net.JoinHostPort(host, strconv.Itoa(number)), Key: key,
		Database: getenv("DB_DATABASE"), ShutdownTimeout: timeout}, nil
}
