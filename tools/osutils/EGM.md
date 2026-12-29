# OS Utils

## Overview
Small helpers for the command line and the local file system.

## Interface
- `LaunchURL(url) error`: opens the default browser (`cmd.go`).
- `YesNoPrompt(message, fallback) bool`: asks a question in the terminal (`cmd.go`).
- `MoveDirContent(src, dest, rootExclude...) error` (`dir.go`).
- `IsProbablyGoRun() bool`: guesses if the program was started with `go run` (`run.go`).

## Invariants
- `LaunchURL` accepts only valid URLs and does not wait for the browser.
- `YesNoPrompt` repeats the question until it reads y, yes, n or no. An empty answer, or the end of the input, returns `fallback`.
- `MoveDirContent` moves with `os.Rename`, so `src` and `dest` must be on the same volume. If a move fails it tries to move everything back. It does not delete `src`.
- `MoveDirContent` creates only the last directory of `dest`; its parent must exist. The exclusions apply only to the first level of `src`.
- `IsProbablyGoRun` only checks if the executable is inside the temporary or the Go cache directory.

## Side Effects
- `LaunchURL` starts an external process: `open`, `rundll32` or `xdg-open`.
- `YesNoPrompt` writes to stderr and reads stdin.
- `MoveDirContent` moves files on disk.

## Verification
- Run: `go test ./tools/osutils/...`
