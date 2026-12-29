# base

## Overview
The shared UI building blocks of the dashboard: header, modals, toasts, tooltips, form controls, code and rich text editors, diagrams and small helpers. Except for `appHeader`, every module registers itself on `window.app` when it is imported by `../main.js`.

## Interface
- Modals (`app.modals`):
  - `open(el)`, `close(el, forceClose)` and `getTop()`. The element can define the hooks `onbeforeopen`, `onafteropen`, `onbeforeclose(el, forced)` and `onafterclose(el, forced)`.
  - `confirm(textOrElem, yesCallback, noCallback, settings)` and `openFilePreview(urlOrFactory)`.
- Messages: `app.toasts.info`, `success`, `error`, `remove` and `removeAll`; `app.attrs.tooltip(textOrFunc, position, styleClass)`.
- Form controls (`app.components`): `select`, `codeEditor`, `tinymce`, `ruleField`, `colorPicker`, `searchbar`, `searchHistoryButton`, `s3ConfigFields`, `s3Test`, `leaflet` (map picker for geo points).
- `app.components.fieldSettings(data, settings)` and the `toDeleteProp` constant (`"@toDelete"`): the common panel of a collection field. Options: `header`, `content`, `footer`, `showHidden`, `showPresentable`, `showDuplicate`, `showRemove`.
- Display (`app.components`): `codeBlock`, `codeBlockTabs`, `formattedDate`, `uploadedFileThumb`, `erd` (collections diagram), `credits`.
- Layout and interaction (`app.components`): `pageSidebar`, `slide`, `sortable`, `dragline`, `copyButton`, `refreshButton`.
- `appHeader()`: ES export with the top navigation, used only by `../main.js`.
- `autoAccordionOpenOnError.js` and `dropdownKeyboardNav.js`: no API. Importing them installs global listeners that open the accordions with invalid inputs and add keyboard navigation to the `.dropdown` popovers.

## Invariants
- `modals.open` needs an element that is already in the DOM, and `modals.close` does not remove it. Callers usually append it to `document.body` and remove it in `onafterclose`.
- Returning `false` from `onbeforeopen` or `onbeforeclose` stops the action. A forced close ignores the result, and going back in the browser history always forces it.
- `close()` without an element closes the top modal, which is the one with the largest inline `z-index`.
- The `manual` class disables closing with Escape or an outside click.
- `confirm` uses a single shared modal, so a second call replaces the first. A callback that returns `false` keeps it open.
- Props follow the rules of `app.utils.extendStore`: functions are reactive getters, except the `on*` callbacks. Components stop their watchers on unmount.
- `select` compares values with strict equality and always passes an array to `onchange`, also in single mode.
- `sortable` never changes its data. The caller must save the reordered copy it receives in `onchange`.
- In `ruleField`, `null` means locked (superusers only) and an empty string is an unlocked empty rule.
- In `s3ConfigFields`, an undefined secret means that one is stored but not shown, and leaving it untouched keeps it. The connection test is shown only without unsaved changes, because it tests the saved settings.
- In `fieldSettings`, renaming a field also renames it in the collection indexes and in the password identity fields. Fields that already have an id are only marked with `toDeleteProp`; new ones are removed at once. A hidden field cannot be presentable.
- `s3Test.js` is a production component, not a test file.

## Side Effects
- `localStorage`: `pbPageSidebarWidth`, `pbTinymceLastDirection`, and the history keys passed to `codeBlockTabs` and `searchHistoryButton`.
- `leaflet` sends the search text to `nominatim.openstreetmap.org` and loads map tiles from `tile.openstreetmap.org`.
- `tinymce` loads its script on first use, or in the background once the active collection has an `editor` field.
- `appHeader` clears the session on logout and writes `app.store.userColorScheme`.
- Appends the shared tooltip, toasts container, confirmation modal and autocomplete dropdown to `document.body`.
- Installs permanent document listeners for the `invalid` and `toggle` events.
- `s3Test` calls `app.pb.props.testS3`. Nothing in `ui/src` defines `app.pb.props`, so do not rely on its result until this is fixed.

## Verification
- Run: `npm --prefix ui run build`
- This only checks that the dashboard bundles: `ui` has no automated tests. The script runs `dprint fmt` first, which can rewrite source files, and regenerates `ui/dist`.
