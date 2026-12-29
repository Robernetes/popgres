# storage

## Overview
The Files storage settings page. It switches the storage of uploaded files between the local file system and an S3 compatible service.

## Interface
- `pageStorageSettings()`: the page of the `#/settings/storage` route. The form is `app.components.s3ConfigFields`.

## Invariants
- Only `s3` is saved, and only when something changed.
- Existing files are not moved when the storage changes. The page shows a warning about it before saving.
- The settings object is passed to the form as a function, because it is replaced on load and reset.

## Side Effects
- `app.pb.settings.getAll` and `app.pb.settings.update`.
- Updates `app.store.settings` and `app.store.title`.

## Verification
- Run: `npm --prefix ui run build`
- This only checks that the dashboard bundles: `ui` has no automated tests. The script runs `dprint fmt` first, which can rewrite source files, and regenerates `ui/dist`.
