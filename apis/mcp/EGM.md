# apis/mcp

## Overview

Builds the popgres MCP (Model Context Protocol) server. The tools are generated from the collections, and every tool call runs the matching REST API request through a caller-supplied `Dispatcher`. This package therefore holds no access logic of its own beyond deciding which tools to show. The HTTP endpoint (`/mcp`), its authentication and the dispatcher live in the parent package, see [apis](../EGM.md) (`mcp_api.go`).

Everything is in `server.go`. The protocol implementation is `github.com/modelcontextprotocol/go-sdk/mcp`.

## Interface

- `NewServer(app core.App, auth *core.Record, version string, dispatch Dispatcher) (*sdk.Server, error)`: creates a server with the tools that `auth` can use. It fails only if the collections cannot be loaded.
- `type Dispatcher func(ctx, method, path string, body any) (int, []byte, error)`: runs an internal REST request with the auth of the MCP request and returns its status and body.
- `const SchemaResourceURI = "popgres://schema"`: JSON resource that lists the collections, their fields and the allowed operations.

Tools per collection (`registerCollectionTools`):

| Tool | Registered when | REST request |
|---|---|---|
| `list_<name>` | list rule allowed | `GET /api/collections/<name>/records` |
| `get_<name>` | view rule allowed | `GET /api/collections/<name>/records/<id>` |
| `create_<name>` | create rule allowed, not a view | `POST /api/collections/<name>/records` |
| `update_<name>` | update rule allowed, not a view | `PATCH /api/collections/<name>/records/<id>` |
| `delete_<name>` | delete rule allowed, not a view | `DELETE /api/collections/<name>/records/<id>` |
| `vector_search_<name>` | the collection has a vector field, list rule allowed, not a view | `POST /api/collections/<name>/vector-search` |

"Allowed" means that the auth record is a superuser or the rule is not nil (`allowed`).

## Invariants

- Showing a tool is not an authorization decision. The rules, hooks and rate limits are enforced by the dispatched REST request, so a tool must never read or write the database directly.
- System collections and collections whose name starts with `_` are never exposed, not even to superusers (`NewServer`).
- In the schema resource, hidden fields are listed only for superusers, and collections without any allowed operation are left out (`schemaInfo`).
- View collections are read only. `registerCollectionTools` returns before the write tools and also before `vector_search_<name>`.
- Tool failures are returned as a tool result with `IsError`, not as a Go error. Any status of 400 or more sets `IsError`, and a 204 becomes `{"status":204}` (`dispatchResult`, `errorResult`).
- File uploads are not supported by the tools (stated in the `data` argument description).

## Side Effects

- Reads the collections through `app.FindAllCollections` each time a server is created.
- Everything else happens inside the injected `Dispatcher`.

## Verification

- This package has no tests of its own. It is covered by `apis/mcp_api_test.go`.
- Build: `go build ./apis/mcp/...`
- Run: `go test ./apis/...` (`POPGRES_TEST_URL` must point to the Postgres test template database, see `CONTRIBUTING.md`).
