# popgres Blueprint

## System Overview

popgres is a fork of PocketBase v0.40.6 that runs on PostgreSQL 17 or later instead of SQLite. One Go binary contains the REST API, realtime, auth, file storage, an MCP server and the dashboard. It can also be used as a Go framework.

This file is the entry point of the EGM contracts: each package has an `EGM.md` with its interface, invariants and side effects. For installation and use, read [README.md](./README.md). For the development setup, read [CONTRIBUTING.md](./CONTRIBUTING.md). For the differences with PocketBase and how to merge a new version of it, read [UPSTREAM.md](./UPSTREAM.md).

The packages are layered. An arrow means "imports":

```mermaid
flowchart TD
    base["examples/base (popgres binary)"] --> root["popgres (this directory)"]
    base --> plugins
    root --> cmd
    root --> migrations
    cmd --> apis
    plugins --> apis
    apis --> forms
    apis --> mails
    apis --> ui["ui (embedded dashboard)"]
    forms --> mails
    forms --> core
    mails --> core
    migrations --> core
    importer["cmd/popgres-import (separate binary)"] --> migrations
    importer --> core
    core --> cluster["core/cluster"]
    core --> tools
```

The diagram leaves out some direct imports that skip a layer, for example from `apis` to `core` and `tools`.

## Local Interface & Invariants

The root directory is the Go package `popgres`.

| File | Owns |
|---|---|
| `popgres.go` | `PocketBase` (the app launcher), `Config`, the global flags, start and shutdown |
| `popgres_dev.go` | The embedded Postgres of the dev mode and the `dev reset` command |
| `popgres_dev_binaries.go` | Download and checksum verification of the embedded Postgres binaries |

Interface:

- `New()` and `NewWithConfig(Config)` create a `PocketBase`. It embeds `core.App` and has the cobra `RootCmd`.
- `(*PocketBase).Start()` registers the `serve`, `superuser`, `restore` and `dev` commands and then calls `Execute()`. `Execute()` alone doesn't register them.
- Global flags: `--dir`, `--encryptionEnv`, `--dev`, `--queryTimeout`.
- `ResetDevPostgres(dataDir)`, `DevPostgresDirName` (`.pg`) and `Version`, which the release build sets.

Invariants:

- The constructors open no database connection. `Execute` bootstraps the app, except for an unknown command, help, version, the `dev` commands or an app that is already bootstrapped.
- The global flags are parsed in the constructor, before the app exists. Their parse errors are ignored there, because `Execute` parses them again.
- The embedded Postgres is used only in dev mode without a database URL, neither in `Config.DatabaseURL` nor in `DATABASE_URL`. `New()` turns on the dev mode under `go run`.
- The embedded Postgres runs with `fsync=off`, so it is only for development data.
- On the platforms listed in `devPostgresJarSHA256`, the binaries are verified with a checksum built into popgres. Changing `devPostgresVersion` requires new checksums. The other platforms rely on the checks of the `embedded-postgres` library.
- `ResetDevPostgres` refuses to run while `postmaster.pid` exists.
- On shutdown, the app closes its connections before the embedded Postgres stops.

Side effects:

- Importing the package registers the system migrations.
- `Execute` listens for the interrupt and `SIGTERM` signals.
- The dev mode downloads Postgres from Maven Central on the first start, caches it in the user cache directory, writes to `<dataDir>/.pg` and starts a server on a free local port. It can also set `POPGRES_PG_DUMP` and `POPGRES_PG_RESTORE` for the process.

## Subdirectories & System Boundaries

- apis: [apis/EGM.md](./apis/EGM.md) - HTTP layer: routes, middlewares, realtime, MCP endpoint, server start and shutdown.
- bench: [bench/EGM.md](./bench/EGM.md) - Load generator that compares popgres with PocketBase.
- cmd: [cmd/EGM.md](./cmd/EGM.md) - The console commands, and the separate `popgres-import` program.
- core: [core/EGM.md](./core/EGM.md) - The `App` interface, collections, fields, records, API rules, row level security, settings, migrations, logs and backups.
- core/cluster: [core/cluster/EGM.md](./core/cluster/EGM.md) - Coordination of several instances through Postgres.
- examples: [examples/EGM.md](./examples/EGM.md) - `examples/base` is the source of the released binary.
- forms: [forms/EGM.md](./forms/EGM.md) - Validation and submit of the record and settings forms.
- mails: [mails/EGM.md](./mails/EGM.md) - The auth emails.
- migrations: [migrations/EGM.md](./migrations/EGM.md) - System migrations of the Postgres schema.
- plugins: [plugins/EGM.md](./plugins/EGM.md) - Optional JavaScript hooks, `migrate` command and self-update commands.
- scripts: [scripts/EGM.md](./scripts/EGM.md) - Test, CI and fixture scripts.
- tools: [tools/EGM.md](./tools/EGM.md) - General purpose packages: search, router, hooks, storage, OAuth2, types and others.
- ui: [ui/EGM.md](./ui/EGM.md) - The dashboard and the Go package that embeds it.

