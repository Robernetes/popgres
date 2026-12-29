# core/cluster

## Overview

Coordination between popgres nodes that share one PostgreSQL database, without any other service. It provides signed messages over `LISTEN`/`NOTIFY`, a key-value store with expiration, advisory locks, once-per-slot cron claims, shared rate limits and the logical replication consumer behind the `replication` realtime source.

[core](../EGM.md) creates one `Cluster` per app and always starts it. "Cluster mode" (`Enabled()`) only adds the heartbeats and the shared rate limits. Messages, locks and cron claims work without it. The operator view is in [docs/CLUSTER.md](../../docs/CLUSTER.md) and [docs/REALTIME.md](../../docs/REALTIME.md).

| File | Owns |
|---|---|
| `cluster.go` | `Cluster`, node id, heartbeat, `LISTEN` connection, message signing, dispatch, resync |
| `kv.go` | `KV` store on `_kv_ttl` |
| `locks.go` | Named advisory locks |
| `maintenance.go` | Cron slot claims and deletion of expired rows (it is not a "maintenance mode") |
| `ratelimit.go` | Shared rate limit counter on `_rate_limits` |
| `replication.go` | Leader election, slot, decoding, event storage, slot metrics, `EventsDeduplicator` |

## Interface

### Lifecycle and messages (`cluster.go`)

- `New(Config) *Cluster`. `Config` has the functions `DSN`, `DB`, `Secret`, `Logger` and `Enabled`, plus `ResyncInterval`. They are functions because the values change on bootstrap. `DB` must return the main pool, never a transaction.
- `Start()`, `Stop()`, `Ready()`, `Connected()`, `Enabled()`, `NodeId()`, `NodeAlive(nodeId)`, `Channel()`, `KV()`.
- `Publish(db, topic, payload)`: with a transaction builder the message is sent only on commit. `Notify(topic, payload)` publishes through the main pool.
- `Subscribe(topic, Handler)` for state changes and `SubscribeData(topic, Handler)` for data events that can be slow. Both return an unsubscribe function. `Handler` receives a `Message{NodeId, Topic, Payload}`.
- `OnResync(fn)` and `Resync()`.
- Diagnostics: `DroppedMessages()`, `InvalidMessages()`, `RealtimeFailures()`, `AddRealtimeFailure()`, `WarnLimited(kind, message, args...)` (at most one warning per kind every 10 seconds).
- `ChannelPrefix`, `MaxPayloadSize` (7000), `DefaultResyncInterval` (1 minute), `ErrNotReady`.

### Shared state

- `KV` (`kv.go`): `Set`, `Claim` (sets only if absent or expired), `Get`, `Has`, `Pop` (atomic get and delete), `Delete`, `DeleteExpired`. Constant `KVTable`.
- Locks (`locks.go`): `LockKey(name)`, `XactLock(db, name)`, `(*Cluster).TryLock(ctx, name)`, `(*Cluster).IsLocked(ctx, name)`.
- Maintenance (`maintenance.go`): `(*Cluster).ClaimCronRun(jobId, slot)`, `(*Cluster).DeleteExpired()`. Constants `CronRunsTable`, `RealtimeEventsMaxAge` (5 minutes).
- Rate limits (`ratelimit.go`): `(*Cluster).RateLimitHit(key, maxAllowed, interval)`. Constant `RateLimitsTable`.

### Realtime replication (`replication.go`)

- `StartReplication(ReplicationConfig)`, `StopReplication()`. `ReplicationConfig` has the callbacks `PrepareTables` and `ResolveCollection`, supplied by core.
- `SetRealtimeSource`, `RealtimeSource`, `IsReplicationLeader`, `CheckReplicationSupport(ctx)`. The sources are `RealtimeSourceHooks` (default) and `RealtimeSourceReplication`.
- `RealtimeEvent`, `FindRealtimeEvents(ids)`, `SlotName(database)`, `SlotMetrics` (a type and a method).
- `EventsDeduplicator`: `NewEventsDeduplicator(max)`, `Filter(ids)`, `Forget(ids)`.
- Constants: `PublicationName` (`popgres_rt_pub`), `TopicRealtimeEvents` (`rt_events`), `RealtimeEventsTable`, `MaxTransactionEvents` (10000), `RetainedWALWarningSize` (1 GiB).

## Invariants

### Messages

