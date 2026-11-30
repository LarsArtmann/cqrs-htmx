# Gotchas (complete consumer reference)

The most frequent and painful mistakes consumers make. Each has a concrete fix.

## 1. Module & versioning

### `/v4` suffix is mandatory

Go modules at v2+ require the major-version suffix in the import path. Forgetting it gives confusing "module not found" or silent wrong-version errors.

```go
// RIGHT
cqrshtmx "github.com/larsartmann/cqrs-htmx/v4"
"github.com/larsartmann/cqrs-htmx/usermgmt/v4"
"github.com/larsartmann/cqrs-htmx/adminui/v4"
"github.com/larsartmann/go-cqrs-lite/command/v4"

// WRONG (won't resolve, or resolves to an ancient v1)
"github.com/larsartmann/cqrs-htmx"
```

### go-cqrs-lite casing is lowercase

`github.com/larsartmann/go-cqrs-lite` — NOT `LarsArtmann/go-cqrs-lite`. The org casing differs from `cqrs-htmx`'s repo. Mix it up and `go mod` fails.

### `GOWORK=off` for submodules

`go.work` covers 30 modules (root, identity-model, usermgmt + 3 auth sub-modules, adminui, dashboardui, loginpage, datastar, huma, setup, health, auditlog, systemadapter, integration_test, e2e/server, and the examples). When building/testing a submodule in isolation, set `GOWORK=off` so it uses its own `go.mod`. The `flake.nix` per-module apps do this for you (`nix run .#test-usermgmt`, `nix run .#test-webauthn`, etc.).

### `go.work` doesn't affect `go get` / `go mod tidy`

If a consumer imports your library, they only see published tags. Make sure tags exist: `usermgmt/v4.x.y`, `adminui/v4.x.y`, `usermgmt/totp/v4.x.y`, etc. (not just `v4.x.y` at root).

## 2. Type system

### One `UserID` type everywhere — construct it strictly

Root `cqrshtmx.UserID`, `identitymodel.UserID`, and `usermgmt.UserID` all alias the same `go-cqrs-lite/id` ULID-backed type. Assignment across modules just works — no bridging needed.

The trap is the deprecated `NewUserID(string)`: it silently SHA-256-hashes non-ULID input, producing valid-looking but wrong IDs. Use the explicit constructors (re-exported by usermgmt from identity-model):

```go
uid, err := usermgmt.ParseUserID(s)   // strict ULID parse
uid := usermgmt.GenerateUserID()       // fresh ULID
uid := usermgmt.SyntheticUserID(s)     // explicit stable hash (declared intent)
```

### `ActorID` is one kind-discriminated type across all modules

`root`, `identitymodel`, and `usermgmt` `ActorID` all alias `go-cqrs-lite/id`'s `ActorID` — kind + raw (`"user"`, `"bot"`, `"system"`, `"service"`, `"unknown"`). Construct with the kind constructors (`id.NewUserActor(uid)`, `id.NewBotActor(...)`, `id.NewSystemActor(...)`, `id.NewServiceActor(...)`) or parse `"kind:raw"` via `ParseActorID(s)` (re-exported by root and usermgmt). `NewActorID(string)` is deleted. Use `.PrefixedString()` for the `kind:raw` form — using `.String()` instead is a known past bug.

### Root `ImpersonatorID` is an `ActorID` alias

`ImpersonatorID = ActorID` (type alias — an impersonator IS an actor).

### Branded IDs don't cross-assign

`SSEEventID`, `CorrelationID`, `RequestID`, `TenantID`, `BotID` are all distinct branded types. Compile-time safety is the point — don't defeat it with `.String()` round-trips.

## 3. HandlerOption ordering

### Validator MUST come after the decoder

`ValidateCommand` / `ValidateQuery` read the decoded value off the request context. If you put them before `DecodeJSON`, validation silently no-ops (nothing decoded yet).

```go
// RIGHT: authorize → decode → validate → respond
cqrshtmx.Authorize("widgets", "create"),
cqrshtmx.DecodeJSON(mapRequest),
cqrshtmx.ValidateCommand(validateWidget),

// WRONG: validate runs before decode → does nothing
cqrshtmx.ValidateCommand(validateWidget),
cqrshtmx.DecodeJSON(mapRequest),
```

### Authorize first

Put `Authorize`/`RequireAuth` first in the option list so unauthorized requests fail fast before you read or decode the body.

### `App.Command("")` panics

Empty command/query type strings are rejected at registration. Always use real `command.Type("CreateItem")` / `query.Type("ListItems")` values.

## 4. Middleware ordering

### The cqrs-htmx trio: `CSRF → HTMX → enrichment`

- `app.Middleware()` (context enrichment) reads HTMX context set by `HTMXMiddleware`. So HTMX must run **before** enrichment.
- CSRF must wrap mutations, so it runs **outside** HTMX.
- Getting this order wrong causes silent CSRF gaps or a missing `htmx.Request` in context.

### Session/auth goes OUTSIDE CSRF

