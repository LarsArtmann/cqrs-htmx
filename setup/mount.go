package setup

import (
	"net/http"

	"github.com/larsartmann/cqrs-htmx/datastar/v4"
	cqrshtmx "github.com/larsartmann/cqrs-htmx/v4"
	"github.com/larsartmann/cqrs-htmx/v4/htmx"
)

// Mount registers all UI routes on the mux with the correct middleware ordering.
//
// Route layout (defaults):
//
//	/auth/*         — registration, login, logout, me (public)
//	/admin/*        — admin panel (behind session + CSRF)
//	/dashboard/*    — CQRS observability dashboard (behind session)
//	/sse            — shared SSE event feed (behind session; only when SSEPath is set)
//	/ds/events      — DataStar SSE feed (behind session; only when DataStarPath is set)
//	/datastar.js    — DataStar SDK script (only when DataStarPath is set and
//	                  DataStarScriptPath is not "-")
//	/health         — readiness check (public)
//	/               — login page (public)
//
// Opt-in mounts (nothing mounts while the Config path is empty):
//
//	SSEScriptPath:        HTMX SSE extension script beside /sse (public; "-" off)
//	SyncPullPath:         frontend-sync pull over the shared journal
//	                      (session-gated; SyncPullFilter is required)
//	SyncClientPath:       offline-sync tab client script (public; served beside
//	                      the pull, "/sync-client.js" by default; "-" off)
//	SyncWorkerPath:       offline-sync SharedWorker script (public; served beside
//	                      the pull, "/sync-worker.js" by default; "-" off)
//	EventCatalogPath:     session-gated JSON event catalog
//	ProjectionStatusPath: session-gated JSON projection statuses
//	DebugPath:            session-gated JSON build metadata
//	DocsPath:             the consumer's own documentation surface from
//	                      DocsHandler, session-gated
//	LivePath:             public liveness probe (always-200 while serving)
//
// Only enabled panels (per Config.Disable* flags) are mounted.
//
// The middleware ordering follows the documented pattern:
//
//	RecommendedSecurityMiddleware (outer — applied via [Bundle.Middleware] or [Bundle.Handler])
//	  └─ SessionMiddleware
//	       └─ CSRFMiddleware (mutations only)
//	            └─ handler
//
// For custom endpoints, use [Bundle.SessionMiddleware] directly.
func (b *Bundle) Mount(mux *http.ServeMux) {
	cfg := b.config

	// Auth routes (register, webauthn, logout, me) — public (no session needed for registration).
	// No CSRF middleware here, deliberately: the login/registration ceremonies are
	// unauthenticated (CSRF attacks ambient cookie authority, which they do not
	// ride), and the cookie-authed mutations (logout, credential deletion) are
	// guarded by the session cookie's SameSite=Strict flag. The admin panel's
	// form mutations, by contrast, take the token dance — see README "Why the
	// /auth/* mutations carry no CSRF token".
	if b.Auth != nil {
		b.Auth.RegisterRoutes(mux)
	}

	// Login page — public (it IS the login page).
	if b.Login != nil {
		b.Login.Mount(mux, "/")
	}

	// Admin panel — behind session + CSRF.
	// Security middleware (headers, nonce, recovery) is applied at the bundle level
	// via [Bundle.Middleware] or [Bundle.Handler], not duplicated per-panel.
	if b.Admin != nil {
		sessionMW := b.SessionMiddleware()
		csrfMW := b.CSRFMiddleware()

		mux.Handle(
			cfg.AdminPath,
			sessionMW(csrfMW(http.StripPrefix(
				trimTrailingSlash(cfg.AdminPath), b.Admin.Handler(),
			))),
		)
	}

	// CQRS dashboard — behind an authenticated session. The dashboard renders
	// event payloads and stream IDs, so it must never be public: the session
	// middleware only enriches the context, it does not block, so an explicit
	// requireSession gate is applied (401, mirroring the admin panel's behavior).
	// A custom [Config.DashboardAuthorizer] can refine access further.
	// No CSRF: the dashboard is read-only by default. If you enable write mode
	// (Config.DashboardReadOnly = false), add CSRF yourself.
	if b.Dashboard != nil {
		sessionMW := b.SessionMiddleware()

		mux.Handle(
			cfg.DashboardPath,
			sessionMW(RequireSession(http.StripPrefix(
				trimTrailingSlash(cfg.DashboardPath), b.Dashboard.Handler(),
			))),
		)
	}

	b.mountEventFeeds(mux)

	// Frontend-sync pull — opt-in (Config.SyncPullPath); mounts nothing when off.
	b.mountSyncPull(mux)

	// Machine endpoints — opt-in (Config paths), session-gated JSON surfaces
	// for monitors and runbooks (the /sse 401 precedent).
	b.mountMachineEndpoints(mux)

	// Health check (readiness) — public, no auth. "-" opts out entirely for
	// consumers whose own health stack owns probing.
	if cfg.HealthPath != "" && cfg.HealthPath != "-" {
		mux.Handle(cfg.HealthPath, b.healthHandler())
	}

	// Liveness — public, always-200 while the process serves. Opt-in via
	// LivePath; distinct from HealthPath (readiness) so a draining journal
	// never triggers an orchestrator restart loop.
	if cfg.LivePath != "" {
		mux.HandleFunc(cfg.LivePath, cqrshtmx.ReadinessHandler())
	}
}

