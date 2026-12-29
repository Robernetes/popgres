# generated

## Overview

Package `generated` embeds the TypeScript declarations (`types.d.ts`) of the JS runtime. The [types generator](../EGM.md) writes the file, and the [jsvm](../../../EGM.md) plugin copies it to the types directory of the app for editor autocompletion.

## Interface

- `Types embed.FS`: contains the single file `types.d.ts`.

## Invariants

- `types.d.ts` is generated code. Do not edit it by hand: change the bindings or the generator and run `make jstypes`.
- The first line is `// <unix timestamp>`. `jsvm` compares its first 13 bytes with the existing copy to know if it must be replaced, so that line must stay first and change with each generation.
- The file must exist for this package to compile (`//go:embed`). The generator also depends on it, because it imports `jsvm`.

## Side Effects

- None

## Verification

- Run: `go build ./plugins/jsvm/internal/types/generated/...`
- This package has no tests of its own.
