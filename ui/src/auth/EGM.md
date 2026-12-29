# auth

## Overview
The pages that work without a superuser session: login, password reset request, first superuser setup, email link confirmations and the OAuth2 result pages. Each file exports one page function that receives the route and returns an element. The routes are registered in `../router.js`.

## Interface
- `pageSuperuserLogin(route)` at `#/login`: password, OTP, or both when MFA is enabled. The optional `demoEmail` and `demoPassword` query params prefill the form.
- `pageRequestSuperuserPasswordReset(route)` at `#/request-password-reset`.
- `pageInstaller(route)` at `#/pbinstall/{token}`: creates the first superuser, or uploads a backup to initialize the app.
- `pageConfirmPasswordReset(route)`, `pageConfirmVerification(route)` and `pageConfirmEmailChange(route)` at `#/auth/confirm-password-reset/{token}`, `#/auth/confirm-verification/{token}` and `#/auth/confirm-email-change/{token}`.
- `pageOAuth2RedirectSuccess(route)` and `pageOAuth2RedirectFailure(route)` at `#/auth/oauth2-redirect-success` and `#/auth/oauth2-redirect-failure`.

## Invariants
- Login, password reset request and installer are guest only routes. The confirmation and OAuth2 pages have no access check.
- The installer and confirmation pages decode the token before rendering. If a required claim is missing, they show an error, go to `#/` and render nothing. Only the installer also checks the expiration; the others leave it to the server.
- Confirmation pages work for any auth collection. They use the `collectionId` claim of the token and a separate SDK client, so the superuser session is not touched.
- The installer token is sent only as a header of the installer requests. It is never saved as the session.
- During login, a 401 response to the password step means that a second factor is required, and its `mfaId` is sent with the OTP.
- The last OTP id is kept, so a user who asks for a new code too soon (429) can still use the previous one.
- The backup option of the installer depends on in-place restore, which the popgres server does not support (`ErrRestoreNotSupported` in `core/backup_pg.go`). The page still waits 3 seconds and continues as if it had worked.

## Side Effects
- `_superusers` SDK calls: `listAuthMethods`, `authWithPassword`, `requestOTP`, `authWithOTP`, `requestPasswordReset` and `create`.
- Token collection SDK calls: `confirmPasswordReset`, `confirmEmailChange`, `confirmVerification` (sent as soon as the page opens) and `requestVerification`.
- Installer backup: `app.pb.backups.upload` and then `app.pb.backups.restore`.
- A successful login saves the session in `localStorage`, through `app.pb`.
- Writes `app.store.title` and `app.store.errors`, and goes to `#/` after a login.
- The OAuth2 result pages call `window.close()`.

## Verification
- Run: `npm --prefix ui run build`
- This only checks that the dashboard bundles: `ui` has no automated tests. The script runs `dprint fmt` first, which can rewrite source files, and regenerates `ui/dist`.
