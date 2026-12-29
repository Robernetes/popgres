# date

## Overview
The date and time field. It follows the common [field type contract](../EGM.md).

## Interface
- `app.fieldTypes.date`: `settings`, `input`, `view` and `dummyData`.
- Options: `min` and `max` dates.
- `view`: uses `app.components.formattedDate`.

## Invariants
- Dates are edited in the browser time zone, whose name is shown in the label, and saved in UTC with `app.utils.toRFC3339Datetime`.
- An empty input does not clear the value until the input loses focus, to avoid losing it while typing.

## Side Effects
- None beyond writing the record value and the field options in memory.

## Verification
- Run: `npm --prefix ui run build`
- This only checks that the dashboard bundles: `ui` has no automated tests. The script runs `dprint fmt` first, which can rewrite source files, and regenerates `ui/dist`.
