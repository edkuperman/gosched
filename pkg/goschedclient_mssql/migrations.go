package goschedclient_mssql

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

type migration struct {
	Version int
	Name    string
	Path    string
}

var reMigration = regexp.MustCompile(`^(\d+)_.*\.sql$`)

func MigrateUp(ctx context.Context, db *sql.DB) error {
	if err := ensureSchemaMigrations(ctx, db); err != nil {
		return fmt.Errorf("ensure schema_migrations: %w", err)
	}

	ms, err := loadMigrations()
	if err != nil {
		return fmt.Errorf("load migrations: %w", err)
	}

	applied, err := appliedVersions(ctx, db)
	if err != nil {
		return fmt.Errorf("read applied versions: %w", err)
	}

	for _, m := range ms {
		if m.Version == 1 {
			continue // ensured separately
		}
		if applied[m.Version] {
			continue
		}

		b, err := migrationsFS.ReadFile(m.Path)
		if err != nil {
			return fmt.Errorf("read %s: %w", m.Name, err)
		}

		tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
		if err != nil {
			return err
		}

		if err := execSQLBatch(ctx, tx, string(b)); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("apply %s: %w", m.Name, err)
		}
		if err := markApplied(ctx, tx, m.Version); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("mark applied %s: %w", m.Name, err)
		}
		if err := tx.Commit(); err != nil {
			return err
		}

		fmt.Printf("mssql applied %03d (%s) at %s\n", m.Version, m.Name, time.Now().UTC().Format(time.RFC3339))
	}

	return nil
}

func loadMigrations() ([]migration, error) {
	entries, err := migrationsFS.ReadDir("migrations")
	if err != nil {
		return nil, err
	}

	var ms []migration
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		m := reMigration.FindStringSubmatch(name)
		if m == nil {
			continue
		}
		v, err := strconv.Atoi(m[1])
		if err != nil {
			return nil, fmt.Errorf("invalid migration version in %s: %w", name, err)
		}
		ms = append(ms, migration{
			Version: v,
			Name:    name,
			Path:    path.Join("migrations", name),
		})
	}
	sort.Slice(ms, func(i, j int) bool { return ms[i].Version < ms[j].Version })
	return ms, nil
}

type execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

func execSQLBatch(ctx context.Context, db execer, script string) error {
	for _, b := range splitOnGO(script) {
		stmt := strings.TrimSpace(b)
		if stmt == "" {
			continue
		}
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}

func splitOnGO(s string) []string {
	lines := strings.Split(s, "\n")
	var out []string
	var cur []string

	flush := func() {
		out = append(out, strings.Join(cur, "\n"))
		cur = nil
	}

	for _, line := range lines {
		if strings.EqualFold(strings.TrimSpace(line), "GO") {
			flush()
			continue
		}
		cur = append(cur, line)
	}
	flush()
	return out
}

func ensureSchemaMigrations(ctx context.Context, db *sql.DB) error {
	b, err := migrationsFS.ReadFile("migrations/001_schema_migrations.sql")
	if err != nil {
		return err
	}
	return execSQLBatch(ctx, db, string(b))
}

func appliedVersions(ctx context.Context, db *sql.DB) (map[int]bool, error) {
	rows, err := db.QueryContext(ctx, `SELECT version FROM dbo.schema_migrations`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	m := map[int]bool{}
	for rows.Next() {
		var v int
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		m[v] = true
	}
	return m, rows.Err()
}

func markApplied(ctx context.Context, tx *sql.Tx, version int) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO dbo.schema_migrations(version, applied_at) VALUES (@p1, SYSUTCDATETIME())`, version)
	return err
}