```
Recovery → SecurityHeaders → [session/auth] → CSRF → HTMX → app.Middleware() → handler
```

If CSRF is outside session, you may leak CSRF tokens to unauthenticated clients or skip auth checks.

### `SecurityHeadersMiddleware` and `CSRFMiddleware` are never auto-applied

Library principle: never enforce defaults consumers might disagree with. You must add them to your chain. For production, use `SecurityHeadersMiddlewareWithConfig` with `RecommendedCSP`/`RecommendedHSTS`.

## 5. Errors (the `errorfamily` rule)

### Banned: `errors.New` / `fmt.Errorf` (as error) / `errors.Join`

Enforced by `branching-flow errorfamily .` (must report 0). Inside this codebase, every error is built with the constructors of `github.com/larsartmann/go-error-family` (imported as `errorfamily`); `go-cqrs-lite/event/v4` re-exposes only the family constants (`event.Rejection`, `event.Conflict`, ...):

```go
return errorfamily.NewRejection("app.bad_input", "email is required")     // → HTTP 400
return errorfamily.NewConflict("app.duplicate", "email exists")           // → HTTP 409
return errorfamily.Wrapf(err, errorfamily.Classify(err), code, msg)       // preserve inner family
```

`fmt.Sprintf` is fine **when building a message string** (not an error object), e.g. formatting a 400 response body.

### Never force a family on dispatch errors

A dispatch error may carry a domain Rejection/Conflict. Forcing it to Transient would change the HTTP status and break clients. Use `errorfamily.Wrapf(err, errorfamily.Classify(err), code, msg)` to preserve the inner family.

### Preserve sentinel identity where `errors.Is` is relied upon

`errors.Is(err, ErrValidation)` is used in places (`ParseEmail`, `ImportUser.Validate`). Wrap `ErrValidation` as the cause with `errorfamily.WrapRejection(ErrValidation, ...)` — don't replace it.

## 6. CSRF specifics

### `CSRFConfig.Secure` and `HandlerConfig.Secure` use `*bool`

In usermgmt, `Secure` is `*bool` — nil defaults to true. To set false explicitly you must use a pointer:

```go
//doc:api-tour
Secure: new(bool),              // false
// or
sec := true
Secure: &sec,
```

The zero-value `HandlerConfig{}` is safe (defaults to secure).

### `CSRFConfig.TrustedProxies` for plain HTTP origins

`setPlaintextHTTPOrigin` auto-sets `Sec-Fetch-Site: same-origin` for plain HTTP only when the remote is loopback OR in `TrustedProxies`. Empty config logs a warning but allows it (back-compat). **Set `TrustedProxies` in production** to prevent CSRF bypass via origin-header stripping.

### nosurf custom header/field names

If you use custom `HeaderName`/`FieldName` in `CSRFConfig`, the library translates them to nosurf's defaults internally. Don't try to register them with nosurf directly.

### MaxBodySize defaults

When both `Config.MaxBodySize` and per-handler `WithMaxBodySize` are zero, `DefaultMaxBodySize` (10 MB) applies. Set one of them to enforce a different limit.

### nosurf token masking (testing CSRF-protected endpoints)

nosurf uses **token masking**: the cookie value is NOT the same as the valid header token. A masked token is derived from the cookie per-request. You can't just echo the cookie value as the CSRF header — it will fail validation.

For tests, use the `CSRFTestToken` helper:

```go
mw := cqrshtmx.Chain(
    cqrshtmx.CSRFMiddleware(cqrshtmx.CSRFConfig{Secure: false, SameSite: http.SameSiteLaxMode}),
    cqrshtmx.CSRFResponseHeaderMiddleware,
)

// Get a valid token for your POST:
token := cqrshtmx.CSRFTestToken(mw)

// Use it:
req := httptest.NewRequest("POST", "/", strings.NewReader(`{}`))
req.Header.Set("X-CSRF-Token", token)
// Also attach the CSRF cookie from a prior GET (standard httptest pattern)
```

## 7. usermgmt specifics

### `SQLEventStore.Close()` does NOT close the `*sql.DB`

The upstream store borrows the handle — you must close the DB yourself. Same for `SQLSessionStore`.

### MySQL is a supported event-store dialect, but the least exercised one

Corrected 2026-11-28: this section used to say the event store has no MySQL dialect. That was true from 3.0.0 (2026-06-22) until v4.6 (2026-08-01), and no module in this workspace requires `storage/v3` anymore. The pinned `storage/v4` ships the dialect, and `usermgmt` maps the `"mysql"` dialect to it (`dialectToUpstream` in `usermgmt/sql_event_store.go`; the MySQL setup lives in `usermgmt/mysql_setup.go`). Prefer Postgres or SQLite anyway: the normal suites, CI and the browser batteries run on those two, while MySQL is covered only by the `integration`-tagged testcontainers suite (`usermgmt/mysql_integration_test.go`, needs Docker).

### `OptimizeSQLiteDB` before creating stores

