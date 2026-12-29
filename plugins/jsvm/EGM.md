# jsvm

## Overview

Package `jsvm` runs JavaScript in the app with the `goja` runtime. It loads the JS migrations (`pb_migrations`) and the JS app hooks (`pb_hooks`: event hooks, routes, middlewares and cron jobs). It also exports its bindings for use in custom goja runtimes.

## Interface

- `Register(app core.App, config Config) error` and `MustRegister(app, config)` (panics on error).
- `Config`: `OnInit`, `HooksWatch`, `HooksDir`, `HooksFilesPattern`, `HooksPoolSize`, `MigrationsDir`, `MigrationsFilesPattern`, `TypesDir`.
- Bindings, each one takes a `*goja.Runtime`:
  - `BindCore`: helpers (`toString`, `toBytes`, `sleep`, `arrayOf`, `unmarshal`, `null*`) and constructors (`Record`, `Collection`, `Field` and typed fields, `DynamicModel`, `Middleware`, `DateTime`, `Command`, etc.).
  - `BindDbx` (`$dbx`), `BindMails` (`$mails`), `BindSecurity` (`$security`), `BindFilesystem` (`$filesystem`), `BindFilepath` (`$filepath`), `BindOS` (`$os`), `BindHTTP` (`$http`, `FormData`), `BindApis` (`$apis` and the API error constructors), `BindForms` (form constructors).
- `FieldMapper`: converts the Go names to JS names (`GetField` to `getField`, `JSON` to `json`, `OAuth2` to `oauth2`).
- `FormData`: browser-like form data for `$http.send`.
- Only in hook files: `$app`, `routerAdd`, `routerUse`, `cronAdd`, `cronRemove`, and one `on*` function for each `On*` hook of the app (`OnServe` is excluded). Only in migration files: `migrate(up, down)`.
- internal: [internal/EGM.md](./internal/EGM.md) - the TypeScript declarations and their generator.

## Invariants

- Handlers are turned into source text and run in other runtimes (`vmsPool`). They cannot use variables or functions declared outside of them in the hook file; load shared code with `require` inside the handler.
- A pooled runtime is used by one call at a time and is then reused, so its global state remains between calls. If all `HooksPoolSize` runtimes are busy, a new one is created for that call.
- In hook, route and middleware handlers `$app` is the app of the event (for example, the transaction app) and is reset after the call. Cron handlers use the registered app.
- Handlers must be synchronous: a returned Promise is only logged as a warning, and its error is returned if it already has one.
- `Register` runs the migration and hook files immediately, before the app is bootstrapped. The migrations run later, and `core.AppMigrations` sorts them by file name.
- The hook files are loaded by iterating a Go map, so their order is not guaranteed.
- A hook file that fails to load panics, or only prints the error if `HooksWatch` is enabled. A migration file that fails to load makes `Register` return an error.
- `HooksWatch` is turned off, with a warning, in cluster mode. On Windows it only prints a message instead of restarting the app.
- There are no JS constructors for the `vector` and `search` fields. Create them with `new Field({type: "vector"})` or `new Field({type: "search"})`.
- Default directories: `<DataDir>/../pb_hooks`, `<DataDir>/../pb_migrations`, and `DataDir` for the types. Only the direct files of the directories are loaded.
- A change in the bindings must also be made in the [types generator](./internal/types/EGM.md).

## Side Effects

- Adds entries to the global `core.AppMigrations`, and binds the app hooks, cron jobs and routes declared by the JS files.
- After each bootstrap, writes `types.d.ts` in `TypesDir` if it is missing or its timestamp is different.
- Writes the types reference line in the hook files that are empty.
- With `HooksWatch`, starts a file watcher and restarts the app process 50 ms after the last change.
- The JS code has the permissions of the process: `$os` reads and writes files and runs commands, `$http.send` and `$filesystem.fileFromURL` make network requests (120 seconds timeout by default).

## Verification

- Run: `go test ./plugins/jsvm/...`
- `POPGRES_TEST_URL` must point to the Postgres test template database (see [CONTRIBUTING.md](../../CONTRIBUTING.md)).
