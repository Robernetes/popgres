# Filesystem Internal

## Overview
The storage drivers of the [filesystem](../EGM.md) package. Go allows importing them only from inside `tools/filesystem`. Both implement the `Driver` interface of the [blob](../blob/EGM.md) package.

## Subdirectories & Boundaries
- fileblob: [EGM.md](./fileblob/EGM.md) - stores the blobs in a local directory, with a metadata file next to each blob.
- s3blob: [EGM.md](./s3blob/EGM.md) - stores the blobs in S3 compatible storage, through its own small S3 client.
