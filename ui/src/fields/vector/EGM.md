# vector

## Overview
The vector field of popgres, for embeddings stored with the pgvector extension. It follows the common [field type contract](../EGM.md).

## Interface
- `app.fieldTypes.vector`: `settings`, `input`, `view` and `dummyData`.
- Options: `dimensions` (1 to 16000), `metric` (`cosine`, `l2` or `ip`, default `cosine`) and `index`, an HNSW index.
- The panel documents how to search: `POST /api/collections/{collection}/vector-search`, or sort with `@vectorDistance(field, [...])`.
- `view`: the first 5 numbers when `short`, otherwise the full array with its number of dimensions.

## Invariants
- `dimensions` cannot be changed after the field is created.
- The value is an array of numbers, or `null` when empty. Any other text is marked as invalid but still sent, and the server validates it.
- The panel states that the HNSW index supports up to 2000 dimensions, but it does not enforce the limit.
- popgres does not create the embeddings. The client or a hook must send them.

## Side Effects
- None beyond writing the record value and the field options in memory.

## Verification
- Run: `npm --prefix ui run build`
- This only checks that the dashboard bundles: `ui` has no automated tests. The script runs `dprint fmt` first, which can rewrite source files, and regenerates `ui/dist`.
