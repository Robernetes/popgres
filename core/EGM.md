# core

## Overview

The heart of popgres: the `App` interface and its implementation `BaseApp`, the collection and record models, the field types, the API rules and their SQL, settings, migrations, logs, backups, and the PostgreSQL row level security (RLS) policies. The HTTP layer ([apis](../apis/EGM.md)), the plugins and the custom Go apps are built on this package.

It is one flat Go package. The tables below show which file owns each topic. Lines marked with `// popgres:` explain where the code differs from PocketBase because of PostgreSQL or the cluster support.

Data lives in two connection pools. The main one holds collections, records and settings. The auxiliary one ("aux") holds the logs in the `_aux` schema, or in a separate database if one is configured.

Child packages:

- [cluster](./cluster/EGM.md): messages, locks, shared state and logical replication between nodes.
- [validators](./validators/EGM.md): shared validation rules and unique error conversion.

## Interface

### App, lifecycle and hooks

| File | Owns |
|---|---|
| `app.go` | The `App` interface: every method and hook with its documentation. No logic |
| `base.go` | `BaseApp`, `BaseAppConfig`, bootstrap and teardown, pools, logger, mail and file clients |
| `events.go` | The event type of every hook, and `HookTagger` |
| `event_request.go`, `event_request_batch.go` | `RequestEvent`, `RequestInfo`, `BatchRequestEvent`, `InternalRequest` |
| `syscall.go`, `syscall_wasm.go` | `execve`, used by `Restart` |

- `NewBaseApp(BaseAppConfig) *BaseApp` opens no connection. `Bootstrap` does it, and `ClearBootstrap` closes them. Also `IsBootstrapped`, `Restart`, `UnsafeWithoutHooks`.
- State: `Settings`, `Store`, `Cron`, `Cluster`, `SubscriptionsBroker`, `Logger`, `DataDir`, `EncryptionEnv`, `IsDev`, `IsRLSStrict`, `TxInfo`, `IsTransactional`.
- Clients: `NewMailClient`, `NewFilesystem`, `NewBackupsFilesystem`. The caller must close the filesystems.
- Environment variables: `DatabaseURLEnv` (`DATABASE_URL`), `LogsDatabaseURLEnv` (`POPGRES_LOGS_URL`), `ClusterModeEnv` (`POPGRES_CLUSTER`), `DBMaxConnsEnv` (`POPGRES_DB_MAX_CONNS`), `DBConnMaxLifetimeEnv` (`POPGRES_DB_CONN_MAX_LIFETIME`), `RealtimeSourceEnv` (`POPGRES_REALTIME_SOURCE`), `RLSStrictEnv` (`POPGRES_RLS_STRICT`), `PgDumpEnv` (`POPGRES_PG_DUMP`), `PgRestoreEnv` (`POPGRES_PG_RESTORE`).
- Defaults: 20 main and 5 aux connections, 30 minutes of connection lifetime, 30 seconds of query timeout.
- Persistence hooks exist for `Model`, `Record` and `Collection`: `On{X}Validate`, `On{X}{Create,Update,Delete}`, the same with `Execute`, and `On{X}After{Create,Update,Delete}{Success,Error}`. The other families are app, mailer, realtime, settings, file, record auth, record and collection requests, and batch.
- Event types are named after their hook. `BootstrapEvent`, `TerminateEvent`, `BackupEvent`, `ServeEvent` (with `UIExtension`), `SettingsReloadEvent`, `MailerEvent`, `MailerRecordEvent`, `FilesystemNewWriterEvent`, `FilesystemDeleteEvent`, `RecordEnrichEvent` and `RealtimeMessageEvent` are for the app. `ModelEvent`, `RecordEvent` and `CollectionEvent` each have an `ErrorEvent` twin. The API ones end in `RequestEvent`, for example `RecordAuthWithPasswordRequestEvent`.
- `RequestEvent` has `RealIP()`, `HasSuperuserAuth()` and `RequestInfo()`. `RequestInfo` is what the `@request.*` rule fields read. Its `RequestInfoContext*` constants name the origin of the request.

### Database, transactions and models