// mountEventFeeds registers the two real-time feeds and their SDK scripts,
// both fanning out from the one shared hub (ADR-0050). The feeds are behind
// the session gate (event metadata is not public data); the script mounts
// are static JS files — public, no session needed.
func (b *Bundle) mountEventFeeds(mux *http.ServeMux) {
	cfg := b.config

	// Shared SSE endpoint. Guarded by SSEPath (not Broadcaster): the hub also
	// exists when only DataStarPath is set, and no /sse route mounts then.
	if b.Broadcaster != nil && cfg.SSEPath != "" {
		if cfg.SSEScriptPath != "" && cfg.SSEScriptPath != "-" {
			mux.Handle(cfg.SSEScriptPath, htmx.ExtensionHandler(htmx.ExtSSE))
		}

		mux.Handle(cfg.SSEPath, b.sseHandler())
	}

	if b.DataStarBroadcaster != nil {
		if cfg.DataStarScriptPath != "" && cfg.DataStarScriptPath != "-" {
			mux.Handle(cfg.DataStarScriptPath, datastar.ScriptHandler())
		}

		mux.Handle(cfg.DataStarPath, b.datastarHandler())
	}
}

// bundleReadinessChecks composes the readiness check set: projection drain
// gate, shared-hub check, then consumer checks ([Config.HealthChecks]) — the
// ONE composition used by both the mounted readiness handler and appkit's
// ReadyCheck, so RunWithAppkit cannot silently drop consumer checks or the
// hub check the way a projection-only adapter did.
func (b *Bundle) bundleReadinessChecks() []cqrshtmx.NamedCheck {
	checks := make([]cqrshtmx.NamedCheck, 0, 2+len(b.config.HealthChecks))

	if b.Service != nil {
		checks = append(checks, cqrshtmx.ProjectionReadinessCheck(b.Service))
	}

	if b.Broadcaster != nil {
		checks = append(checks, cqrshtmx.HubReadinessCheck(b.Broadcaster))
	}

	return append(checks, b.config.HealthChecks...)
}

// healthHandler builds a readiness check handler that verifies all projection
// workers have caught up and none have failed. It returns 503 while any
// projection is still draining its initial journal backlog (essential for
// async startup — see Config.AsyncStartup), and 200 once every worker reaches
// "live" state. If the service is nil (should not happen in normal usage), it
// returns a simple 200 OK.
//
// [Config.HealthChecks] entries append AFTER the built-ins, so consumers keep
// ONE probe surface: their own checks (with per-check Timeout) report in the
// same response body and can flip it to 503 exactly like the built-ins.
func (b *Bundle) healthHandler() http.HandlerFunc {
	checks := b.bundleReadinessChecks()

	if len(checks) == 0 {
		return cqrshtmx.ReadinessHandler()
	}

	return cqrshtmx.ReadinessHandler(checks...)
}
