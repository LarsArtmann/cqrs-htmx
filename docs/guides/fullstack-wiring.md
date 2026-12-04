# Full-Stack Wiring Guide

> How to compose all cqrs-htmx sub-modules into a single application using the `setup/v4` SDK module,
> and optionally integrate go-health-dashboard and samber-do-auditlog.

> Not sure the SDK is right for your app at all? Start with
> [setup vs hand-wiring](setup-vs-hand-wiring.md) — the honest decision tree
> (including when to skip the library entirely), then come back here.

## The One-Call SDK

The `setup/v4` module eliminates all wiring boilerplate. It creates shared stores, constructs the
`usermgmt.Service`, builds the admin/dashboard/login UI panels, and mounts everything with the
correct middleware ordering — in one import.

```go
package main

import (
    "context"
    "log"
    "os"
    "os/signal"
    "syscall"

    "github.com/larsartmann/cqrs-htmx/setup/v4"
    totp "github.com/larsartmann/cqrs-htmx/usermgmt/totp/v4"
)

func main() {
    ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
    defer stop()

    bundle, err := setup.New(setup.Config{
        Title:   "My App",
        TOTP:    totp.New(totp.Config{Issuer: "MyApp"}),
    })
    if err != nil { log.Fatal(err) }

    // Mount, serve with safe timeouts, drain gracefully, close.
    if err := bundle.Run(ctx, ":8080"); err != nil { log.Fatal(err) }
}
```

`Bundle.Run` applies `ReadHeaderTimeout` + `IdleTimeout` but no `WriteTimeout` —
the dashboard's SSE streams outlive any fixed write deadline. To add your own
routes next to the bundle's, compose a mux and use `Bundle.RunHandler`:

```go
mux := http.NewServeMux()
mux.HandleFunc("POST /orders", myOrdersHandler)
err := bundle.RunHandler(ctx, ":8080", bundle.Handler(mux))
```

### What you get

| Route          | Panel                                         | Auth                      |
| -------------- | --------------------------------------------- | ------------------------- |
| `/auth/*`      | Registration, login (TOTP/WebAuthn/OAuth2)    | Public (registration)     |
| `/admin/*`     | Admin dashboard (users, tenants, memberships) | Session + CSRF (401 else) |
| `/dashboard/*` | CQRS/ES observability (events, projections)   | Session gate (401 else)   |
| `/health`      | Readiness check (verifies projection health)  | Public                    |
| `/`            | Login page                                    | Public                    |

Custom `AdminPath`/`DashboardPath` values are passed to the panels as their
`BasePath`, so every internal link and HTMX target matches the mount location.
Paths are validated at `New`: colliding paths (or `/`, which belongs to the
login page) are rejected with a descriptive error instead of panicking at
Mount time.

The table is the default surface; setup also mounts opt-in routes from config.
`SyncPullPath` adds the ADR-0056 frontend-sync pull (session-gated,
cursor-based, payload-carrying) with the mandatory `SyncPullFilter` predicate,
plus the `/sync-client.js` and `/sync-worker.js` scripts beside it: the setup
README's [Frontend sync pull](../../setup/README.md#frontend-sync-pull) section
has the details, and `docs/guides/frontend-sync.md` the protocol.

### Customization

Every sub-component is exposed on the `Bundle` struct:

```go
bundle, _ := setup.New(setup.Config{Title: "My App", DisableDashboard: true})
defer bundle.Close()

// Access the Service for domain operations
user, err := bundle.Service.Register(ctx, email)

// Access the Auth handler to add custom routes
bundle.Auth.RegisterRoutes(mux)

// Add your own CQRS endpoints with shared middleware
app := cqrshtmx.MustNew(cqrshtmx.Config{Commands: cmdDisp})
mux.Handle("POST /orders",
    bundle.SessionMiddleware()(
        app.Command("CreateOrder", cqrshtmx.DecodeJSON(mapOrder)),
    ),
)
```

### Feature flags

Go zero-value (false) = **all panels enabled**. Set to `true` to disable:

```go
setup.Config{
    Title:            "API Only",
    DisableAdmin:     true,  // no admin panel
    DisableDashboard: true,  // no CQRS dashboard
    DisableLogin:     true,  // use your own login page
}
```

