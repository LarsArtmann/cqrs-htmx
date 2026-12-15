# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/).

## [v4.19.2] - 2026-12-15

### Added

- **Full-page render golden `testdata/page.golden.html` (2026-12-04).** Pins the entire rendered login HTML exactly as mounted (layout shell, favicon, stylesheet, light-theme body class, passkey form, OAuth2 buttons, registration section, nonce-stamped scripts) so markup drift that could break the JS contract (the `lp-*` IDs), the CSP nonce attributes, or compiled Tailwind class coverage fails loudly with the first differing line; deterministic (constant nonce, fixed theme), regenerate with `go test . -run TestPage_FullRenderGolden -update`.

### Fixed

- **The passkey fallback names the cause it saw instead of blaming the browser (2026-12-06).** The embedded script treated a missing `PublicKeyCredential` as "your browser does not support passkeys", but WebAuthn is a secure-context API: every modern browser withholds it on a plain-`http://` origin that is not `localhost` (a LAN IP, a machine name). Visitors on such an address were sent looking for a browser problem that did not exist (reported twice from a LAN-addressed dev server). The script now separates the two causes with `window.isSecureContext`, falling back to the address scheme on engines without the property. An untrusted origin gets "Passkeys are switched off on this page" with the refused address and a link to the same page on `http://localhost:<port>` (plus the port-forwarding hint for other devices); a trusted origin without the API keeps the previous message. Both notices are server-rendered and hidden until the script reveals one; the script fills the address and the link target through `textContent` and `href` only. On the way: the "Don't have an account?" prompt is now hidden as a whole (it used to lose only its link), and on a `Config.RegisterFirst` page the unusable registration form is hidden too (previously only the login form was). Pinned by the Node probe tests, `TestPage_PasskeyUnavailableNotices` and `TestPage_JSHooksRender` (every selector the script resolves must exist in the markup), and by the browser spec `e2e/tests/loginpage-insecure-origin.spec.ts` (a request-routed untrusted host in real Chromium, with a localhost control in the same browser); both render goldens (Go and Playwright) were regenerated. README § Browser support rewritten.

## [v4.19.1] - 2026-11-24

### Changed

- **go.mod-only chore (2026-11-24 family re-tag wave, commit `619ddb57`): the `go` directive written in minor form and dependency pins aligned.** `go 1.27.3` → `go 1.27`; the two direct internal pins bump one patch each (`cqrs-htmx/v4` v4.19.0 → v4.19.1, `usermgmt/v4` v4.21.0 → v4.21.1) and the 12 indirect internal pins (`identity-model/v4` and 11 `go-cqrs-lite` submodule pins, each +0.1 patch: catalog v4.15.1, command v4.14.2, commandlifecycle v4.3.2, event v4.15.3, id v4.7.6, kv v4.4.1, otel v4.5.4, projectionhost v4.7.2, schema v4.7.2, stack v4.5.2, storage v4.11.2); templ and external pins untouched; no code change in this module.

## [v4.19.0] - 2026-11-21

## [v4.18.0] - 2026-11-11

### Added

- **`Config.ExtraSection` — a consumer-provided sign-in section inside the library's card.** The page was passwordless by construction (WebAuthn + OAuth2), so consumers with another sign-in lane (an extension+password fallback, a company SSO link) had to hand-roll a second page or fork the shell. The section renders below the WebAuthn form and OAuth2 buttons, separated by the page divider, and COUNTS as a sign-in method everywhere the page counts methods: the "No authentication method is configured" alert and the `New` warning stay silent, and `AutoRedirect` is suppressed (OAuth2 is no longer the only door while it is set — pinned by `TestServeHTTP_ExtraSectionBlocksAutoRedirect`). The component owns its markup, styles, and scripts; per-request values ride the render context.
- **`Config.Service` is now optional when `ExtraSection` is set** (nil `Service` with no `ExtraSection` still rejected at `New`): a consumer with no usermgmt service at all can mount the page and host its own sign-in section inside the library's shell. Every service read (`HasWebAuthn`, `ConfiguredOAuth2Providers`) is nil-guarded; pinned by `TestNew_NilServiceWithExtraSection` + `TestServeHTTP_ExtraSectionOnlyRenders`.
- README: new § Consumer sign-in sections (`ExtraSection`) + a `Configuration` table row.

