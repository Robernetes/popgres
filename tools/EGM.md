# Tools

## Overview
The general purpose packages that the rest of popgres is built on. They do not import `core`, `apis` or other higher level packages, only each other. The PostgreSQL specific parts of the fork are mainly in `dbutils`, `search` and `types`.

## Subdirectories & Boundaries

Data and queries:
- dbutils: [EGM.md](./dbutils/EGM.md) - index definitions, JSON expressions and the `popgres_*` SQL functions.
- search: [EGM.md](./search/EGM.md) - converts filters, sorts and paging to PostgreSQL queries.
- picker: [EGM.md](./picker/EGM.md) - keeps only the requested fields of a response.
- types: [EGM.md](./types/EGM.md) - dates, JSON values, geographic points and vectors for the database.
- tokenizer: [EGM.md](./tokenizer/EGM.md) - splits text and respects quotes and parentheses.

HTTP, realtime and events:
- router: [EGM.md](./router/EGM.md) - HTTP router with middlewares, events and the API error format.
- subscriptions: [EGM.md](./subscriptions/EGM.md) - clients and topics of the realtime API.
- hook: [EGM.md](./hook/EGM.md) - event hooks with a chain of handlers.
- template: [EGM.md](./template/EGM.md) - cached HTML templates.

Authentication and security:
- auth: [EGM.md](./auth/EGM.md) - OAuth2 and OpenID Connect providers.
- security: [EGM.md](./security/EGM.md) - hashes, encryption, JWT and random text.

Files and email:
- filesystem: [EGM.md](./filesystem/EGM.md) - local and S3 file storage, file serving and thumbs.
- archive: [EGM.md](./archive/EGM.md) - creates and extracts zip files.
- mailer: [EGM.md](./mailer/EGM.md) - sends emails with SMTP or `sendmail`.

Runtime and helpers:
- cron: [EGM.md](./cron/EGM.md) - job scheduler, with one run per cluster.
- logger: [EGM.md](./logger/EGM.md) - `slog` handler that writes in batches.
- routine: [EGM.md](./routine/EGM.md) - goroutines and functions with panic recovery.
- store: [EGM.md](./store/EGM.md) - map in memory for concurrent use.
- osutils: [EGM.md](./osutils/EGM.md) - terminal, browser and directory helpers.
- list: [EGM.md](./list/EGM.md) - slice helpers.
- inflector: [EGM.md](./inflector/EGM.md) - text and identifier helpers.
