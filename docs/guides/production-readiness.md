# Production Readiness Guide

> A single checklist for taking a cqrs-htmx application to production.
>
> **Audience:** developers preparing to deploy cqrs-htmx-based apps. Each item links to the detailed guide or example.

---

## What "Production-Ready" Means

A production cqrs-htmx app must handle: transient failures (retry), cascading failures (circuit breaker), observability (tracing + metrics), security (CSRF + signing + encryption), and operational recovery (projection rebuild, DLQ replay). This guide links every hardening topic.

## The Production Hardening Stack

```mermaid
graph TD
    subgraph "HTTP Layer"
        CSRF[CSRF Middleware]
        SEC[Security Headers]
        REC[Recovery Middleware]
    end

    subgraph "Dispatch Layer"
        DREC[CommandRecovery]
        DRET[CommandRetry]
        DCB[CommandCircuitBreaker]
        DTR[CommandTracing]
        DMT[CommandMetrics]
        DLG[CommandLogging]
    end

    subgraph "Event Store"
        SIGN[Event Signing]
        ENC[Event Encryption]
        SNAP[Snapshots]
    end

    subgraph "Operations"
        PROJ[Projection Health]
        DLQ[Dead Letter Queue]
        CATALOG[Event Catalog]
        REBUILD[Projection Rebuild]
    end

    CSRF --> REC
    SEC --> REC
    REC --> DREC
    DREC --> DCB
    DCB --> DRET
    DRET --> DTR
    DTR --> DMT
    DMT --> DLG
```

## Checklist

### 1. Dispatch Resilience

- [ ] **Wire recovery middleware** — `middleware.CommandRecovery()` prevents panics from crashing requests
- [ ] **Wire retry middleware** — `middleware.CommandRetry(middleware.DefaultRetryConfig())` handles transient (503-class) failures
- [ ] **Wire circuit breaker** — `middleware.CommandCircuitBreaker(middleware.DefaultCircuitBreakerConfig())` stops cascading failures
- [ ] **Check middleware ordering** — see [Dispatch Middleware Ordering](dispatch-middleware-ordering.md)
- [ ] **Runnable proof** — `examples/middleware-demo/` shows the full stack working

### 2. Observability

- [ ] **OTel tracing** — `cqrsotel.Setup()` + `middleware.CommandTracing(tracer)` for per-command spans
- [ ] **Prometheus metrics** — `cqrsprom.Setup()` + `middleware.CommandTypedMetrics(recorder)` for `/metrics`
- [ ] **Override global meter provider** — `otel.SetMeterProvider(promProvider.AsMeterProvider())` so metrics export to Prometheus
- [ ] **Runnable proof** — `examples/observability-demo/` shows the full observability stack
- [ ] **See** [leveraging-go-cqrs-lite](leveraging-go-cqrs-lite.md) §2

### 3. Event Security

- [ ] **Event signing** — `signing.SignMiddleware(signer)` on publish, `signing.VerifyMiddleware(verifier)` on handle (HMAC-SHA256 or Ed25519)
- [ ] **Event encryption** — `encryption.NewEncryptedStore(store, cipher)` for at-rest encryption (AES-256-GCM)
- [ ] **See** [leveraging-go-cqrs-lite](leveraging-go-cqrs-lite.md) §4 and `integration_test/signing_encryption_test.go`

### 4. CSRF Protection

- [ ] **Wire CSRF middleware** — `httputil.CSRFMiddleware(httputil.CSRFConfig{})` (opt-in, not enforced by default). The `cqrshtmx.CSRF*` aliases are deprecated re-exports over httputil.
- [ ] **Ordering** — `Chain(httputil.CSRFMiddleware(...), HTMXMiddleware, app.Middleware())` — CSRF first
- [ ] **See** `docs/guides/csrf-trusted-proxies.md` and `docs/guides/leveraging-httputil.md` (re-export migration table)

### 5. Projection Health