| File | Owns |
|---|---|
| `db.go` | `Save`, `Delete`, `Validate` and their variants, `ModelQuery`, id defaults |
| `db_model.go` | `Model` and `BaseModel` (new or saved state) |
| `db_tx.go` | `RunInTransaction`, `AuxRunInTransaction`, `TxAppInfo` |
| `db_retry.go` | Retry policy, query timeout, SQLSTATE helpers |
| `db_table.go` | `HasTable`, `TableColumns`, `TableInfo`, `TableIndexes`, `DeleteTable`, `Vacuum` |
| `db_view_deps.go` | Drops and recreates the views that depend on a changed table |
| `db_connect.go`, `db_connect_nodefaultdriver.go`, `db_dsn.go`, `db_builder.go` | pgx driver (or a stub with the `no_default_driver` build tag), DSN parameters, read and write routing |

- Save and delete variants: `WithContext`, `NoValidate`, and an `Aux` twin for the logs database.
- Optional model interfaces: `DBExporter`, `PreValidator`, `PostValidator`, `FilesManager`, `HookTagger`.
- `DefaultDBConnect`, `DBConnectFunc`, `GenerateDefaultRandomId`, `DefaultIdLength`, `DefaultIdAlphabet`, `DefaultIdRegex`, `TableInfoRow`.

### Collections

| File | Owns |
|---|---|
| `collection_model.go` | `Collection`, constructors, default fields and indexes, save and delete flow |
| `collection_model_auth_options.go`, `collection_model_auth_templates.go` | Options of the auth collections, their defaults, email templates and placeholders |
| `collection_model_view_options.go`, `collection_model_base_options.go` | `ViewQuery`; an unused stub |
| `collection_validate.go` | Every validation rule of a collection |
| `collection_query.go` | Lookups, the collections cache, references, `TruncateCollection` |
| `collection_record_table_sync.go` | `SyncRecordTableSchema`: columns and indexes of the record table |
| `collection_ddl.go` | `CollectionDDLLockTimeout` (5 seconds) |
| `collection_import.go` | `ImportCollections`, `ImportCollectionsByMarshaledJSON` |
| `view.go` | `SaveView`, `DeleteView`, `CreateViewFields`, `DryRunView`, `FindRecordByViewFile` |

- Constructors: `NewCollection`, `NewBaseCollection`, `NewAuthCollection`, `NewViewCollection`. Types `CollectionTypeBase`, `CollectionTypeAuth`, `CollectionTypeView`.
- `Collection` methods: `IsBase`, `IsAuth`, `IsView`, `GetIndex`, `AddIndex`, `RemoveIndex`, `IntegrityChecks`.
- Auth option types: `PasswordAuthConfig`, `OAuth2Config`, `OAuth2ProviderConfig`, `OAuth2KnownFields`, `MFAConfig`, `OTPConfig`, `TokenConfig`, `AuthAlertConfig`, `EmailTemplate`. The `EmailPlaceholder*` constants name the template variables.
- `DryRunView` returns a `DryRunViewResult` with the detected fields and a sample.
- Lookups: `FindCollectionByNameOrId` reads the database, `FindCachedCollectionByNameOrId` the cache. The cache key is `StoreKeyCachedCollections`.

### Fields

`field.go` has the `Field` interface, the `Fields` registry and the optional interfaces `SetterFinder`, `GetterFinder`, `DriverValuer`, `MultiValuer`, `RecordInterceptor` and `MaxBodySizeCalculator`, plus the `InterceptorAction*` names. `fields_list.go` has `FieldsList`. The registry maps each type name to a `FieldFactoryFunc`.

Each type has a struct named after it: `TextField`, `EditorField`, `EmailField`, `URLField`, `NumberField`, `BoolField`, `DateField`, `AutodateField`, `SelectField`, `RelationField`, `FileField`, `JSONField`, `GeoPointField`, `PasswordField` (its value is a `PasswordFieldValue`), `VectorField` and `SearchField`.

