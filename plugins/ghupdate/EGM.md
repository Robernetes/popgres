# ghupdate

## Overview

Package `ghupdate` adds an `update` command that replaces the running executable with the latest GitHub release. It is kept only for backward compatibility; the [update](../update/EGM.md) plugin replaces it. The popgres binary (`examples/base`) registers neither of them.

## Interface

- `Register(app core.App, rootCmd *cobra.Command, config Config) error`: adds the `update` command to `rootCmd`.
- `MustRegister(app, rootCmd, config)`: the same, but panics on error.
- `Config`: `Owner`, `Repo`, `ArchiveExecutable`, `BaseURL`, `Context`, `HttpClient`.
- `HttpClient`: interface with `Do(*http.Request) (*http.Response, error)`, mostly for tests.
- Command: `update [--backup]` (`--backup` is true by default).

## Invariants

- **The defaults point to PocketBase, not to popgres**: `Owner`, `Repo` and `ArchiveExecutable` default to `pocketbase`. With an empty `Config`, `update` would install the PocketBase executable, so a popgres app must set them.
- The current version is `rootCmd.Version` at registration time. Nothing is downloaded unless the release tag is newer.
- `compareVersions` compares the dot separated parts as numbers. A part that is not a number counts as `0`, so pre-release suffixes are not ordered.
- The release needs an asset whose name ends with `_<os>_<arch>.zip`: linux `amd64`, `arm64` or `armv7`; darwin and windows `amd64` or `arm64`. Other platforms return an error.
- In a probable Docker container or NixOS, the command asks for confirmation first (default: no).
- If moving the new executable or creating the backup fails, the old executable is renamed back. A failure of that rename is only logged at debug level.
- The download is not checked against a checksum or signature.

## Side Effects

- Sends HTTP requests to `<BaseURL>/repos/<Owner>/<Repo>/releases/latest` and to the asset URL.
- Downloads and extracts in `<DataDir>/.pb_temp_to_delete` (`core.LocalTempDirName`) and then removes that whole directory.
- Renames the running executable to `<name>.old`, puts the new one in its place and tries to delete the old one.
- With `--backup`, creates the app backup `@update_<tag>.zip` after the executable is replaced.

## Verification

- Run: `go test ./plugins/ghupdate/...`
- The tests cover `compareVersions` and the asset search, not the update process.
