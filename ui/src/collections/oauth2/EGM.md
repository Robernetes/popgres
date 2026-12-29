# oauth2

## Overview
The extra settings of the OAuth2 providers that need more than a client id and secret. Each file registers its components in the global `app.oauth2` registry when `../../main.js` imports it. The provider settings modal looks up the component by provider name.

## Interface
- Component signature: `app.oauth2[providerName](providerInfo, namePrefix, data)` returns an element and edits `data.config` directly.
- `app.oauth2.apple`: a button that generates the client secret, with `app.modals.openAppleSecretGenerator(settings)`.
- `app.oauth2.lark`: selects the Feishu or Lark site.
- `app.oauth2.microsoft`: tenant endpoints and the id token email claim.
- `app.oauth2.oidc`, `app.oauth2.oidc2` and `app.oauth2.oidc3`: display name, endpoints, user info source and PKCE.
- `app.oauth2.gitlab`, `app.oauth2.gitea` and `app.oauth2.mailcow`: endpoints of self hosted servers.
- `app.components.oauth2EndpointFields(providerInfo, namePrefix, data, settings)`: reusable fields for the auth, token and user info URLs.

## Invariants
- The registry key must be the exact provider name of the backend. A provider without a key gets no extra fields.
- A new file must also be imported in `../../main.js`.
- Input names must start with `namePrefix`, so that server errors are shown next to the right input.
- Lark always overwrites the three endpoint URLs from the selected site, also when the modal opens.
- OIDC uses either the user info URL or the id token options. Selecting the URL sets `extra` to null, not to an empty object, because the server merges objects.
- The endpoints are required for mailcow and optional for GitLab and Gitea.
- The Apple secret lasts at most 15777000 seconds, about 6 months.

## Side Effects
- `app.pb.settings.generateAppleClientSecret(...)` when the Apple secret is generated.
- Changes `data.config` of the settings modal. Lark and OIDC can also change it on mount, without user input.

## Verification
- Run: `npm --prefix ui run build`
- This only checks that the dashboard bundles: `ui` has no automated tests. The script runs `dprint fmt` first, which can rewrite source files, and regenerates `ui/dist`.
