# migratecmd

## Overview

Package `migratecmd` adds the `migrate` command to an app and, optionally, writes a migration file each time a collection changes through the API (automigrate). It generates JS or Go migration files. JS migrations also need the [jsvm](../jsvm/EGM.md) plugin to run.

## Interface

- `Register(app core.App, rootCmd *cobra.Command, config Config) error`: adds the command (skipped if `rootCmd` is nil) and binds the automigrate hooks.
- `MustRegister(app, rootCmd, config)`: the same, but panics on error.
- `Config`: `Dir`, `Automigrate`, `TemplateLang`.
- `TemplateLangJS` (`"js"`) and `TemplateLangGo` (`"go"`, the default).
- `ErrEmptyTemplate`: returned by the diff templates when the collection has no changes to migrate.
- Command `migrate`:
  - `up` (default), `down [number]`, `history-sync`: run by `core.MigrationsRunner` with the system and app migrations.
  - `create <name>`: writes a blank migration file.
  - `collections`: writes a snapshot of all collections.

## Invariants

- `Dir` defaults to `<DataDir>/../pb_migrations` for JS and `<DataDir>/../migrations` for Go. The base name of `Dir` is the package name of the Go files.
- Automigrate is turned off, with a warning, in cluster mode, because the files are written on the disk of a single node.
- Automigrate listens only to the collection create, update and delete API requests (`OnCollection*Request`). Changes made in code with `app.Save` and the collections import request do not create a file.
- The migration is generated after the collection change (`e.Next()`), so an error while writing it does not undo the change.
- The `_migrations` row and the file are written in the same transaction, so the new file is already marked as applied in the local database.
- The OAuth2 providers and the `created` and `updated` dates are never written to a migration.
- Diffs match the fields by id. Changes only in the order of the fields are ignored.
- Snapshots are imported with `deleteMissing=false`, and their down migration does nothing.
- The JS files start with a fixed reference to `../pb_data/types.d.ts` (`jsTypesDirective`). It only affects the editor autocompletion, and it does not match the default popgres data directory (`popgres_data`).
- File names are `<unix seconds>_<name>.<lang>`. A collection name that ends in `test` gets a final `_`, so that the file is not a `_test` file.

## Side Effects

- Creates `Dir` if it is missing and writes files in it.
- Automigrate inserts rows in the `_migrations` table.
- `up` and `down` change the database schema and data through the migrations; `history-sync` deletes the rows of missing files.
- `create`, `collections` and `down` ask for confirmation in the terminal (default: no).

## Verification

- Run: `go test ./plugins/migratecmd/...`
- `POPGRES_TEST_URL` must point to the Postgres test template database (see [CONTRIBUTING.md](../../CONTRIBUTING.md)).
