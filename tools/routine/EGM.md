# Routine

## Overview
Runs functions with panic recovery.

## Interface
- `FireAndForget(f func(), wg ...*sync.WaitGroup)`: runs `f` in a new goroutine.
- `SafeWrap(f func() error) func() error`: returns a function that changes a panic into an error.

## Invariants
- `FireAndForget` recovers and logs a panic. The caller is not told about it, so use it only when the result does not matter.
- Only the first wait group is used. It is increased before the goroutine starts and released when `f` ends, also after a panic.
- `SafeWrap` runs in the goroutine of the caller. The error includes up to 2 KB of the stack.

## Side Effects
- `FireAndForget` starts a goroutine and writes recovered panics to the standard log.

## Verification
- Run: `go test ./tools/routine/...`
