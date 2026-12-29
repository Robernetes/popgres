# migrations

## Overview

The system migrations that create the popgres schema on PostgreSQL, plus the `Register` helper for app migrations. Importing the package is enough to register them: each file adds itself to `core.SystemMigrations` in `init()`. The root `popgres` package, `cmd/popgres-import` and the test app import it for that effect. The runner is in [core](../core/EGM.md).

## Interface

- `Register(up, down func(app core.App) error, optFilename ...string)` (`1640988000_init.go`): adds a user migration to `core.AppMigrations`. The name defaults to the caller's file name. The Go templates of `plugins/migratecmd` use it.

System migrations, in the order in which they run:

| File | Creates |
|---|---|
| `1640987999_popgres_functions.go` | The `pgcrypto` extension, `popgres_id()` and the SQL helpers of `dbutils.PostgresFunctionsSQL` |
| `1640988000_aux_init.go` | The `_aux` schema, the `_logs` table with its indexes, and the SQL helpers again for that schema |
| `1640988000_init.go` | `_params`, `_collections` and the collections `_mfas`, `_otps`, `_externalAuths`, `_authOrigins`, `_superusers` and `users` |
| `1761400000_popgres_cluster.go` | The `UNLOGGED` tables `_kv_ttl`, `_cron_runs`, `_rate_limits` and `_realtime_events` |
| `1761500000_popgres_rls.go` | The row level security roles, schema and policies (`core.InstallRLS`) |
| `1761600000_popgres_rls_tokens.go` | The v1.1 RLS changes: fixes the `search_path` of `popgres_strftime` and reinstalls RLS if it is installed |
| `1761700000_popgres_rls_macros.go` | The v1.2 RLS change: regenerates the policies of the rules with time macros (`core.SyncRLSPolicies`) |

## Invariants

- Migrations are sorted by file name (`core.MigrationsList`). The functions migration must stay before `1640988000_init.go`, because the system tables use `popgres_id()` as the default of their primary key.
- The file name is also the identity of a migration, so do not rename one that was released.
- `_params.value` is `TEXT`, not `JSONB`, because the settings can be stored encrypted.
- The cluster tables are `UNLOGGED` on purpose. Their data is temporary and may be lost if Postgres crashes, so do not keep durable data there.
- `_logs` lives in the auxiliary database connection, which may be a separate database. That is why the SQL helpers are created there too. This migration is applied again if the `_logs` table is missing (`ReapplyCondition`).
- `_mfas`, `_otps`, `_externalAuths` and `_authOrigins` can be listed and viewed only by their owner. The owner can also delete `_externalAuths` and `_authOrigins`.
- The default `users` collection allows public sign up (empty create rule). The other rules require the owner.
- RLS policies do not affect the app connection role, because it owns the tables.
- `1761600000_popgres_rls_tokens.go` and `1761700000_popgres_rls_macros.go` have no down migration.

## Side Effects

- Importing the package changes the global `core.SystemMigrations` list.
- Running the migrations creates extensions, functions, schemas, tables and policies, and RLS also creates database roles. Those roles are kept on uninstall, because other databases on the server could use them.
- The down migrations drop tables and their data.

## Verification

- This package has no tests of its own. The test app imports it, so the tests of the other packages run on this schema.
- Build: `go build ./migrations/...`
