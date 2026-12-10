package config

import (
	"log/slog"
	"os"
	"path/filepath"
	"testing"
)

func TestCheckReadOnlyDir(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "f")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	if err := CheckReadOnlyDir(filepath.Join(dir, "missing")); err == nil {
		t.Error("missing dir: want error")
	}
	if err := CheckReadOnlyDir(file); err == nil {
		t.Error("regular file: want error")
	}
	if err := CheckReadOnlyDir(dir); err == nil {
		t.Error("writable dir: want error")
	}
}

func TestLoadRejectsInvalidValues(t *testing.T) {
	cases := map[string]map[string]string{
		"bad listen": {EnvListen: "8080"},
		"bad level":  {EnvLogLevel: "verbose"},
		"writable":   {EnvDataDir: t.TempDir()},
	}
	for name, env := range cases {
		t.Run(name, func(t *testing.T) {
			for k, v := range env {
				t.Setenv(k, v)
			}
			if _, err := Load(); err == nil {
				t.Fatal("want error")
			}
		})
	}
}

func TestParseLevel(t *testing.T) {
	got, err := parseLevel("WARN")
	if err != nil || got != slog.LevelWarn {
		t.Fatalf("parseLevel(WARN) = %v, %v", got, err)
	}
}

func TestListenPort(t *testing.T) {
	if p, err := ListenPort(":8080"); err != nil || p != "8080" {
		t.Fatalf("ListenPort = %q, %v", p, err)
	}
	if _, err := ListenPort("8080"); err == nil {
		t.Fatal("want error")
	}
}