### Persistence

Defaults to in-memory (lost on restart). Provide your own stores for production:

```go
setup.Config{
    EventStore:  myEventStore,  // must implement event.SeekableJournal
    EventBus:    myEventBus,
    ReadModelDB: sqlDB,         // optional: enables SQL-backed read models
}
```

### Service source precedence (who builds the `usermgmt.Service`)

`setup.New` builds the service from exactly ONE of three sources. The
precedence is strict and conflicts fail fast at `New` — nothing is silently
ignored:

1. **`Config.Service`** — adopt a service YOU built (custom stores,
   SecurityHooks, MaxUsers, snapshotting, custom `AuditLog`). The bundle
   sources its shared infrastructure from the adopted service
   (`svc.Journal()` / `svc.EventBus()`), and lifecycle ownership stays with
   you: `Bundle.Close` does NOT close an adopted service.
2. **`Config.ServiceConfig`** — the escape hatch: the bundle still builds
   and owns the service, but from a full `*usermgmt.ServiceConfig` you pass
   verbatim (MaxUsers, TokenPepper, SecurityHooks, CheckpointStore,
   SnapshotConfig, SessionStore, Lockout, ...). One default is applied on
   top: a nil `ServiceConfig.AuditLog` gets the in-memory audit log.
   `Bundle.Close` closes a service built this way.
3. **Flattened fields** — the convenience path (`EventStore`, the auth
   provider fields, `SessionTTL`, `Logger`, ...). Use this until you hit a
   knob it cannot express, then switch to `ServiceConfig`.

Mutual exclusion: `Service` and `ServiceConfig` are mutually exclusive, and
either conflicts with the flattened service-construction fields
(`EventStore`, `EventBus`, `ReadModelDB`, `TOTP`, `WebAuthn`, `OAuth2`,
`SessionTTL`, `Logger`, `AsyncStartup`, `OnProjectionFailed`) — set those
inside `ServiceConfig` instead. UI-level fields (paths, colors,
`DashboardReadOnly`, `SSEPath`, ...) stay on `setup.Config` in all modes.

Because `ServiceConfig` is passed verbatim, any FUTURE
`usermgmt.ServiceConfig` capability reaches setup with zero setup-side
changes — do not file "expose X in setup.Config" requests; pass a
`ServiceConfig`.

### The HTTP-layer seams (what `ServiceConfig` does NOT cover)

The ServiceConfig-verbatim policy above covers the SERVICE layer. Three seams live
outside it, and the bundle exposes each of them directly (audit 2026-09):

**`Config.AuthHandlerConfig`** — `usermgmt.HandlerConfig` is an HTTP-layer
struct only the bundle constructs (the `/auth/*` handler has no setters), so
there is no verbatim form you could pass instead. This seam unlocks the six
per-group rate limiters, the cookie `Secure`/`SessionMaxAge` flags, the
handler `Timeout`, the OAuth2 redirect URLs, and the import/export
authorizer:

```go
bundle, err := setup.New(setup.Config{
    Title: "Hardened",
    AuthHandlerConfig: &usermgmt.HandlerConfig{
        WebAuthnRateLimit: usermgmt.RateLimitConfig{
            Enabled: true, MaxRequests: 10, Window: time.Minute,
        },
        OAuth2SuccessURL: "/welcome",
    },
})
```

An empty `CookieName` inside inherits `Config.CookieName` (the auth handler
must write the cookie the session middleware reads); a mismatch is rejected
at `New`. The value composes with all three service sources.

**`Config.Metrics` / `Config.Version`** — the go-appkit Prometheus surface
and `/version` build stamp, on the `RunWithAppkit` serve path only. `Run` /
`RunHandler` users mount their own metrics (see
`docs/guides/leveraging-go-cqrs-lite.md` §2.3).

**Machine endpoints** — `EventCatalogPath` / `ProjectionStatusPath` /
`DebugPath` mount the root module's JSON handlers, session-gated:

```go
bundle, err := setup.New(setup.Config{
    Title:                "Observable",
    EventCatalogPath:     "/events/catalog",
    ProjectionStatusPath: "/health/projections",
    DebugPath:            "/debug",
    LivePath:             "/health/live", // public liveness; HealthPath "-" opts readiness out
})
```

