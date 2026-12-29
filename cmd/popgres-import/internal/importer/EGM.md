# importer

## Overview

Package `importer` copies the collections, records, settings, logs and local storage files of a PocketBase SQLite `pb_data` directory into a popgres (Postgres) app. It is internal to the [popgres-import](../../EGM.md) command. User guide: [MIGRATING.md](../../../../docs/MIGRATING.md).

## Interface

- `Import(app core.App, pbDataDir string, opts Options) (*Report, error)`: runs the import into an already bootstrapped app. It does not copy the storage files.
- `CopyStorage(pbDataDir, popgresDataDir string) error`: copies the local `storage` directory. It returns no error when the source has none.
- `Options`: `SkipLogs` (skip `auxiliary.db`) and `Force` (allow a target that already has non-system collections).
- `Report`: the counts (`Collections`, `Records`, `Params`, `Logs`), the `Storage` note and the findings (`FailedViews`, `FailedIndexes`, `FailedRules`, `APIOnlyRules`).
  - `(*Report).String()`: human readable summary.
  - `(*Report).HasManualChanges()`: true if there are failed views, indexes or rules. `APIOnlyRules` does not count.

## Invariants

- This is the only popgres package allowed to depend on a SQLite driver (`modernc.org/sqlite`). The CI checks that nothing outside `cmd/popgres-import` links one.
- Without `Force`, `Import` stops if the target has any non-system collection other than `users`.
- Non-system target collections that match a source collection by id or name are deleted and recreated, so that the source field ids and options are kept. This includes `users`, even without `Force`.
- System collections are never deleted. With `Force`, the records of every imported non-view collection, system ones included, are deleted before the copy so that a repeated import does not duplicate them.
- The records and `_params` are written in one transaction. The collections are imported before it and the logs after it, so a failed import can leave the collections in place.
- Records are inserted with direct SQL, not with `app.Save`: ids, password hashes and token keys are kept, and model validations and record hooks do not run.
- `convertValue` maps the SQLite values by field type. Multi-value fields always become a JSON array, empty dates become `NULL`, and invalid JSON text is stored as a JSON string.
- Failed views and indexes do not stop the import. The views are imported one by one, and an index that Postgres rejects is removed from its collection, reported, and the import is retried (`importWithoutFailedIndexes`, up to about 100 retries).
- After the copy, `checkRules` executes the API rules of all non-system collections of the target, as a guest and as a record of each auth collection. It only reports the rules, it never changes them.
- `reorderCollections` rewrites the `_collections` rows in the source `rowid` order.
- `Import` unbinds the core hook that deletes the files of the deleted models (`__pbFilesManagerDelete__`), so the app must be used only for the import. The replaced collections keep their id, and with S3 their files are the original PocketBase files.
- The source must not be in use by a running PocketBase. `openSQLite` opens it read-only with a `file:` URI (the driver ignores the options of a plain path), and as `immutable` only if there is no `-wal` or `-journal` file, because SQLite would ignore their changes.
- `CopyStorage` replaces the existing files (temp file and rename) and never deletes the other files of the target.

## Side Effects

- Reads `data.db` and, unless `SkipLogs` is set, `auxiliary.db` from the source directory. They are not changed, but SQLite can create a `-shm` file if there is a `-wal` file.
- Deletes, creates and updates collections and their tables, rewrites `_collections`, and replaces the `_params` rows with the same id in the target database.
- Inserts the logs in `_logs` through `app.AuxDB()`. The ones already imported are skipped (`ON CONFLICT DO NOTHING`), but `Report.Logs` counts all source rows.
- Reloads the app settings and the cached collections.
- `CopyStorage` writes files in `<popgresDataDir>/storage`.

## Verification

- Run: `go test ./cmd/popgres-import/internal/importer/...`
- `POPGRES_TEST_URL` must point to the Postgres test template database (see [CONTRIBUTING.md](../../../../CONTRIBUTING.md)).
