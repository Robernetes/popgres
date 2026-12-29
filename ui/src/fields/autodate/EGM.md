# autodate

## Overview
The autodate field: a date that the server sets when a record is created, updated or both. It follows the common [field type contract](../EGM.md).

## Interface
- `app.fieldTypes.autodate`: `settings`, `view`, `onrecordduplicate` and `dummyData`. It has no `input`.
- Options: "Create", "Update" or "Create/Update", stored as `field.onCreate` and `field.onUpdate`.
- `view`: uses `app.components.formattedDate`.

## Invariants
- The value is never edited in the record form and is removed from duplicated records.
- At least one of `onCreate` and `onUpdate` is set. The panel applies "Create" on mount when both are off.
- The option is disabled in system collections.
- `dummyData` returns `undefined` for submit examples, so the field is hidden in them.

## Side Effects
- Mounting the options panel can change `field.onCreate` and `field.onUpdate`.

## Verification
- Run: `npm --prefix ui run build`
- This only checks that the dashboard bundles: `ui` has no automated tests. The script runs `dprint fmt` first, which can rewrite source files, and regenerates `ui/dist`.
