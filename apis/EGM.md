# apis

## Overview

The HTTP layer of popgres: the REST API, the realtime (SSE) stream, the dashboard routes, the MCP endpoint, the default middlewares and the server start and shutdown. Handlers parse and check the request, trigger the matching `core` hook and do the work through `core.App`. In cluster mode the package also shares rate limits between the nodes, publishes realtime events and forwards the few requests that only another node can answer.

Main dependencies: [core](../core/EGM.md) for data, hooks, rules and settings, [forms](../forms/EGM.md) for record writes and settings tests, [mails](../mails/EGM.md) for the auth emails, and [tools/router](../tools/router/EGM.md) for routing.

## Interface

### Exported Go API

- Server (`serve.go`): `Serve(app, ServeConfig) error`. `ServeConfig` has `ShowStartBanner`, `HttpAddr`, `HttpsAddr`, `CertificateDomains` and `AllowedOrigins`.
- Router (`base.go`): `NewRouter(app)` returns a router with the default middlewares and all routes except the dashboard, which `Serve` adds together with CORS. Also `WrapStdHandler`, `WrapStdMiddleware`, `Static(fsys, indexFallback)`, `MustSubFS` and `StaticWildcardParam`.
- Auth middlewares (`middlewares.go`): `RequireGuestOnly`, `RequireAuth(optCollectionNames...)`, `RequireSuperuserAuth`, `RequireSuperuserOrOwnerAuth(ownerIdPathParam)`, `RequireSameCollectionContextAuth(collectionPathParam)`.
- Other middlewares: `SkipSuccessActivityLog`, `BodyLimit(limitBytes)`, `CORS(CORSConfig)` with `DefaultCORSConfig`, `Gzip()` and `GzipWithConfig(GzipConfig)`.
- Middleware ids and priorities: the `Default...MiddlewareId` and `Default...MiddlewarePriority` constants, used to unbind or order them. Also `DefaultMaxBodySize` (32 MiB), `ErrRequestEntityTooLarge`, `RequestEventKeyLogMeta` and `DefaultEnableAuthIdActivityLog`.
- Record helpers (`record_helpers.go`): `RecordAuthResponse(e, authRecord, authMethod, meta)`, `EnrichRecord`, `EnrichRecords` and `ErrMFA`.
- Batch (`batch.go`): `ValidBatchActions` (the list of allowed actions, can be extended), `BatchActionHandlerFunc`, `HandleFunc`, `BatchRequestResult` and `BatchResponseError`.
- Errors (`api_error_aliases.go`): `ToApiError`, `NewApiError`, `NewBadRequestError`, `NewUnauthorizedError`, `NewForbiddenError`, `NewNotFoundError`, `NewTooManyRequestsError`, `NewInternalServerError`.
- Realtime client store keys: `RealtimeClientAuthKey`, `RealtimeClientIPKey`.
- Other: `DefaultInstallerFunc` (`installer.go`), `MCPPath` and `MCPVersion` (`mcp_api.go`), `EmailChangeConfirmForm` (`record_auth_email_change_confirm.go`).
- Child package: [mcp](./mcp/EGM.md), the MCP server and its tools.

### HTTP routes

The Auth column shows what the route registration requires:

- Superuser: `RequireSuperuserAuth()`.
- Any auth: `RequireAuth()`, a record of any auth collection.
- Same collection: `RequireSameCollectionContextAuth("")`, a record of the collection in the path.
- None: no auth middleware. If the handler does its own check, the column says so.

Settings, crons, logs, SQL and health:

