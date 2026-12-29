# fields

## Overview
One directory per collection field type. Each `init.js` registers a definition in the global `app.fieldTypes` registry, and the rest of the dashboard uses the registry instead of checking field types by name. This contract describes the shape that all of them share. Each child contract lists only what is specific to that type.

## Field Type Contract
Registration: `app.fieldTypes[type] = { ... }`, where the key is the backend field type. All members are optional in the consumers that check them, but every built-in type has `icon`, `label` and `settings`.

| Member | Called with | Purpose |
| --- | --- | --- |
| `icon`, `label` | | Remixicon class and name in the "New field" menu |
| `settings(props)` | `field`, `fieldIndex`, `originalField`, `collection`, `originalCollection` | Options panel in the collection editor, built with `app.components.fieldSettings` |
| `input(props)` | `field`, `record`, `originalRecord`, `collection` | Form control in the record form |
| `view(props)` | `field`, `record`, `short`, and `meta` in summaries | Read only value: table cell, summary (`short: true`) or full preview (`short: false`) |
| `onrecordsave(props)` | the `input` props plus `payload` | Changes the payload before the request. Throwing stops the save |
| `onrecordduplicate(props)` | `field`, `collection`, `originalRecord`, `clone` | Changes the copy of a duplicated record |
| `dummyData(field, forSubmit)` | | Example value for the API preview. `undefined` hides the field |
| `filterModifiers(field)` | | Modifiers for the filter autocomplete, such as `lower`, `each` or `length` |
| `identifierExtractor(field, prefix)` | | Filter identifiers, when they are not just the field name |
| `summaryPriority` | | Order in record summaries, ascending, default 0 |

## Shared Invariants
- A new type needs its `init.js` imported in `../main.js`, after `../base/fieldSettings`.
- `input` and `settings` write directly to the reactive `props.record[field.name]` and `props.field`. The hooks `onrecordsave` and `onrecordduplicate` must change `payload` or `clone`, because their return value is ignored.
- Props are getters. Read them inside functions, so that the element stays reactive.
- Input names follow the server error paths: `field.name` in `input`, and `fields.<fieldIndex>.<option>` in `settings`.
- Composite inputs (file and relation) dispatch a bubbling `change` event, which clears the field error.
- Types without `settings` are not listed in the fields tab, types without `input` are skipped in the record form, and types without `view` get no table column.
- The options panel offers `help` for every type except `autodate`, and `required` for every type except `autodate` and `search`.

## Subdirectories & Boundaries
- autodate: [contract](./autodate/EGM.md) - dates set by the server on create or update.
- bool: [contract](./bool/EGM.md) - on and off switch.
- date: [contract](./date/EGM.md) - date and time, edited in local time and stored in UTC.
- editor: [contract](./editor/EGM.md) - rich text with TinyMCE.
- email: [contract](./email/EGM.md) - email address with domain limits.
- file: [contract](./file/EGM.md) - file uploads, with deferred deletion.
- geoPoint: [contract](./geoPoint/EGM.md) - longitude and latitude, with a map.
- json: [contract](./json/EGM.md) - free JSON value.
- number: [contract](./number/EGM.md) - number with limits.
- password: [contract](./password/EGM.md) - options only, no input or view.
- relation: [contract](./relation/EGM.md) - references to records of another collection.
- search: [contract](./search/EGM.md) - popgres only, Postgres full text search column.
- select: [contract](./select/EGM.md) - one or more values of a fixed list.
- text: [contract](./text/EGM.md) - plain text, also used for record ids.
- url: [contract](./url/EGM.md) - link with domain limits.
- vector: [contract](./vector/EGM.md) - popgres only, pgvector embeddings.

## Verification
- Run: `npm --prefix ui run build`
- This only checks that the dashboard bundles: `ui` has no automated tests. The script runs `dprint fmt` first, which can rewrite source files, and regenerates `ui/dist`.
