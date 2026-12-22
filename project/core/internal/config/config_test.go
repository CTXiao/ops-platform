package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadPrecedence(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte(`{"addr":":7000","db":"file.db"}`), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	env := func(key string) string {
		if key == "OPS_ADDR" {
			return ":8000"
		}
		return ""
	}

	settings, err := Load(path, map[string]string{}, env)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if settings.Addr != ":8000" {
		t.Fatalf("addr = %q, want env :8000", settings.Addr)
	}
	if settings.DBPath != "file.db" {
		t.Fatalf("db = %q, want file.db", settings.DBPath)
	}
	if settings.WebDir != "core/frontend/dist" {
		t.Fatalf("default lost: %q", settings.WebDir)
	}

	settings, err = Load(path, map[string]string{"addr": ":9000"}, env)
	if err != nil {
		t.Fatalf("Load flags: %v", err)
	}
	if settings.Addr != ":9000" {
		t.Fatalf("flag must win: %q", settings.Addr)
	}
}

func TestLoadRejectsMalformedFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte("{"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	if _, err := Load(path, nil, nil); err == nil {
		t.Fatal("malformed config must fail")
	}
}

func TestResolveSecret(t *testing.T) {
	t.Setenv("OPS_TEST_SECRET", "s3cret")
	value, err := ResolveSecret("env://OPS_TEST_SECRET")
	if err != nil || value != "s3cret" {
		t.Fatalf("env resolve = %q, %v", value, err)
	}

	dir := t.TempDir()
	file := filepath.Join(dir, "secret.txt")
	if err := os.WriteFile(file, []byte("file-secret\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	value, err = ResolveSecret("secret://" + file)
	if err != nil || value != "file-secret" {
		t.Fatalf("secret resolve = %q, %v", value, err)
	}
	if _, err := ResolveSecret("plain-text"); err == nil {
		t.Fatal("plain text must be rejected")
	}
	if _, err := ResolveSecret("vault://x"); err == nil {
		t.Fatal("vault must be rejected until configured")
	}
}
