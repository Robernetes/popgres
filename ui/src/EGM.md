# src

## Overview
The dashboard application. `main.js` is the entry point: it imports every module for its side effects, renders the root element, loads the server side extensions and then starts the router. Most modules do not export anything. They attach their API to the global `window.app`, which is also what UI extensions use. The files in this directory hold the shared core: API client, global store, routes and helpers.

## Interface
- `window.app` namespaces: `app.store`, `app.pb`, `app.utils`, `app.routes`, `app.components`, `app.modals`, `app.toasts`, `app.attrs`, `app.fieldTypes`, `app.collectionTypes`, `app.oauth2`, `app.consts`.
- `t` proxy (`main.js`): an element created with a `pbEvent` option dispatches the document events `mount:<pbEvent>` and `unmount:<pbEvent>`, with the element as `detail`, and gets a `data-pb` attribute.
- `app.pb` (`pb.js`): the PocketBase SDK client for `PB_BACKEND_URL`. `app.getFileToken(collectionIdOrName)` returns a cached superuser file token. `app.checkApiError(err, showToast = true)` is the common API error handler.
- Record events (`pb.js`): `create`, `update` and `delete` calls made with `app.pb.collection(...)` dispatch the document events `record:create`, `record:update`, `record:delete` and `record:save` (create or update).
- `app.store` (`store.js`): reactive global state. It holds the session (`superuser`, `errors`, `title`, `page`), the branding and navigation (`headerLinks`, `settingsNavGroups`, `creditLinks`, `predefinedAccentColors`), the color scheme, and the server data (`settings`, `collections`, `activeCollection`, `collectionScaffolds`, `oauth2Providers`).
- `app.store` methods: `loadSettings()`, `loadCollections(activeIdOrName)`, `silentlyReloadCollections()`, `addOrUpdateCollection(collection)`, `loadOAuth2Providers()`.
- `app.routes` (`router.js`): `guestOnly(path, handler)`, `superuserOnly(path, handler)`, `blank(path, handler)` and `fallbackPath`. `initRouter()` is the only ES export used at startup.
- `app.utils` value and path helpers (`utils.js`): `isObject`, `isEmpty`, `toArray`, `pushUnique`, `getByPath`, `setByPath`, `deleteByPath`, `emptyClone`, `filterRedactedProps`, and similar.
- `app.utils` text, date and file helpers: `slugify`, `sentenize`, `truncate`, `displayValue`, `randomString`, `randomSecret`, `toRFC3339Datetime`, `toLocalDatetime`, `toDatetimeLocalInputValue`, `copyToClipboard`, `download`, `downloadJSON`, `downloadCSV`, `generateThumb`, `getFileType` and the `has*Extension` checks.
- `app.utils` URL and storage helpers: `isActivePath`, `getHashQueryParams`, `replaceHashQueryParams`, `getApiExampleURL`, `getLocalHistory`, `saveLocalHistory`.
- `app.utils` component helpers: `extendStore(store, attrs, ...exclude)` merges component props into a store and returns the watchers to stop; `bulkSelectRange` handles shift click selection.
- `app.utils` collection helpers: `normalizeSearchFilter`, `defaultRecordsSort`, `sortedCollections`, `sortedCollectionsByType`, `hasCollectionChanges`, `extractColumnsFromQuery`, `getAllCollectionIdentifiers`, `getDummyFieldsData`, `parseIndex`, `buildIndex`, `replaceIndexFields`, `replaceIndexColumn`.
- `app.utils.mimeTypes` (`mimeTypes.js`): list of `{ext, mimeType}` for the file field options.
- Shared components: [base](./base/EGM.md). Field types: [fields](./fields/EGM.md). Collections: [collections](./collections/EGM.md). Records: [records](./records/EGM.md). API docs modal: [apiPreview](./apiPreview/EGM.md). Login and confirmation pages: [auth](./auth/EGM.md). Logs: [logs](./logs/EGM.md). Settings pages: [settings](./settings/EGM.md).

## Invariants
- The import order in `main.js` matters: `utils`, `mimeTypes`, `store` and `pb` come first, because the other modules use them while loading.
- Routes must be registered before `app.store._ready` is true. After that, the `app.routes` functions throw. UI extensions therefore register their routes while `/_/extensions.js` is loading.
- The router starts only after `/_/extensions.js` has loaded or failed. A failed extension script is only logged and does not block the dashboard.
- `guestOnly` redirects signed in superusers to `#/`, `superuserOnly` redirects guests to `#/login`, and `blank` does no access check.
- popgres has no `@rowid`: `defaultRecordsSort` returns `-created,-id` when the collection has a `created` field, `-id` otherwise, and an empty string for view collections.
- `normalizeSearchFilter` sends the text as a raw filter when it contains `=`, `~`, `>` or `<`. Any other text becomes `field?~value` for every fallback field, joined with `||`.
- `parseIndex` and `buildIndex` use the PocketBase index format with backtick quoted names. `USING <method>` and `CONCURRENTLY` are not parsed and give an empty result, so rebuilding such an index loses its definition.
- `extendStore` treats a function prop as a reactive getter, unless its name starts with `on`, it is excluded, or the store default is itself a function. The caller must stop the returned watchers on unmount.
- `filterRedactedProps` must run before saving settings, so that the `******` placeholders do not overwrite stored secrets.
- `checkApiError` ignores aborted requests. A 401 outside the login page clears the session.
- Form errors are matched by path: an input shows the error found in `app.store.errors` at the path given by its `name` attribute.
- `getFileToken` returns nothing for a loaded collection without protected files. Concurrent calls share one token request.
- The startup token refresh clears the session only on a 401 or 403 response.

## Side Effects
- Every SDK request carries the `x-request-source: pbui` header.
- Loads the collections, settings and OAuth2 providers whenever the auth store changes to a valid superuser.
- `localStorage`: the session (`__pb_superusers__<path>`), `pbLastFileToken`, `pbSettings` and `pbColorScheme`.
- The `tabsSync` BroadcastChannel copies collections, settings and the color scheme between open tabs.
- Updates `document.title`, the favicon, the theme color meta tag, the `--accentColor` CSS property and the `data-color-scheme` attribute.
- Each `hashchange` resets `app.store.title` and `app.store.errors`.

## Verification
- Run: `npm --prefix ui run build`
- This only checks that the dashboard bundles: `ui` has no automated tests. The script runs `dprint fmt` first, which can rewrite source files, and regenerates `ui/dist`.
