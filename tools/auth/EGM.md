# OAuth2 Providers

## Overview
The OAuth2 and OpenID Connect login providers. Each one describes the endpoints and scopes of a service and converts its user data to a common `AuthUser`. Storing users and sessions is not part of this package.

## Interface
- `Provider` (`auth.go`): the common interface. Getters and setters for the configuration (`ClientId`, `ClientSecret`, `RedirectURL`, `AuthURL`, `TokenURL`, `UserInfoURL`, `Scopes`, `PKCE`, `DisplayName`, `Extra`, `Context`), the read-only `Logo` and `Order`, and `BuildAuthURL`, `FetchToken`, `FetchRawUserInfo`, `FetchAuthUser`, `Client`.
- `NewProviderByName(name) (Provider, error)`, and the `Providers` registry of `ProviderFactoryFunc`.
- `AuthUser`: `Id`, `Name`, `Username`, `Email`, `AvatarURL`, `RawUser`, `AccessToken`, `RefreshToken`, `Expiry`. `AvatarUrl` is deprecated.
- `BaseProvider` (`base_provider.go`): implements everything except `FetchAuthUser`. All providers embed it.
- One file per provider, each with a `Name*` constant, a type and a `New*Provider` constructor: Apple, Bitbucket, Box, Discord, Facebook, Gitea, Gitee, GitHub, GitLab, Google, Instagram, Kakao, Lark, Linear, Livechat, Mailcow, Microsoft, Monday, Notion, OIDC, Patreon, Planning Center, Spotify, Strava, Trakt, Twitch, Twitter, VK, WakaTime, Yandex.
- OIDC is registered as `oidc`, `oidc2` and `oidc3`. The name of the Instagram provider is `instagram2`.
- [internal](./internal/EGM.md): the key and signature helpers.

## Invariants
- `AuthUser.Email` must hold only a verified address, or be empty (documented on the field). Each provider applies this in its own way. Some assign the address without a check in the code: Facebook, Linear, Mailcow (it is the mailbox of the user), Yandex, VK and the default mode of Microsoft with a single tenant.
- To add a provider: embed `BaseProvider`, implement `FetchAuthUser` and register it in `Providers` from `init`. The factory must return a new instance each time.
- `BuildAuthURL` and `FetchToken` do not add the PKCE parameters. `PKCE()` only tells the caller whether to send them. It is off for Bitbucket, Linear and VK.
- A user info response with status `>= 400` is an error.
- OIDC: if `UserInfoURL` is set, only that response is used and the `id_token` is not checked. Otherwise the time and audience claims are validated, the issuer only if `Extra["issuers"]` is set, and the signature only if `Extra["jwksURL"]` is set.
- Apple always checks the expiration, issuer, audience and signature of the `id_token`.
- Microsoft picks the email from `Extra["idTokenEmailClaim"]` (`verified_primary_email`, `email_and_xms_edov`, `any_verified` or `email`). Setting it adds the `openid` scope. Without it, the Graph API `mail` is used for a single tenant, and `any_verified` if the token URL is a multi-tenant one (`common` or `organizations`), because any tenant can set `mail` to an address that it does not own. The signature of that `id_token` is not verified.
- Twitch takes the email from the `id_token`, because its user API does not tell whether the address is verified. `BuildAuthURL` requests it with the `claims` parameter and the `openid` scope, so an authorization URL built in another way gives no email.
- Notion needs `email_verified`. Gitee uses the profile email only if it is in the list of confirmed emails, otherwise the confirmed primary one.
- The time claims of the `id_token` have a leeway of 5 minutes (`idTokenLeeway`). `PB_ID_TOKEN_LEEWAY` changes it, in seconds.
- Inactive accounts are rejected by Bitbucket, Box, Gitea, Linear, Mailcow, Monday and Planning Center.
- OIDC and Mailcow have no default endpoints; the caller must set them.
- `BaseProvider` has no locks and does not validate its configuration.

## Side Effects
- Network: the token exchange, the user info request, an extra request for the emails (GitHub, Gitea, Gitee, Bitbucket) and the signing keys (Apple, OIDC). There is no default timeout; use `SetContext`.
- At start, each file registers its provider in the global `Providers` map, and `PB_ID_TOKEN_LEEWAY` is read once.

## Verification
- Run: `go test ./tools/auth/...`
