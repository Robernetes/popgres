# backups

## Overview
The Backups settings page. It lists, creates, uploads, downloads and deletes backups, and edits the automatic backup options and their S3 storage.

## Interface
- `pageBackupsSettings(route)`: the page of the `#/settings/backups` route.
- `backupsList({ reset })`: the list. Changing `reset` reloads it.
- `backupsForm({ onsave })`: the automatic backup schedule, the number of backups to keep and the S3 storage.
- `backupUploadButton(onSuccess)`: uploads a zip file.
- `openBackupCreateModal({ oncreated })` and `openBackupRestoreModal(key)`.

## Invariants
- The popgres server does not support restoring from the dashboard. `POST /api/backups/{key}/restore` answers 204, but the background job always fails with `ErrRestoreNotSupported` and is only logged. The restore modal still treats the response as a success. Use the `popgres restore <backup>` command with the app stopped.
- Restore requires typing the backup name. Upload and delete require a confirmation.
- Uploaded files are not validated, and the page warns about it.
- A new backup cannot be created while the health check reports `canBackup` as false.
- The create modal closes after 1.5 seconds, while the server keeps working on the backup.
- Automatic backups are on only when `backups.cron` is not empty.

## Side Effects
- `app.pb.backups`: `getFullList`, `create`, `upload`, `delete`, `restore` and `getDownloadURL`, with `app.pb.files.getToken` for the downloads.
- `app.pb.settings.getAll` and `app.pb.settings.update`, and an update of `app.store.settings`.
- Calls `app.pb.health.check` every 3.5 seconds while the list is visible.
- Reloads the browser page 2 seconds after a restore request.

## Verification
- Run: `npm --prefix ui run build`
- This only checks that the dashboard bundles: `ui` has no automated tests. The script runs `dprint fmt` first, which can rewrite source files, and regenerates `ui/dist`.
