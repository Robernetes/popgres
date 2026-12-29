# file

## Overview
The file field: upload, preview, sort and remove the files of a record. It follows the common [field type contract](../EGM.md).

## Interface
- `app.fieldTypes.file`: `settings`, `input`, `view`, `onrecordsave`, `onrecordduplicate`, `filterModifiers` (`each` and `length` when multiple), `dummyData` and `summaryPriority` (-1).
- `filesToDeleteProp` (`"@@filesToDelete"`): the record key with the stored files to remove, by field name.
- Options: `maxSelect`, `mimeTypes` with presets, `maxSize`, `thumbs` and `protected`.
- `view`: thumbnails with `app.components.recordFileThumb`, at most 5 when `short` and 100 otherwise.

## Invariants
- Stored files are strings and new files are `Blob` objects. Any other value, for example from an old draft, is dropped.
- Removing a stored file only marks it, so it can be restored until the save. `onrecordsave` takes the marked files out of the payload. New files are removed at once.
- Stored files always come before new ones when sorting.
- Once `maxSelect` is reached, the upload button and the drop area accept no more files. The limit is not applied inside a single multi-file selection, so the server must validate it.
- Files are not copied to duplicated records.
- The placeholders of `dummyData` for submit examples are wrapped in `[[` and `]]`, which `docsCreate.js` removes.

## Side Effects
- Opens stored files in a new tab, with a token from `app.getFileToken`.
- Dispatches a bubbling `change` event when the list changes.

## Verification
- Run: `npm --prefix ui run build`
- This only checks that the dashboard bundles: `ui` has no automated tests. The script runs `dprint fmt` first, which can rewrite source files, and regenerates `ui/dist`.