| Method | Path | Handler | Auth |
|---|---|---|---|
| GET | `/api/settings` | `settingsList` | Superuser |
| PATCH | `/api/settings` | `settingsSet` | Superuser |
| POST | `/api/settings/test/s3` | `settingsTestS3` | Superuser |
| POST | `/api/settings/test/email` | `settingsTestEmail` | Superuser |
| POST | `/api/settings/apple/generate-client-secret` | `settingsGenerateAppleClientSecret` | Superuser |
| GET | `/api/crons` | `cronsList` | Superuser |
| POST | `/api/crons/{id}` | `cronRun` | Superuser |
| GET | `/api/logs` | `logsList` | Superuser |
| DELETE | `/api/logs` | `logsTruncate` | Superuser |
| GET | `/api/logs/stats` | `logsStats` | Superuser |
| GET | `/api/logs/{id}` | `logsView` | Superuser |
| POST | `/api/sql` | `runSQL` | Superuser |
| GET | `/api/health` | `healthCheck` | None. Superusers get extra data |

Collections:

| Method | Path | Handler | Auth |
|---|---|---|---|
| GET | `/api/collections` | `collectionsList` | Superuser |
| POST | `/api/collections` | `collectionCreate` | Superuser |
| GET | `/api/collections/{collection}` | `collectionView` | Superuser |
| PATCH | `/api/collections/{collection}` | `collectionUpdate` | Superuser |
| DELETE | `/api/collections/{collection}` | `collectionDelete` | Superuser |
| DELETE | `/api/collections/{collection}/truncate` | `collectionTruncate` | Superuser |
| GET | `/api/collections/{collection}/rls` | `collectionRLS` | Superuser |
| PUT | `/api/collections/import` | `collectionsImport` | Superuser |
| GET | `/api/collections/meta/scaffolds` | `collectionScaffolds` | Superuser |
| GET | `/api/collections/meta/oauth2-providers` | `collectionListOAuth2Providers` | Superuser |
| POST | `/api/collections/meta/dry-run-view` | `collectionDryRunView` | Superuser |

Records:

| Method | Path | Handler | Auth |
|---|---|---|---|
| GET | `/api/collections/{collection}/records` | `recordsList` | None. List rule |
| GET | `/api/collections/{collection}/records/{id}` | `recordView` | None. View rule |
| POST | `/api/collections/{collection}/records` | `recordCreate(true, nil)` | None. Create rule |
| PATCH | `/api/collections/{collection}/records/{id}` | `recordUpdate(true, nil)` | None. Update rule |
| DELETE | `/api/collections/{collection}/records/{id}` | `recordDelete(true, nil)` | None. Delete rule |
| POST | `/api/collections/{collection}/vector-search` | `recordsVectorSearch` | None. List rule |
| POST | `/api/batch` | `batchTransaction` | None. The rules of each record action |
| POST | `/api/rls/token` | `rlsToken` | Any auth |

Record auth. The paths of this table start with `/api/collections/{collection}`, except the two redirect routes:

| Method | Path | Handler | Auth |
|---|---|---|---|
| GET | `/auth-methods` | `recordAuthMethods` | None |
| POST | `/auth-refresh` | `recordAuthRefresh` | Same collection |
| POST | `/auth-with-password` | `recordAuthWithPassword` | None |
| POST | `/auth-with-oauth2` | `recordAuthWithOAuth2` | None |
| POST | `/request-otp` | `recordRequestOTP` | None |
| POST | `/auth-with-otp` | `recordAuthWithOTP` | None |
| POST | `/request-password-reset` | `recordRequestPasswordReset` | None |
| POST | `/confirm-password-reset` | `recordConfirmPasswordReset` | None. Token in the body |
| POST | `/request-verification` | `recordRequestVerification` | None |
| POST | `/confirm-verification` | `recordConfirmVerification` | None. Token in the body |
| POST | `/request-email-change` | `recordRequestEmailChange` | Same collection |
| POST | `/confirm-email-change` | `recordConfirmEmailChange` | None. Token and password in the body |
| POST | `/impersonate/{id}` | `recordAuthImpersonate` | Superuser |
| GET, POST | `/api/oauth2-redirect` (full path) | `oauth2SubscriptionRedirect` | None. `state` must be a waiting realtime client |

Files, backups and realtime:

