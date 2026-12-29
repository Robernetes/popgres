# plugins

## Overview

Optional features that a Go app can add to a popgres instance. Each plugin is an independent package with the same entry points: `Register` returns an error and `MustRegister` panics. The popgres binary (`examples/base/main.go`) registers `jsvm` and `migratecmd`. It has no `update` command, because that command would download the PocketBase releases.

## Subdirectories & Boundaries

- ghupdate: [ghupdate/EGM.md](./ghupdate/EGM.md) - `update` command based on GitHub releases. Kept only for backward compatibility; it points to PocketBase by default.
- jsvm: [jsvm/EGM.md](./jsvm/EGM.md) - JS runtime for app hooks, routes, cron jobs and migrations.
- migratecmd: [migratecmd/EGM.md](./migratecmd/EGM.md) - `migrate` command and automatic migration files.
- update: [update/EGM.md](./update/EGM.md) - `update` command based on BugStage releases.
