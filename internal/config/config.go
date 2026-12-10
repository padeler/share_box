// Package config loads and validates runtime configuration from environment variables.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"strings"
	"syscall"
)

// Environment variable names.
const (
	EnvListen   = "SHAREBOX_LISTEN"
	EnvDataDir  = "SHAREBOX_DATA_DIR"
	EnvLogLevel = "SHAREBOX_LOG_LEVEL"
)

// Documented defaults, matching the container layout.
const (
	DefaultListen   = ":8080"
	DefaultDataDir  = "/data"
	DefaultLogLevel = "info"
)

// Config is the validated runtime configuration.
type Config struct {
	Listen   string
	DataDir  string
	LogLevel slog.Level
}

// Load reads configuration from the environment and validates it.
func Load() (Config, error) {
	listen := envOr(EnvListen, DefaultListen)
	if _, _, err := net.SplitHostPort(listen); err != nil {
		return Config{}, fmt.Errorf("%s=%q: invalid host:port: %w", EnvListen, listen, err)
	}

	level, err := parseLevel(envOr(EnvLogLevel, DefaultLogLevel))
	if err != nil {
		return Config{}, err
	}

	dataDir := envOr(EnvDataDir, DefaultDataDir)
	if err := CheckReadOnlyDir(dataDir); err != nil {
		return Config{}, fmt.Errorf("%s=%q: %w", EnvDataDir, dataDir, err)
	}

	return Config{Listen: listen, DataDir: dataDir, LogLevel: level}, nil
}

// ListenPort returns the port component of a host:port listen address.
func ListenPort(listen string) (string, error) {
	_, port, err := net.SplitHostPort(listen)
	if err != nil {
		return "", fmt.Errorf("invalid listen address %q: %w", listen, err)
	}
	return port, nil
}

// CheckReadOnlyDir verifies that path is a readable directory that this process cannot write to.
// The data directory must be mounted read-only; a writable mount is a deployment error.
func CheckReadOnlyDir(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("stat data dir: %w", err)
	}
	if !info.IsDir() {
		return errors.New("data dir is not a directory")
	}
	if err := syscall.Access(path, accessR|accessX); err != nil {
		return fmt.Errorf("data dir is not readable: %w", err)
	}
	if syscall.Access(path, accessW) == nil {
		return errors.New("data dir is writable; mount it read-only (e.g. \":ro\") and/or run as a read-only user")
	}
	return nil
}

// access(2) mode bits.
const (
	accessX = 0x1
	accessW = 0x2
	accessR = 0x4
)

func envOr(key, def string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return def
}

func parseLevel(s string) (slog.Level, error) {
	switch strings.ToLower(s) {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return 0, fmt.Errorf("%s=%q: must be one of debug, info, warn, error", EnvLogLevel, s)
	}
}
