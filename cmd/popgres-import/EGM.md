# popgres-import

## Overview

Command line program that imports a PocketBase `pb_data` directory into a popgres database. It is a separate binary so that the main popgres binary does not link a SQLite driver. User guide: [MIGRATING.md](../../docs/MIGRATING.md).

## Interface

Usage: `popgres-import [flags] <pb_data dir>`

| Flag | Meaning |
|---|---|
| `-db` | Target Postgres connection string (default: the `DATABASE_URL` env variable). |
| `-dir` | popgres data directory where the storage files are copied. If empty, the files are not copied. |
| `-encryptionEnv` | Name of the env variable with the encryption key of the PocketBase settings. |
| `-skipLogs` | Do not import the request logs. |
| `-force` | Import into a database that already has collections. |
| `-debug` | Print the executed SQL statements. |

Exit codes: `0` success, `1` error, `2` wrong usage, `3` imported, but the report lists something that needs manual changes.

- internal: [internal/EGM.md](./internal/EGM.md) - the import logic (`importer.Import`, `importer.CopyStorage`).

## Invariants

- Exactly one positional argument and a target database are required.
- The app is bootstrapped before the import, so the system migrations (blank import of `migrations`) are applied to the target database first.
- The storage files are copied only after the database import succeeds. If the copy fails, the report is printed and the program exits with `1`. The database is already imported, so the import must be repeated with `-force`.
- All the logic is in `run`, which returns the exit code. Do not use `os.Exit` or `log.Fatal` in it, because they skip the deferred cleanup (temp directory removal and `ClearBootstrap`).
- The usage must not print the value of `DATABASE_URL`, because it has the credentials.

## Side Effects

- Writes to the target database (see the [importer contract](./internal/importer/EGM.md)).
- Creates a `popgres_import_*` temp directory, used as the app data directory when `-dir` is empty.
- With `-dir`, creates or replaces files in that directory.
- Prints the report to stdout.

## Verification

- Run: `go test ./cmd/popgres-import/...`
- The tests need `POPGRES_TEST_URL` to point to the Postgres test template database (see [CONTRIBUTING.md](../../CONTRIBUTING.md)).