Directories without a contract: `tests` (test app, fixtures, PocketBase golden files, end to end and SDK tests), `docs` (user documentation), `assets` (logos), `ui/public` (vendored libraries, fonts and images), `ui/dist` (generated) and `ui/src/css` (styles).

## Global Invariants

- **Import direction.** `tools` never imports `core` or `apis`, and `core` never imports `apis`, `forms`, `mails` or `migrations`.
- **PocketBase compatibility.** The REST API, its JSON responses and the official SDKs must keep working. The tests compare the responses with `tests/golden/`. A different response needs a reason in `docs/COMPATIBILITY.md` and `tests/golden/accepted.txt`.
- **Inherited files.** Mark every change to a PocketBase file with a `// popgres: <reason>` comment. Put new features in their own files when possible.
- **PostgreSQL only.** Versions 17 and 18 are supported, so don't use features that exist only in 18. `scripts/check-sql-patterns.sh` rejects SQL that works only in SQLite.
- **No SQLite in the main binary.** Only `cmd/popgres-import` may depend on a SQLite driver. The CI checks it.
- **SQL values are parameters.** Never put user input into the SQL text.
- **Two layers of access rules.** The API evaluates the collection rules, and `core` also compiles them to row level security policies for direct SQL clients. A nil rule means superusers only, and an empty rule means everyone. A change in how rules are evaluated must cover both layers.
- **Time macros in policies are SQL.** Macros such as `@now` are evaluated by Postgres on each query, not when a policy is compiled. See [core](./core/EGM.md).
- **Several instances share one database.** Shared state belongs in Postgres, not in `app.Store()` or on the local disk. Publish cluster messages after the commit, with ids only. They can be lost, so cached state also needs a resync.
- **Cluster mode limits.** It requires S3 file storage and doesn't support the built-in HTTPS server, automigrate or hooks watching.
- **Transactions.** Inside `RunInTransaction` use only the app passed to the callback. Hook handlers must call `e.Next()`.
- **Offline restore.** Backups are restored with the `popgres restore` command while all the instances are stopped. The in-place restore of PocketBase isn't supported.
- **Generated files.** Never edit `ui/dist`, `plugins/jsvm/internal/types/generated/types.d.ts` or `tests/data/data.pg.sql` by hand.

## Global Side Effects

- **Main database** (`DATABASE_URL`): the system and record tables, the `pgcrypto` and `vector` extensions, the `popgres_*` SQL functions, the `popgres_rls` schema, advisory locks and `NOTIFY` messages. The logs go to the `_aux` schema, or to the database in `POPGRES_LOGS_URL`.
- **Database server**: the roles `popgres_anon`, `popgres_authenticated` and `popgres_api` are shared by all the popgres databases of the server. With `POPGRES_REALTIME_SOURCE=replication`, a publication and a logical replication slot, which retains WAL while no instance consumes it.
- **Files**: the data directory (`popgres_data` by default), and S3 if it is enabled for files or backups.
- **Processes**: `pg_dump` and `pg_restore` for the backups.
- **Network**: SMTP, OAuth2 providers, S3 and, in the dev mode, Maven Central.

Environment variables read by the server:

| Variable | Purpose |
|---|---|
| `DATABASE_URL`, `POPGRES_LOGS_URL` | Connection strings of the main and logs databases |
| `POPGRES_DB_MAX_CONNS`, `POPGRES_DB_CONN_MAX_LIFETIME` | Size of the main pool, and lifetime of the connections of both pools |
| `POPGRES_CLUSTER` | Turns on the cluster mode |
| `POPGRES_REALTIME_SOURCE` | `hooks` (default) or `replication` |
| `POPGRES_RLS_STRICT` | Runs the main list and view queries of the API under the row level security policies |
| `POPGRES_PG_DUMP`, `POPGRES_PG_RESTORE` | Paths of the Postgres client tools |

## System Verification

Run everything from the repository root. The Go tests need `POPGRES_TEST_URL`, pointing to the Postgres test template database (see [CONTRIBUTING.md](./CONTRIBUTING.md)).

- Run: `make test`
- The same suite with the PocketBase parity check, as in the CI: `make test-accept`
- Only this package: `go test .`
- Lint and SQL patterns: `make lint` and `./scripts/check-sql-patterns.sh`
- Build: `go build ./...`
- Dashboard: `npm --prefix ui run build`. It can reformat the sources and regenerates `ui/dist`.
