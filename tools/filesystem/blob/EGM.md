# Blob

## Overview
A storage independent bucket API. `Bucket` validates the input, manages the open and closed state and detects content types. A `Driver` does the actual storage work. The implementations are [fileblob](../internal/fileblob/EGM.md) and [s3blob](../internal/s3blob/EGM.md).

## Interface
- `NewBucket(drv Driver) *Bucket` (`bucket.go`).
- `Bucket`: `List`, `ListPage`, `Attributes`, `Exists`, `NewReader`, `NewRangeReader`, `NewWriter`, `Copy(ctx, dstKey, srcKey)` (destination first), `Delete`, `Close`.
- `ListIterator.Next(ctx)`: returns `io.EOF` at the end. Data types: `ListOptions`, `ListPage`, `ListObject`, `Attributes`, `WriterOptions`.
- `Reader` (`reader.go`): `Read`, `Seek`, `Close`, `WriteTo`, `ContentType`, `ModTime`, `Size`.
- `Writer` (`writer.go`): `Write`, `ReadFrom`, `Close`.
- `Driver`, `DriverReader`, `DriverWriter`, `ReaderAttributes` (`driver.go`): what a storage backend must implement.
- `HexEscape`, `HexUnescape` (`hex.go`): the `__0xXX__` escaping shared by the drivers.
- `ErrNotFound`, `ErrClosed`, `FirstPageToken`.

## Invariants
- Keys, metadata keys and metadata values must be valid UTF-8. Metadata keys must not be empty, are lowercased and must be unique without regard to case.
- Driver errors go through `Driver.NormalizeError` (`wrapError`). A driver must map missing objects to `ErrNotFound`, otherwise `Exists` returns an error instead of false.
- `Driver.ListPaged` must return keys in lexicographic order, also across pages. An empty `NextPageToken` means the end.
- A write is successful only if `Writer.Close` returns nil. `Close` or `Abort` is always required. `Close` stores what was written until then, so call `Abort` after a failed read or write.
- Without a content type, `Writer` buffers up to 512 bytes to detect it, so the driver writer may be created late and its errors can appear in `Write` or `Close`. `DisableContentTypeDetection` turns this off.
- If `ContentMD5` is set and does not match, `Close` cancels the write and returns an error.
- `Reader.Seek` is lazy: the driver reader is reopened on the next `Read`, with the context given when the reader was created. Seeking past the end stops at the end without an error.
- Only `Prefix` and `Delimiter` of `ListOptions` are used by `List` and `ListPage`. `ListPage` needs a page size above 0 and starts with `FirstPageToken`.
- `Bucket` is guarded by a mutex; a second `Close` returns `ErrClosed`. `Reader` and `Writer` are not safe for concurrent use.

## Side Effects
- All the storage I/O happens in the `Driver`.
- Logs a message when a `Reader` or `Writer` is garbage collected without being closed, or when a seek goes past the end.

## Verification
- Run: `go test ./tools/filesystem/...`
- This package has no tests of its own; it is exercised by the `tools/filesystem` tests. To check only this package: `go vet ./tools/filesystem/blob/`.
