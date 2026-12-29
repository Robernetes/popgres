# records

## Overview
Everything that lists, shows, edits or picks records: the records table, the search bar, the record summary label, the file thumbnail, and the preview, edit, impersonate and picker modals. Values are always rendered by the field type hooks described in [fields](../fields/EGM.md).

## Interface
- `app.components.recordsList(props)`: the paginated table, with sorting, column selection, bulk delete and JSON download. Main props: `collection`, `filter`, `sort`, `reset`, `onchange(filter, sort)`, `onselect(record)`.
- `app.components.recordsSearchbar(props)`: the filter input, with autocomplete for the collection fields.
- `app.components.recordSummary(record, meta)`: a short label with the presentable fields of a record.
- `app.components.recordFileThumb(props)`: the thumbnail button of one record file.
- `app.modals.openRecordUpsert(collection, record, modalSettings)`: the create and edit form. `record` can be null, an id or an object. Hooks: `onsave(record, isNew)`, `ondelete`, `onduplicate`, `ontokensreset`, `onpasswordresetsend`, `onverificationsend`.
- `app.modals.openRecordPreview(record, modalSettings)`: the read only view, used for view collections.
- `app.modals.openRecordsPicker(settings)`: selects and orders up to `maxSelect` records of one collection.
- `app.modals.openRecordFilePicker(settings)`: selects one stored file, and optionally a thumb size.
- `app.modals.openRecordImpersontate(record)`: creates an impersonation token. The name is misspelled in the code and callers must use it as it is.
- `app.consts.COLUMNS_STORAGE_PREFIX`: prefix of the saved column preferences.

## Invariants
- Lists do not request the total count. They load 40 (table), 50 (records picker) or 100 (file picker) records at a time, and offer more only while the last page was full.
- The table accepts one sort field, which must exist and not be hidden. Anything else falls back to `app.utils.defaultRecordsSort`.
- The save payload is the whole record, not a diff. It skips `expand` and the keys that start with `@@`, which are reserved for internal UI state. The `onrecordsave` hooks run last and can change the payload.
- Password, password confirmation and `tokenKey` values are never written to drafts or to the copied JSON.
- Drafts are only offered, never applied automatically. Existing records use one draft each, and all new records of a collection share one.
- Closing the form asks for a confirmation when there are unsaved changes. A forced close, such as browser back, skips the question and keeps the draft.
- When `settings.meta.hideControls` is on, existing records open locked and must be unlocked before saving.
- `record:delete` events must be matched by collection id or name, because the event has the identifier used by the caller.
- The file picker offers only files that are not protected.
- Thumbnail requests are limited by a semaphore shared by the whole page.

## Side Effects
- SDK record calls: `getList`, `getFullList`, `getOne`, `create`, `update`, `delete`, `impersonate`, `requestPasswordReset` and `requestVerification`. The form also reads and deletes `_externalAuths` records.
- Listens to the document events `record:create`, `record:save` and `record:delete` while mounted.
- `localStorage`: `draft_<collectionId>_<recordId>`, `pbColumns_<collectionId>`, `pbRecordsSearchHistory_<collectionId>` and `pbLastRecordFilePickerCollection`.
- Bulk delete sends one request per record, in parallel groups of 100.
- Writes `app.store.errors`, copies to the clipboard and downloads JSON files.

## Verification
- Run: `npm --prefix ui run build`
- This only checks that the dashboard bundles: `ui` has no automated tests. The script runs `dprint fmt` first, which can rewrite source files, and regenerates `ui/dist`.
