# relation

## Overview
The relation field: references to records of another collection, with a picker and lazy loading of the related records. It follows the common [field type contract](../EGM.md).

## Interface
- `app.fieldTypes.relation`: `settings`, `input`, `view`, `filterModifiers` (`each` and `length` when multiple) and `dummyData`.
- Options: `collectionId`, `minSelect`, `maxSelect` and `cascadeDelete`.
- `view`: uses `app.components.recordSummary` for each related record, at most 3 when `short` and 1000 otherwise.
- `fieldsWithExcerpt(collectionId, expandedRelFields, maxLength)` in `view.js`: a `fields` query that shortens the editor values.

## Invariants
- The related collection cannot be changed after the field is created, and it cannot be a view.
- The value is an array of ids when `maxSelect` is more than 1, otherwise one id or an empty string.
- `minSelect` is reset to 0 for single relations.
- `view` stops at cyclic references, using `meta.parents`, and lazy loads up to 10 levels.
- Ids without a loaded record are shown as they are and requested in groups per collection, up to 500 ids at a time.

## Side Effects
- Loads the related records with `app.pb.collection(...).getFullList` or `getOne`.
- `view` adds the loaded records to `record.expand`, and shares them through the document event `pb:lazyExpandSummaryRels`.
- Opens `app.modals.openRecordsPicker`, and `app.modals.openCollectionUpsert` from the options.

## Verification
- Run: `npm --prefix ui run build`
- This only checks that the dashboard bundles: `ui` has no automated tests. The script runs `dprint fmt` first, which can rewrite source files, and regenerates `ui/dist`.
