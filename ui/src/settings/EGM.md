# settings

## Overview
The Settings area of the dashboard. This directory has only the navigation shared by all the pages; each page is in its own subdirectory and is registered as a superuser only route in `../router.js`.

## Interface
- `settingsSidebar()`: the sidebar built from `app.store.settingsNavGroups`, a map of group names to links with `href`, `label`, `icon` and an optional `isActive(el)`.
- `#/settings`: [application](./application/EGM.md) - general options, rate limits, batch, proxy, superuser IPs, MCP and realtime information.
- `#/settings/mail`: [mail](./mail/EGM.md) - sender and SMTP server.
- `#/settings/storage`: [storage](./storage/EGM.md) - local or S3 file storage.
- `#/settings/backups`: [backups](./backups/EGM.md) - backups list and options.
- `#/settings/crons`: [crons](./crons/EGM.md) - registered cron jobs.
- `#/settings/export-collections` and `#/settings/import-collections`: [sync](./sync/EGM.md) - move collections between instances.
- `#/settings/sql`: [sql](./sql/EGM.md) - SQL console.

## Invariants
- Every link needs an `href`. Links that do not start with `#/` open in a new tab.
- A link is active only on an exact path match, or when its `isActive` returns true.
- Settings forms send only the keys they edit and remove the masked secrets with `app.utils.filterRedactedProps` first.
- If the settings cannot be loaded, the form pages stay in the loading state on purpose, so that a form with missing data is never saved.

## Side Effects
- None in this directory. The pages list their own.

## Verification
- Run: `npm --prefix ui run build`
- This only checks that the dashboard bundles: `ui` has no automated tests. The script runs `dprint fmt` first, which can rewrite source files, and regenerates `ui/dist`.
