package store

import (
	"context"
	"database/sql"
	"slices"
	"strings"
	"testing"

	"github.com/sj14/darts-o-mat/internal/server/store/storetest"
	"github.com/skudra-go/ant"
	"github.com/skudra-go/ant/dialect/sqlite"
	"github.com/skudra-go/ant/migrate"
	"github.com/skudra-go/ant/schema"
)

func TestSQLiteMigrationsMatchModels(t *testing.T) {
	t.Parallel()
	st, err := NewSQLite(t.Context(), ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	checkSchema(t, st.db)
}

func TestPostgresMigrationsMatchModels(t *testing.T) {
	t.Parallel()
	checkSchema(t, newPostgresDatabase(t, "darts_o_mat_schema").db)
}

func checkSchema(t *testing.T, db *database) {
	t.Helper()
	ctx := t.Context()
	if err := migrateSchema(ctx, db); err != nil {
		t.Fatal(err)
	}
	want, err := ant.SchemaOf[database](db.Dialect())
	if err != nil {
		t.Fatal(err)
	}
	d, err := db.Migrations()
	if err != nil {
		t.Fatal(err)
	}
	got, err := d.Inspector.Inspect(ctx, d, db.DB(), nil)
	if err != nil {
		t.Fatal(err)
	}
	got.Tables = slices.DeleteFunc(got.Tables, func(table *schema.Table) bool { return table.Name == "ant_migrations" })
	// The SQL files use the original column types. Ant chooses different names
	// for text, timestamps and floats, and different storage for Go durations and uint64.
	for _, table := range want.Tables {
		// Statistics always supply these values. Marking them as defaulted would
		// make Ant emit DEFAULT inside SQLite multi-row inserts with ON CONFLICT.
		switch table.Name {
		case "game_stats":
			table.Column("bots").Default = "false"
			fallthrough
		case "quits", "tournament_stats":
			table.Column("discipline").Default = "''"
		}
		for _, col := range table.Columns {
			switch col.Type {
			case "text", "VARCHAR":
				col.Type = "varchar"
				if got.Dialect == "postgres" {
					col.Type = "character varying"
				}
			case "datetime":
				col.Type = "timestamp"
			case "real":
				col.Type = "double precision"
			case "timestamptz":
				col.Type = "timestamp with time zone"
			case "numeric(20,0)", "interval":
				col.Type = "bigint"
			}
		}
	}
	for _, table := range got.Tables {
		// Both databases add parentheses to partial index predicates. PostgreSQL
		// also makes the implicit conversion from varchar to text explicit.
		for _, index := range table.Indexes {
			switch index.Where {
			case "(email <> '')", "((email)::text <> ''::text)":
				index.Where = "email <> ''"
			}
		}
		for _, col := range table.Columns {
			if col.Identity && strings.HasPrefix(col.Default, "nextval(") {
				col.Default = ""
			}
			col.Default = strings.ToLower(strings.TrimSuffix(col.Default, "::character varying"))
		}
	}
	plan, err := schema.Diff(got, want)
	if err != nil {
		t.Fatal(err)
	}
	for _, change := range plan.Changes {
		t.Error(change)
	}
}

func TestMigrationsIgnoreCancel(t *testing.T) {
	t.Parallel()
	pool, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	pool.SetMaxOpenConns(1)
	db, err := ant.Wrap[database](sqlite.Dialect, pool)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := migrateSchema(ctx, db); err != nil {
		t.Fatal(err)
	}
	checkHistory(t, db)
}

func checkHistory(t *testing.T, db *database) {
	t.Helper()
	cfg := migrate.Config{Source: migrationSource("migrations/" + db.Dialect().Name())}
	entries, err := migrate.Status(t.Context(), db, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) == 0 {
		t.Fatal("empty migration history")
	}
	for _, entry := range entries {
		if entry.State != migrate.Done {
			t.Errorf("migration %s: %s", entry.ID, entry.State)
		}
	}
}

func TestPostgresMigrationsConcurrently(t *testing.T) {
	t.Parallel()
	dsn := storetest.Postgres(t, "darts_o_mat_migrate_concurrently")
	const replicas = 4
	errs := make(chan error, replicas)
	for range replicas {
		go func() {
			st, err := NewPostgres(t.Context(), dsn)
			if err == nil {
				err = st.Close()
			}
			errs <- err
		}()
	}
	for range replicas {
		if err := <-errs; err != nil {
			t.Error(err)
		}
	}
	checkHistory(t, openPostgres(t, dsn).db)
}

// An older installation already has the initial schema and a real account.
// The next migration adds the admin flag and makes that account the first admin.
func TestUpgradeFromBun(t *testing.T) {
	t.Parallel()
	for _, engine := range []string{"sqlite", "postgres"} {
		t.Run(engine, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			driver, dsn := "sqlite", t.TempDir()+"/old.db"
			open := NewSQLite
			if engine == "postgres" {
				driver, dsn = "pgx", storetest.Postgres(t, "darts_o_mat_upgrade")
				open = NewPostgres
			}
			pool, err := sql.Open(driver, dsn)
			if err != nil {
				t.Fatal(err)
			}
			defer pool.Close()
			initial, err := migrationFiles.ReadFile("migrations/" + engine + "/since-v0.0.1/20261022000000_initial.tx.up.sql")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := pool.ExecContext(ctx, string(initial)); err != nil {
				t.Fatal(err)
			}
			_, err = pool.ExecContext(ctx, `CREATE TABLE bun_migrations (name VARCHAR NOT NULL);
		INSERT INTO bun_migrations VALUES ('20261022000000');
		INSERT INTO players (name) VALUES ('Alice');
		INSERT INTO accounts (username,password_hash,player_id) VALUES ('alice','hash',1);`)
			if err != nil {
				t.Fatal(err)
			}
			for range 2 {
				st, err := open(ctx, dsn)
				if err != nil {
					t.Fatal(err)
				}
				a, err := st.GetAccountByUsername(ctx, "alice")
				st.Close()
				if err != nil || !a.Admin || a.PlayerID != 1 || a.PasswordHash != "hash" {
					t.Fatalf("account after upgrade: %+v, %v", a, err)
				}
			}
			var reapplied int
			if err := pool.QueryRowContext(ctx, "SELECT COUNT(*) FROM ant_migrations WHERE version='20261022000000'").Scan(&reapplied); err != nil {
				t.Fatal(err)
			}
			if reapplied != 0 {
				t.Fatal("initial migration ran again")
			}
		})
	}
}
