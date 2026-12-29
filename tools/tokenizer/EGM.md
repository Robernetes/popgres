# Tokenizer

## Overview
Splits a text by separators, without breaking quoted text or parentheses.

## Interface
- `New(io.Reader)`, `NewFromString`, `NewFromBytes` (`tokenizer.go`).
- `Tokenizer`: `Scan`, `ScanAll`, `Separators`, `KeepSeparator`, `KeepEmptyTokens`, `IgnoreParenthesis`.
- `DefaultSeparators`: the comma.

## Invariants
- A separator inside parentheses or inside `'`, `"` or backtick quotes does not split. A backslash escapes the next quote or parenthesis.
- Unbalanced quotes or parentheses are an error.
- `Scan` returns `io.EOF` at the end. Empty tokens are skipped unless `KeepEmptyTokens(true)`.
- Tokens are trimmed of whitespace, except the whitespace characters used as separators. The quotes stay in the token.
- A read error or a NUL character is treated as the end of the input.

## Side Effects
- Reads the given reader. It is not safe for concurrent use.

## Verification
- Run: `go test ./tools/tokenizer/...`
