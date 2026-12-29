# application

## Overview
The Application settings page. It edits the app name, URL and accent color, and one accordion per server feature. popgres adds the MCP server switch and a read only panel about the realtime source.

## Interface
- `pageApplicationSettings()`: the page of the `#/settings` route.
- Sections that edit `pageData.formSettings`: `batchAccordion`, `trustedProxyAccordion`, `rateLimitAccordion`, `superuserAccordion` and `mcpAccordion`, all called with `pageData`.
- `mcpAccordion(pageData)`: popgres only. Turns on the MCP server at `/mcp` and explains how clients authenticate.
- `realtimeAccordion()`: popgres only. Shows the source of the realtime events and the state of the Postgres replication slot: name, activity, lag and retained WAL.
- `sortRules(rules)`: sorts the rate limit rules by precedence, in place.
- `openRateLimitInfoModal()` and `basePredefinedTags`: help and suggestions for the rate limit labels.

## Invariants
- Only `meta`, `batch`, `mcp`, `trustedProxy`, `rateLimits` and `superuserIPs` are loaded in the form and saved.
- All sections are saved together with the page button. No section saves on its own.
- The realtime source cannot be changed here. It is set with the `POPGRES_REALTIME_SOURCE` environment variable.
- Changing the superuser IPs to a new non-empty list asks for a confirmation, because it can lock out the user. After the save, the session is refreshed, and cleared if that fails.
- Rate limit rules are sorted before saving, with the more specific labels first. Adding the first rule turns the limiter on and removing the last one turns it off.
- Accent colors that are too light for white text are not applied.

## Side Effects
- `app.pb.settings.getAll` and `app.pb.settings.update`, and an update of `app.store.settings`.
- `app.pb.health.check` to read the realtime state, the client IP and the proxy headers.
- `app.pb.collections.getFullList` for the rate limit suggestions.
- `app.pb.collection("_superusers").authRefresh` after changing the superuser IPs.
- Changes the `--accentColor` CSS property while the color is being edited.

## Verification
- Run: `npm --prefix ui run build`
- This only checks that the dashboard bundles: `ui` has no automated tests. The script runs `dprint fmt` first, which can rewrite source files, and regenerates `ui/dist`.
