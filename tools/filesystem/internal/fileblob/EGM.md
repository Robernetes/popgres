# File Blob Driver

## Overview
Implements the [blob](../../blob/EGM.md) `Driver` interface on top of a local directory. `filesystem.NewLocal` uses it. Content type, metadata and MD5 are kept in a JSON file next to each blob, because the file system has no place for them.

## Interface
- `New(dir string, opts *Options) (blob.Driver, error)` (`fileblob.go`).
- `Options`: `Metadata`, `DirFileMode` (default `0777`), `CreateDir`, `NoTempDir`.
- `MetadataInSidecar` (default) and `MetadataDontWrite`: the values of `Options.Metadata`.

## Invariants
- `dir` must exist and be a directory, unless `CreateDir` is true.
- A key or a list prefix must stay inside the root directory (`driver.isEscapingPath`). The check compares paths and does not resolve symbolic links.
- Keys ending in `.attrs` are rejected: that extension is reserved for the metadata files.
- Characters that are not safe in file names are stored as `__0x<hex>__` (`escapeKey`). On Windows this also covers `> < : " | ? *`.
- Writes go to a temporary file that `Close` renames to the final path. A context cancelled before `Close` discards the write.
- With `NoTempDir` the temporary file is created next to the target. It is needed when `os.TempDir` is on another mount, because the rename would fail. A killed process can leave `.tmp` files behind.
- A missing `.attrs` file is not an error: the content type becomes `application/octet-stream` and MD5 is nil.
- `NormalizeError` adds `blob.ErrNotFound` to "not exist" errors. The driver methods return raw errors.
- `ListPaged` uses a page size of 1000 when none is set. The page token is the last returned key, so the directories must be visited in the order of the keys (`walkKeys`) and not in the `filepath.WalkDir` one. Unreadable entries are skipped.
- `Delete` removes the file and its `.attrs` file. Empty parent directories stay.

## Side Effects
- Disk: `NewTypedWriter` creates the parent directories and the temporary file before the first write. `Close` creates or replaces the blob and its `.attrs` file.
- `ListPaged` walks the directory tree and opens the `.attrs` file of each matching file.
- `New` creates the root directory when `CreateDir` is true, and fills the default `DirFileMode` in the given `Options`.

## Verification
- Run: `go test ./tools/filesystem/...`
- This package has no tests of its own; it is exercised by the `tools/filesystem` tests. To check only this package: `go vet ./tools/filesystem/internal/fileblob/`.
