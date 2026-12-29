# logs

## Overview
The Logs page: an hourly chart and a paginated table that share one reactive settings store, a modal with the details of a log, and a modal with the logs settings.

## Interface
- `pageLogs(route)`: the page of the `#/logs` route. It reads the `logId`, `filter` and `superuserRequests` query params.
- `logsChart(logsSettings)` and `logsList(logsSettings)`: the chart and the table. `logsSettings` is the shared store, with the filter, presets, zoom range, reset trigger, loading flags and active log.
- `app.modals.openLogPreview(logIdOrModel, settings)`: opens the details of a log.
- `app.modals.openLogsSettings(modalSettings)`: edits the retention, minimum level, data size and privacy options. Extra hooks: `onsave(settings)` and `ondelete()`.
- `logLevel(log)` and `defaultLogLevels()`: small label elements.

## Invariants
- The list is sorted by `-created,-id`, because popgres has no `@rowid`.
- The list and the chart must build the same filter: the presets plus the normalized search over `level`, `message` and `data`.
- Requests made by superusers are hidden by default, with the preset `data.auth!='_superusers'`.
- Pages have 50 items and no total count. "Load older" shows only when the last page was full.
- Without zoom, the list is limited to logs created before the first load, so that new logs do not shift the next pages.
- Changing the filter resets the zoom. The zoom reloads the list but not the chart.
- Deleting all logs always requires a confirmation.
- The settings modal saves only the `logs` key.

## Side Effects
- SDK calls: `app.pb.logs.getList`, `getStats`, `getOne` and `truncate`; `app.pb.settings.getAll` and `update`.
- `localStorage`: `pbLogSuperuserRequests` and the search history `pbLogsSearchHistory`.
- Keeps the `filter`, `superuserRequests` and `logId` query params of the URL hash in sync.
- Opening a log force closes any other open modal.
- Downloads logs as JSON and copies them to the clipboard.
- The chart needs the global `uPlot` loaded in `ui/index.html`.

## Verification
- Run: `npm --prefix ui run build`
- This only checks that the dashboard bundles: `ui` has no automated tests. The script runs `dprint fmt` first, which can rewrite source files, and regenerates `ui/dist`.
