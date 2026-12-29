# scripts

## Overview

Shell scripts for the tests, the CI and the test fixtures, plus the SQL file that prepares a Postgres server for the tests. Each shell script changes to the repository root first, so it can be called from any directory.

## Interface

| File | Purpose | Needs |
|---|---|---|
| `ci-test.sh` | Runs all Go tests, prints the failures and checks the parity with the PocketBase v0.40.6 tests (`tests/cmd/parity`). Used by the CI and the `Makefile` | `POPGRES_TEST_URL`, `go`, `jq` |
| `test-linux.sh [go test args]` | Runs `go test` in a Linux container like the CI. Defaults to `./...` | `POPGRES_TEST_URL`, Docker |
| `sdk-test.sh` | Builds `examples/base`, starts it and runs the official PocketBase JS SDK tests of `tests/sdk/js`. Port: `SDK_TEST_PORT`, default 8095 | `DATABASE_URL`, `go`, `node` 22 or later, `curl` |
| `gen-fixtures.sh` | Regenerates `tests/data/data.pg.sql` from the PocketBase test data. Port: `GEN_FIXTURES_PORT`, default 5499 | Docker, `go` |
| `check-sql-patterns.sh` | Fails if the Go sources contain SQL that only works in SQLite. Used by the CI | `git` |
| `ci-db-setup.sql` | Creates the role `popgres_app`, the databases `popgres` and `popgres_test`, and the `vector` and `pgcrypto` extensions in both | `psql` as a superuser, with the `app_password` variable |

Two subdirectories hold only configuration and have no contract:

- `cluster/nginx.conf`: the round-robin load balancer of the demo in `docker-compose.cluster.yml`. It has no sticky sessions and turns off buffering for the realtime connections.
- `test-runner/Dockerfile`: the image of `test-linux.sh`, with Go 1.27 and the Postgres 18 client tools used by the backups.

## Invariants

- `ci-db-setup.sql` can be run again safely. It resets the attributes and the password of `popgres_app` every time.
- `popgres_app` must stay `NOSUPERUSER` and `NOBYPASSRLS`. A superuser must create `vector`, because it is not a trusted extension.
- `ci-test.sh` fails if either the tests or the parity check fail. The parity check always runs.
- `check-sql-patterns.sh` skips the tests, Go comment lines and `cmd/popgres-import`, the only place where SQLite SQL is allowed. It uses `git grep`, so it does not see untracked files.
- `tests/data/data.pg.sql` is generated. Change it only with `gen-fixtures.sh`, which uses Postgres 17 so that the file loads in 17 and 18.
- `sdk-test.sh` needs a database that is empty or already belongs to popgres.
- `test-linux.sh` mounts the sources read only and tests a copy. It builds the image only if it does not exist, so remove `popgres-test-runner:local` after changing the Dockerfile.

## Side Effects

- `ci-test.sh` writes `test-output.jsonl` in the repository root.
- `test-linux.sh` builds the image `popgres-test-runner:local` and keeps the Docker volumes `popgres_gomod` and `popgres_gocache`.
- `sdk-test.sh` runs the migrations on the target database, creates a temporary superuser and deletes it at the end, and installs the npm packages of `tests/sdk/js`.
- `gen-fixtures.sh` starts and removes the container `popgres_gen_fixtures` and overwrites `tests/data/data.pg.sql`.
- `ci-db-setup.sql` creates a role, databases and extensions on the server.

## Verification

- The scripts have no tests of their own.
- Quick check without a database: `./scripts/check-sql-patterns.sh`
- Full suite: `./scripts/ci-test.sh` (`POPGRES_TEST_URL` must point to the Postgres test template database, see `CONTRIBUTING.md`).
