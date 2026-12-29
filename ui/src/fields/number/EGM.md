# number

## Overview
The number field. It follows the common [field type contract](../EGM.md).

## Interface
- `app.fieldTypes.number`: `settings`, `input`, `view` and `dummyData`.
- Options: `min`, `max` and `onlyInt`.

## Invariants
- An empty or missing value is edited and saved as 0.
- An empty `min` or `max` is saved as `null`, so 0 is a valid limit.
- `required` means that the value must not be 0.

## Side Effects
- None beyond writing the record value and the field options in memory.

## Verification
- Run: `npm --prefix ui run build`
- This only checks that the dashboard bundles: `ui` has no automated tests. The script runs `dprint fmt` first, which can rewrite source files, and regenerates `ui/dist`.
