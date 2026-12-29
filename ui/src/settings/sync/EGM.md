# sync

## Overview
The pages that export and import the collections configuration as JSON, the review modal that shows the changes before an import, and the table that compares two versions of a collection.

## Interface
- `pageExportCollections(route)` at `#/settings/export-collections`: select, copy or download collections.
- `pageImportCollections(route)` at `#/settings/import-collections`: paste or load a JSON file and review the changes.
- `app.modals.openImportCollectionsReview(oldCollections, newCollections, settings)`: shows the differences and runs the import. Settings: `deleteMissing` and `onsubmit(collections)`.
- `collectionsDiffTable(props)`: compares `collectionA` (old) and `collectionB` (new).
- File format: a JSON array of collections, each with an `id` and a `name`.

## Invariants
- The exported data never includes `created`, `updated` or the OAuth2 providers.
- Collections are matched by `id`. A collection missing in the file is deleted, unless the "Merge" option is on. Fields missing from a listed collection are deleted in both cases.
- The option to restore the original ids matches collections by name or id, and fields by name.
- If the import would delete collections or fields, the modal lists them and asks for a second confirmation.
- Repeated ids in the file are reduced to the last one.

## Side Effects
- `app.pb.collections.getFullList` and `app.pb.collections.import`. The import can delete collections and their records.
- Reloads the collections in `app.store` after an import.
- Downloads `pb_schema.json` and reads a local file.

## Verification
- Run: `npm --prefix ui run build`
- This only checks that the dashboard bundles: `ui` has no automated tests. The script runs `dprint fmt` first, which can rewrite source files, and regenerates `ui/dist`.
