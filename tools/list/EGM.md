# List

## Overview
Generic slice helpers.

## Interface
- `ExistInSlice`, `ExistInSliceWithRegex`, `SubtractSlice`, `NonzeroUniques`, `ToUniqueStringSlice`, `ToInterfaceSlice`, `ToChunks` (`list.go`).

## Invariants
- `ExistInSliceWithRegex` treats an item as a regular expression only if it starts with `^` and ends with `$`. Invalid expressions are skipped without an error. An empty list matches nothing.
- `ToUniqueStringSlice` accepts nil, strings, string slices, JSON arrays (as text or as a `json.Marshaler`) and values that `cast` can convert. It removes empty and repeated values.
- `ToChunks` treats a chunk size of 0 or less as 1. The chunks share the memory of the original slice.
- `NonzeroUniques` and `SubtractSlice` keep the order and return a new slice.

## Side Effects
- `ExistInSliceWithRegex` keeps up to 500 compiled patterns in a package level cache. When it is full, new patterns are compiled on each call.

## Verification
- Run: `go test ./tools/list/...`
