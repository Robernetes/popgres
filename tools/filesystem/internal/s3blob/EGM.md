# S3 Blob Driver

## Overview
Implements the [blob](../../blob/EGM.md) `Driver` interface on top of S3 compatible storage. `filesystem.NewS3` uses it.

## Interface
- `New(s3Client *s3.S3) (blob.Driver, error)` (`s3blob.go`): the only exported symbol.
- [s3](./s3/EGM.md): the S3 REST client and uploader used by the driver.

## Invariants
- `New` fails if `Bucket`, `Endpoint` or `Region` is empty. The credentials are not checked and the client must not be nil.
- `NormalizeError` adds `blob.ErrNotFound` to S3 errors with status 404 or code `NoSuchBucket`, `NoSuchKey` or `NotFound`.
- Keys are escaped before they are sent (`escapeKey`): characters below 32 and the `/` of `../`. Metadata keys and values are URL escaped. Reads reverse both.
- `ListPaged` uses a page size of 1000 when none is set and returns objects and common prefixes sorted by key.
- `Attributes` leaves `CreateTime` zero. MD5 is taken from the ETag only when it is a quoted hex value (`eTagToMD5`).
- The writer uploads in the background. The object is stored only if `Close` returns nil. Closing without writing creates an empty object.
- `Close` of the driver does nothing.

## Side Effects
- Network: S3 list, head, get, copy, delete and upload requests. No timeout is set here, cancellation comes from the caller context.
- One background goroutine per writer, fed through an `io.Pipe` (`writer.open`).

## Verification
- Run: `go test ./tools/filesystem/internal/s3blob/...`
