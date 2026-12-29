# url

## Overview
The URL field. It follows the common [field type contract](../EGM.md).

## Interface
- `app.fieldTypes.url`: `settings`, `input`, `view` and `dummyData`.
- Options: `exceptDomains` and `onlyDomains`, as comma separated lists.
- `view`: a link that opens in a new tab.

## Invariants
- `exceptDomains` and `onlyDomains` exclude each other: each input is disabled while the other has a value.
- A click on the link does not reach the table row, so it does not open the record.

## Side Effects
- None beyond writing the record value and the field options in memory.

## Verification
- Run: `npm --prefix ui run build`
- This only checks that the dashboard bundles: `ui` has no automated tests. The script runs `dprint fmt` first, which can rewrite source files, and regenerates `ui/dist`.
