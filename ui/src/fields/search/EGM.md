# search

## Overview
The full text search field of popgres. In Postgres it is a generated `tsvector` column with a GIN index, always in sync with the selected source fields. It follows the common [field type contract](../EGM.md).

## Interface
- `app.fieldTypes.search`: only `icon`, `label`, `settings` and `dummyData`.
- Options: `fields`, up to 8 source fields, and `language`, the Postgres text search configuration (default `simple`).
- The panel documents how to use it: filter with `field ~ 'words'` and sort with `-@textRank(field, 'words')`.

## Invariants
- Records have no value for this field. There is no `input` or `view`, and `dummyData` returns `undefined` to hide it from the API examples.
- Source fields can be `text`, `editor`, `email`, `url` or `select`. This list must match `core.SearchField`.
- The `email` field of auth collections cannot be a source, because its visibility is checked per record.
- The order of `fields` matters: the first one has the highest relevance.
- The presentable option is not available.

## Side Effects
- None beyond writing the record value and the field options in memory.

## Verification
- Run: `npm --prefix ui run build`
- This only checks that the dashboard bundles: `ui` has no automated tests. The script runs `dprint fmt` first, which can rewrite source files, and regenerates `ui/dist`.