Plus `Config.RequestLogging` (structured access lines, composed outermost in
`Bundle.Middleware`) and `Config.SSEScriptPath` (the HTMX SSE extension at
`/sse.js` beside `SSEPath` — DataStarScriptPath symmetry).

## Manual Wiring (when you need full control)

If `setup/v4` doesn't fit your needs, wire modules individually. This is the full manual path:

```go
// 1. Shared stores
store := memorystorage.NewMemoryStore()
bus := watermill.NewEventBus()

// 2. User management
svc, err := usermgmt.NewService(usermgmt.ServiceConfig{
    EventStore: store,
    EventBus:   bus,
    AuditLog:   usermgmt.NewAuditLog(),
    TOTP:       totp.New(totp.Config{Issuer: "MyApp"}),
})

// 3. CQRS App
app := cqrshtmx.MustNew(cqrshtmx.Config{Commands: cmdDisp})

// 4. UI panels
admin, _ := adminui.New(adminui.Config{Service: svc, Title: "Admin"})
dash, _ := dashboardui.New(dashboardui.Config{
    EventSource: store, Journal: store.(event.Journal),
    EventBus: bus, ProjectionHost: svc.ProjectionHost(),
})
login, _ := loginpage.New(loginpage.Config{Service: svc, Title: "Sign In"})

// 5. Routes + middleware
mux := http.NewServeMux()
usermgmt.NewAuthHandler(svc).RegisterRoutes(mux)
login.Mount(mux, "/")
admin.Mount(mux, "/admin/")
dash.Mount(mux, "/dashboard/")

sessionMW := usermgmt.NewSessionMiddleware(svc, "session")
csrfMW := httputil.CSRFMiddleware(httputil.CSRFConfig{})
http.ListenAndServe(":8080", cqrshtmx.Chain(
    cqrshtmx.RecommendedSecurityMiddleware(),
)(mux))
```

### Middleware ordering rules

```
OUTER → INNER:
RecommendedSecurityMiddleware()    — security headers, per-request CSP nonce, panic recovery
  SessionMiddleware                — authenticate session cookie, inject *usermgmt.User
    CSRFMiddleware (mutations only) — validate CSRF token on POST/PUT/DELETE
      HTMXMiddleware                — detect HTMX requests
        your handler
```

Non-negotiable rules:

1. **Session OUTSIDE CSRF** — authenticate before checking CSRF.
2. **CSRF on mutations only** — GET (SSE, views) skips CSRF.
3. **Security OUTERMOST** — recovery catches panics from everything.

### HTML pages over several reads: the props seam (ADR-0068)

A page that needs more than one read (rows for the table, counts for the
badges, the navigation for the shell) is not a bigger query and not a second
query for the sidebar. It is one query set feeding one props struct, rendered
by a view set the request selects from:

```go
mux.Handle("GET /tenants", app.QuerySet(tenantsSet,
    cqrshtmx.Views(
        cqrshtmx.Region("#tenant-rows", tenantsRows),       // hx-get hx-target="#tenant-rows"
        cqrshtmx.Region("#tenant-search", tenantsSearch).Default(),
        cqrshtmx.Page(tenantsPage),                         // visit, hx-boost, history restore
        cqrshtmx.OOB("tenant-count", tenantCount),          // rides fragment responses
    ),
    cqrshtmx.OnLoadError(func(r *http.Request, rep cqrshtmx.LoadReport) {
        slog.Warn("tenants page degraded", "failures", len(rep.Failures))
    }),
))
```

The loaders run in parallel: `cqrshtmx.Load` takes any plain function (a
`svc.AllTenants()` call is one), `cqrshtmx.LoadQuery` adapts a dispatched
query, and `.PageOnly()` marks what a fragment swap cannot use. An `HX-Target`
that no region matches is refused before a single loader runs. Two invariants
carry the whole seam: a query never returns a templ component, and a component
never dispatches. The full contract, the cost table and the migration recipe
are in [`query-set-to-templ.md`](query-set-to-templ.md). The seam lands with
the next root tag (`v4.20.0`); until that tag exists only in-repo code can
call it.