Call `usermgmt.OptimizeSQLiteDB(ctx, db)` **before** `NewSQLSessionStore` / `NewSQLEventStore`. It enables WAL + `synchronous=NORMAL` + busy_timeout. No-op on Postgres/MySQL. Opt-in.

### WebAuthn provider must be injected for passkey login

In v4, passkey auth requires importing `usermgmt/webauthn/v4` and injecting a `*webauthn.Provider` as `ServiceConfig.WebAuthn` (was `WebAuthnConfig` in v3). If nil, login endpoints can't function. For localhost: `RPID: "localhost"`, `RPOrigins: []string{"http://localhost:8080"}`. Same pattern applies to TOTP (`ServiceConfig.TOTP`) and OAuth2 (`ServiceConfig.OAuth2`) — see `docs/migrations/v3-to-v4.md`.

### `TokenPepper` is REQUIRED for bots

`Service.RegisterBot` / `ResolveBotByToken` need a `TokenPepper` set in `ServiceConfig`. Without it, bot registration panics or returns an error.

### Session stores, OAuth2 states, WebAuthn sessions are NOT event-sourced

These are ephemeral auth artifacts. Defaults are in-memory — for multi-instance deployments, implement `SessionStore` / `OAuth2StateStore` / `WebAuthnSessionStore` against Redis. The `Service.Stop()`/`Close()` methods manage their eviction goroutines.

### `Service.Close()` may not close the bus/store

In-memory `memory.NewMemoryStore()` and `watermill.NewEventBus()` may or may not implement `io.Closer`. `Close()` handles both via type assertion. If you provided your own store/bus, close them yourself if needed.

### `DeleteUser` revokes sessions

For security, deleting a user deletes their sessions. Don't expect a deleted user's session to remain valid.

### Email-based OAuth2 linking can surprise

A new OAuth2 provider with a matching email **links to the existing user** (not a new account). Multiple providers (Google + GitHub) can link to one user. `UnlinkExternalAccount` is rejected if it would leave 0 passkeys AND ≤1 external accounts (lockout prevention).

## 8. Realtime

### `Broadcaster.Unsubscribe` closes the channel

Never send on a channel after Unsubscribe. The read-loop pattern (`defer broadcaster.Unsubscribe(ch)`) is safe because the read loop exits when the channel closes.

### `Broadcaster.Close()` for graceful shutdown

Call `broadcaster.Close()` on server shutdown to close all subscriber channels at once. Without it, connected SSE clients get a connection reset on abrupt shutdown. After Close, Subscribe returns an already-closed channel and Broadcast is a no-op.

### Broadcasts are non-blocking

Slow consumers silently drop events. If you need guaranteed delivery, pair with idempotency + ACK so the client retries on reconnect.

### ACK is opt-in (`X-Command-Id` header)

Without the header, no ACK is broadcast and idempotency is a no-op. The frontend must generate and attach the ID for every mutation. See `adminui/assets/admin.js` for the reference client implementation.

### SSE replay needs monotonic event IDs

For `JournalSSEStore` replay to work, your events need ULID IDs the journal can order. The default event store provides these.

### Server-Timing header must be set before the body

Like all HTTP headers, `Server-Timing` is committed at first `WriteHeader`/`Write`. `MeasureServerTiming(ctx, "db")` with `defer` records at function return — which is AFTER the write for non-streaming handlers, so it misses the header. For a metric you want in the header, end its region before the write.

## 9. Testing & build tooling (contributor concerns)

The testing conventions (`bdd` type prefix, no `time.After`/`select`), the nix-based build commands (`nix run .#test`/`.#lint`/`.#coverage`), the `errorfamily` and coverage CI gates, and the LSP-vs-CLI discrepancy are all documented in the project's **AGENTS.md** under "Test Commands" and "Key Gotchas." They are contributor concerns, not consumer concerns — consult AGENTS.md directly when working inside this repo.

## 10. adminui

### The panel reads `*usermgmt.User` from context

Your session middleware must put it there. `usermgmt.NewSessionMiddleware` already does. If you roll your own session middleware, use `usermgmt.WithUser(ctx, u)`.

### `Mount` requires a trailing slash

`panel.Mount(mux, "/admin/")` — the standard mux requires the trailing slash for prefix matching. Use `"/"` to host at the site root.

### `ModeTenantAdmin` requires `TenantID`

`Config.TenantID` must be set when `Mode == ModeTenantAdmin`. Super-admin mode ignores it. Tenant-admin mode does NOT register `/users` or `/tenants` routes — they 404 by design (scoped panel).

### templ files are pre-compiled

`*_templ.go` is committed. Consumers import the generated files directly — they never run `templ generate`. Only contributors editing `.templ` run `templ generate` (CLI v0.3.x) in `adminui/`.

### The panel serves htmx.js internally

On Path C the panel registers its own htmx.js route (`adminui/assets.go`). **Do NOT** also register `htmx.ScriptHandler()` yourself — that creates a duplicate route. This is the Path A/B exception: only self-host htmx.js when you're NOT using adminui.