| File | Type | PostgreSQL column | Notes |
|---|---|---|---|
| `field_text.go` | `text` | `TEXT` | The only type for the primary key. Setter `name:autogenerate` |
| `field_editor.go` | `editor` | `TEXT` | Size limit in bytes, 5 MiB by default |
| `field_email.go`, `field_url.go` | `email`, `url` | `TEXT` | Allowed or excluded domains, not both |
| `field_number.go` | `number` | `DOUBLE PRECISION` | Setters `name+`, `name-` |
| `field_bool.go` | `bool` | `BOOLEAN` | |
| `field_date.go`, `field_autodate.go` | `date`, `autodate` | `TIMESTAMPTZ`, nullable | An empty date is `NULL` |
| `field_select.go`, `field_relation.go` | `select`, `relation` | `TEXT`, or `JSONB` if multiple | Setters `name+`, `+name`, `name-` |
| `field_file.go` | `file` | `TEXT`, or `JSONB` if multiple | Stores only names. Getter `name:unsaved` |
| `field_json.go` | `json` | `JSONB`, nullable | 1 MiB by default |
| `field_geo_point.go` | `geoPoint` | `JSONB` | `{lon, lat}`. 0,0 is the empty value |
| `field_password.go` | `password` | `TEXT` | bcrypt hash. Getters `name` (plain until saved), `name:hash` |
| `field_vector.go` | `vector` | pgvector column | `Dimensions`, `Metric`, optional HNSW index. `VectorExtensionStatus` |
| `field_search.go` | `search` | Generated `tsvector` | Up to 8 source fields, GIN index |

### Records, filters and authentication

| File | Owns |
|---|---|
| `record_model.go` | `Record`: values, modifiers, export, hooks, save, delete and cascade |
| `record_query.go` | `RecordQuery`, `Find*`, `CountRecords`, `FindAuthRecordByToken`, `FindAuthRecordByEmail`, `CanAccessRecord` |
| `record_query_expand.go` | `ExpandRecord`, `ExpandRecords`, `ExpandFetchFunc` |
| `record_field_resolver.go` | `RecordFieldResolver`: allowed fields, joins, hidden fields, `@request.*` values |
| `record_field_resolver_runner.go` | Resolves one path (`a.b`, `x_via_y`, `@request.*`, `@collection.*`) and its modifiers to SQL |
| `record_field_resolver_replace_expr.go` | Expression helper of the `:changed` modifier |
| `record_proxy.go` | `RecordProxy`, `BaseRecordProxy` |
| `record_model_auth.go` | Email, verified, token key and password helpers |
| `record_model_superusers.go` | `CollectionNameSuperusers`, `IsSuperuser`, protection of the last superuser |
| `record_tokens.go` | `New*Token` methods, token types and claims |
| `external_auth_*.go`, `auth_origin_*.go`, `mfa_*.go`, `otp_*.go` | `ExternalAuth`, `AuthOrigin`, `MFA`, `OTP` and their queries |

- `Record` families: `Get*`, `Set`, `SetRaw`, `Load`, `Original`, `Fresh`, `Clone`, `Expand*`, `PublicExport`, `Hide`, `Unhide`, `WithCustomData`, `IgnoreEmailVisibility`, `IgnoreUnchangedFields`, `ReplaceModifiers`.
- Tokens: `NewAuthToken`, `NewStaticAuthToken`, `NewVerificationToken`, `NewPasswordResetToken`, `NewEmailChangeToken`, `NewFileToken`, `NewRLSToken`.
- Filter modifiers: `:each`, `:isset`, `:length`, `:lower`, `:changed`.

### Row level security

| File | Owns |
|---|---|
| `rls.go` | Compiles the five API rules of a collection to policies, functions and grants. It writes nothing |
| `rls_sync.go` | `InstallRLS`, `UninstallRLS`, `SyncRLSPolicies`, `RLSApplyStatus`, repair on startup |
| `rls_strict.go` | `RunAsRLSRole`, `IsRLSStrict` |

- Roles: `popgres_anon` and `popgres_authenticated` for external clients, `popgres_api` for the strict mode.
- SQL objects: schema `popgres_rls`, functions `popgres_rls.auth()` and `popgres_rls.set_claims(token, is_local)`, policies `popgres_{list,view,create,update,delete}`, rule functions `rls_<collectionId>_<rule>`, settings `popgres.token` and `popgres.rule`.
- `CompileRLS`, `RLSRuleTranslatable`, `RLSCollection`, `RLSPolicy`, `ErrRLSRolesPermission`. User documentation: [docs/RLS.md](../docs/RLS.md).

### Settings, migrations, logs, backups and cluster integration

