# apiPreview

## Overview
The "API preview" modal of a collection. It shows generated documentation for each API action, with JavaScript SDK, Dart SDK and curl examples filled with the name, fields and options of the collection. Each action is a separate module that is loaded only when its tab is opened.

## Interface
- `app.modals.openApiPreview(collection, settings)`: builds and opens the modal. `settings` accepts the `onbeforeopen`, `onafteropen`, `onbeforeclose` and `onafterclose` hooks.
- `docsX(collection)` modules: each exports one function that returns the tab element.
  - Records: `docsList`, `docsView`, `docsCreate`, `docsUpdate`, `docsDelete`, `docsRealtime`, `docsBatch`.
  - Auth: `docsListAuthMethods`, `docsAuthWithPassword`, `docsAuthWithOAuth2`, `docsAuthWithOTP`, `docsAuthRefresh`, `docsVerification`, `docsPasswordReset`, `docsEmailChange`.
- Example payload helpers in `docsCreate.js`, also used by `docsUpdate.js`: `fullDummyPayload`, `primitivesDummyPayload`, `replaceDummyPayloadPlaceholder`.
- Shared text blocks: `expandInfo()`, `fieldsInfo()` and `filterSyntax()`, the reference of filter operators.

## Invariants
- The tabs depend on the collection type. All types get List and View. Base and auth collections add Create, Update, Delete, Realtime and Batch. Auth collections add the auth tabs.
- Password, OAuth2 and OTP tabs are shown disabled when that method is off. The OAuth2 and Verification tabs are hidden for `_superusers`.
- API rules do not hide tabs. A `null` rule only adds the "superusers only" note and the 403 example.
- The tabs are computed once, when the modal is created.
- Fields of type `search` are left out of the create and update examples, because they are generated Postgres columns without a record value.
- All SDK examples use the `pbLastSDK` history key, which stores the tab index. Every module must keep the same order: JavaScript, Dart, curl.
- Example records come from `app.utils.getDummyFieldsData`, so a field type controls its example with its `dummyData` hook.

## Side Effects
- Opening the auth methods tab calls `app.pb.collection(name).listAuthMethods()` to show the real response. The other tabs make no requests.
- Reads and writes `pbLastSDK` in `localStorage`, through `app.components.codeBlockTabs`.
- Appends the modal to `document.body` and removes it after closing.

## Verification
- Run: `npm --prefix ui run build`
- This only checks that the dashboard bundles: `ui` has no automated tests. The script runs `dprint fmt` first, which can rewrite source files, and regenerates `ui/dist`.
