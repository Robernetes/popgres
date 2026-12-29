# password

## Overview
The options of the password field. The value itself is edited by the record form of auth collections. It follows the common [field type contract](../EGM.md).

## Interface
- `app.fieldTypes.password`: only `icon`, `label` and `settings`.
- Options: `min` and `max` length (up to 71), bcrypt `cost` (4 to 31, default 10) and `pattern`.

## Invariants
- It cannot be added from the "New field" menu, which skips this type.
- The hidden, presentable and duplicate options are not available.
- The `password` field of auth collections is always required, so its `required` option is not shown.
- The dashboard never shows the value: there is no `view`, and the record preview skips the type.

## Side Effects
- None beyond writing the record value and the field options in memory.

## Verification
- Run: `npm --prefix ui run build`
- This only checks that the dashboard bundles: `ui` has no automated tests. The script runs `dprint fmt` first, which can rewrite source files, and regenerates `ui/dist`.