### Route-split coexistence: HTMX and DataStar on one hub (ADR-0050)

HTMX and DataStar clients can consume the SAME domain events from separate
endpoints — one fan-out hub, two wire formats. This is the accepted strategy
(ADR-0050): route-split, not dual-mode handlers. The one-call SDK composes it
for you via `setup.Config.DataStarPath` (see below); the manual recipe is the
same wiring the flag performs:

```go
// Requires: setup bundle with SSEPath set (owns the hub + journal bridge).
//   go get github.com/larsartmann/cqrs-htmx/datastar/v4
//   go get github.com/larsartmann/go-datastar/broadcast

dsb := broadcast.NewBroadcasterFromHub(bundle.Broadcaster.Hub())

// Optional: map domain events to DataStar patches (fragment/signal patches).
bridge := ds.NewEventBridge(dsb)
bridge.Map("usermgmt.user.registered", func(e event.Event) (ds.Patch, error) {
    return ds.ElementsPatch("<tr><td>new user</td></tr>",
        ds.WithSelectorID("user-rows"), ds.WithModeAppend()), nil
})

mux.Handle("GET /datastar.js", ds.ScriptHandler()) // SDK script
// The events feed is 401 session-gated exactly like /sse — event metadata is
// not public data (ADR-0050). Wrap it in YOUR session gate, e.g. the same
// requireSession-style wrapper that guards your /sse mount:
mux.Handle("GET /ds/events", sessionGate(dsb))
```

Why route-split: HTMX partial HTML and DataStar patches are different
renderings of the same state — one route cannot serve both without doubling
its render/test surface. Separate endpoints on a shared hub keep the test
matrix linear, and one `Broadcast` reaches every client of either transport.

Details and tradeoffs (when NOT to share the hub, CORS posture, scoped
feeds): see `sse-and-datastar.md` and `datastar-integration.md`. The
contract test `integration_test/datastar_route_split_test.go` proves this
exact wiring compiles and delivers cross-transport.

### OpenAPI-first APIs: Huma v2 on the same pipeline (the `huma/v4` module)

HTMX and DataStar serve browsers; a typed JSON API is the third frontend shape,
and Huma v2 is the usual pick for it: it registers typed operations, validates
the request against the Go types, owns the status codes, and generates the
OpenAPI 3.1 document. Huma cannot mount an `http.HandlerFunc` — so
`App.Command`/`App.Query` (and the authorize → decode → validate → dispatch →
map-error pipeline inside them) were unreachable from an OpenAPI-first app.

`huma/v4` is the adapter. It runs the same stages inside a Huma handler and
answers failures with the same RFC 9457 problem document, while Huma keeps
decode, input validation, status codes and OpenAPI generation. It is a separate
module with its own `go.mod`, so the Huma dependency never enters the graph of a
consumer that does not import it.

```go
//   go get github.com/larsartmann/cqrs-htmx/huma/v4

import (
    huma "github.com/danielgtaylor/huma/v2"
    "github.com/danielgtaylor/huma/v2/adapters/humago"
    cqrsadapter "github.com/larsartmann/cqrs-htmx/huma/v4"
)

pipe, err := cqrsadapter.New(cqrsadapter.Config{
    Commands: cmdDisp,      // the dispatchers your endpoints already use
    Queries:  qryDisp,
    Checker:  svc.Authz(), // the SAME engine Authorize/AuthorizeIn ask — grants mean one thing
    Timeout:  5 * time.Second,
})
if err != nil { log.Fatal(err) }

api := humago.New(mux, huma.DefaultConfig("Visits API", "1.0.0"))

cqrsadapter.RegisterCommand(api, pipe,
    huma.Operation{OperationID: "create-visit", Method: "POST", Path: "/visits", DefaultStatus: 201},
    func(ctx context.Context, in *CreateVisitInput) (command.Command, error) {
        return newVisitCmd(in.Body.URL), nil
    },
    cqrsadapter.Authorize("visits", "create"),   // 401 anonymous, 403 denied, 503 engine down
    cqrsadapter.ValidateCommand(validateVisit),  // 400 + code cqrshtmx.validate.failed
)
```

