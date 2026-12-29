# select

## Overview
The select field: one or more values of a fixed list. It follows the common [field type contract](../EGM.md).

## Interface
- `app.fieldTypes.select`: `settings`, `input`, `view`, `filterModifiers` (`each` and `length` when multiple) and `dummyData`.
- Options: `values`, one per line, and `maxSelect`.

## Invariants
- The value is an array when `maxSelect` is more than 1, otherwise a string.
- Empty and repeated values are removed when the list of choices is committed.
- `maxSelect` cannot be larger than the number of values.

## Side Effects
- Editing the choices clears their error in `app.store.errors`.

## Verification
- Run: `npm --prefix ui run build`
- This only checks that the dashboard bundles: `ui` has no automated tests. The script runs `dprint fmt` first, which can rewrite source files, and regenerates `ui/dist`.
