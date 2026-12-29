# DB Utils

## Overview
SQL helpers that replace the SQLite specific parts of PocketBase with PostgreSQL ones: index definitions, JSON expressions, and the source of the `popgres_*` SQL functions.

## Interface
- `ParseIndex(createIndexExpr) Index` (`index.go`), with `Index` (`IsValid`, `Build`, `BuildPostgres`) and `IndexColumn`.
- `FindSingleColumnUniqueIndex(indexes, column) (Index, bool)`. `HasSingleColumnUniqueIndex` is deprecated.
- `NormalizeIdentifierQuotes(expr) string`: changes backtick quotes to double quotes.
- `JSONEach`, `JSONArrayLength`, `JSONExtract` (`json.go`): return SQL expressions.
- `AliasOrIdentifier(columnOrTableIdentifier) string` (`select.go`).
- SQL constants (`pg_functions.go`): `PostgresFunctionsSQL`, made of `PostgresJSONFunctionsSQL` and `PostgresStrftimeFunctionsSQL`, and the matching `Drop*` constants.

## Invariants
- `Index.Build` returns the stored definition (the PocketBase format with backticks). `Index.BuildPostgres` returns the SQL to execute. Do not mix them.
- `BuildPostgres` changes `COLLATE NOCASE` to a `lower(col)` expression, drops `BINARY` and keeps other collations.
- Both return an empty string for an invalid index. An index needs a name, a table and at least one column.
- `ParseIndex` does not return errors: check `IsValid`. If one column cannot be parsed, all the columns are cleared.
- `FindSingleColumnUniqueIndex` ignores the case of the column name and any `WHERE` clause.
- The JSON expressions need the `popgres_*` functions in the database. The migrations create them in the main and in the logs schema.
- `JSONExtract` returns SQL NULL for a missing path and for a JSON null. A value that is not a JSON array counts as an array of one element.
- `popgres_strftime` works in UTC and returns NULL for invalid values, modifiers or formats.
- The column names given to the JSON helpers are not escaped here: pass trusted identifiers.

## Side Effects
- None. The package only builds strings.

## Verification
- Run: `go test ./tools/dbutils/...`
