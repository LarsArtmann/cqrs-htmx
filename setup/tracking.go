package setup

import (
	"net/http"

	"github.com/larsartmann/cqrs-htmx/usermgmt/v4"
	cqrshtmx "github.com/larsartmann/cqrs-htmx/v4"
	errorfamily "github.com/larsartmann/go-error-family"
)

// mountTracking registers the browser-side client tracking endpoint and the
// embedded tracker script when [Config.TrackingSink] is set. The endpoint
// runs behind the session middleware (enrich-only: an anonymous visitor is
// still tracked, by device) and the root module's request enrichment, so
// every signal carries the user, the device key and a request ID the server
// observed. [cqrshtmx.TrackHandler] owns the rest of the posture: it refuses
// cross-site beacons and wrong methods before reading the body.
//
// In the DisableService shell the bundle has no service to authenticate
// against, so the chain is the enrichment alone.
func (b *Bundle) mountTracking(mux *http.ServeMux) {
	cfg := b.config
	if cfg.TrackingSink == nil {
		return
	}

	if cfg.TrackerScriptPath != "" && cfg.TrackerScriptPath != "-" {
		mux.Handle(cfg.TrackerScriptPath, cqrshtmx.TrackerScriptHandler())
	}

	mux.Handle(cfg.TrackPath, b.trackingChain()(cqrshtmx.TrackHandler(cfg.TrackingSink)))
}

// trackingChain composes the attribution chain for the tracking endpoint:
// session first (it puts the user on the context), then enrichment (it reads
// the user off the context and adds the request ID and the device key).
func (b *Bundle) trackingChain() func(http.Handler) http.Handler {
	enrich := cqrshtmx.ContextEnrichmentMiddleware(sessionUserID)
	if b.Service == nil {
		return enrich
	}

	session := b.SessionMiddleware()

	return func(next http.Handler) http.Handler {
		return session(enrich(next))
	}
}

// sessionUserID is the enrichment extractor: the user the bundle's session
// middleware put on the context, or an error for an anonymous request (the
// enrichment then leaves the user unset instead of inventing one).
func sessionUserID(r *http.Request) (cqrshtmx.UserID, error) {
	user, ok := usermgmt.UserFromContext(r.Context())
	if !ok || user == nil || user.ID.IsZero() {
		return cqrshtmx.UserID{}, errorfamily.NewRejection(
			"setup.no_session_user",
			"the request carries no authenticated user",
		)
	}

	return user.ID, nil
}

// TrackerScriptTag returns the script tag for the page head, pointing at the
// bundle's configured script path and endpoint. It returns "" when tracking
// is off or the script mount is "-" (the consumer hosts the script itself).
func (b *Bundle) TrackerScriptTag() string {
	cfg := b.config
	if cfg.TrackingSink == nil || cfg.TrackerScriptPath == "" || cfg.TrackerScriptPath == "-" {
		return ""
	}

	return cqrshtmx.TrackerScriptTag(cfg.TrackerScriptPath, cfg.TrackPath)
}

// trackingPostures manifests the tracking surface: the beacon endpoint is
// public (anonymous visitors are tracked by device; the handler refuses
// cross-site senders) and the tracker script is a static file.
func (b *Bundle) trackingPostures() []cqrshtmx.RoutePosture {
	cfg := b.config
	if cfg.TrackingSink == nil {
		return nil
	}

	rows := []cqrshtmx.RoutePosture{{
		Method:  http.MethodPost,
		Pattern: cfg.TrackPath,
		Posture: cqrshtmx.PosturePublic,
		Why: "client-tracking beacons: anonymous visitors are tracked by device, " +
			"signed-in ones by user — the handler refuses cross-site senders",
	}}

	if cfg.TrackerScriptPath != "" && cfg.TrackerScriptPath != "-" {
		rows = append(rows, cqrshtmx.RoutePosture{
			Method:  http.MethodGet,
			Pattern: cfg.TrackerScriptPath,
			Posture: cqrshtmx.PosturePublic,
			Why:     "static client-tracker script, no data",
		})
	}

	return rows
}
