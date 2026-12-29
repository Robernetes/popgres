# internal

## Overview

Private code of the `popgres-import` command. Go does not allow packages outside `cmd/popgres-import` to import it, which keeps the SQLite driver out of the main binary. It has no source files of its own.

## Subdirectories & Boundaries

- importer: [importer/EGM.md](./importer/EGM.md) - reads a PocketBase `pb_data` directory and copies its collections, records, settings, logs and storage files into a popgres app.
