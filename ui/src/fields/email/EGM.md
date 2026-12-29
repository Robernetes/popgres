# email

## Overview
The email address field. It follows the common [field type contract](../EGM.md).

## Interface
- `app.fieldTypes.email`: `settings`, `input`, `view`, `filterModifiers` (`lower`) and `dummyData`.
- Options: `exceptDomains` and `onlyDomains`, as comma separated lists.

## Invariants
- `exceptDomains` and `onlyDomains` exclude each other: each input is disabled while the other has a value.
- The `email` field of auth collections does not use this `input`. `records/recordUpsertModal.js` renders its own.

## Side Effects
- None beyond writing the record value and the field options in memory.

## Verification
- Run: `npm --prefix ui run build`
- This only checks that the dashboard bundles: `ui` has no automated tests. The script runs `dprint fmt` first, which can rewrite source files, and regenerates `ui/dist`.
