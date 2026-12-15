# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/).

## [v4.14.0] - 2026-12-15

### Added

- **`OAuth2UserInfo.Claims` carries every claim the provider returned (the prerequisite of #49).** For OIDC providers it is the ID token's claim map, otherwise the raw UserInfo response body; the JSON field is additive and omitted when empty, so older consumers never see a change. An ID token whose claims cannot be extracted, or a UserInfo body that does not decode, now fails with a transient `oauth2.extract_claims` or `oauth2.decode_userinfo_claims` error instead of silently carrying no claims.

### Fixed

- **Providers returning neither `sub` nor `id` are rejected (2026-10-25, S39).** An empty subject used to pass silently, degrading the external-account identity key to email-only matching (every email-sharing account links to one user); `FinishLogin`/`FinishLoginWithToken` now fail with `oauth2.empty_subject` at the contract seam. Pinned for both the userinfo and the OIDC ID-token paths.

### Added

- **OIDC nonce round-trip: `BeginLoginWithNonce` + `FinishLoginWithNonce` (2026-10-25, S39).** `BeginLoginWithNonce` embeds a nonce in the authorization request (OIDC Core §3.1.2.1) and returns it; `FinishLoginWithNonce` rejects an id_token whose nonce claim does not match (mismatched OR missing) — replayed or injected tokens can no longer verify. Use the pair together; the plain `BeginLogin`/`FinishLogin` keep their PKCE-only behavior, and an empty nonce skips the check. Additive: no existing signature changed.

## [v4.13.0] - 2026-10-11

### Added

- **Public (secret-less) PKCE clients** (issue #8): `ProviderConfig.ClientType` (`ClientTypeConfidential` default / `ClientTypePublic`) makes `ClientSecret` optional for public clients while keeping PKCE S256 mandatory. Backward compatible — the zero value stays confidential.
- **`preferred_username` claim** (issue #9): extracted from the OIDC ID token and the UserInfo endpoint (with `login` fallback for GitHub-style providers) and surfaced as `preferred_username` in the user info JSON (additive, `omitempty`).
- **`FinishLoginWithToken`** (issue #9): like `FinishLogin`, but additionally returns the verified raw ID token so consumers can read provider-specific claims without a library round-trip. Non-OIDC providers return an empty token.

### Notes

- **First recorded external consumer:** dnsblockd (github.com/LarsArtmann/dnsblockd) embeds `usermgmt/oauth2/v4.7.0` as the protocol engine for its dashboard SSO (Pocket ID; authorization-code + PKCE S256; confidential client) — see ADR 0014 "Downstream consumers" for the adoption shape and the two upstream considerations it surfaced (mandatory client secret; fixed ID-token claim set), both resolved in this release (issues #8, #9).

# [v4.7.0] - 2026-08-07

### Added

- Updated to match usermgmt v4.7.0 interfaces.

## [v4.6.1] - 2026-07-27

### Changed

- **Lockstep version bump** with root `cqrs-htmx/v4` v4.6.1 — no code changes in this sub-module; the bump keeps the lockstep release consistent. go-cqrs-lite `v4.1.0` → `v4.2.0` (command, event, id, idempotency, query); go-branded-id `v0.3.2` → `v0.5.0`.

## [v4.6.0] - 2026-07-26

### Changed

- **Lockstep version bump** with root `cqrs-htmx/v4` v4.6.0. go-cqrs-lite sub-module version refs aligned to v4.1.0; go-error-family bumped to v0.10.0.
- **Projection health integration** (`provider.go`): the OAuth2 provider now integrates with event-store projection health monitoring for authentication-related projections (commit `2bfee80`).

## [v4.0.2] - 2026-07-08

### Changed

- **go-error-family direct import**: Migrated from transitive dependency (via go-cqrs-lite event/v3) to direct import. Error constructors now use `errorfamily.New*`/`Wrap*` directly.
- Enriched error contexts with domain-specific identifiers.

### Fixed

- **go-cqrs-lite version drift**: Aligned to latest available tags across all sibling modules.

## [v4.0.1] - 2026-07-02

### Fixed

- Fixed `gochecknoglobals` lint finding (RSA test key fixture).
- Resolved lint issues across auth sub-modules.

## [v4.0.0] - 2026-07-02

### Added — OAuth2/OIDC extracted as independent module

- **New module**: `github.com/larsartmann/cqrs-htmx/usermgmt/oauth2/v4`
- Implements the `OAuth2Provider` interface from core `usermgmt` via structural typing (no import of core needed).
- `Provider` type with `BeginLogin`/`FinishLogin` methods (PKCE + OIDC discovery).
- Depends only on `golang.org/x/oauth2 v0.36.0` + `coreos/go-oidc/v3 v3.19.0` — zero transitive auth deps in core.
- Dual-mode: OIDC discovery when `IssuerURL` set, pure OAuth2 when empty.
- 18 tests: config validation, PKCE, pure OAuth2 + OIDC flows with mock servers.
- See ADR-0035 for the extraction rationale and interface design.
