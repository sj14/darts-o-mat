package store

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"github.com/skudra-go/ant"
	"github.com/skudra-go/ant/migrate"
)

//go:embed migrations
var migrationFiles embed.FS

// Keep the release directories and the numeric versions recorded by older servers.
type migrationSource string

func (dir migrationSource) Snapshot(context.Context) ([]byte, error) { return nil, nil }

func (dir migrationSource) List(context.Context) ([]migrate.Migration, error) {
	files, err := fs.Glob(migrationFiles, string(dir)+"/*/*.tx.up.sql")
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no migrations in %s", dir)
	}
	var changes []migrate.Migration
	for _, file := range files {
		data, err := migrationFiles.ReadFile(file)
		if err != nil {
			return nil, err
		}
		version, name, _ := strings.Cut(strings.TrimSuffix(path.Base(file), ".tx.up.sql"), "_")
		changes = append(changes, migrate.Migration{Kind: migrate.Versioned, Version: version, Name: name, File: file, SQL: string(data)})
	}
	return changes, nil
}

// Preserve the advisory lock shared with older replicas during a rolling upgrade.
const migrationLock = 0x6461727473

func migrateSchema(ctx context.Context, db *database) error {
	engine := db.Dialect().Name()
	exists := "SELECT EXISTS (SELECT 1 FROM sqlite_master WHERE type='table' AND name='bun_migrations')"
	if engine == "postgres" {
		exists = "SELECT to_regclass('bun_migrations') IS NOT NULL"
		unlock, err := advisoryLock(ctx, db, migrationLock)
		if err != nil {
			return err
		}
		defer unlock()
	}
	// Once started, finish recording the migrations even during server shutdown.
	ctx = context.WithoutCancel(ctx)
	cfg := migrate.Config{Source: migrationSource("migrations/" + engine), NoLock: true}
	var legacy bool
	if err := db.DB().QueryRowContext(ctx, exists).Scan(&legacy); err != nil {
		return err
	}
	if legacy {
		versions, err := ant.Raw[string](db, "SELECT name FROM bun_migrations").All(ctx)
		if err != nil {
			return err
		}
		cfg.Skip = versions
	}
	return migrate.Up(ctx, db, cfg)
}
