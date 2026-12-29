# core/validators

## Overview

Shared [ozzo-validation](https://github.com/pocketbase/ozzo-validation) rules and error helpers used by [core](../EGM.md) and [forms](../../forms/EGM.md). Its most important job is turning a PostgreSQL unique violation into a field error that the API can return.

| File | Owns |
|---|---|
| `validators.go` | `ErrUnsupportedValueType`, `JoinValidationErrors` |
| `db.go` | Unique id rule, conversion of unique violations |
| `equal.go` | Generic equality rule |
| `file.go` | Size and mime type rules for uploaded files |
| `string.go` | Regex and IP or subnet rules |

## Interface

- `ErrUnsupportedValueType`: the error for a value of the wrong Go type (code `validation_unsupported_value_type`).
- `JoinValidationErrors(errA, errB) error`: merges two `validation.Errors`. If only one side is a non-empty `validation.Errors` it returns that one, otherwise `errors.Join`.
- `NormalizeUniqueIndexError(err, tableOrAlias, fieldNames) error`: turns SQLSTATE `23505` into `validation.Errors` with the code `validation_not_unique` for each matching field.
- `UniqueId(db, tableName) validation.RuleFunc`: fails with `validation_invalid_or_existing_id` if the id is already in the table.
- `Equal[T comparable](valueToCompare T) validation.RuleFunc`: fails with `validation_values_mismatch`.
- `UploadedFileSize(maxBytes)` and `UploadedFileMimeType(validTypes)`: rules for a `*filesystem.File`. Codes `validation_file_size_limit` and `validation_invalid_mime_type`.
- `IsRegex(value) error` and `IPOrSubnet(value) error`: used directly as rules, they are not factories.

## Invariants

- `NormalizeUniqueIndexError` must return the original error unchanged when it can't map it: nil, already `validation.Errors`, not a `23505`, another table, or no matching field. Callers pass every save error through it, so it must never swallow one.
- The violation is detected with `errors.As` on `*pgconn.PgError`, not from the error text. An error wrapped without `%w` loses the field level message.
- The column names are read from `PgError.Detail` (the text between `Key (` and `)=(`). Table and column matching is case-insensitive, and the result keeps the caller's field name casing.
- `UniqueId` fails closed: any query error other than `sql.ErrNoRows` counts as an existing id. It takes no lock, so it doesn't replace the database constraint.
- `UniqueId`, `IsRegex`, `IPOrSubnet` and the file rules accept empty values. Combine them with a `Required` rule if the value is mandatory. `Equal` does compare zero values.
- `UploadedFileMimeType` detects the type from the file content, never from the extension. An empty `validTypes` rejects every file.
- `Equal` dereferences pointers and compares the dynamic types too, so an `int` never equals an `int64`.
- In `JoinValidationErrors`, `errB` wins on duplicate keys, and a plain error is dropped if the other side is a non-empty `validation.Errors`.
- The error codes are part of the API responses. The code of `IPOrSubnet` is misspelled as `validation_invlaid_ip_or_subnet`; correcting it changes the contract.

## Side Effects

- `UniqueId` runs one `SELECT` with the given builder.
- `UploadedFileMimeType` opens, reads and closes the uploaded file.

## Verification

- Run: `go test ./core/validators/...`
- `db_test.go` uses the test app, so `POPGRES_TEST_URL` must point to the Postgres test template database (see [CONTRIBUTING.md](../../CONTRIBUTING.md)).
