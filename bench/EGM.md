# bench

## Overview

Compares popgres with PocketBase v0.40.6. `main.go` is an HTTP load generator that works with any PocketBase compatible server. `run.sh` builds the binaries, starts the servers with Docker Compose, runs every scenario and prints a report. The published numbers are in `docs/BENCHMARKS.md`.

## Interface

- `run.sh`: runs the whole benchmark. Needs `go`, `git`, `docker` and the upstream tag `v0.40.6` in the local repository. Options are environment variables: `BENCH_DURATION`, `BENCH_CONCURRENCY`, `BENCH_RUNS`, `BENCH_RECORDS`, `BENCH_CLIENTS`, `BENCH_EVENTS`, `BENCH_RATE`, `BENCH_TARGETS`, `BENCH_BASE_IMAGE` and `BENCH_KEEP`.
- `main.go`: the `bench` command. `-scenario` selects what to run:
  - `setup`: signs in as superuser (`-email`, `-password`), recreates the collection `bench_posts` and adds `-records` records.
  - `reads`: a random mix of record views and filtered list pages, for `-d` with `-c` workers.
  - `writes`: concurrent record creates, for `-d` with `-c` workers.
  - `realtime`: connects `-clients` SSE clients, creates `-events` records at `-rate` per second and measures the delivery time.
  - `report`: prints markdown tables from a results file (`-in`), using the median run by requests per second for reads, writes and realtime.
- `-url` takes several comma separated URLs, used round-robin. `-target` is only a label for the results.
- `Result`: the JSON object printed for each measured scenario.
- `docker-compose.yml`: services `postgres`, `pocketbase`, `popgres` (single node), `node1` to `node3` (cluster) and `runner` (the load generator).

## Invariants

- `reads` needs the records created by `setup`, and it only uses the record ids found at the first URL.
- `setup` gives `bench_posts` public list, view and create rules, so the load runs without auth. Never run it against a real server.
- Only the services of the current target run at the same time, apart from the shared `postgres` and `runner` (`run_target`).
- CPU limits are part of the comparison: 2 per app server, 4 for Postgres and 4 for the runner.
- The three node target uses `POPGRES_REALTIME_SOURCE=replication` and Postgres with `wal_level=logical`. `wait_slot` waits up to 10 minutes for the replication slot, so earlier scenarios do not affect the realtime numbers.
- Realtime latency is measured from the `sent` field set by the writer. Events without it are ignored, and the writer and the clients must share one clock.
- Latency percentiles only include successful requests. Failures are counted in `errors`.

## Side Effects

- `setup` deletes and recreates the `bench_posts` collection on the target server.
- `run.sh` writes `bench/.bin/` and `bench/results/<date>.jsonl`, and adds and removes a temporary git worktree in `bench/.bin/pocketbase-src`.
- `run.sh` starts containers and removes them with their volumes on start and on exit. `BENCH_KEEP` keeps them on exit.
- Logs go to stderr and results to stdout, so the output can be piped to the results file.

## Verification

- This package has no tests of its own.
- Check: `go vet ./bench/...`
- Full run (slow, needs Docker): `./bench/run.sh`
