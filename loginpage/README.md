# loginpage — Passwordless Login Page for cqrs-htmx

A ready-made, self-contained login page that eliminates the 200+ lines of
hand-rolled HTML/JS every cqrs-htmx consumer currently writes.

> Sibling panels: [adminui](../adminui/README.md) manages users and tenants
> (identity operations); [dashboardui](../dashboardui/README.md) introspects
> the event store (CQRS/ES observability). [setup/v4](../setup/README.md)
> mounts all three in one call.

## What it does

- Renders a polished login page with WebAuthn (passkey) sign-in
- Handles the full WebAuthn ceremony client-side (Base64URL helpers,
  `navigator.credentials` prompts, assertion/attestation serialization)
- **Auto-detects OAuth2 providers** — buttons populated from `Service.ConfiguredOAuth2Providers()`
- **Server-side user ID generation** — registration auto-generates ULID, no client-side ID
- **Browser WebAuthn detection** — graceful fallback for unsupported browsers
- **RFC 7807 error parsing** — extracts `title` from Problem Details JSON responses
- **Accessibility** — `aria-live="polite"` on error regions for screen readers
- Includes optional registration flow (3-step WebAuthn enrollment)
- Auto-includes CSRF token (meta tag for JS + hidden form field)
- Handles all error states with user-friendly messages
- **templ-components design system** — built on `layout.Base`, `forms.Input`,
  `display.Button`, and `feedback.Alert`; every class is a Tailwind utility
  compiled by the consumer (see [Styling](#styling))
- **CSP-nonce support** — set `NonceFromRequest` to have the inline scripts
  carry the same nonce your middleware wrote into the CSP header
- **Server-driven theming** — `Theme`/`ThemeFromRequest` render the resolved
  color scheme SSR-first (body class, no theme script), so a cookie stays the
  single source of truth
- WebAuthn ceremony JS embedded via `go:embed` — zero runtime JS dependencies

### Session-cookie dependency of the registration flow

The 3-step enrollment (`register → registerBegin → registerFinish`) rides the
session cookie that `POST /auth/register` sets in its response: the embedded
JS sends every fetch with `credentials: "same-origin"`, and usermgmt's
enrollment ceremonies enforce the owner-match rule (401 without a session,
403 for another user's id — ADR-0055). This works unchanged because the
cookie is set before the ceremonies begin. Constraint for consumers: mount
the login page and the auth routes on the same origin, and do not strip the
`session_token` cookie between steps.

## Quick start

```go
import loginpage "github.com/larsartmann/cqrs-htmx/loginpage/v4"

loginHandler, err := loginpage.New(loginpage.Config{
    Service:     svc,
    Title:       "My App",
    Redirect:    "/dashboard",
    AccentColor: "#0ea5e9",
})
if err != nil {
    log.Fatal(err)
}

mux.Handle("GET /login", loginHandler)
```

The consumer must also register the usermgmt auth endpoints and CSRF middleware:

```go
svc.AuthHandler().RegisterRoutes(mux)
mux.Use(httputil.CSRFMiddleware(httputil.CSRFConfig{}))
```

## Configuration

| Field              | Type                         | Default      | Description                                                                                                                                                                                                                                         |
| ------------------ | ---------------------------- | ------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Service`          | `*usermgmt.Service`          | **required** | Provides auth-method detection                                                                                                                                                                                                                      |
| `Title`            | `string`                     | `"Sign in"`  | Page `<title>` and heading                                                                                                                                                                                                                          |
| `Brand`            | `string`                     | = Title      | App name shown above the form                                                                                                                                                                                                                       |
| `Redirect`         | `string`                     | `"/"`        | Post-login redirect (root-relative)                                                                                                                                                                                                                 |
| `AccentColor`      | `string`                     | `"#4f46e5"`  | Accent used only for the SVG favicon (any CSS color)                                                                                                                                                                                                |
| `CSSPath`          | `string`                     | `"/app.css"` | URL of the consumer's compiled Tailwind stylesheet                                                                                                                                                                                                  |
| `Theme`            | `string`                     | `""`         | Force `"light"`/`"dark"` (empty = prefers-color-scheme)                                                                                                                                                                                             |
| `ThemeFromRequest` | `func(*http.Request) string` | `nil`        | Per-request theme hook (e.g. cookie); wins over `Theme`                                                                                                                                                                                             |
| `NonceFromRequest` | `func(*http.Request) string` | `nil`        | CSP nonce for the inline scripts (base64url, sanitized)                                                                                                                                                                                             |
| `NoRegistration`   | `bool`                       | `false`      | Hide the registration section                                                                                                                                                                                                                       |
| `RegisterFirst`    | `bool`                       | `false`      | Render the registration section on load (e.g. a `/register` route)                                                                                                                                                                                  |
| `AuthPrefix`       | `string`                     | `""`         | URL prefix for auth API (`/api` → `/api/auth/..`); must be empty or root-relative (leading `/`, no `//`) — validated at `New` because it feeds link targets and the `AutoRedirect` 302 `Location`                                                   |
| `OAuth2Buttons`    | `[]OAuth2Button`             | **auto**     | OAuth2 provider buttons (auto-detected if empty)                                                                                                                                                                                                    |
| `NoOAuth2`         | `bool`                       | `false`      | Force-hide every OAuth2 button, including auto-detected ones; mutually exclusive with `OAuth2Buttons` (rejected at `New`)                                                                                                                           |
| `NoWebAuthn`       | `bool`                       | `false`      | Force-hide the passkey form and registration section on THIS page while the service keeps WebAuthn for other surfaces; mutually exclusive with `NoOAuth2` (rejected at `New`)                                                                       |
| `AutoRedirect`     | `bool`                       | `false`      | When OAuth2 is the ONLY sign-in method (no WebAuthn, exactly one provider), redirect straight to the provider instead of rendering a button; mutually exclusive with `NoOAuth2` (rejected at `New`)                                                 |
| `ExtraSection`     | `templ.Component`            | `nil`        | Consumer-provided sign-in section rendered inside the card (an extension+password form, a company SSO link). Counts as a sign-in method: silences the setup notice/warning and blocks `AutoRedirect`. A non-nil value also makes `Service` optional |
| `CredentialName`   | `string`                     | `"Passkey"`  | Label for newly registered credentials                                                                                                                                                                                                              |

## OAuth2 buttons

OAuth2 sign-in buttons are full-page redirects (no JavaScript needed). When
`OAuth2Buttons` is nil or empty, the page auto-detects configured providers
via `Service.ConfiguredOAuth2Providers()` and generates buttons with display
names (e.g., "google" -> "Google", "azure-ad" -> "Azure Ad").

You can also set them explicitly:

```go
loginpage.Config{
    Service: svc,
    OAuth2Buttons: []loginpage.OAuth2Button{
        {Provider: "google", Label: "Sign in with Google"},
        {Provider: "github", Label: "Sign in with GitHub"},
    },
}
```

The `Provider` string must match a key in your `oauth2.Provider` configuration.
Buttons link to `{AuthPrefix}/auth/oauth/{provider}/begin`.

### One-click sign-in (`AutoRedirect`)

With `AutoRedirect: true`, a page whose only sign-in method is a single OAuth2
provider skips the button entirely: `GET /login` answers with a redirect
(302) straight to `{AuthPrefix}/auth/oauth/{provider}/begin`. With multiple
providers the page renders normally (the visitor must choose), and with
WebAuthn visible the passkey form always renders. Mutually exclusive with
`NoOAuth2` (rejected at `New`).

**Sessions.** The page is session-agnostic by design: an already-authenticated
visitor still gets the 302 and re-authenticates (landing on `Redirect`). To
let signed-in users skip the page entirely, wrap its route with your own
session gate before it, e.g. `setup.RequireSessionRedirect`:

```go
mux.Handle("/login", session(setup.RequireSessionRedirect("/app", loginHandler)))
```

**OAuth-only page from a shared service (`NoWebAuthn`).** The service-level
recipe is simple when WebAuthn is unconfigured. When one shared
`*usermgmt.Service` serves several surfaces (a passkey app AND an SSO page),
hide the passkey form page-level instead of re-wiring the service:

```go
ssoPage, err := loginpage.New(loginpage.Config{
    Service:      sharedService, // HasWebAuthn() == true — kept for the other surface
    NoWebAuthn:   true,          // this page hides the passkey form + registration
    AutoRedirect: true,          // sole provider => 302 straight to its begin URL
})
```

`NoWebAuthn` only changes what THIS page renders — the service's WebAuthn
endpoints stay mounted wherever you registered them. Combined with
`AutoRedirect` it turns the page into a pure OAuth2 entry point; combined
with multiple providers it renders the provider chooser without the passkey
form. `NoWebAuthn` + `NoOAuth2` is rejected at `New` (a page with no sign-in
method at all is a misconfiguration).

## Consumer sign-in sections (`ExtraSection`)

The page is passwordless by default (WebAuthn + OAuth2). `Config.ExtraSection`
hosts a sign-in lane the library knows nothing about — an extension+password
fallback, a company SSO link, an OTP form — inside the library's card, below
the other sections (a divider separates it when another section is visible).

```go
page, err := loginpage.New(loginpage.Config{
    Service: svc, // optional when ExtraSection is set
    ExtraSection: myLoginForm, // any templ.Component
})
```

The section counts as a sign-in method everywhere the page counts methods:
no "No authentication method is configured" alert, no `New` warning, and
`AutoRedirect` stays off (OAuth2 is no longer the only door while it is set).
The component owns its markup, styles, and scripts; per-request values (a CSP
nonce, a CSRF token) ride the render context, which is the request's context.
The page renders `<meta name="csrf-token">` and the hidden CSRF field for it
either way.

A non-nil `ExtraSection` also makes `Config.Service` optional: a consumer with
no usermgmt service at all can mount the page and host its own sign-in section
inside the library's shell.

## Option B: Embed in your own layout

For consumers who want full layout control, use the exported templ component:

```go
data, err := loginpage.NewPageData(cfg, r)
// Then in your templ template:
// @loginpage.Page(data)
```

## Adaptive rendering

The page adapts to the configured auth strategies:

| Configuration     | Rendered UI                              |
| ----------------- | ---------------------------------------- |
| WebAuthn only     | Email field + "Sign in with passkey"     |
| OAuth2 only       | OAuth2 buttons                           |
| WebAuthn + OAuth2 | Passkey form + divider + OAuth2 buttons  |
| No strategies     | "No authentication method is configured" |

Registration section appears only when WebAuthn is configured (since
registration requires a WebAuthn enrollment ceremony).

## Styling

The page is built entirely on [templ-components](https://github.com/larsartmann/templ-components):
`layout.Base` (page shell), `forms.Input`, `display.Button`, `feedback.Alert`.
All classes are Tailwind v4 utilities, so the consumer must compile a
stylesheet that scans this package. With Tailwind v4's CSS-first config:

```css
@import "tailwindcss" source(none);
@source "TEMPL_COMPONENTS_DIR/{layout,forms,display,feedback,utils}/**/*";
@source "LOGINPAGE_DIR/**/*"; /* page.templ, page_templ.go, assets/login.js */
@custom-variant dark (&:where(.dark, .dark *));
```

Serve the compiled file and point `Config.CSSPath` at it (default `/app.css`).
The WebAuthn ceremony JS is still inlined via `go:embed` and injects NO
markup at runtime: the loading spinner is the library's `feedback.Spinner`
server-rendered hidden inside each submit button (the JS only toggles its
visibility class).

## Theming

- Empty `Theme`/`ThemeFromRequest` — follows `prefers-color-scheme` via the
  library's ThemeScript
- Resolved theme (`"light"`/`"dark"`) — applied SSR-first: the body carries
  the class on first paint and no theme script is emitted, so cookie-driven
  consumers keep a single source of truth
- `Config.AccentColor` colors the generated SVG favicon (brand initial on a
  rounded square); markup colors come from the Tailwind classes
- `NoIndex` is always emitted — login pages should stay out of search results

## Browser support

At load time the embedded script checks whether the browser exposes
`PublicKeyCredential`. When it does, the passkey form works. When it does not,
the passkey login and registration forms are hidden and replaced by the notice
for the cause the script saw, because a missing API has two unrelated causes
that need different fixes:

- **Untrusted origin** — `window.isSecureContext` is `false` (on engines
  without the property: plain `http://` on a host other than localhost). The
  page shows "Passkeys are switched off on this page", the address the browser
  refused, and a link to the same page on `http://localhost:<port>`, the one
  host that enables passkeys without TLS. From another device the port has to
  be forwarded to the server's machine first (an SSH tunnel does it).
- **Browser without WebAuthn** — the origin is trusted and the API is still
  missing. The page shows "Your browser does not support passkeys" and a
  modern-browser hint.

The first cause is the common one: WebAuthn is a secure-context API, so every
modern browser withholds it on `http://<LAN-IP>:<port>` or
`http://<machine-name>`. Signing in there needs the `localhost` address, a
tunnel, or `https://`, and the WebAuthn relying-party ID and origins must
match that address. OAuth2 buttons, when configured, stay visible either way.

Both notices are server-rendered and start hidden; the script only fills the
address and the link target (through `textContent` and `href`) and toggles the
`hidden` class.

## What it does NOT do

- **No password fields** — auth is passwordless
- **No account management** — profile/credential management belongs in the
  consumer app or adminui
- **No email sending** — email verification stays as JSON API endpoints
- **No TOTP second-factor UI** — planned for a future version
