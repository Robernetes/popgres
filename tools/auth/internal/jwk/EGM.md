# JWK

## Overview
Fetches JSON Web Keys and checks the signature of a token with them. The Apple and OIDC providers of [auth](../../EGM.md) use it to verify the `id_token`.

## Interface
- `ValidateTokenSignature(ctx, token, jwksURL string) error` (`jwk.go`).
- `Fetch(ctx, jwksURL, kid string) (*JWK, error)`: returns the key with the given id.
- `JWK`: `Kty`, `Kid`, `Use`, `Alg`, `E`, `N`, `Crv`, `X`; `PublicKey() (any, error)` returns an `*rsa.PublicKey` or an `ed25519.PublicKey`.

## Invariants
- Only `RSA` keys and `OKP` keys with the `Ed25519` curve are supported.
- The key must match the `kid` and have a non-empty `alg`. The token must have a `kid` header.
- Only the signing method named by the `alg` of the key is accepted, never the one that the token asks for.
- `ValidateTokenSignature` also applies the default time checks of the JWT parser, without leeway. The leeway that the callers use for their own claims check does not apply here.
- The keys are not cached.

## Side Effects
- Network: one GET request to `jwksURL` per call, with `http.DefaultClient`. Only the context limits its duration.

## Verification
- Run: `go test ./tools/auth/internal/jwk/...`