Stage order is the route builder's: **authorize → build → validate → guard →
dispatch**. The options mirror `HandlerOption` (`Authorize`, `AuthorizeIn`,
`AuthorizeOn` = typed `AuthorizeRequest`, `RequireAuth`, `ValidateCommand`,
`Guard`, `WithTimeout`), and `pipe.Authorize`/`DispatchCommand`/`DispatchQuery`/
`MapError` are exported for handler shapes the helpers do not cover.

Identity reaches the pipeline the same way it does on the routes: mount
`app.Middleware()` (or your own enrichment) around the Huma handler so the
request context carries the user/actor/correlation IDs.

What it deliberately does not do: decode (Huma does), render (Huma writes the
typed output), HTMX headers (a JSON API has none), and the `BeforeDispatch`/
`AfterDispatch` hooks, which take an `*http.Request` a Huma handler never sees —
use Huma middleware for tracing and metrics there.

Details, the full option table and the error-document shape: `huma/README.md`.

## External Integrations (Optional)

### go-health + go-health-dashboard (the `health/v4` module)

Real-time health checks and dashboard with one check per projection
(live/stopped pass, drain transient, failed infrastructure — same semantics as
`cqrshtmx.ProjectionReadinessCheck`). Separate module so consumers who don't
need it pay zero dep cost. Available since the v4.8.0 family release.

```go
import (
    "github.com/larsartmann/cqrs-htmx/health/v4"
    gohealth "github.com/larsartmann/go-health"
    healthdashboard "github.com/larsartmann/go-health-dashboard"
)

probe, err := health.NewProbe(bundle.Service,
    gohealth.WithCriticalServices("user-read-model", "casbin-projection"),
    gohealth.WithRefreshInterval(5*time.Second), // drives the probe cache
)
if err != nil { log.Fatal(err) }
if err := probe.Start(ctx); err != nil { log.Fatal(err) } // starts the refresh cache
defer probe.Stop()

// go-health-dashboard UI (HTML / SSE / JSON via Accept negotiation).
// The dashboard serves the probe's CACHE — Start + a refresh interval are
// required for it to show live data.
dash := health.NewDashboard(probe, healthdashboard.WithTitle("Health"))
mux.Handle("/health-dashboard/", http.StripPrefix("/health-dashboard", dash))
```

Already inside a samber/do injector? Merge projection checks with your own
service checks: `gohealth.New(injector, gohealth.WithHealthRecorder(health.Recorder(svc)))` —
projection names win on collision.

### samber-do-auditlog (the `auditlog/v4` module)

DI lifecycle audit logging with a self-contained live HTML viewer (SSE updates,
JSON report API). Available since the v4.8.0 family release.

```go
import (
    cqrsauditlog "github.com/larsartmann/cqrs-htmx/auditlog/v4"
    auditlog "github.com/larsartmann/samber-do-auditlog"
    "github.com/larsartmann/samber-do-auditlog/live"
    "github.com/samber/do/v2"
)

setup, err := cqrsauditlog.WithAuditLog(
    auditlog.Config{MaxEvents: 10_000},
    live.Config{Prefix: "/auditlog"},
)
if err != nil { log.Fatal(err) }

injector := do.NewWithOpts(setup.Opts)
defer func() { _ = injector.Shutdown() }()

mux.Handle("/auditlog/", setup.Viewer) // live dashboard + JSON/SSE API
// setup.Plugin exposes reports/exports for programmatic access.
```

## See Also

- [Architecture review: module integration & composability](../architecture-understanding/2026-08-09_05-36_module-integration-composability.html)
- [setup vs hand-wiring: the decision tree](setup-vs-hand-wiring.md)
- [Production readiness checklist](production-readiness.md)
- [Middleware ordering rules](dispatch-middleware-ordering.md)
- [samber/do integration guide](leveraging-samber-do.md)
- [Huma v2 adapter README](../../huma/README.md)
- [Query set → props → view set (ADR-0068)](query-set-to-templ.md): one props struct behind a page, a region and its out-of-band fragments
- Examples: [admin-demo](../../examples/admin-demo/), [dashboard-demo](../../examples/dashboard-demo/)
