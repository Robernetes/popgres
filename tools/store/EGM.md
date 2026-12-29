# Store

## Overview
A generic map in memory that is safe for concurrent use. Other packages use it as a cache or as a registry.

## Interface
- `New(data) *Store[K, T]` (`store.go`).
- Read: `Get`, `GetOk`, `Has`, `GetAll`, `Keys`, `Values`, `Length`.
- Write: `Set`, `SetFunc`, `GetOrSet`, `SetIfLessThanLimit`, `Remove`, `RemoveAll`, `Reset`.
- JSON: `MarshalJSON`, `UnmarshalJSON`.
- `ShrinkThreshold` (200).

## Invariants
- The functions given to `SetFunc` and `GetOrSet` run with the lock held. They must not use the same store, or they block forever.
- `GetOrSet` calls its function only if the key is missing, and once even with concurrent calls.
- `SetIfLessThanLimit` returns false and does nothing if the key is new and the limit was reached. Existing keys can always be updated.
- `New`, `Reset` and `GetAll` copy the map but not its values.
- `UnmarshalJSON` adds to the existing data and does not remove other keys.
- The zero value can be used without `New`.

## Side Effects
- Only memory, behind an `RWMutex`. After 200 `Remove` calls the map is copied to a new one, so that Go can free the old memory.

## Verification
- Run: `go test ./tools/store/...`
