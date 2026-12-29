# bool

## Overview
The boolean field, shown as a switch. It follows the common [field type contract](../EGM.md).

## Interface
- `app.fieldTypes.bool`: `settings`, `input`, `view` and `dummyData`.
- `view`: a "True" or "False" label.

## Invariants
- A missing value is shown as false.
- `required` means that the value must be true.
- `records/recordUpsertModal.js` calls `app.fieldTypes.bool.input` for the auth `verified` field and needs its `change` event to bubble.

## Side Effects
- None beyond writing the record value and the field options in memory.

## Verification
- Run: `npm --prefix ui run build`
- This only checks that the dashboard bundles: `ui` has no automated tests. The script runs `dprint fmt` first, which can rewrite source files, and regenerates `ui/dist`.
