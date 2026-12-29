# cmd

## Overview

Package `cmd` builds the system console commands of a popgres app (`serve`, `superuser` and `restore`). `PocketBase.Start` in the root package registers them. The directory also holds the separate `popgres-import` program.

## Interface

- `NewServeCommand(app core.App, showStartBanner bool) *cobra.Command`: `serve [domain(s)]`, starts the web server with `apis.Serve`. Flags: `--origins` (CORS, default `*`), `--http`, `--https`.
- `NewSuperuserCommand(app core.App) *cobra.Command`: `superuser` with these subcommands:
  - `upsert <email> <password>`, `create <email> <password>`, `update <email> <password>`, `delete <email>`
  - `otp <email>`: creates a one time password and prints it.
  - `ips [ip or subnet...]`: replaces the `SuperuserIPs` setting. Without arguments it clears the restriction.
- `NewRestoreCommand(app core.App) *cobra.Command`: `restore <backup> --yes`, restores a local zip file or, if there is no such file, the backup with that name in the backups storage.
- popgres-import: [popgres-import/EGM.md](./popgres-import/EGM.md) - separate binary that imports a PocketBase `pb_data` directory.

## Invariants

- The commands use the app passed to the constructor and do not bootstrap it. The caller does it (`PocketBase.Execute` in the root package).
- `serve` listens on `127.0.0.1:8090` without domains, and on `0.0.0.0:80` and `0.0.0.0:443` with at least one domain. Explicit `--http` and `--https` values win.
- `serve` treats `http.ErrServerClosed` as a normal exit.
- `superuser delete` succeeds with a warning if the account does not exist. `update` and `otp` return an error in that case.
- `superuser otp` requires OTP auth to be enabled in the `_superusers` collection.
- `restore` changes nothing without `--yes`. All app instances must be stopped first; the command asks for it but does not check it.
- `restore` requires an app that exposes `DatabaseURL()` and `LogsDatabaseURL()`.
- No package outside `popgres-import` may import a SQLite driver.

## Side Effects

- `serve` opens the network listeners.
- `superuser` creates, updates or deletes `_superusers` records and OTPs, or updates the app settings.
- `restore` drops and recreates the database objects of the backup and replaces the local data files that are part of it (`core.RestoreBackupArchive`). A backup from the storage is first downloaded to a `popgres_backup_*.zip` temp file, which is removed at the end.
- All commands print their result to the console. `superuser otp` prints the password in clear text.

## Verification

- Run: `go test ./cmd/...`
- `POPGRES_TEST_URL` must point to the Postgres test template database (see [CONTRIBUTING.md](../CONTRIBUTING.md)).
- Only the `superuser` command has tests in this package (`superuser_test.go`).
