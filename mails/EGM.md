# mails

## Overview

Sends the emails of the auth records: verification, password reset, email change, OTP and login alert. Each function resolves the email template of the record's collection, wraps it in the shared HTML layout and sends it through the app mail client inside a mailer hook. It is called by [apis](../apis/EGM.md) and by the test email form in [forms](../forms/EGM.md).

## Interface

All functions are in `record.go`, take `app core.App` and `authRecord *core.Record` first, and return an `error`.

| Function | Extra arguments | Collection template | Hook |
|---|---|---|---|
| `SendRecordVerification` | none | `VerificationTemplate` | `OnMailerRecordVerificationSend` |
| `SendRecordPasswordReset` | none | `ResetPasswordTemplate` | `OnMailerRecordPasswordResetSend` |
| `SendRecordChangeEmail` | `newEmail string` | `ConfirmEmailChangeTemplate` | `OnMailerRecordEmailChangeSend` |
| `SendRecordOTP` | `otpId string, pass string` | `OTP.EmailTemplate` | `OnMailerRecordOTPSend` |
| `SendRecordAuthAlert` | `info string` | `AuthAlert.EmailTemplate` | `OnMailerRecordAuthAlertSend` |

- Child package: [templates](./templates/EGM.md), the HTML layout.

## Invariants

- Mails go to `authRecord.Email()`, except `SendRecordChangeEmail`, which goes to `newEmail`. The sender comes from `Settings().Meta`.
- The actual send happens in the final hook handler with `e.Mailer` and `e.Message`, so hooks can replace the message or the mailer, or stop the send.
- Rendering uses `text/template`, which does not escape (`resolveTemplateContent`). The escaping is done by hand: `resolveEmailTemplate` escapes the `{RECORD:<field>}` values, except autodate, date, bool and number fields, and `SendRecordAuthAlert` escapes `info`. A new placeholder with user data must be escaped too.
- Hidden fields never become `{RECORD:<field>}` placeholders.
- Placeholders passed by the caller win over the defaults (app name, app URL and record fields).
- `SendRecordOTP` sets the OTP `sentTo` field only after a successful send and only if it is empty. `apis` uses that field to decide whether an OTP login also verifies the email.
- After the OTP mail was sent, a failure to find or update the OTP record is only logged.

## Side Effects

- Network: sends one email per call through `app.NewMailClient()`.
- Database: `SendRecordOTP` updates the related OTP record.
- Creates a signed token for the verification, password reset and email change mails. The token, or the OTP password, is also placed in the `Meta` of the hook event.
- Triggers the mailer hook of the table above.

## Verification

- Run: `go test ./mails/...`
- `POPGRES_TEST_URL` must point to the Postgres test template database (see `CONTRIBUTING.md`).
