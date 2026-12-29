# editor

## Overview
The rich text field, edited with TinyMCE. It follows the common [field type contract](../EGM.md).

## Interface
- `app.fieldTypes.editor`: `settings`, `input`, `view`, `filterModifiers` (`lower`) and `dummyData`.
- Options: `maxSize` in bytes and `convertURLs`.
- `view`: plain text cut to 200 characters when `short`, otherwise a read only TinyMCE editor.

## Invariants
- The editor is created in a timeout after the input is mounted, and the timeout is cleared on unmount.

## Side Effects
- Creating an editor can load the TinyMCE script, through `app.components.tinymce`.

## Verification
- Run: `npm --prefix ui run build`
- This only checks that the dashboard bundles: `ui` has no automated tests. The script runs `dprint fmt` first, which can rewrite source files, and regenerates `ui/dist`.
