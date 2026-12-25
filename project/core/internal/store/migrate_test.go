package store

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestMigrateFilesAppliesInOrderAndSkipsApplied(t *testing.T) {
	dir := t.TempDir()
	sqlStore, err := NewSQLite(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("NewSQLite: %v", err)
	}
	defer sqlStore.Close()
	if err := sqlStore.Migrate(context.Background(), "schema/001_init.sql"); err != nil {
		t.Skipf("schema path unavailable: %v", err)
	}

	first := filepath.Join(dir, "001_create_widget.sql")
	second := filepath.Join(dir, "002_add_widget_name.sql")
	if err := os.WriteFile(first, []byte("CREATE TABLE widget (id TEXT PRIMARY KEY);\n"), 0o644); err != nil {
		t.Fatalf("write first: %v", err)
	}
	if err := os.WriteFile(second, []byte("ALTER TABLE widget ADD COLUMN name TEXT;\n"), 0o644); err != nil {
		t.Fatalf("write second: %v", err)
	}

	if err := sqlStore.MigrateFiles(context.Background(), []string{first, second}); err != nil {
		t.Fatalf("MigrateFiles: %v", err)
	}
	if err := sqlStore.MigrateFiles(context.Background(), []string{first, second}); err != nil {
		t.Fatalf("second MigrateFiles must skip applied: %v", err)
	}
}

func TestMigrateFilesStopsOnFailure(t *testing.T) {
	dir := t.TempDir()
	sqlStore, err := NewSQLite(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("NewSQLite: %v", err)
	}
	defer sqlStore.Close()

	broken := filepath.Join(dir, "001_broken.sql")
	later := filepath.Join(dir, "002_later.sql")
	if err := os.WriteFile(broken, []byte("CREATE TABLE broken (;\n"), 0o644); err != nil {
		t.Fatalf("write broken: %v", err)
	}
	if err := os.WriteFile(later, []byte("CREATE TABLE later (id TEXT);\n"), 0o644); err != nil {
		t.Fatalf("write later: %v", err)
	}

	if err := sqlStore.MigrateFiles(context.Background(), []string{broken, later}); err == nil {
		t.Fatal("broken migration must fail")
	}
	var count int
	if err := sqlStore.db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'later'`).Scan(&count); err != nil {
		t.Fatalf("query: %v", err)
	}
	if count != 0 {
		t.Fatal("later migration must not run after failure")
	}
}
