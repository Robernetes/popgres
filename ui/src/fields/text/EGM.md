# text

## Overview
The plain text field, also used for the record id. It follows the common [field type contract](../EGM.md).

## Interface
- `app.fieldTypes.text`: `settings`, `input`, `view`, `filterModifiers` (`lower`) and `dummyData`.
- Options: `min`, `max`, `pattern` and `autogeneratePattern`.
- `view`: record ids get a copy button and a "(you)" mark on the current superuser.

## Invariants
- A primary key cannot be edited after the record is created.
- With an `autogeneratePattern`, an empty value is allowed on create, even if the field is required.
- For existing records, the primary key input also shows the autodate values of the record in a tooltip.

## Side Effects
- None beyond writing the record value and the field options in memory.

## Verification
- Run: `npm --prefix ui run build`
- This only checks that the dashboard bundles: `ui` has no automated tests. The script runs `dprint fmt` first, which can rewrite source files, and regenerates `ui/dist`.
