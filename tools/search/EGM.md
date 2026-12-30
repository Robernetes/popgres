# Search

## Overview
Converts the `filter`, `sort` and paging parameters of the API to PostgreSQL queries and runs them. The expressions keep the PocketBase (SQLite) behaviour as far as possible, and add vector and full text search.

## Interface
- `NewProvider(fieldResolver) *Provider` (`provider.go`), with chained setters (`Query`, `Filter`, `AddFilter`, `Sort`, `AddSort`, `Page`, `PerPage`, `CountCol`, `SkipTotal`, `Sequential`, `MaxFilterExprLimit`, `MaxSortExprLimit`) and `Parse`, `Exec`, `ParseAndExec`. It returns a `Result`.
- `FilterData` (`filter.go`): `BuildExpr`, `BuildExprWithLimit`.
- `SortField` with `BuildExpr`, `ParseSortFromString`, `SortAsc`, `SortDesc` (`sort.go`).
- `FieldResolver`, `ResolverResult`, `NullFallbackPreference`, `SimpleFieldResolver` and `NewSimpleFieldResolver` (`simple_field_resolver.go`).
- `ValueType` and its constants (`filter_pg.go`): the SQL type hint of an operand.
- `MultiMatchSubquery`, `Join` (`multi_match_subquery.go`).
- `TokenFunctions` (`token_functions.go`): the `geoDistance` and `strftime` filter functions.
- `MacroSQLResolver` and `MacroSQL` (`macro_sql.go`): a resolver that implements it gets the time macros as SQL expressions instead of values. Used for the expressions stored in the database (the RLS policies).
- Full text search (`text_search.go`): `IsValidTextSearchConfig`, `TextSearchConfigLiteral`, `TextSearchQueryExpr`, `DefaultTextSearchConfig`, `MaxTextSearchQueryLength`.
- Limits, query parameter names and `Err*` errors (`provider.go`).

## Invariants
- Filter values are always bound as parameters, never written in the SQL. Sort expressions have no parameters, so `@vectorDistance` parses each number and `@textRank` encodes the text as hex.
- `MacroSQL` can't be a bound param: the caller must inline its SQL. Code that reads the Go value of a param must handle it, because `cast.ToString` returns an empty string for it. Each macro of `identifierMacros` needs its equivalent in `macroSQL`.
- Only the fields accepted by the `FieldResolver` can be used. `NewSimpleFieldResolver()` without fields rejects all of them.
- Limits: 200 expressions per filter, 3500 bytes per filter, 8 sort fields, 255 bytes per sort field (400,000 for `@vectorDistance`), 1000 rows per page (default 30).
- The 255 byte limit includes the arguments of `@textRank`. `@vectorDistance` has its own limit, because the vector is part of the sort field.
- The count and the data queries run at the same time. Use `Sequential(true)` when the query belongs to a transaction. `SkipTotal(true)` skips the count and returns -1 totals.
- `=` and `!=` treat NULL and the empty text as equal, unless one side has `NullFallbackDisabled` (for example, a JSON path).
- `~` is `ILIKE`, without case. If the value has no `%`, it is wrapped in `%` and its wildcards are escaped. The result of a function or a column on the right side is wrapped in the SQL, and its params are not changed (`isLikeParamOperand`).
- If only one side is JSON, the other is converted to `jsonb`. A value that does not fit the type of the column is compared as text instead of failing. This needs `ResolverResult.JSON` and `Type` to be correct.
- A normal operator over a multiple relation requires all the related rows to match. The `?` operators (`?=`, `?~`, and so on) require only one.
- A full text field must be on the left and accepts only `~`, `!~`, `?~` and `?!~`, with a text value of at most 1000 bytes.
- `@rowid` is not supported because PostgreSQL has no row id. `@random` is.
- The generated SQL needs the `popgres_*` functions of [dbutils](../dbutils/EGM.md).

## Side Effects
- `Exec` runs a SELECT and, unless it is skipped, a COUNT query, in two goroutines when they are concurrent. The rest of the package only builds expressions.
- Keeps up to 500 parsed filters in a package level cache.
- `Parse` and `Exec` change the `Provider`, which is not safe for concurrent use.

## Verification
- Run: `go test ./tools/search/...`
- `POPGRES_TEST_URL` must point to the Postgres test template database (see `CONTRIBUTING.md`).
