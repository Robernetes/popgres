## popgres v1.4.0 (unreleased)

- **Security:** the OAuth2 emails of Twitch, Notion, Gitee and of the multi-tenant Microsoft apps were used without checking that they are verified (also in PocketBase). A user of these providers with an unverified email could sign in as the existing record with the same email. The already linked OAuth2 accounts are not affected by the change, but the new users without a verified email can't sign-up if the `email` field is required (the default) and the app doesn't submit one:
    - Twitch: the email is loaded from the `id_token` (the auth URL has the new `openid` scope and `claims` parameter). If your app replaces the scopes, add `openid`.
    - Notion: the `email_verified` property is required.
    - Gitee: only the confirmed emails are used, so the `emails` permission is required.
    - Microsoft with a multi-tenant token URL (`common` or `organizations`) and the default "Extract email from" option: the `mail` field is replaced by the `verified_primary_email` or `email` + `xms_edov` claims of the `id_token`. **Add one of these optional claims to your Azure app**, otherwise the new users will have no email. The single-tenant apps are not affected.
- The Microsoft `verified_primary_email` claim is supported also as a list. Before, the email was empty.

## popgres v1.3.0

- Fixed several bugs inherited from PocketBase (the ones that change the behaviour of the API or of the hooks are listed in [COMPATIBILITY.md](docs/COMPATIBILITY.md#pocketbase-bugs-fixed-in-popgres)):
    - The `deleteMissing` option of a collections import can be changed by the `OnCollectionsImportRequest` hooks. Before, the change was ignored and the missing collections were deleted.
    - The `exceptDomains` and `onlyDomains` options of the `url` fields ignore the port and the letter case of the host. Before, a port was enough to skip `exceptDomains`.
    - The `max` option of a `date` field can't be before its `min` option. A collection saved with that configuration must be fixed before saving or importing it again.
    - The record replaced by a `OnRecordConfirmPasswordResetRequest` hook is the one that is saved.
    - The `*.pb.js` files are loaded in the order of their filenames.
    - Stopping or restarting the cron scheduler during a tick could block forever.
    - `security.Decrypt` returns an error instead of panicking if the encrypted text is too short.
    - The `exceptDomains` and `onlyDomains` options of the `email` fields ignore the letter case of the domain.
    - `~` and `!~` with a function (eg. `strftime`, `geoDistance`) or with `@request.body.*:each` on the right side returned wrong results or an error.
    - Router groups: after an `Unbind`, the subgroups created later still had the middleware, and after binding it again the existing subgroups and routes didn't have it. Check it if your app unbinds and rebinds an auth middleware.
    - The nested fields of a form body that are more than one level deep (eg. `backups.s3.bucket`) or that are defined after another nested field were ignored.
    - An interrupted upload no longer stores a truncated file or replaces the existing one.
    - The upload of a file with a name longer than 255 bytes could fail if it has non-ASCII characters.
    - With the local storage, the list and the delete of more than 1000 files could skip some of them.
    - The Planning Center OAuth2 login always failed with "the user is not active".
    - The OAuth2 `id_token` leeway (`PB_ID_TOKEN_LEEWAY`) is used also by the providers that verify the token signature (Apple and OIDC with a `jwksURL`).
    - The `fields` query param no longer fails with an array that has objects and other values, the values generated from a pattern (`autogeneratePattern`) can reach the max length of their repetitions, and `archive.Extract` supports the current directory.
    - An UI extension without files no longer fails the load of the other ones, and the revert of the init migration deletes also the `_externalAuths` table.
- The database password is no longer visible in the arguments of `pg_dump` and `pg_restore` if it is set with the `password` query parameter of `DATABASE_URL`.
- A backup created without a name can't be deleted while it is in progress.
- Dashboard: the error of a failed cron run is shown, the replication lag and the retained WAL are correct from 2 GB, the errors of the superuser IPs are marked, the address search waits before each request, and the installer no longer offers to restore a backup (it never worked, it shows the `popgres restore` command instead).
- Dashboard: the CSV export of the SQL console has all the returned rows and not only the visible ones, a multiple files selection doesn't exceed the max files of the field, the errors of the backups S3 options are shown next to their inputs, the change of an OIDC provider host no longer shows a false error, and the records picker can't be submitted before loading the current selection.
- The new JS migrations reference the types of the default data directory (`popgres_data`).

## popgres v1.2.0

- New `search` field type for the full text search of the text fields of a collection (a generated `tsvector` column with a GIN index, always in sync also for the SQL changes), with the word stemming of a Postgres text search language. Filter with `field ~ 'words'` (web search syntax: phrases, `or` and `-word`) and sort by relevance with `-@textRank(field, 'words')`. See [SEARCH.md](docs/SEARCH.md).
- Fixed the time macros (`@now`, `@todayStart`, etc.) of the API rules in the RLS policies: they were compiled to the fixed time of the last collection change, so eg. a rule like `expires > @now` kept showing the expired records to the direct SQL clients and in strict mode. They are now evaluated on each query. The existing policies are regenerated on the first start (system migration).
- Fixed the first records query of each database connection failing after a collection field change ("cached plan must not change result type"): the query is retried (outside of a transaction).
- Fixed a deadlock when the settings are saved while they are being reloaded (eg. after a change made by another node or by the periodic resync): the save never finished and the settings stayed locked until a restart.
- A node no longer reloads its own settings change a second time on the next cluster resync (the `OnSettingsReload` hooks were called twice).
- Fixed the import of collections (also with `popgres-import`) or any other transaction that changes several collections failing with "The relation collection doesn't exist" if the cluster state was resynced at the same time (eg. by the periodic resync).
- The `@vectorDistance` sort accepts vectors with the size of real embeddings (before, the sort field was limited to 255 characters).
- The restore API (`POST /api/backups/{key}/restore`) returns an error instead of a successful response without restoring anything, and the dashboard shows how to restore the backup with the `popgres restore` command.
- Fixed the S3 connection test of the dashboard, which always failed.
- `popgres-import` fixes:
    - A repeated import (`-force`) no longer deletes the storage files of the replaced collections. **With S3 they were the original PocketBase files**, because the imported settings use the same bucket.
    - A repeated import with `-dir` replaces the already copied files, instead of failing with "file exists" after the database was imported.
    - The SQLite files are opened in read-only mode (before, a leftover WAL file was merged into the source `data.db`), also from a read-only file system.
    - The temp directory is removed also when the command fails or exits with code 3, the report is printed also if the copy of the files fails, and the usage no longer prints the value of `DATABASE_URL`.

## popgres v1.1.0

- The cluster messages (LISTEN/NOTIFY) use a channel derived from a random secret stored in `_params` and they are signed with it, so the other roles of the database (eg. the direct SQL clients) can't read or forge them. **Upgrade note:** stop all the nodes before starting v1.1 (the v1.0 and v1.1 nodes can't exchange messages).
- The nodes compare their cached collections and settings with the database after each LISTEN (re)connection, after a dropped message and every minute, so a lost change message can't leave a node with stale API rules.
- The realtime events are dispatched separately from the collections and settings changes.
- The replication leader lock connection has an `idle_session_timeout`, so the leadership is released about a minute after the leader host dies (instead of the server TCP keepalive timeout).
- The backup restore creates the RLS roles if they are missing (eg. on a new server) and the next app start reinstalls the RLS privileges and policies (the dumps don't include the privileges). The backups don't include the data of the temporary `UNLOGGED` cluster tables.
- The replication leader stores and publishes the events in batches while it decodes a transaction (a large transaction doesn't need to fit in memory) and a single transaction sends at most 10 000 events. The batches are flushed at most 5ms after their first event (instead of after 5ms without new changes, which delayed the events under a steady load).
- The realtime replication slot is created with the `FAILOVER` option (and the existing slot is altered), and a warning is logged if the slot is missing (eg. after a failover to a standby without it). The other instances warn if no instance consumes the slot.
- An instance that falls back to the `hooks` realtime source checks the replication again every minute, and the instances warn if they use different realtime sources.
- **Breaking (direct SQL clients):** `popgres_rls.set_claims` accepts only the new short-lived RLS tokens (`POST /api/rls/token`, 15 minutes by default) instead of the API auth tokens. The RLS tokens are rejected by the API, so a token that leaks from a database session can't be used against the API. The token expiration is checked with the clock time (also inside a long transaction).
- **Breaking (direct SQL clients):** the external roles read only the records allowed by the list rule (before: the list or the view rule). The view rule policy applies only to the strict mode API role, so a `SELECT` can't read all the records of a "view only by id" collection.
- The `hmac` call of `popgres_rls.auth()` and the `popgres_strftime` SQL functions are schema qualified (they don't depend on the search_path of the caller).
- Added the readiness check `GET /api/health?ready` (`503` if the database or the cluster LISTEN connection is not available) and the cluster counters and the database pool stats to the superusers health data.
- The main pool size can be set with `POPGRES_DB_MAX_CONNS` and the connections are closed after 30 minutes (`POPGRES_DB_CONN_MAX_LIFETIME`).
- The collection changes wait at most 5 seconds for the table locks (eg. a table used by a long running direct SQL transaction), instead of blocking all the queries of the table while they wait.
- The realtime slot name of a database whose name has characters other than `[a-z0-9_]` has a hash suffix (eg. the `my-db` and `my_db` databases had the same slot). The existing slots keep their name.
- New [UPSTREAM.md](UPSTREAM.md) guide: the changes of popgres to the PocketBase code and how to merge a new PocketBase version. The changes in the inherited Go files are marked with `// popgres:` comments.
- New [OPERATIONS.md](docs/OPERATIONS.md) guide: health checks, database connections, poolers and multiple databases on one server.
- The release archives have an SPDX SBOM and the checksums file is signed with cosign keyless (see [verifying a release](.github/SECURITY.md#verifying-a-release)). A release is published only for a commit with a successful CI run, and the GitHub Actions are pinned by commit SHA.
- **Docker:** the image runs as the non-root user `popgres` (uid/gid 10001) and its base images are pinned by digest. **Upgrade note:** the data directory or volume used by a previous image (owned by root) must be made writable by it, eg. `docker run --rm -u 0 -v popgres_data:/app/popgres_data --entrypoint chown popgres -R 10001:10001 /app/popgres_data`.
- The dev mode verifies the downloaded embedded Postgres binaries with the SHA-256 checksums built into popgres (Linux and macOS on amd64/arm64, Windows on amd64) and caches them in the user cache directory.
- The development `docker-compose.dev.yml` exposes Postgres only on `127.0.0.1`.
- Fixed the parsing of the embedded Postgres port (dev mode).
- The vector search `filter` accepts the `@collection.*` and `@request.*` fields only from the superusers (the same as the records list).
- The MCP `popgres://schema` resource lists the collections without any allowed operation only for the superusers.
- A realtime request for a client of a node that is not connected to the cluster is not forwarded (the nodes store a heartbeat in the shared key-value store), so it fails right away instead of waiting for the forward timeout.
- The realtime access checks of the guests with the same subscription options are executed once per record event (instead of one query per guest with a non-public rule).
- Fixed the views that use another view collection being dropped when the fields of that view collection change (eg. after a field change of its source collection), and the restore of the views in their dependency order after a single/multiple field change.

## popgres v1.0.0

The first popgres release, a fork of PocketBase v0.40.6 that runs on PostgreSQL 17+. See the [release notes](docs/releases/v1.0.0.md) and [COMPATIBILITY.md](docs/COMPATIBILITY.md).

The entries below are the PocketBase changelog until the fork.

---

## v0.40.6

- Replaced the GitHub update command with update from the new host in relation to [#7841](https://github.com/pocketbase/pocketbase/discussions/7841).
    Note that this will be most likely the last release here on GitHub. The next time when you run update, new releases will be fetched from `https://ganigeorgiev.com` _(there is nothing there yet)_.

- Additional fileblob bucket escape checks for just in case if the filesystem abstraction is used as standalone without the PocketBase validations.

- Added a global restriction for the max `WxH` pixels size when generating a thumb to reduce the risk of excessive memory usage.
    The issue was initially privately reported by [@reload3d](https://github.com/reload3d) but it is treated as regular public issue since it is a [known Go caveat](https://github.com/golang/go/issues/27830).
    The default limit is pretty generous and currently set to max `250<<20 (262144000)` pixels and can be changed with the env `PB_THUMBS_MAX_SOURCE_PIXELS`.
    **The workaround is not bulletproof and thumbs generation remains one of the main culprit for potential OOMs in PocketBase**, so better solutions will have to be investigated in the future, including eventually switching to [libvips](https://github.com/libvips/libvips) or other similar library once there is [better CGO portability](https://github.com/golang/go/issues/81450) _(if you have better suggestions, please open a discussion)_.

- Bumped the min Go GitHub action version to 1.27.3 as it includes a [security fix](https://groups.google.com/g/golang-announce/c/66pojueaQek) related to the recent eMudhra CA compromise.
    _I didn't rush a fix 2 days ago as the impact for most PocketBase servers is not that serious and requires to already have a MiTM, but nonetheless it is recommended to update. Please make sure to also check for OS/Docker image updates to make sure that you have the latest `ca-certificates` bundle._

- Bumped `golang.org/x/` dependencies ([#7865](https://github.com/pocketbase/pocketbase/discussions/7865)).

- Bumped goja and its related dependencies _(string allocations optimization, `Date.getYear/setYear` support and other minor correctness fixes)_.

- Minor UI fixes - superuser IPs description grammar fix, rotating btn loader icon alignment fix, slight dark background correction in attempt to minimize the color profile differences between Chrome and Firefox, etc.


## v0.40.5

- Minor improvements for the JSVM migration error handling:
    - Included the recovered panic stack trace of `routine.SafeWrap` in the returned error (max 2KB).
    - Wrap the individual `up`/`down` JSVM migration arguments in `routine.SafeWrap` so that in case of panic we can still print the failed js migration filename.

- Updated `modernc.org/sqlite` to 1.60.1 _(minor performance improvements for queries with large text fields and/or many params)_.

- Bumped the min Go GitHub action version to 1.27.2 as it includes several [`net/http` security fixes](https://github.com/golang/go/issues?q=milestone%3AGo1.27.2).
    _One of the fixes is for a DoS that could potentially affect PocketBase applications and it is advised to update._

- Other minor fixes _(godoc typos, normalized negative jsvm pool size, extra CORS wildcard subdomain checks to prevent misuse, support `Promise` as autocomplete suggestions return, autoexpand textarea scrollbar-gutter fix, etc.)_.


## v0.40.4

- Fixed migration deadlock if a logs db write happens to run while the migration is still executing ([#7836](https://github.com/pocketbase/pocketbase/issues/7836)).

- `app.ResetBootstrapState()` was soft-deprecated in favour of `app.ClearBootstrap()`.
    _Additionally a new `app.OnBootstrapClear()` hook was added to allow clearing custom allocated `OnBootstrap` resources in case the app uses a non-standard initialization (e.g. doesn't call `Start()` or intentionally skip the `OnTerminate` hook)._

- Bumped `golang.org/x/*` dependencies.


## v0.40.3

- Write the status header for JSON responses only if the fields picker succeed or has acceptable fallback.
    _This is to allow custom response status code for failed json writes._

- Fixed collection index validator to allow expressions with parenthesis in the optional `WHERE` clause.

- Clamped arccosine to [-1,1] in the Harvesine formula for the `geoDistance()` filter function to workaround edge case related to float rounding errors for some coordinates.

- Prevent unnecessary body chunk read if we already known that we are beyond the allowed limit.

- Updated the `json` field validator to check the `encoding/json/v2` semantics and allow duplicated keys on record marshalize for compliance with old jsonv1 data.

- Fixed nested cascade delete of self-referenced relation records.

- Minor UI fixes (updated dark primary btn color contrast, force reload the records list if the deleted record has self-referenced cascade relation field, etc.).

- Changed JSVM `$app` variable definition from TS type to interface ([#7834](https://github.com/pocketbase/pocketbase/issues/7834)).

- Bumped `golang.org/x/*` dependencies to silence security scanners ([#7829](https://github.com/pocketbase/pocketbase/discussions/7829)).


## v0.40.2

- Return an error when filter params fallback fails to json serialize and optimized params replacement to execute in a single pass.

- Fixed collection index parsing error for indexes with missing name.

- Minor UI autocomplete optimizations _(prefix match, autocomplete debounce, etc.)_.

- Fixed linter warnings and comment typos.

- Bumped goja and its related dependencies _(regex unescaped dash error fix and base64 optimizations)_.

- Bumped the min Go GitHub action version to 1.27.1 as it includes some [minor `database/sql` and `enconding/json/v2` bug fixes](https://github.com/golang/go/issues?q=milestone%3AGo1.27.1).


## v0.40.1

- Fixes for some reported regressions related to the `encoding/json/v2` update:
    - allow mangling invalid UTF8 characters when serializing json data ([#7814](https://github.com/pocketbase/pocketbase/issues/7814))
    - fixed OAuth2 providers config merge incorrectly replacing the entire slice ([#7815](https://github.com/pocketbase/pocketbase/issues/7815))


## v0.40.0

- Propagate console command errors and recovered panics to `app.Start()` so that the program can exit with non-zero code while still ensuring that `app.OnTerminate` hook was triggered _(responsible for the app graceful shutdown handling)_.
    _⚠️ Note that this could be a slight breaking change in case you are chaining PocketBase commands and relied on the previous `0` exit status for `Command.RunE` returned errors._
    _Or in other words, if you have `./pocketbase invalid && someothercommand` and previously relied that `someothercommand` will be always executed then this is no longer the case and you'll have to adjust it or replace `&&` with `;`._

- Added quotes around the default `Content-Disposition` serving filename in case custom name with special characters is provided.

- Added `Cross-Origin-Opener-Policy:same-origin` to the default security response headers.
    _This is an extra precaution to prevent tab-nabbing in case custom UI plugins use `target="_blank"` without `rel="noopener"`._

- Added `Record.GetInt64(field)` helper (note that the serializable max safe integer of the `number` field is ~2^53-1).

- Added `Store.Keys()` method that returns a slice with all of the store keys.

- Added new `DELETE /api/logs` endpoint and UI control to delete all logs without changing the `maxDays` retention setting.

- Added new log settings option to limit the max `Log.Data` size that will be saved in the database (default to ~16KB).
    _This is an extra precaution for the cases when logging user supplied data without validating it beforehand._
    _If the resulting `Log.Data` json is above the limit, it is truncated to the last valid decoded character and an extra `"__pb_truncated__":true` log data entry will be added.`_
    _Additionally, for just in case the log message is also truncated at max 8k characters._

- Added new `filesystem` low-level helper methods:
    - `filesystem.NewWriter(key, opts)` to allow direct file create from an `io.Reader` value.
    - `filesystem.OnNewWriter()` hook to allow listening for new/to-be-created files _(it is not exposed in `core.App` instance for now to avoid introducing breaking changes)_.
    - `filesystem.OnDelete()` hook to allow listening for deleted files _(it is not exposed in `core.App` instance for now to avoid introducing breaking changes)_.

- Optimized backups to no longer transaction lock the database during backup generation ([#7799](https://github.com/pocketbase/pocketbase/discussions/7799#discussioncomment-18108244)).

- Updated `modernc.org/sqlite` to 1.57.0 and registered by default the new `_defensive=1` DSN query parameter to enable [SQLite's defensive mode](https://sqlite.org/c3ref/c_dbconfig_defensive.html#sqlitedbconfigdefensive).

- Bumped the min Go version to 1.27.0 and migrated to the new `encoding/json/v2` package.
    _⚠️ Please note that Go 1.27.0 retrofitted `encoding/json` to use the v2 package under the hood but unfortunately is not fully backward compatible._
    _I recommend to not push blindly an update on production and to test your PocketBase application first locally to see if everything works correctly._