| Method | Path | Handler | Auth |
|---|---|---|---|
| POST | `/api/files/token` | `fileApi.fileToken` | Any auth |
| GET | `/api/files/{collection}/{recordId}/{filename}` | `fileApi.download` | None. Protected files need a file token in `?token` and the view rule |
| GET | `/api/backups` | `backupsList` | Superuser |
| POST | `/api/backups` | `backupCreate` | Superuser |
| POST | `/api/backups/upload` | `backupUpload` | Superuser |
| GET | `/api/backups/{key}` | `backupDownload` | None. Needs a superuser file token in `?token` |
| DELETE | `/api/backups/{key}` | `backupDelete` | Superuser |
| POST | `/api/backups/{key}/restore` | `backupRestore` | Superuser |
| GET | `/api/realtime` | `realtimeConnect` | None |
| POST | `/api/realtime` | `realtimeSetSubscriptions` | None. Rules are checked for each event |

Outside `/api`:

| Method | Path | Handler | Auth |
|---|---|---|---|
| POST, GET, DELETE | `/mcp` | closure in `bindMCPApi` | Checked in the handler: 404 if MCP is disabled, 401 without auth |
| GET | `/_/{path...}` | `Static(ui.DistDirFS, false)` | None. Only if the UI is bundled |
| GET | `/_/extensions/<name>/{path...}` | `Static(ext.FS, false)` | None. One per UI extension |
| GET | `/_/extensions.js` | closure in `bindUIExtensions` | None. Only if the UI is bundled |

## Invariants

### Startup and shutdown

- `Serve` order: cluster checks, migrations, router, CORS, dashboard, `OnServe`, then listen. `OnServe` handlers must call `Next()`, or `Serve` returns an error.
- Cluster mode does not allow an HTTPS address and requires S3 file storage (`checkClusterServeConfig`). For the same reason `PATCH /api/settings` rejects disabling S3 in cluster mode.
- On shutdown the base request context is cancelled first, so that long requests such as SSE end. The server then has 1 second to finish.
- The MCP endpoint and the cluster forwarding build their mux on first use, to include the routes added in `OnServe`. MCP must stay stateless, so that any node can answer.

### Middlewares

- Execution order, by priority: www redirect, CORS, activity logger, panic recover, load auth, superuser IP list, security headers, rate limit, body limit. The rate limit and the IP list read the loaded auth, so they must run after it.
- `loadAuthToken` never rejects a request. An invalid token means guest, so a route that needs auth must bind a `Require...` middleware or check it in the handler.
- `collectionPathRateLimit` and `rateLimit` share one id, and so do `dynamicCollectionBodyLimit` and `BodyLimit`. Binding the specific one to a route replaces the default.
- The records and vector search routes unbind the default rate limit, so their handlers must call `checkCollectionRateLimit` themselves.
- Rate limits are skipped for superusers, excluded IPs and forwarded requests, and they allow the request if the counter fails.

### Rules and visibility

- A nil rule means superusers only (403). An empty rule means everyone. Any other rule is a filter. The manage rule is different: both nil and empty deny (`hasAuthManageAccess`).
- A failed view, update or delete rule returns 404, and a failed create rule returns 400.
- Rules may use hidden fields, but client filters may not. The rule expression must be built before `SetAllowHiddenFields` is called for the client filter.
- Only superusers can use `@collection.` and `@request.` in a client filter or sort.
- In RLS strict mode only the main query of the records list and view runs as the RLS role, and only for rules that can be translated (`isRLSStrictRequest`). All other operations, including vector search, still rely on the API rule, so do not remove those checks.
- The create rule is evaluated before the insert, on a temporary record whose `verified` value is forced to false.

### Transactions

- Send success responses through `execAfterSuccessTx`, so that inside a transaction they are written only after the commit.
- A batch runs in one transaction, always has a timeout (3 seconds if not set) and uses the auth of the outer request. Batch actions skip the route middlewares, so a new entry in `ValidBatchActions` must apply its own limits.

### Authentication

