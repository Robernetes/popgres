# ui

## Overview
The superuser dashboard and the small Go package that embeds it in the popgres binary. The dashboard is a plain JavaScript single page app: DOM building, reactive state and hash routing come from Shablon, a prebuilt library loaded as a global script from `public/libs/shablon`, and Vite bundles the code from `src` into `dist`. There is no Svelte dependency or source file. The Go package exposes `dist` to the server, which serves it under `/_/`.

## Interface
- `DistDirFS` (`embed.go`, build tag `!no_ui`): an `fs.FS` with the content of `dist`, without the `dist` prefix. Consumed by `apis/serve.go`, `apis/extensions.go`, `apis/installer.go` and `apis/record_auth_with_oauth2_redirect.go`.
- `DistDirFS` (`embed_no_ui.go`, build tag `no_ui`): the same variable, left nil so that the dashboard is not bundled.
- `index.html`: the Vite entry point. It loads the Shablon, uPlot and Prism globals from `public/libs` and then the module `/src/main.js`.
- npm scripts in `package.json`: `dev` (Vite dev server) and `build` (`dprint fmt && vite build`).
- `PB_*` variables in `.env` and `.env.development`: exposed to the code as `import.meta.env.PB_*` (`envPrefix` in `vite.config.js`). `PB_BACKEND_URL` is `../` by default and `http://127.0.0.1:8090` in development. The rest are documentation links and the displayed version.
- `@` import alias: resolves to `src` (`vite.config.js`).
- Source contracts: [src](./src/EGM.md)

## Invariants
- `dist` must exist when the Go package is compiled without the `no_ui` tag, because of `//go:embed all:dist`.
- Code that uses `DistDirFS` must handle nil, which is its value in `no_ui` builds.
- Asset URLs are relative (`base: "./"` in `vite.config.js`), because the dashboard is served from a sub path.
- The scripts in `index.html` must stay before `/src/main.js`: the modules use the globals `t`, `store`, `watch`, `router`, `Prism` and `uPlot`.
- `dist` is generated and committed. Change `src` or `public` and rebuild; never edit `dist` by hand.
- `dprint` skips `node_modules`, `public` and `dist` (`dprint.json`).

## Side Effects
- `npm run build` can reformat the source files (`dprint fmt`) and rewrites `dist`.
- Embedding `dist` adds its content to the binary size.
- No runtime side effects in the Go package.

## Verification
- Run: `npm --prefix ui run build` (dashboard) and `go build ./ui/...` (Go package)
- Neither has tests of its own. `apis/extensions_test.go` covers the served dashboard with and without `DistDirFS`.