- The wire format is `signature|nodeId|topic|payload`, signed with HMAC-SHA256 and the cluster secret. Nodes with a different format or secret reject each other's messages and count them as invalid.
- Any database role can `LISTEN` and `NOTIFY`. The protection is the secret, which gives both the channel name and the signature, so it must stay unreadable for untrusted roles. The signature has no timestamp, so it doesn't stop a replay.
- `Publish` returns an error for a payload over 7000 bytes, an empty topic or a topic with `|`. Send ids and keep larger data in a table.
- `Publish` returns nil without sending anything while the secret is not available (`ErrNotReady`, a new database).
- A publisher receives its own messages. Handlers must compare `Message.NodeId` with `NodeId()`.
- Delivery is lossy. Any cached state needs an `OnResync` handler, which runs after every connection, after a dropped state message and every `ResyncInterval`.
- There are two queues of 1024 messages, with one goroutine each. A full queue drops the message instead of blocking `LISTEN`. Only the state queue then requests a resync; dropped data messages are lost. Handlers must not block.
- `LISTEN` must be active before `Ready()` closes and before the resync is requested, otherwise the changes in between are missed.
- `Stop` must run while the pool is still open, because it deletes the heartbeat.
- The heartbeat is the key `@node_<id>` with a TTL of 3 resync intervals, so `NodeAlive` can stay true for up to 3 minutes after a remote node dies. Without cluster mode no heartbeat is written.
- Node ids have only `[a-z0-9]`. A `_` or `|` in them would break the realtime client ids or the message parsing.

### Shared state and locks

- `KV` always uses the main pool, never the caller's transaction, so its writes survive a rollback. Expiration uses the Postgres clock.
- `Claim`, `Pop` and `RateLimitHit` are single atomic statements. Splitting them into a read and a write breaks the "only one node wins" guarantee.
- `XactLock` protects nothing outside of a transaction.
- `TryLock` returns a nil unlock function **and** a nil error if the lock is held elsewhere: check `unlock == nil`. It keeps one pool connection until it is released.
- Changing the hash or the prefix in `LockKey` breaks the mutual exclusion between versions during a rolling deploy.
- A cron slot is unique by job id and slot time. The claims are kept for 24 hours.
- The rate limit window starts with the first hit. Rejected hits count but don't extend the window.

### Replication

- There is one leader per database. It holds a session advisory lock on a dedicated connection, and closing that connection is what releases the leadership. Don't move this lock to the pool.
- The lock connection has an idle timeout of 60 seconds and must be pinged more often than that.
- Delivery is at least once. The order must stay: insert the events, publish their ids, confirm the LSN. Confirming earlier loses events after a crash.
- Event ids come from the transaction LSN and the change index, so decoding a transaction again gives the same ids. `ON CONFLICT DO NOTHING` and `EventsDeduplicator` depend on it.
- Already stored events are published again on purpose, because the previous leader could have died between both steps.
- The server position of a keepalive is confirmed only outside of a transaction and with no pending events.
- A transaction gives at most 10000 events. The rest are dropped with one warning.
- The slot name is concatenated without quotes into the replication commands, so `SlotName` must return only `[a-z0-9_]`. An existing slot with the v1.0 name takes precedence.
- A slot with the status `lost` is dropped and created again, and the events in the gap are lost.
- Published tables need an `id` column and `REPLICA IDENTITY FULL`, otherwise the delete snapshots are incomplete.
- The snapshots of deleted records contain every published column, hidden ones included. Treat `_realtime_events` as sensitive data.
- The loop can switch the source from hooks to replication when it becomes available, but it never switches back.

## Side Effects

- Tables: writes to `_kv_ttl`, `_cron_runs`, `_rate_limits` and `_realtime_events` (all `UNLOGGED`, created in [migrations](../../migrations/EGM.md)), and the `popgresRealtimeSlot` row of `_params`.
- Connections outside of the pool: one for `LISTEN`; with replication, one for the leader lock and one for the replication stream.
- `pg_notify` on one channel for all topics, and session or transaction advisory locks.
- Goroutines for listening, the periodic resync, both dispatch queues and the replication loop.
- The replication slot `popgres_rt_<database>` is never dropped on stop. An unused slot keeps retaining WAL on the server.
- Through the core callback, each new leader updates the publication and the replica identity of the tables.

## Verification

- Run: `go test ./core/cluster/...`
- The tests need `POPGRES_TEST_URL` pointing to the Postgres test template database (see [CONTRIBUTING.md](../../CONTRIBUTING.md)).
- The behaviour with several nodes and with replication is covered by `go test -count=1 ./tests/e2e/...`.