- `recordAuthResponse` checks the superuser IP list, then the auth rule, then triggers the hook, then checks MFA. Every login flow must end there. An empty `authMethod` skips MFA and the login alert, and is used only for refresh and impersonate.
- An empty MFA rule means that MFA is required, and an error in the rule fails the login.
- Unknown accounts must not be revealed. Password login runs a dummy password check, and the OTP, password reset and verification requests answer as if the account existed.
- Accounts created in advance by an attacker must not keep working credentials after the real owner verifies them. Keep these password resets to a random value:
  - OAuth2 login on an unverified record that is not the logged in one. It also deletes the old provider links of any unverified record.
  - OTP login that verifies the record, if MFA is disabled for the collection.
  - `confirm-verification`, if password auth is disabled for the collection.
- OAuth2 finds the record in this order: existing provider link, logged in record, matching email, new record. It never creates superusers.
- OTP login allows 5 attempts per 180 seconds for each record and client IP. The handler calls `checkRateLimit` directly, so this limit applies even if the rate limits are disabled in the settings.
- Avatar downloads must use `safeHTTPClient`, which blocks private and local addresses.

### Realtime

- The topic `<collection>/<id>` uses the view rule, `<collection>/*` uses the list rule. Rules are checked again for every event.
- Each `POST /api/realtime` replaces all subscriptions. The client IP must match, and a client with auth cannot change to another auth.
- Limits: 1000 subscriptions of up to 2500 characters. A connection closes after 5 minutes without messages, or after 30 minutes in total. `OnRealtimeConnectRequest` can change both times.
- Delete messages are prepared before the delete, while the rules can still be evaluated, and are sent only after it succeeds.
- Only guest access checks are memoized, once per broadcast (`memoizeRealtimeGuestAccessCheck`).
- In cluster mode client ids start with the node id. All nodes should use the same realtime source, `hooks` or `replication`, because a mix loses events. With `replication`, the local hooks do not broadcast record events.

### Cluster forwarding

- Only realtime subscribe and the OAuth2 redirect are forwarded, and only when the client belongs to another live node. The receiving node runs the whole request again, including auth, but skips the rate limits.
- A forwarded request is taken with `Pop`, so it runs once. The wait limit is 5 seconds, and a timeout does not prove that the request did not run.

### Other limits

- `/api/sql` returns at most 1000 rows and silently drops the rest. It stops after 3 minutes, even if the client is gone. Statements that start with a known write keyword return only the affected rows.
- Thumbnails are created only for `100x100` and the sizes set in the file field.
- A new backup is rejected while another backup is active on any node.

## Side Effects

- Database: records, collections, settings, OTP, MFA, auth origins and external auths, all through `core.App`. `/api/sql` runs any SQL. `DELETE /api/logs` deletes without model hooks.
- `Serve` runs the pending migrations and opens the listeners. If there is no superuser yet, it creates an installer superuser, prints its URL and tries to open the browser.
- HTTPS mode requests certificates with autocert and caches them in the data directory.
- Cluster tables: `_rate_limits` (one write per checked request in cluster mode), `_kv_ttl` (email resend limits, forwarded requests, Apple names) and `_realtime_events` (deleted record snapshots). Nodes are notified with Postgres `NOTIFY`.
- Files: record files, thumbnails and backups, on the local disk or S3.
- Network: OAuth2 providers, avatar downloads and emails. Most emails are sent in background goroutines, but the email change mail is sent during the request, and the login alert blocks the request for up to 15 seconds.
- `POST /api/crons/{id}` answers 204 first and does the work in the background. Later errors are not in the response.
- `POST /api/backups/{key}/restore` always answers 400, because a running app can't be restored. Use `popgres restore`.
- Each request can write a log entry in the background, depending on the log settings.
- Hooks: most handlers trigger an `On...Request` hook of `core`. Exceptions include `/api/sql`, `/api/rls/token`, vector search, collection truncate and `dry-run-view`.

## Verification

- Run: `go test ./apis/...`
- `POPGRES_TEST_URL` must point to the Postgres test template database (see `CONTRIBUTING.md`).
