# Template

## Overview
Loads and caches `html/template` templates. It was made for the JavaScript plugins, but Go code can use it too.

## Interface
- `NewRegistry() *Registry` (`registry.go`): `LoadFiles`, `LoadString`, `LoadFS`, `AddFuncs`.
- `Renderer.Render(data) (string, error)` (`renderer.go`).

## Invariants
- The `Load*` methods never return an error. A parse error is returned later by `Render`.
- Templates are cached for the life of the registry, with their parse errors. Changes to a file on disk are not noticed.
- Call `AddFuncs` before loading: templates that are already cached do not get the new functions. It has no lock, so do not call it at the same time as the `Load*` methods.
- `LoadFiles` needs at least one file name, otherwise it panics.
- Values are escaped as HTML. The built in `raw` function turns this off, so use it only with trusted content.

## Side Effects
- `LoadFiles` and `LoadFS` read files the first time that a set is used.

## Verification
- Run: `go test ./tools/template/...`
