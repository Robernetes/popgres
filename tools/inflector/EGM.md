# Inflector

## Overview
Text helpers for identifiers, sentences and English words.

## Interface
- `UcFirst`, `Sentenize`, `Snakecase`, `Camelize`, `Columnify`, `Sanitize(str, removePattern) (string, error)` (`inflector.go`).
- `Singularize(word) string` (`singularize.go`).

## Invariants
- `Columnify` keeps only word characters and `. * - _ @ #`. It is used to clean database identifiers.
- `Sentenize` trims the text, makes the first letter upper case and adds a final period unless it ends in `.`, `?` or `!`.
- `Snakecase` keeps abbreviations together: `myTestDB` becomes `my_test_db`.
- `Singularize` applies the first matching rule of an ordered list (`singularRules`), so the order matters. A word without a match is returned as it is.
- `Sanitize` returns an error for an invalid pattern.

## Side Effects
- `Singularize` keeps its compiled patterns in a package level cache that is safe for concurrent use.

## Verification
- Run: `go test ./tools/inflector/...`
