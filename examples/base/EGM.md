# examples/base

## Overview

The `main` package of the prebuilt popgres server. It creates the app, adds the optional plugins (JS hooks, migrate command) and a static file route, and starts the CLI. `bench/run.sh` and `scripts/sdk-test.sh` build their server from here, and it is the reference for using popgres as a Go framework.

## Interface

A command, not a library. It adds these flags to the root command of `popgres.New()`:

| Flag | Default | Purpose |
|---|---|---|
| `--hooksDir` | empty | Directory of the JS app hooks |
| `--hooksWatch` | `true` | Restart the app when a hooks file changes (no effect on Windows) |
| `--hooksPool` | `15` | Prewarmed JS runtimes for the hooks |
| `--migrationsDir` | empty | Directory of the user migrations |
| `--automigrate` | `true` | Turn auto migrations on or off |
| `--publicDir` | `pb_public` next to the executable, or `./pb_public` with `go run` | Directory of the static files |
| `--indexFallback` | `true` | Serve `index.html` for missing static paths |

## Invariants

- `app.RootCmd.ParseFlags` must run before the plugins are registered, because their configuration reads the flag values.
- The static route `GET /{path...}` is added with hook priority 999 and only if that route does not exist yet, so an app can define its own.
- There is no update command on purpose, because it would download the PocketBase releases.
- The migrate command generates JS templates here (`migratecmd.TemplateLangJS`).

## Side Effects

- Starts the app: opens the Postgres connections and, with `serve`, runs the migrations and the HTTP server (see [apis](../../apis/EGM.md)).
- Reads JS hooks, JS migrations and public files from disk.
- With `--automigrate` on, the migrate plugin can write migration files.

## Verification

- This package has no tests of its own.
- Check: `go vet ./examples/base/...`
- Build: `go build ./examples/base` (writes the executable to the current directory, use `-o` to choose another path)
- End to end check of the built server: `./scripts/sdk-test.sh` (see [scripts](../../scripts/EGM.md)).