| File | Owns |
|---|---|
| `settings_model.go`, `settings_query.go` | `Settings` and its config types, `Param`, `ReloadSettings`, encryption, `FindRateLimitRule` |
| `migrations_list.go`, `migrations_runner.go` | `Migration`, `MigrationsList`, `MigrationsRunner`, `AppMigrations`, `SystemMigrations` |
| `log_model.go`, `log_query.go`, `log_printer.go` | `Log`, `LogQuery`, `LogsStats`, `DeleteOldLogs`, console output |
| `backup.go`, `backup_create.go` | `IsBackupActive`, `ActiveBackupName`, automatic backups, `CreateBackup` |
| `backup_pg.go`, `backup_restore.go` | `pg_dump` and `pg_restore`, `RestoreBackupArchive`, `ErrPgToolsMissing`, `ErrRestoreNotSupported` |
| `cluster_secret.go`, `cluster_hooks.go` | The secret of the cluster messages, cron claims, cleanup cron |
| `collections_cache.go` | Keeps the background reloads from replacing the cached collections of a transaction in progress |
| `notify_watcher.go` | Keeps the cached settings and collections in sync between nodes |
| `realtime_replication.go` | Selects the realtime source and maintains the publication |
| `system_alert.go` | Alert emails to the superusers |

- Settings types: `SMTPConfig`, `S3Config`, `BatchConfig`, `MCPConfig`, `BackupsConfig`, `MetaConfig`, `LogsConfig`, `TrustedProxyConfig`, `RateLimitsConfig`, `RateLimitRule`.
- `LogsStats` returns a list of `LogsStatsItem` (logs per hour).

## Invariants

### Hooks and lifecycle

- Every hook handler must call `e.Next()`, otherwise the chain stops, including the final database action.
- `OnRecord*` and `OnCollection*` fire only because system handlers on `OnModel*` forward them. `UnsafeWithoutHooks` removes those too, along with validation, file handling and table sync.
- Order of a save: create or update hook, validate hook, execute hook, SQL, after hook. The `NoValidate` variants skip only the validation.
- Bootstrap order matters. The cluster starts listening before the collections and settings are loaded, and the state fingerprints are taken before the load. Otherwise a change from another node can be missed.
- On teardown the replication and the cluster stop before the pools close.
- `BaseApp` is copied by value for transactions and by `UnsafeWithoutHooks`. New mutable state must be behind a pointer. A new hook must also be created in `initHooks`.
- `Settings()` returns the live shared object. Edit a `Clone()` and save it.
- `RequestInfo()` is parsed once per request. Later calls refresh only the auth record and the context.

### Transactions and retries

- Inside a transaction use only the callback's `txApp`. The original app uses another connection.
- A nested `RunInTransaction` joins the outer one without a savepoint, so ignoring its error doesn't undo its writes.
- The main and aux databases have separate transactions.
- The after success hooks wait until the transaction ends. If one fails, `Save` or `RunInTransaction` returns an error although the data is already committed.
- An `OnComplete` callback must not register another one on the same `TxAppInfo`: it deadlocks. Use `event.App`.
- Queries created with `ModelQuery` and `RecordQuery` are retried up to 12 times for the SQLSTATE `40001`, `40P01` and `55P03` and for stale cached plans. A statement can't be retried inside an aborted transaction: the caller must repeat the whole transaction.
- Wrap database errors with `%w`. The retry, unique violation and lock timeout checks look for `*pgconn.PgError`.
- Dropping or altering a table or column used by views must go through `withDependentViews`. A view that can't be recreated is dropped silently.
- `DeleteTable`, `DeleteView`, `SaveView`, `CreateViewFields` and `DryRunView` put their arguments into the SQL. Pass only trusted values.

### Collections

