# Archive

## Overview
Creates and extracts zip archives. The backups and the self update plugins use it.

## Interface
- `Create(src, dest string, skipPaths ...string) error` (`create.go`): zips the content of the `src` directory. `skipPaths` are relative to `src`.
- `Extract(src, dest string) error` (`extract.go`): extracts a zip file into a directory.

## Invariants
- `Extract` rejects entries whose path leaves `dest` (Zip Slip) with an "invalid file path" error.
- Only directories and regular files are extracted. Symbolic links and other special files are skipped.
- `dest` of `Extract` must not be `.`: the path check compares cleaned paths, so every entry is rejected.
- `Create` skips a path if it is equal to a `skipPaths` item or is inside it. Empty directories are not stored.
- If `Create` fails it removes the incomplete zip file. If `Extract` fails the files already extracted stay.

## Side Effects
- Disk: `Create` makes the parent directories of `dest` and overwrites an existing file. `Extract` creates directories and overwrites existing files.

## Verification
- Run: `go test ./tools/archive/...`
