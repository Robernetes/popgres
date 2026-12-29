# Logger

## Overview
A `slog` handler that collects the logs and writes them in batches. The app uses it to store its logs in the database.

## Interface
- `NewBatchHandler(options BatchOptions) *BatchHandler` (`batch_handler.go`).
- `BatchOptions`: `WriteFunc` (required), `BeforeAddFunc`, `Level`, `BatchSize`.
- `BatchHandler`: the `slog.Handler` methods (`Enabled`, `Handle`, `WithGroup`, `WithAttrs`), `SetLevel` and `WriteAll(ctx)`.
- `Log` (`log.go`): `Time`, `Level`, `Message`, `Data`.
- `BlockKey`: a context key that the write function can check to block until the write ends. The handler itself does not read it.

## Invariants
- `NewBatchHandler` panics without a `WriteFunc`. The default level is `slog.LevelInfo` and the default batch size is 100.
- Logs are written when the queue reaches `BatchSize` or when `WriteAll` is called. There is no timer: the caller must call `WriteAll` periodically and before exit.
- The queue is emptied before `WriteFunc` runs, so a failed write loses those logs.
- Handlers made with `WithGroup` and `WithAttrs` share the queue, the options and the mutex of the root handler.
- `BeforeAddFunc` can return false to drop a log.
- Errors in the attributes are saved as JSON if they support it, otherwise as text (`normalizeLogAttrValue`).

## Side Effects
- Calls `WriteFunc` in the goroutine that logs, without holding the mutex.

## Verification
- Run: `go test ./tools/logger/...`
