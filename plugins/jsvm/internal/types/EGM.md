# types

## Overview

`main` program that generates the TypeScript declarations of the JS runtime (`generated/types.d.ts`). It joins a handwritten heading, the `on*` hook functions found by reflection on `core.App`, and the Go types converted by `tygoja`.

## Interface

- `make jstypes`, or `go run ./plugins/jsvm/internal/types/types.go`: regenerates the file. It has no flags.
- `heading`: handwritten declarations of the globals (`$app`, `$dbx`, `$http`, `routerAdd`, `cronAdd`, `migrate`, `Record`, `Collection`, the field classes, etc.).
- `hooksDeclarations()`: one global function for each `On*` method of `core.App`, except `OnServe`.
- generated: [generated/EGM.md](./generated/EGM.md) - embeds the result.

## Invariants

- `heading` is not checked against the runtime: a binding added, changed or removed in [jsvm](../../EGM.md) `binds.go` must also be updated here, and the file generated again.
- Names are converted with `jsvm.FieldMapper`, the same mapper that the runtime uses.
- In the output, `core.App` becomes `CoreApp` (without the `on*` hooks and `cron`), and `popgres.PocketBase` becomes `PocketBase`.
- The first line of the output is the generation time in unix seconds, so each run changes the file even if the types are the same.

## Side Effects

- Overwrites `plugins/jsvm/internal/types/generated/types.d.ts`.

## Verification

- Run: `go vet ./plugins/jsvm/internal/types/...`
- This program has no tests of its own.
