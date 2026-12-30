# Picker

## Overview
Keeps only the requested fields of a value. It implements the `fields` query parameter of the API.

## Interface
- `Pick(data any, rawFields string) (any, error)` (`pick.go`).
- `Modifier`, `ModifierFactoryFunc` and the `Modifiers` registry (`modifiers.go`).
- The `excerpt(max, withEllipsis?)` modifier (`excerpt_modifier.go`): plain text extract of an HTML value.
- `ErrInvalidModifierData`: a modifier failed with the given data.

## Invariants
- `rawFields` is a list separated by commas, with dots for nested fields, `*` for all the fields of a level and `:modifier(args)` for modifiers. An empty text keeps everything.
- The data is converted to JSON and back first, so the result has plain maps and slices and the original value is not changed.
- For a `search.Result` the fields apply to `items`; the paging data is always kept.
- Modifier errors wrap `ErrInvalidModifierData`, so the caller can choose to ignore them. Unknown modifiers and wrong arguments are other errors.
- An array is filtered only if its first item is an object. In that case the items that are not objects are returned as they are.
- `excerpt` needs `max > 0` and leaves values that are not text as they are.

## Side Effects
- At start, the package registers `excerpt` in the global `Modifiers` map. The map has no lock: register other modifiers before serving requests.

## Verification
- Run: `go test ./tools/picker/...`
