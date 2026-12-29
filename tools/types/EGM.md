# Types

## Overview
Value types that can be saved in PostgreSQL and in JSON: dates, geographic points, JSON values and vectors.

## Interface
- `DateTime` (`datetime.go`): `NowDateTime`, `ParseDateTime`, date arithmetic and comparison methods, `DefaultDateLayout`.
- `GeoPoint` (`geo_point.go`): `Lon`, `Lat`, `AsMap`.
- `JSONArray[T]`, `JSONMap[T]` (with `Get` and `Set`) and `JSONRaw` with `ParseJSONRaw`.
- `Vector` (`vector.go`): a pgvector value, a list of `float32`.
- `Pointer(val) *T` (`types.go`).
- All of them except `Pointer` have `Value`, `Scan` and `String`.

## Invariants
- `DateTime` is written in UTC with milliseconds (`2006-01-02 15:04:05.000Z`). The zero value is an empty text in JSON and NULL in the database, because the columns are `TIMESTAMPTZ`.
- `ParseDateTime` and `DateTime.Scan` do not fail for an invalid text: they give the zero date. Check `IsZero`.
- `JSONRaw` does not check that its content is valid JSON. If it is empty it is JSON `null` and database NULL.
- `JSONArray` and `JSONMap` accept only text, bytes or nil in `Scan`. If the JSON is invalid they are reset to empty and return an error. Nil values are written as `[]` and `{}`.
- Object keys are written in a fixed order, so the same `JSONMap` always gives the same text.
- `GeoPoint` is saved as a JSON object with `lon` and `lat`. Scanning nil leaves the current value.
- An empty `Vector` is NULL in the database and `null` in JSON. `Scan` rejects items that are not finite numbers, except in a `Vector` or `[]float32` value, which it takes without a copy or a check.

## Side Effects
- None. `NowDateTime` reads the clock.

## Verification
- Run: `go test ./tools/types/...`