## [v4.17.0] - 2026-11-07

Maintenance release riding the 2026-11-06/07 family trains — no loginpage API or behavior change.

### Changed

- **Dependency train alignment.** `github.com/larsartmann/cqrs-htmx/v4` → **v4.18.1** (pristine htmx 2.0.11 + idiomorph 0.8.0 assets with sha pins, HTTP QUERY W0/W1/W2 surface), `cqrs-htmx/usermgmt/v4` → **v4.20.0**, templ-components family → **v1.27.0** (+submodules, one templ era), `go-cqrs-lite/kv/v4` → **v4.4.0**, `go-sse` → current.
- **Go directive 1.27.2 → 1.27.3.**
- **`page_templ.go` regenerated with the canonical templ v0.3.1100 generator** (the 2026-11-06 templ-era resolution; output-only change, the `.templ` source is untouched).

## [v4.16.0] - 2026-11-05

> Section cut retroactively 2026-11-07: the v4.16.0 family train tagged this module while its CHANGELOG entry sat in [Unreleased] — the features below shipped in the tag (verified: `Routes()` and `Config.NoWebAuthn` are present in `git show loginpage/v4.16.0:loginpage/`).

### Added

- **`Handler.Routes()` — the page's route-posture manifest (authorization L4, 2026-11-03).** One public row (`GET /`, relative to the mount pattern): the login page is the anonymous entry point by definition — gating it would lock every visitor out before they can authenticate. Only GET/HEAD are answered; other methods 405. Part of the family-wide route-posture system (`docs/guides/route-posture.md` in the root module).

- **`Config.NoWebAuthn` (W14/S36 follow-through, 2026-10-26).** Page-level counterpart of `Config.NoOAuth2`: force-hides the passkey form and the registration section on THIS page while the shared `*usermgmt.Service` keeps its WebAuthn provider for other surfaces (the service and its mounted endpoints are untouched). Unlocks the OAuth-only recipe on a shared service — `NoWebAuthn` + `AutoRedirect` + a sole provider turns the page into a pure OAuth2 entry point (302 straight to the begin URL). Mutually exclusive with `Config.NoOAuth2` (rejected at `New`: a page with no sign-in method at all is a misconfiguration). README §One-click sign-in documents the recipe and the session semantics (the page is session-agnostic by design; wrap the route with a session gate such as `setup.RequireSessionRedirect` to let signed-in visitors skip it).

### Changed

- **`Config.AuthPrefix` is now validated at `New`.** The prefix feeds every auth link target and the `AutoRedirect` 302 `Location` header, so it must be empty or a root-relative path (leading `/`, not protocol-relative `//host`): bare-relative values (`"api"`) mis-resolve against the page URL and protocol-relative values redirect off-site. Previously such values were silently accepted.

### Fixed

- **WebAuthn ceremonies work against real usermgmt responses (S57/W10, 2026-10-25).** The embedded JS read `begin.options.challenge` (and `user.id` / `allowCredentials` / `excludeCredentials`) directly off the begin endpoint's response — but usermgmt's `/auth/webauthn/{login,register}/begin` return the browser options wrapped in a `{"publicKey": {...}}` envelope, so every real ceremony crashed in the browser with `Cannot read properties of undefined (reading 'replace')`. Found by the first browser-level proof this page ever had (the Playwright virtual-authenticator E2E in `e2e/tests/loginpage-webauthn.spec.ts`); the node smoke suite had only ever fed bare options objects. Both `prepareLoginOptions` and `prepareRegOptions` now unwrap the envelope first (bare objects keep working); pinned by a new jstests case using the exact usermgmt wire shape.