- Cached collections are shared pointers. Load the collection with `FindCollectionByNameOrId` before changing it: the table sync compares it with the cached one.
- Order inside the save transaction: view creation, `_collections` row, table sync, RLS sync. The RLS sync must be last because it compiles again the rules of all collections.
- Fields are identified by id, not by name. The same id with a new name renames the column; a new id drops the column and its data.
- Table sync order: drop indexes, rename table, drop search columns, drop other columns, add and rename, convert single and multiple, add search columns, create indexes. PostgreSQL doesn't alter a column used by a generated one.
- An existing column changes its type only between single and multiple (the search columns are dropped and added again). Any other `ColumnType` change needs a migration. Going from multiple to single keeps the last value.
- Don't wrap the errors of `SyncRecordTableSchema`: the API reads the index errors from them.
- The id, the type and the `System` flag of a collection can't change. System collections can't be renamed or deleted, and their rules can't change.
- `Collection.MarshalJSON` hides the token and OAuth2 secrets. A new secret must be added there. `OAuth2Config.UnmarshalJSON` keeps the omitted secrets of existing providers.
- Changing `AuthRule` creates a new auth token secret, which invalidates the issued tokens.
- A nil rule means superusers only, and an empty rule means everyone.
- The import validates after saving and depends on the rollback of its transaction. With `deleteMissing` it deletes collections and fields with their data.
- A view query needs an `id` column, a single statement and no `*` columns.

### Fields

- `ColumnType` must start with the SQL type, because `ColumnBaseType` extracts it for casts and filters.
- `PrepareValue` receives user input and database values, and must return the exact Go type that `ValidateValue` expects.
- An interceptor must call `actionFunc()` for every action that it doesn't handle.
- A new field type also needs changes outside of its file: `fieldValueType` in `record_field_resolver_runner.go`, the importer, the JavaScript bindings and the dashboard.
- Files are uploaded before the database write and the old ones are deleted only after the commit. Changing this order loses files on a rollback.
- A file name sent as text is accepted only if the record already has it.
- The plain password must stay in the record until the save succeeds, because the token key change depends on it.
- A record id is also a directory name. The exact default pattern `^[a-z0-9]+$` skips the check of forbidden characters and of ids that differ only in case, so don't loosen that constant.
- The search field has no record value and can't be written. It rejects the `email` of auth collections, and a hidden source needs a hidden search field.
- `Dimensions` of a vector field can't change. The limit is 16000, or 2000 with an index.

### Records, filters and tokens

- Read values with `Get` or `GetRaw`. Saving doesn't refresh `Original()`: load the record again if you need it.
- `PublicExport` never includes `password` or `tokenKey`, and includes `email` only if it is visible. Internal values use the `@pbInternal` prefix so that they are not exported.
- Changing the password or the email creates a new `tokenKey`, which invalidates all tokens of the record.
- A delete removes the record first and then its references, all in one transaction. A required relation that would become empty without `CascadeDelete` cancels everything.
- `RecordFieldResolver` with `allowHiddenFields` set to true is the privileged mode. Client filters need false, which also applies the list rule of every joined collection. `FindRecordsByFilter` is always privileged: never pass it a filter from a client, and bind values with params.
- Every join must go through `registerJoin`, otherwise the list rule of that collection isn't applied. `UpdateQuery` must run once, after building all the expressions.
- With multiple relations all the related rows must match, unless a `?` operator is used.
- `ExpandRecords` with a nil fetch function checks no rules. The nesting limit is 6 levels.
- `FindAuthRecordByToken` accepts an RLS token only if `TokenTypeRLS` is requested. RLS tokens share the auth secret, so without this check they would work as API tokens.
- The SQL function `popgres_rls.auth()` repeats the token verification of Go. A change in the claims or in the signing key must be made in both.
- Verifying an unverified record deletes its external auths and changes its token key before the update, to prevent account pre-hijacking.
- Every auth collection must keep unique indexes on `tokenKey` and `email`.

### Row level security

- `popgres.token` can be set by any role, so `auth()` verifies the token on every call. An invalid token means guest, not an error.
- The tables use `ENABLE`, never `FORCE`: the app role owns them and bypasses the policies.
- It fails closed. A nil rule has no policy, and a rule that can't be translated has the policy `FALSE`. If the SQL of a collection can't be applied, its external privileges are revoked, the error is logged and the save continues.
- Any `@request.*` other than `@request.auth.*`, and the `:isset` and `:changed` modifiers, can't be translated.
- The time macros (`@now`, `@todayStart` and similar) are compiled to SQL expressions of `statement_timestamp()` (`search.MacroSQL`), so they are evaluated on each query. Build the policy filters only with `RecordFieldResolver.searchResolver()`: with the plain resolver the current time would be stored as a fixed value.
- `popgres_view` is only for `popgres_api`. With it an external role could list every record that the view rule allows.
- The compiled SQL must be deterministic: its hash decides whether it is applied again.
- Startup doesn't compile the policies again. A change in the SQL of `InstallRLS` reaches the existing databases only with a new system migration that calls it.
- In strict mode the API removes the translated rule from the main query, so the policy is its only enforcement.

