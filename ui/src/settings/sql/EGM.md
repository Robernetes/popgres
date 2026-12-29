# sql

## Overview
The SQL console. It runs raw SQL in the Postgres database of the app and shows the result in a table that can be sorted and exported as CSV.

## Interface
- `pageSQLConsole(route)`: the page of the `#/settings/sql` route.
- Result fields used from `app.pb.sql.run`: `columns`, `rows`, `affectedRows` and `execTime`.

## Invariants
- Queries that contain a write keyword ask for a confirmation. The list is in `needConfirmation` and must match `knownWriteQueryPrefixes` in `apis/sql.go`. It is only a warning in the page, not a permission check, and it does not include every statement that can write.
- When `settings.meta.hideControls` is on, the first query also asks for a confirmation.
- The server returns at most 1000 rows and stops after 3 minutes. Only the result of the last statement is returned, and all values are strings.
- The table shows 250 rows at first, and the CSV has only the rows that are shown.
- Sorting compares text, also for numbers.

## Side Effects
- `app.pb.sql.run`, which can change or delete any data in the database.
- Saves the last 10 successful queries as plain text in `localStorage`, as `pbSQLConsoleHistory`.
- Leaving the page or running an empty query cancels the pending request.
- Downloads CSV files and writes `app.store.title`.

## Verification
- Run: `npm --prefix ui run build`
- This only checks that the dashboard bundles: `ui` has no automated tests. The script runs `dprint fmt` first, which can rewrite source files, and regenerates `ui/dist`.
