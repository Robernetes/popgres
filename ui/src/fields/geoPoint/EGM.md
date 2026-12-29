# geoPoint

## Overview
The geographic point field, with longitude and latitude inputs and an optional map. It follows the common [field type contract](../EGM.md).

## Interface
- `app.fieldTypes.geoPoint`: `settings`, `input`, `view`, `identifierExtractor` and `dummyData`.
- `identifierExtractor`: returns `<field>.lon` and `<field>.lat`, the identifiers used in filters.
- `view`: a "longitude, latitude" label.

## Invariants
- The value is an object with `lon` (-180 to 180) and `lat` (-90 to 90). Missing coordinates are shown as 0.
- The map is created only when the user opens it.

## Side Effects
- Opening the map uses `app.components.leaflet`, which contacts the OpenStreetMap services.

## Verification
- Run: `npm --prefix ui run build`
- This only checks that the dashboard bundles: `ui` has no automated tests. The script runs `dprint fmt` first, which can rewrite source files, and regenerates `ui/dist`.