- [ ] **Monitor projection lag** — `cqrshtmx.ProjectionStatusHandler(provider)` serves live projection status
- [ ] **Wire DLQ** — projectionhost's dead-letter queue captures failed events for replay. The usermgmt default is already durable when the event store is SQLite-dialect (`durableDeadLetterStore` puts `projection_dead_letters` on the same database — poison entries survive restarts); in-memory deployments and postgres/mysql dialects keep the in-memory store (go-cqrs-lite ships no dialect-correct SQL DLQ for them at the pinned version — override with `projectionhost.WithDeadLetterStore` if you need durability there)
- [ ] **See** `docs/guides/projection-health-monitoring.md`

### 6. Operational Recovery

- [ ] **Projection rebuild** — `svc.RebuildProjection(ctx, name)` stops host, resets, replays journal
- [ ] **See** `docs/guides/rebuild-projection-runbook.md` and `docs/guides/event-replay-and-rebuild.md`

### 7. Performance (Optional)

- [ ] **Decider state cache** — `decider.WithStateCache[State](decider.NewStateCache(256))` eliminates full event replay on every `Execute`
- [ ] **Snapshots** — `SnapshotConfig{Store, Codec, Strategy}` for large aggregates (opt-in, v4.2.x+)
- [ ] **See** ROADMAP.md "Perf" section for evaluation details

### 8. Documentation

- [ ] **Event catalog** — `eventcatalog.Handler(catalog)` serves immutable event schemas
- [ ] **API docs** — `openapi.OpenAPISpecHandler(spec)` or `catalog/v4/docserver` for OpenAPI/AsyncAPI
- [ ] **See** `docs/guides/event-catalog-guide.md`

### 9. systemd Readiness Signals (setup + RunWithAppkit)

- [ ] **Serve with `RunWithAppkit`** — it is the production drain path: `/health/ready` flips to 503 the moment shutdown begins, waits `DrainDelay` (2s default), then stops accepting and drains (see `setup/README.md` § Drain posture)
- [ ] **Wire `Type=notify` + the three hook seams** — `Config.AppkitStartHooks` (post-listen, pre-serve), `Config.AppkitDrainHooks` (at the readiness flip, before the listener closes), and `Config.AppkitShutdownHooks` (after connections release, before the bundle closes stores/projections/SSE)

```go
import "github.com/coreos/go-systemd/v22/daemon"

bundle := setup.MustNew(setup.Config{
    // ...
    AppkitStartHooks: []appkit.Hook{func(context.Context) error {
        _, _ = daemon.SdNotify(false, daemon.SdNotifyReady) // READY=1: port bound, about to serve
        return nil
    }},
    AppkitDrainHooks: []appkit.Hook{func(context.Context) error {
        _, _ = daemon.SdNotify(false, daemon.SdNotifyStopping) // STOPPING=1: readiness flipped, draining
        return nil
    }},
    AppkitShutdownHooks: []appkit.Hook{func(ctx context.Context) error {
        return otelProvider.Shutdown(ctx) // flush spans while stores/projections are still live
    }},
})
```

- [ ] **Ordering guarantee (pinned by test)** — start hooks run before the first accepted request, drain hooks before the listener closes, shutdown hooks before `Bundle.Close()`
- [ ] **See** `setup/README.md` § Drain posture and the `appkit.ServiceConfig` hook contracts

### 10. CSP and Library Inline Styles

- [ ] **Know the one sanctioned inline-style exemption** — templ-components' auto-fit Grid emits `style="--tc-grid-min:190px;"` (a custom-property declaration for the responsive column floor; the library's documented inline-style exemption, same shape as the chart/heatmap width properties). Under a nonce CSP (`httputil.Nonce`), the browser blocks it and every console-error guard reddens on the FIRST grid page.
- [ ] **Grant the carve-out with `'unsafe-hashes'`, never `'unsafe-inline'`** — hash the exact attribute string and allow only it: append `'unsafe-hashes' 'sha256-<hash>'` to your `style-src`. Compute the hash at RUNTIME from the library's constant (`tcAutoFitGridStyle` in setup-demo's `main.go`) so an upstream width change fails LOUDLY in your console guard instead of silently carrying a stale allowance. Identify WHICH inline style a CSP error blocks by base64-SHA-256-matching: `printf '%s' "<style-value>" | openssl dgst -sha256 -binary | base64` — compare against the hash in the browser's console message (semicolons count: the value includes the trailing `;`, no trailing space).
- [ ] **Set the `adminui.Config.CSPBuilder` knob — before anything hand-rebuilt** — a panel mount needing the carve-out passes a builder and touches no middleware: the panel's own `Middleware()` then serves recovery + security headers + nonce with YOUR policy, a custom builder changes only the CSP header (every other baseline header stays byte-identical), and `nil` (the default) keeps the recommended policy. admin-demo's `gridCarveOutCSP` computes the hash at RUNTIME from the library constant (`tcAutoFitGridStyle`), as the carve-out bullet requires:

    ```go
    panel, err := adminui.New(adminui.Config{
        Service:    svc,
        CSPBuilder: gridCarveOutCSP(), // 'unsafe-hashes' + the runtime-computed sha256
    })
    ```

