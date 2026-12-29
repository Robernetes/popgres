# Filesystem

## Overview
The file storage of the app: uploads, downloads, HTTP serving and image thumbs, over a local directory or S3 compatible storage. It also defines `File`, the value of a file that is waiting to be uploaded.

## Interface
- `NewLocal(dirPath)`, `NewS3(bucketName, region, endpoint, accessKey, secretKey, s3ForcePathStyle)`: create a `*System` (`filesystem.go`).
- `System`:
  - Read: `Exists`, `Attributes`, `GetReader`, `GetReuploadableFile`, `List`, `IsEmptyDir`. `GetFile` is deprecated, use `GetReader`.
  - Write: `Upload`, `UploadFile`, `UploadMultipart`, `NewWriter`, `Copy(srcKey, dstKey)`, `Delete`, `DeletePrefix`.
  - HTTP and images: `Serve`, `CreateThumb`.
  - Lifecycle and hooks: `SetContext`, `Close`, `OnNewWriter` (`NewWriterEvent`), `OnDelete` (`DeleteEvent`).
- `File` (`file.go`): `Reader`, `Name`, `OriginalName`, `Size`, `AsMap()`. Constructors: `NewFileFromPath`, `NewFileFromBytes`, `NewFileFromMultipart`, `NewFileFromURL`.
- `FileReader` and its implementations `MultipartReader`, `PathReader`, `BytesReader`.
- `ErrNotFound`, `ThumbSizeRegex`, `MetadataOriginalName`.
- Subpackages: [blob](./blob/EGM.md) (bucket API) and [internal](./internal/EGM.md) (storage drivers).

## Invariants
- The caller must close the `System` and every reader or writer it returns. A write is stored only if the writer `Close` returns nil.
- `System` has no mutex. Set the context and the hooks before sharing it.
- The hooks wrap the operation: it runs only if every handler calls `e.Next()`. `Copy` does not trigger `OnNewWriter`, and overwriting a file does not trigger `OnDelete`.
- File names are normalized (`normalizeName`): snake case base of at most 100 characters, a random suffix of 10 characters and the cleaned extension. Double extensions such as `.tar.gz` are kept. A missing extension is detected from the content.
- `NewFileFromBytes` and `NewFileFromURL` reject empty content. `NewFileFromURL` reads the whole body in memory with no size limit.
- `DeletePrefix("")` is an error. It returns the list of errors, empty on success, and continues after a failed file.
- `Serve` answers with `Content-Disposition: attachment`, except for a fixed list of image, video, audio and PDF types (`inlineServeContentTypes`; SVG is not in it). `?download=1` always forces the attachment.
- `Serve` sets its headers only if they are missing, with a restrictive `Content-Security-Policy` and a 30 day `Cache-Control`.
- Thumb sizes are `WxH`, `WxHt`, `WxHb`, `WxHf`, `0xH` or `Wx0`. The source may have at most `PB_THUMBS_MAX_SOURCE_PIXELS` pixels (default `250 << 20`), checked before decoding the image.
- JPEG, GIF, TIFF and BMP thumbs keep their format, everything else (WebP too) becomes PNG. Only the first frame of an animation is used. Panics of the image libraries are returned as errors.

## Side Effects
- Disk I/O (`NewLocal`, which creates the directory) or S3 requests (`NewS3`).
- `NewFileFromURL` sends an HTTP GET request with `http.DefaultClient`.
- `Serve` writes the response headers and body.
- `CreateThumb` reads the `PB_THUMBS_MAX_SOURCE_PIXELS` environment variable and stores the thumb through `NewWriter`.
- `GetFile` prints a deprecation warning on every call.

## Verification
- Run: `go test ./tools/filesystem/...`
- The tests import the `tests` package of the repository, so `POPGRES_TEST_URL` should point to the Postgres test template database (see `CONTRIBUTING.md`).