- **`NewPageData` (Option B) now populates Nonce, Theme, CSRF, and the error message from the request (S36, 2026-10-25).** Consumers embedding the login form via `NewPageData` into their own layout got a `PageData` with an empty Nonce and no Theme — under the recommended nonce-CSP the embedded scripts were dead, and SSR theming was silently lost. Both construction paths (`ServeHTTP` and `NewPageData`) now share one request-scoped enrichment helper; a hostile nonce is sanitized the same way in both. Pinned by `TestNewPageData_PopulatesNonceAndTheme`.

- **Favicon data-URI percent-encoding (2026-10-18 full-code-review wave).** The inline SVG favicon carried the raw accent color (`fill='#4f46e5'`) unencoded — data-URI content ends at the first `#`, so every hex accent (the default!) truncated the URI at the fragment boundary and no favicon ever rendered. The SVG is now `url.QueryEscape`-encoded; tests pin `%23` and reject any raw `#`.

### Changed

- **Family train alignment (2026-11-05).** Rode the v4.16.0 family train: root v4.16.0, usermgmt v4.18.0, templ-components v1.27.0 (+submodules), the `go` floor 1.27.2, and every `_templ.go` regenerated with the canonical pinned templ v0.3.1100 generator.

## [v4.13.0] - 2026-10-14

### Added

- **`Config.AutoRedirect`** — when OAuth2 is the page's ONLY sign-in method (WebAuthn unconfigured, exactly one provider visible), `GET` answers with a 302 straight to `{AuthPrefix}/auth/oauth/{provider}/begin` instead of rendering a button the visitor would only click once. Multiple providers render the page normally (the visitor must choose); WebAuthn always wins the page. Mutually exclusive with `Config.NoOAuth2` (rejected at `New`). The setup module passes it through as `setup.Config.LoginAutoRedirect`.

## [v4.12.3] - 2026-10-11

### Added

- **node:test smoke suite for the embedded WebAuthn JS (2026-10-11).** `go test ./...` now also runs `internal/jstests/login.test.js` through `node --test` when node is on PATH (clean skip otherwise): seeded Base64URL property round-trips (x200), serializer shape goldens, and prepare* decoding — generated with the tool under test, never hand-derived. `login.js` gained three browser-inert guards (lazy config parse, DOMContentLoaded wiring, CommonJS export tail) so the same file is testable in node and runs unchanged in the browser. The goldens cover the exact bytes browsers must produce for WebAuthn ceremonies.

### Changed

- **Rebuilt on the templ-components design system.** The hand-rolled `lp-*`
  CSS card is gone: the page now renders via `layout.Base`, `forms.Input`,
  `display.Button`, and `feedback.Alert`, and every class is a Tailwind v4
  utility compiled by the consumer (`@source` this package — see README
  "Styling"). `Config.CSSPath` now defaults to `/app.css` and is effectively
  required. `assets/login.css` is deleted; `assets/login.js` remains embedded
  and its class hooks changed (`hidden` instead of `lp-hidden`, an injected
  spinner instead of the `.lp-btn-loading` CSS class).

### Added

- **`Config.NoOAuth2`** force-hides every OAuth2 sign-in button — including the ones auto-detected from the service's configured providers — for consumers that expose OAuth2 only elsewhere. Mutually exclusive with `Config.OAuth2Buttons` (rejected at `New`). Closes the 2026-10-04 review follow-up (a).
- **Library-owned loading spinner.** The submit buttons now server-render the library's `feedback.Spinner` hidden behind the `lp-spinner` hook; `assets/login.js` only toggles its visibility and no longer injects hand-built spinner markup at runtime (the old `SPINNER_HTML` is gone).

- **CSP-nonce support** — `Config.NonceFromRequest` renders the inline config
  JSON and WebAuthn scripts with the consumer's per-request nonce (sanitized
  to base64url before embedding), for consumers whose CSP has no
  `'unsafe-inline'` for `script-src`. Closes the 2026-10-04 review follow-up (b).
- **Server-driven theming** — `Config.Theme` / `Config.ThemeFromRequest`
  resolve the color scheme per request and render it SSR-first (body class,
  `NoThemeScript`), keeping cookie-driven consumers the single source of truth.
