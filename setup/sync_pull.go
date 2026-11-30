package setup

import (
	"net/http"

	cqrshtmx "github.com/larsartmann/cqrs-htmx/v4"
	"github.com/larsartmann/go-cqrs-lite/event/v4"
	errorfamily "github.com/larsartmann/go-error-family"
)

// attachSyncPull builds the read half of the frontend sync protocol
// (ADR-0056) when [Config.SyncPullPath] is set: a cursor-based pull over the
// shared journal, filtered by the consumer's permission predicate. The shared
// store must be an event.Journal — the same capability the SSE replay needs;
// a store without it is rejected here so New fails instead of mounting a
// half-working endpoint.
func (b *Bundle) attachSyncPull() error {
	if b.config.SyncPullPath == "" {
		return nil
	}

	journal, ok := b.Stores.EventStore.(event.Journal)
	if !ok || journal == nil {
		return errorfamily.NewRejection(
			"setup.sync_pull_requires_journal",
			"SyncPullPath needs an event store that implements event.Journal — the store on this bundle cannot replay history",
		)
	}

	b.syncPull = cqrshtmx.SyncPullHandler(
		journal,
		cqrshtmx.WithSyncPullFilter(b.config.SyncPullFilter),
		cqrshtmx.WithSyncPullBackendID(b.config.SyncBackendID),
	)

	return nil
}

// mountSyncPull registers the sync pull (session-gated: it streams event
// payloads) and the two embedded offline-sync scripts (static files, public).
func (b *Bundle) mountSyncPull(mux *http.ServeMux) {
	cfg := b.config
	if cfg.SyncPullPath == "" {
		return
	}

	if cfg.SyncClientPath != "" && cfg.SyncClientPath != "-" {
		mux.Handle(cfg.SyncClientPath, cqrshtmx.SyncClientHandler())
	}

	if cfg.SyncWorkerPath != "" && cfg.SyncWorkerPath != "-" {
		mux.Handle(cfg.SyncWorkerPath, cqrshtmx.SyncWorkerHandler())
	}

	sessionMW := b.SessionMiddleware()
	mux.Handle(cfg.SyncPullPath, sessionMW(RequireSession(b.syncPull)))
}

// SyncClientScriptTag returns the script tag for the offline-sync tab client,
// or "" when SyncPullPath is unset or the client script mount is "-".
func (b *Bundle) SyncClientScriptTag() string {
	cfg := b.config
	if cfg.SyncPullPath == "" || cfg.SyncClientPath == "" || cfg.SyncClientPath == "-" {
		return ""
	}

	return cqrshtmx.SyncClientScriptTag(cfg.SyncClientPath)
}

// syncPullPostures manifests the sync pull (session-gated: it carries event
// payloads) and its two static scripts.
func (b *Bundle) syncPullPostures() []cqrshtmx.RoutePosture {
	cfg := b.config
	if cfg.SyncPullPath == "" {
		return nil
	}

	rows := []cqrshtmx.RoutePosture{{
		Method:  http.MethodGet,
		Pattern: cfg.SyncPullPath,
		Posture: cqrshtmx.PostureAuthenticated,
		Why:     "the sync pull streams event payloads — session-gated and filtered by the configured SyncPullFilter",
	}}

	for _, script := range []struct{ path, what string }{
		{cfg.SyncClientPath, "offline-sync client script"},
		{cfg.SyncWorkerPath, "offline-sync worker script"},
	} {
		if script.path != "" && script.path != "-" {
			rows = append(rows, cqrshtmx.RoutePosture{
				Method:  http.MethodGet,
				Pattern: script.path,
				Posture: cqrshtmx.PosturePublic,
				Why:     "static " + script.what + ", no data",
			})
		}
	}

	return rows
}
