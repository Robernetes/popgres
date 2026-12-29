# S3 Client

## Overview
A small S3 REST client with AWS Signature V4 signing. It covers only what the [s3blob driver](../EGM.md) needs: single object operations, listing and streamed (multipart) uploads. It works with any S3 compatible endpoint.

## Interface
- `S3` (`s3.go`): client configuration with `Client HTTPClient`, `Bucket`, `Region`, `Endpoint`, `AccessKey`, `SecretKey` and `UsePathStyle`.
  - `URL(path) string` builds the request URL, `SignAndSend(req) (*http.Response, error)` signs and sends a request.
  - `CopyObject`, `DeleteObject`, `GetObject`, `HeadObject`, `ListObjects`: one request each. All accept optional `func(*http.Request)` hooks.
- `HTTPClient` (`s3.go`): interface with `Do(*http.Request) (*http.Response, error)`.
- `Uploader` (`uploader.go`): `S3`, `Payload io.Reader`, `Key`, `Metadata`, `MaxConcurrency`, `MinPartSize`; `Upload(ctx, optReqFuncs...) error`. `ErrUsedUploader` reports a reused uploader.
- Request and response types: `ListParams` (with `Encode()`), `ListObjectsResponse`, `ListObjectCommonPrefix`, `ListObjectContent`, `GetObjectResponse`, `HeadObjectResponse`, `CopyObjectResponse`.
- `ResponseError` (`error.go`): `Status`, `Code`, `Message`, `RequestId`, `Resource`, `Raw`.

## Invariants
- Signing (`S3.sign`): only `host`, `content-type` and `x-amz-*` headers are signed. The payload is not hashed: `x-amz-content-sha256` is `UNSIGNED-PAYLOAD` unless the caller sets it.
- `Accept-Encoding` defaults to `identity`, to avoid transparent decompression and a zeroed `Content-Length`.
- `S3.URL` uses `https` unless `Endpoint` starts with `http://`. The path is parsed as a URL first (existing percent escapes are decoded) and then escaped with the AWS UriEncode rules.
- A response status `>= 400` returns a nil response and a `*ResponseError`. If the error body cannot be read or decoded as XML the errors are joined, so match with `errors.As`.
- Callers must close the body of `SignAndSend` responses and `GetObjectResponse.Body`. The other methods close their own responses.
- The hooks run after the package sets its own headers and before signing. For the `Uploader` they apply to every internal request and may run concurrently.
- `Uploader` needs a non-nil `S3`, a non-empty `Key` and a non-nil `Payload`. `MaxConcurrency <= 0` becomes 5 and `MinPartSize <= 0` becomes 6 MiB.
- A first chunk smaller than `MinPartSize` is sent as a single PUT, anything else as a multipart upload. A failed part or a failed completion triggers an abort request.
- Create a new `Uploader` for each upload. Reuse is only detected after a multipart complete or abort, not after a single PUT.
- There are no retries and no timeouts in this package. The caller context is the only limit.
- `HeadObjectResponse.Metadata` keys are lowercased and have no `x-amz-meta-` prefix.

## Side Effects
- Network: one HTTP request per `S3` method; the `Uploader` sends one PUT, or an init, the parts and a complete or abort. A nil `Client` means `http.DefaultClient`.
- Changes the headers of the request passed to `SignAndSend`.
- Multipart uploads run up to `MaxConcurrency` goroutines, each with a `MinPartSize` buffer (about 30 MiB in total by default).
- `Upload` consumes `Payload` but does not close it.

## Verification
- Run: `go test ./tools/filesystem/internal/s3blob/s3/...`
