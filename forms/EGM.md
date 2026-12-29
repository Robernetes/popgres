# forms

## Overview

Form structs that load, validate and submit user input for the REST handlers in [apis](../apis/EGM.md). `RecordUpsert` is the important one: the record create and update handlers use it, also inside a batch. The others back the settings endpoints. The package is also exposed to the JS hooks by `plugins/jsvm`.

## Interface

Every form is built with a `New...` constructor and run with `Submit()`. All except `RecordUpsert` also export `Validate()`.

- `RecordUpsert` (`record_upsert.go`), built with `NewRecordUpsert(app, record)`: creates or updates a record.
  - Setup: `SetContext`, `SetApp`, `SetRecord`, `Load(data map[string]any)`.
  - Access level: `ResetAccess`, `GrantManagerAccess`, `GrantSuperuserAccess`, `HasManageAccess`.
  - `Submit() error`: runs the form checks, then `app.SaveWithContext`.
  - `DrySubmit(callback)`: deprecated. Saves without validations or hooks, runs the callback and reverts.
- `AppleClientSecretCreate` (`apple_client_secret_create.go`): fields `ClientId`, `TeamId`, `KeyId`, `PrivateKey`, `Duration`. `Submit() (string, error)` returns an ES256 signed JWT.
- `TestEmailSend` (`test_email_send.go`): fields `Email`, `Template`, `Collection`. Sends one of the templates `TestTemplateVerification`, `TestTemplatePasswordReset`, `TestTemplateEmailChange`, `TestTemplateOTP` or `TestTemplateAuthAlert`.
- `TestS3Filesystem` (`test_s3_filesystem.go`): field `Filesystem`, either `storage` or `backups`. Checks that upload, list and delete work.

## Invariants

`RecordUpsert`:

- The default access level is the lowest. Grant manager or superuser access only after the caller has checked it.
- Without superuser access, `Load` restores the original value of hidden fields. The auth `password` field is the only exception. Set the access level before calling `Load`.
- `Load` ignores unknown fields and `expand`.
- For auth collections (`validateFormFields`):
  - Without manage access, `email` cannot change on update, and `verified` cannot change at all.
  - `password` and `passwordConfirm` are required on create and must match.
  - Changing the password on update without manage access requires a valid `oldPassword`.
- The password checks are skipped when the password was set in code on the record, or when a new record has a generated random password (`syncPasswordFields`).

Other forms:

- `AppleClientSecretCreate`: `TeamId` and `KeyId` have exactly 10 characters, `Duration` is 1 to 15777000 seconds, and the key must be a PEM `PRIVATE KEY` block.
- `TestEmailSend`: `Collection` must be an auth collection and defaults to `_superusers`. The mail uses an unsaved record with dummy values, so no real record is touched.
- `TestS3Filesystem`: tests the saved settings, not values from the request, and fails if that S3 storage is disabled.

## Side Effects

- `RecordUpsert.Submit` writes the record through the app save flow, including its model hooks.
- `TestEmailSend.Submit` sends a real email through [mails](../mails/EGM.md).
- `TestS3Filesystem.Submit` uploads `pb_settings_test_<random>/test.txt` to the bucket and deletes that prefix.
- `AppleClientSecretCreate` has none. It stores nothing.

## Verification

- Run: `go test ./forms/...`
- `POPGRES_TEST_URL` must point to the Postgres test template database (see `CONTRIBUTING.md`).
