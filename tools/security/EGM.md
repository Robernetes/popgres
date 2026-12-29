# Security

## Overview
Hashing, encryption, JWT and random text helpers.

## Interface
- Hashes (`crypto.go`): `MD5`, `SHA256`, `SHA512`, `HS256`, `HS512`, `S256Challenge` (PKCE) and `Equal`.
- Encryption (`encrypt.go`): `Encrypt(data, key)`, `Decrypt(cipherText, key)`.
- JWT (`jwt.go`): `NewJWT`, `ParseJWT`, `ParseUnverifiedJWT`.
- Random text: `RandomString`, `RandomStringWithAlphabet`, `PseudorandomString`, `PseudorandomStringWithAlphabet` (`random.go`), `RandomStringByRegex` (`random_by_regex.go`).

## Invariants
- Use `Equal` to compare hashes or secrets: it takes constant time.
- `Encrypt` uses AES-GCM with a random nonce stored before the data, all in base64. The key must have 32 characters for AES-256. Keys of 16 and 24 are accepted too, and give a weaker cipher.
- `Decrypt` expects a value made by `Encrypt`. A base64 value shorter than the 12 byte nonce panics.
- `ParseJWT` accepts only `HS256`. `ParseUnverifiedJWT` does not check the signature, only the `exp`, `iat` and `nbf` claims: never trust its result for access control.
- In `NewJWT` an `exp` value in the payload wins over the `duration` argument.
- `Random*` functions use `crypto/rand`. `Pseudorandom*` functions do not, so they must not be used for secrets.
- An alphabet must not be empty and must have only one byte characters.
- `RandomStringByRegex` limits `*` and `+` and returns an error for anchors such as `^` and `$`. The upper limit of a repetition is never reached, so `a?` always gives an empty text.

## Side Effects
- None, apart from reading the random source of the system.

## Verification
- Run: `go test ./tools/security/...`
