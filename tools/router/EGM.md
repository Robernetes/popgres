# Router

## Overview
An HTTP router over `http.ServeMux`, with groups, middlewares, typed events and a common error format. The API is built on it.

## Interface
- `NewRouter(eventFactory) *Router[T]`, `Router.BuildMux() (http.Handler, error)` (`router.go`), with `EventFactoryFunc` and `EventCleanupFunc`.
- `RouterGroup[T]` (`group.go`): `Group`, `Bind`, `BindFunc`, `Unbind`, `Route`, `HasRoute` and the shorthands `Any`, `GET`, `SEARCH`, `POST`, `PUT`, `PATCH`, `DELETE`, `HEAD`, `OPTIONS`.
- `Route[T]` (`route.go`): `Method`, `Path`, `Action`, `Middlewares`, with `Bind`, `BindFunc`, `Unbind`.
- `Event` (`event.go`), the base request event:
  - Request: `BindBody`, `FindUploadedFiles`, `RemoteIP`, `IsTLS`, `SetCookie`, `Written`, `Status`, `Flush`.
  - Response: `JSON`, `XML`, `String`, `HTML`, `Blob`, `Stream`, `FileFS`, `NoContent`, `Redirect`.
  - Request data store: `Get`, `Set`, `GetAll`, `SetAll`.
  - Errors: `Error`, `BadRequestError`, `NotFoundError`, `ForbiddenError`, `UnauthorizedError`, `TooManyRequestsError`, `InternalServerError`.
- `ApiError` (`error.go`): `NewApiError`, `ToApiError` and one constructor per common status. `SafeErrorItem`, `SafeErrorParamsResolver` and `SafeErrorResolver` define what an error may show to the client.
- `ErrorHandler`, `ResponseWriter`, `WriteTracker`, `StatusTracker`, `RWUnwrapper`.
- `UnmarshalRequestData(data, dst, structTagKey, structPrefix) error` with `JSONPayloadKey` (`unmarshal_request_data.go`).
- `RereadableReadCloser`, `Rereader` (`rereadable_read_closer.go`).
- `DefaultMaxMemory`, `IndexPage`, `ErrUnsupportedContentType`, `ErrInvalidRedirectStatusCode`, `ErrFileNotFound`.

## Invariants
- A middleware must call `e.Next()` to continue. The route action is always last.
- Middlewares are sorted by `Priority` across all the levels. The group order only decides between equal priorities.
- A later middleware with the same `Id` replaces the earlier one. `Unbind` needs an id, so functions added with `BindFunc` cannot be removed.
- `Unbind` on a group applies to all of its children, also to the ones created later. A child has the middleware again only if it is bound to the child or back to the group.
- The routes and middlewares are fixed when `BuildMux` runs. It adds a catch-all 404 route if there is none. Invalid or duplicated patterns panic in `http.ServeMux`.
- A returned error becomes an `ApiError`: `sql.ErrNoRows` and `fs.ErrNotExist` give 404 and any other error gives 400, not 500.
- If the response was already written, the error is dropped without a log.
- `ApiError.Data` shows only the codes and messages of safe errors. Other values become `validation_invalid_value`, so internal texts are not sent to the client. The original is in `RawData()`.
- `RemoteIP` uses only the connection address and never the proxy headers.
- `BindBody` supports JSON, XML, multipart and URL encoded forms. An empty body leaves `dst` as it is. Forms also include the query parameters.
- The request body can be read again after it was read to the end. This package does not limit the size of the body.
- `JSON` applies the `fields` parameter only to 2xx responses.
- There is no panic recovery here. After a panic the event cleanup function does not run.

## Side Effects
- Writes the response headers, status and body. `ErrorHandler` logs an error that cannot be encoded.
- Copies the request body in memory, up to 16 MiB, and then in a temporary file `pb_buffer_file_*` that is removed at the end of the request.
- `BuildMux` changes the router: it adds the catch-all route and fills empty middleware ids.

## Verification
- Run: `go test ./tools/router/...`
