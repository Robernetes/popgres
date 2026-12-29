# mail

## Overview
The Mail settings page, with the sender and the SMTP server, and the modal that sends a test email.

## Interface
- `pageMailSettings(route)`: the page of the `#/settings/mail` route.
- `app.modals.openMailTest(preselectedCollectionIdOrName, template)`: sends one of the auth emails to an address. Templates: `verification` (default), `password-reset`, `email-change`, `otp` and `login-alert`. Also used by the auth options of a collection.

## Invariants
- Only `meta` and `smtp` are saved.
- The sender name and address are always required. The SMTP host and port are required only when SMTP is enabled.
- An undefined SMTP password means that one is stored but not shown. Leaving it untouched keeps it.
- Without SMTP, the page says that popgres sends with the unix `sendmail` command.
- The test button is shown only when there are no unsaved changes, because the test uses the saved settings.

## Side Effects
- `app.pb.settings.getAll`, `update` and `testEmail`. The last one sends a real email.
- A test email request is cancelled after 15 seconds.
- Saves the last test address in `localStorage` as `pbLastTestEmail`.
- Updates `app.store.settings` and `app.store.title`.

## Verification
- Run: `npm --prefix ui run build`
- This only checks that the dashboard bundles: `ui` has no automated tests. The script runs `dprint fmt` first, which can rewrite source files, and regenerates `ui/dist`.
