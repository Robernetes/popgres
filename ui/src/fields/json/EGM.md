# json

## Overview
The JSON field, edited as code. It follows the common [field type contract](../EGM.md).

## Interface
- `app.fieldTypes.json`: `settings`, `input`, `view`, `onrecordsave` and `dummyData`.
- Options: `maxSize` in bytes. The panel also explains how the server normalizes string values.
- `view`: one line of text when `short`, otherwise a formatted code block.

## Invariants
- The text is parsed when the editor loses focus. An empty text becomes `null`.
- JSON strings are kept with their double quotes in the record, to tell them apart from invalid JSON.
- `onrecordsave` stops the save when a string value is not valid JSON. It throws a `ClientResponseError` with status 400, so the error looks like a server one.

## Side Effects
- None beyond writing the record value and the field options in memory.

## Verification
- Run: `npm --prefix ui run build`
- This only checks that the dashboard bundles: `ui` has no automated tests. The script runs `dprint fmt` first, which can rewrite source files, and regenerates `ui/dist`.