- **`Config.RegisterFirst`** — renders the registration section on load, for
  consumers exposing `/register` as a distinct route (the JS toggle links
  still switch sections).

### Fixed

- **Hardened config embedding against HTML injection** (defense-in-depth; all inputs are consumer-controlled `Config` fields, not remote input):
  - The client config JSON (contains `CredentialName`, `AuthPrefix`) is now escaped before being embedded in the `application/json` script block — `encoding/json/v2` does not HTML-escape, so a value containing `</script>` could previously break out of the block.
  - `Config.AccentColor` is now validated (`New`/`NewPageData` fail fast) — it is embedded unescaped in the inline `<style>` block and the SVG favicon, so markup/quote characters were previously injectable.
  - `Config.CSSPath` is now validated to be a root-relative path or absolute http(s) URL, rejecting executable schemes like `javascript:`.
- Corrected the `Config.OAuth2Buttons` field doc: a nil/empty slice **auto-detects** configured providers (the previous comment claimed an empty slice hides all buttons — it never did).

# [v4.11.0] - 2026-09-19

### Changed

- **Coordinated family-train cut (v4.11.0).** No loginpage code changes since v4.10.0 (verified by tree diff): internal requires (root, usermgmt, identity-model) move to v4.11.0 and dependencies ride the Go 1.27.1 fleet floor (`go-etag v0.4.0` requires Go ≥ 1.27.1). Consumer action: build with Go ≥ 1.27.1.

## [v4.8.0] – [v4.10.0] — 2026-08-14 → 2026-09-10

- Coordinated lockstep bumps riding the family release trains (root v4.8.0–v4.10.0, usermgmt v4.8.0–v4.10.0). No loginpage-specific feature entries were recorded in this file for those trains; the historical detail lives in the root `CHANGELOG.md` sections for those versions.

## [v4.7.0] - 2026-08-07

### Added

- HTMX partial rendering support.
- Updated dependencies (root v4.7.0, usermgmt v4.7.0).

## [v4.6.1] - 2026-07-27

### Changed

- **Lockstep version bump** with root `cqrs-htmx/v4` v4.6.1 — no code changes in this sub-module; the bump keeps the lockstep release consistent. go-cqrs-lite `v4.1.0` → `v4.2.0` (command, event, id, idempotency, query); go-branded-id `v0.3.2` → `v0.5.0`.

## [v4.6.0] - 2026-07-27

### Changed

- **Lockstep version bump** with root `cqrs-htmx/v4` v4.6.0 — no code changes in this sub-module; the bump keeps the lockstep release consistent. go-cqrs-lite sub-module version refs aligned to v4.1.0; go-error-family bumped to v0.10.0.

## [v4.5.0] - 2026-07-24

### Changed

- **Dependency tidy**: aligned go-cqrs-lite and sibling module version refs across the workspace.

## [v4.4.0] - 2026-07-23

### Changed

- **httputil upgrade** to v0.6.0 — adapted to go-cqrs-lite stack/sqlopt split.
- **identity-model extraction**: identity-model extracted as a standalone module; loginpage now depends on it transitively via usermgmt.
- **go-cqrs-lite schema bump** to v4.0.3.

## [v4.3.0] - 2026-07-12

### Changed

- **go-cqrs-lite v3 → v4 migration**: all module paths migrated from `/v3` to `/v4`; vendored eventtest removed.

## [v4.0.0] - 2026-07-12

### Added — loginpage extracted as independent module

- **New module**: `github.com/larsartmann/cqrs-htmx/loginpage/v4`
- Self-contained passwordless WebAuthn login page (templ + HTMX).
- OAuth2 button support with auto-discovery — providers are rendered automatically when configured on the usermgmt service.
- Server-side ID generation for WebAuthn registration ceremonies.
- Graceful no-auth fallback (renders a message when no auth providers are configured).
- Depends on `cqrs-htmx/v4` and `cqrs-htmx/usermgmt/v4` — renders a ready-made login UI that mounts alongside any usermgmt-backed application.
