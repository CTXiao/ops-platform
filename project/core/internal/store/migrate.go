package store

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// MigrateFiles applies SQL files in the given order and records each version.
// An already applied version is skipped; the first failure stops the run.
func (s *SQLiteStore) MigrateFiles(ctx context.Context, paths []string) error {
	applied, err := s.appliedMigrations(ctx)
	if err != nil {
		return err
	}
	for _, path := range paths {
		version := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
		if applied[version] {
			continue
		}
		body, readErr := os.ReadFile(path)
		if readErr != nil {
			return fmt.Errorf("migration %s: %w", version, readErr)
		}
		tx, txErr := s.db.BeginTx(ctx, nil)
		if txErr != nil {
			return txErr
		}
		if _, execErr := tx.ExecContext(ctx, string(body)); execErr != nil {
			_ = tx.Rollback()
			return fmt.Errorf("migration %s: %w", version, execErr)
		}
		if _, insertErr := tx.ExecContext(ctx, `INSERT INTO schema_migration (version, applied_at) VALUES (?, ?)`,
			version, time.Now().UTC().Format(time.RFC3339Nano)); insertErr != nil {
			_ = tx.Rollback()
			return fmt.Errorf("migration %s: record: %w", version, insertErr)
		}
		if commitErr := tx.Commit(); commitErr != nil {
			return commitErr
		}
	}
	return nil
}

func (s *SQLiteStore) appliedMigrations(ctx context.Context) (map[string]bool, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT version FROM schema_migration`)
	if err != nil {
		if strings.Contains(err.Error(), "no such table") {
			return map[string]bool{}, nil
		}
		return nil, err
	}
	defer rows.Close()
	applied := map[string]bool{}
	for rows.Next() {
		var version string
		if scanErr := rows.Scan(&version); scanErr != nil {
			return nil, scanErr
		}
		applied[version] = true
	}
	return applied, rows.Err()
}