- [ ] **Legacy fallback: own the security layer where the knob cannot reach** — surfaces mounted outside `adminui.Config` (a `setup.Config` bundle's own middleware, a chain you assemble) take the same builder through one call, `cqrshtmx.RecommendedSecurityMiddlewareWithCSP(yourCSP)`; setup-demo's `gridCarveOutCSP` is the working reference. Modules pinned before root v4.19.0 rebuild the stack by hand: `setup.Config{DisableSecurityMiddleware: true, ExtraMiddleware: [...]}` with the three recommended entries (recovery, security headers, nonce-with-your-CSP-builder). Admin surfaces mounting the same grids need the same carve-out either way (the library attribute fires under ANY nonce CSP, and no gate collects console errors outside the e2e battery).
- [ ] **Keep a console-error guard in your browser tests** — the battery's console guard is what turns an upstream inline-style change into a red test instead of a silent visitor-facing console error.

## Quick-Start Template

```go
func main() {
    // 1. Observability
    otelProvider, _ := cqrsotel.Setup(
        cqrsotel.WithService("my-app", "1.0.0", "local"),
        cqrsotel.WithStdoutExporter(os.Stdout),
    )
    defer otelProvider.Shutdown(context.Background())

    promProvider, _ := cqrsprom.Setup(cqrsprom.WithViews(cqrsotel.NewCQRSViews()...))
    defer promProvider.Shutdown(context.Background())
    otel.SetMeterProvider(promProvider.AsMeterProvider())

    tracer := cqrsotel.NewTracer("my-app")
    meter := cqrsotel.NewMeter("my-app")
    recorder, _ := middleware.NewOTelMetricsRecorder(meter)

    // 2. Dispatch middleware (ordered outer-to-inner)
    cmdDisp := command.NewDispatcher()
    cmdDisp.Use(middleware.CommandRecovery())
    cmdDisp.Use(middleware.CommandCircuitBreaker(middleware.DefaultCircuitBreakerConfig()))
    cmdDisp.Use(middleware.CommandRetry(middleware.DefaultRetryConfig(), middleware.WithLogger(logger)))
    cmdDisp.Use(middleware.CommandTracing(tracer))
    cmdDisp.Use(middleware.CommandTypedMetrics(recorder))
    cmdDisp.Use(middleware.CommandLogging(logger))

    // 3. Build app
    app := cqrshtmx.MustNew(cqrshtmx.Config{Commands: cmdDisp})

    // 4. HTTP middleware stack
    mux := http.NewServeMux()
    mux.Handle("GET /metrics", promProvider.Handler())
    // ...your routes...

    handler := cqrshtmx.Chain(
        cqrshtmx.RecoveryMiddleware,
        httputil.SecurityHeaders(httputil.DefaultSecurityHeadersConfig()),
        httputil.CSRFMiddleware(httputil.CSRFConfig{}),
    )(mux)

    http.ListenAndServe(":8080", handler)
}
```

## See also

- [Leveraging go-cqrs-lite](leveraging-go-cqrs-lite.md) — full adoption map
- [Dispatch Middleware Ordering](dispatch-middleware-ordering.md) — correct middleware stacking
- `examples/middleware-demo/` — resilience middleware proof
- `examples/observability-demo/` — tracing + metrics proof
