# Adopt Ant's migration workflow

**Goal** — Define the server schema in Go, generate reviewed SQL for SQLite and PostgreSQL, and let Ant check both databases for drift. Existing installations must keep their data and upgrade on startup without extra tools.

The [store](../../internal/server/store/store.go) already uses Ant for queries and transactions. The [migration runner](../../internal/server/store/migrate.go) reads hand-written SQL from release directories and skips versions recorded by Bun. The [schema tests](../../internal/server/store/migrate_test.go) adjust types, defaults and index expressions before comparing the schemas. The steps below retire those adjustments where Ant can handle them directly.

Work through the steps in order. Keep each step independently reviewable and tick it off when its completion criteria hold for both databases.

## 1. Restore the statistics defaults

- [ ] Check [Ant issue #372](https://github.com/skudra-go/ant/issues/372) and [PR #416](https://github.com/skudra-go/ant/pull/416). Prefer a released fix. If it is pending, try the patch locally before changing the pinned dependency.
- [ ] Restore the model defaults for `discipline` in `game_stats`, `tournament_stats` and `quits`, and for `bots` in `game_stats`.
- [ ] Exercise `InsertMany` with `ON CONFLICT DO NOTHING`. Mix zero and explicit values in both orders, repeat a key and read the results back.
- [ ] Remove the statistics default overrides from the schema tests once the writes work.

**Done when** SQLite accepts the batches, explicit values survive, and duplicate results leave the original rows unchanged. SQLite does not allow `DEFAULT` as a cell in a `VALUES` list. The proposed fix groups compatible rows and omits defaulted columns.

## 2. Establish the target schema

- [ ] Use the registered models in `store.database` to generate a clean schema for each dialect in a disposable database. Keep a separate copy built from the existing SQL migrations.
- [ ] Run Ant's native `drift` check on both pairs. Check whether it already handles type aliases, generated IDs, default expressions and the partial unique email index.
- [ ] Record the remaining differences and review the generated SQL. Use `diff` to compare models with a saved snapshot and `drift` to compare a live database with its expected schema. Creating a snapshot alone changes no tables.
- [ ] Agree on the two PostgreSQL representation decisions below before writing conversions.

| Current storage | Ant default | Decision or check |
| --- | --- | --- |
| SQLite `VARCHAR`, `TIMESTAMP`, `DOUBLE PRECISION` | `TEXT`, `DATETIME`, `REAL` | Check timestamp reads, ordering and coordinates. Rebuild only where necessary. |
| PostgreSQL unbounded `VARCHAR` | `TEXT` | Check unique constraints, indexes and defaults. |
| PostgreSQL `BIGINT` for Go `uint64` | `NUMERIC(20,0)` | Prefer Ant's mapping. Consider `int64` separately only if the domain and API allow it. |
| PostgreSQL `BIGINT` nanoseconds for Go `time.Duration` | `INTERVAL` | Decide whether microsecond precision is acceptable. Keep integer storage if exact nanoseconds must survive. |

**Done when** each remaining difference has an explicit conversion or a documented reason to retain the existing storage. Avoid global test substitutions that would also mask mistakes in future tables.

## 3. Upgrade existing databases safely

- [ ] Before trying an upgrade, back up representative databases and verify that the backups restore. Include partially migrated and fully migrated Bun installations, plus databases opened by the Ant experiment.
- [ ] Add forward migrations for both dialects. Preserve released SQL, version numbers and checksums. Review generated drops, renames, required columns and data conversions by hand.
- [ ] On SQLite, preserve IDs, autoincrement counters, constraints and indexes across table rebuilds. On PostgreSQL, verify duration units and precision with known values. Check compatibility with older replicas before a rolling deployment.
- [ ] Compare accounts, games, settings, dart positions and statistics before and after the upgrade. Check that the next insert gets a fresh ID and that restarting applies nothing twice.

**Done when** a fresh install and every supported upgrade path converge on the same schema with the expected data. Document any necessary deployment precautions before rollout.

## 4. Use Ant's migration layout and generator

- [ ] Configure a separate migration directory and snapshot per dialect. Verify the layout with the pinned Ant version. Keep SQL and snapshots in version control and embed everything the server needs at startup.
- [ ] Move existing files without changing their contents or version identities. Verify history recognition before removing the custom `migrationSource`. Defer squashing until upgrades from every supported version are covered.
- [ ] Evaluate Ant's `baseline` for importing Bun history. Only baseline through a verified contiguous prefix of applied migrations. Keep the existing skip logic until an automatic, restart-safe replacement handles older installations.
- [ ] Add a developer command such as `make migrations` that runs Ant's `diff` for both dialects. Keep hand-written data changes alongside the generated DDL.
- [ ] Preserve PostgreSQL startup serialization, cancellation behavior and the single-process SQLite setup.

Proposed layout under `internal/server/store/migrations/`

```text
sqlite/versions/
    <version>_<name>.sql
    schema.snapshot.json
postgres/versions/
    <version>_<name>.sql
    schema.snapshot.json
```

**Done when** one model edit generates both SQL files and snapshots, a second run produces no changes, and startup needs neither a migration CLI nor network access to download tools.

## 5. Replace the custom schema comparison

- [ ] Run Ant's native `drift` check for both dialects in CI. Also check that snapshots match the Go models so a missing migration cannot pass unnoticed.
- [ ] Deliberately change a column, a default and an index in disposable databases. Confirm the checks report each mismatch, then remove the manual schema rewrites they supersede.
- [ ] Retain coverage for legacy upgrades, restart safety, concurrent PostgreSQL startup, transaction rollback and mixed statistics batches.
- [ ] Run `go test ./...` and `go vet ./...`. Follow the [server instructions](../../internal/server/AGENTS.md#testing) to enable the PostgreSQL tests on an isolated instance. Verify the server still builds with `CGO_ENABLED=0`.
- [ ] Update the [database documentation](../../internal/server/AGENTS.md#database), the [server TODO](../../internal/server/TODO.md#technical) and the Nix dependency hash if dependencies changed.

**Done when** both databases pass native drift checks and intentional discrepancies fail. Keep any unavoidable exception narrow and explain it where it is implemented.

## Routine for future schema changes

1. Edit the Go model and register any new table.
2. Generate migrations for both dialects.
3. Review both SQL files and add any required data changes.
4. Verify fresh installs, upgrades and drift checks.
5. Commit models, SQL and snapshots together.

The dedicated [pgx notification bus](../../internal/server/store/bus.go) stays in place. Application-specific data changes, such as assigning the first administrator, remain explicit SQL.

[Ant migration guide](https://skudra.net/migrations/overview) · [Ant migration CLI](https://github.com/skudra-go/ant/blob/main/migrate/cli.go)