### Settings, migrations, logs and backups

- The settings are one row of `_params` with the id `settings`. The table also has rows of the cluster, the replication and RLS: never clear it.
- `_params.value` is text because it can hold encrypted data. The encryption key has 32 characters and comes from the environment variable named by `EncryptionEnv()`.
- `Settings.MarshalJSON` hides the secrets and `DBExport` keeps them. Add every new secret to the hidden list.
- The `Settings` methods must not acquire the read lock twice, for example with `IsNew()` inside `DBExport`. A concurrent reload that waits for the write lock deadlocks both.
- A migration is identified by its file name. Renaming an applied one runs it again.
- The migration locks have different names for main and aux. With the same name, a node sharing one database would wait for itself.
- The logs are written in the background. A blocking write could deadlock inside an aux transaction.
- The expression in `LogsStats` must match the index `idx_logs_created_hour`.
- `RestoreBackup` always returns `ErrRestoreNotSupported`. Restoring is offline, with `RestoreBackupArchive` and the app stopped, and it takes no lock.
- The backup lock is the source of truth. The stored name is only informative.
- Files in S3 are not part of the backups.
- `pgToolConnection` moves the password of `user:password@host` (or of a `password=` keyword) to the environment, so that `pg_dump` and `pg_restore` don't get it as an argument. It doesn't handle a URL with `?password=`: that one stays in the arguments. Use it for any new call to these tools.

### Cluster and realtime

- The cached collections contain the uncommitted changes of a transaction until it ends. A background reload must use `reloadCommittedCollections`, not `ReloadCachedCollections`.
- Messages between nodes can be lost. Any new synchronized state needs a topic, a fingerprint and a resync handler in `notify_watcher.go`.
- A fingerprint is stored before its state is loaded and confirmed after the load. If another load changed it in the meantime, the state is loaded again, so the cache is never left older than its fingerprint.
- The messages are published in the after success hooks, once the change is committed.
- Every cron run is claimed in the database, also without cluster mode. If the claim fails, the job skips that run.
- Published tables need `REPLICA IDENTITY FULL` before they join the publication.

## Side Effects

- Database: rows of `_collections`, `_params`, `_migrations`, `_logs`, `_externalAuths`, `_authOrigins`, `_mfas`, `_otps`, `_superusers` and of every record table. DDL for the record tables, views and indexes.
- Server objects: the extensions `vector` (first vector field) and `pgcrypto` (required by RLS), three server-wide roles, the schema `popgres_rls`, policies and grants, the publication `popgres_rt_pub`.
- Advisory locks for migrations, RLS sync and repair, and backups. `NOTIFY` with the topics `settings` and `collections`.
- `RunAsRLSRole` changes the role of the transaction. If the app is already in one, the change lasts until it ends.
- Files: creates the data directory and clears `.pb_temp_to_delete` on every bootstrap. Uploads and deletes record files in local storage or S3. Deleting a record or collection removes its files in the background, and a failure there is only logged.
- Processes: `pg_dump` and `pg_restore`. `Restart` replaces the current process and isn't supported on Windows.
- System crons: `__pbLogsCleanup__` (every 6 hours), `__pbMFACleanup__` and `__pbOTPCleanup__` (every hour), `__popgresClusterCleanup__` (every 5 minutes) and `__pbAutoBackup__` (from the settings).
- Emails to the superusers when an automatic backup fails.
- Global state: the `Fields` registry, `AppMigrations`, `SystemMigrations` and an RLS translation cache that is never cleared.

## Verification

- Run: `go test ./core/...`
- The tests need `POPGRES_TEST_URL` pointing to the Postgres test template database (see [CONTRIBUTING.md](../CONTRIBUTING.md)).
- RLS, cluster and replication also have end to end tests: `go test -count=1 ./tests/e2e/...`.
