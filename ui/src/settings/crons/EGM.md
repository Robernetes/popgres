# crons

## Overview
The Crons settings page. It lists the cron jobs registered in the server and can run one on demand. Jobs are defined in Go or JavaScript code, not here.

## Interface
- `pageCronsSettings(route)`: the page of the `#/settings/crons` route.
- `cronsList({ reset })`: the list of jobs, with their id and expression. Changing `reset` reloads it.

## Invariants
- A job cannot be started again while its request is pending.
- Running a job does not ask for a confirmation. The success message means only that the job was triggered.

## Side Effects
- `app.pb.crons.getFullList` and `app.pb.crons.run`. Running a job executes its code on the server.
- Writes `app.store.title`.

## Verification
- Run: `npm --prefix ui run build`
- This only checks that the dashboard bundles: `ui` has no automated tests. The script runs `dprint fmt` first, which can rewrite source files, and regenerates `ui/dist`.
