package adminui

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"log/slog"
	"net/http"

	"github.com/a-h/templ"
	cqrshtmx "github.com/larsartmann/cqrs-htmx/v4"
	"github.com/larsartmann/cqrs-htmx/v4/htmx"
)

// setHTMLNoStoreHeaders sets Content-Type and Cache-Control for HTML responses
// that must never be cached. Shared by renderPage and renderPartial.
func setHTMLNoStoreHeaders(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
}

// renderPage writes a full templ component (a page) as HTML.
func renderPage(w http.ResponseWriter, r *http.Request, c templ.Component) {
	renderHTML(w, r, "adminui: render page", c)
}

// renderPartial writes a templ fragment for an HTMX swap (no full document).
// A render failure must answer non-200: htmx treats 200 as success and would
// swap a truncated fragment into the DOM silently, so the error path mirrors
// renderPage's explicit 500.
func renderPartial(w http.ResponseWriter, r *http.Request, c templ.Component) {
	renderHTML(w, r, "adminui: render partial", c)
}

// renderHTML writes one templ component as a no-store HTML response. A render
// failure is logged under logMsg and answered with an explicit 500.
func renderHTML(w http.ResponseWriter, r *http.Request, logMsg string, c templ.Component) {
	setHTMLNoStoreHeaders(w)
	if err := c.Render(r.Context(), w); err != nil {
		slog.ErrorContext(r.Context(), logMsg, "error", err)
		http.Error(w, "render error", http.StatusInternalServerError)
	}
}

// toastDetail is the payload dispatched as the adminui:toast HTMX trigger event.
// Aliased to the shared cqrshtmx.ToastDetail so the wire shape is identical to
// dashboardui's.
type toastDetail = cqrshtmx.ToastDetail

// triggerToast queues a toast on the client by setting the HX-Trigger header.
// kind is "" (default), "ok", or "err".
func triggerToast(w http.ResponseWriter, kind, message string) {
	detail, err := json.Marshal(toastDetail{Message: message, Kind: kind})
	if err != nil {
		return // unreachable: marshaling a static struct never fails
	}
	// Preserve any existing trigger events (other HX-Trigger entries).
	triggers := map[string]jsontext.Value{}
	if h := w.Header().Get("Hx-Trigger"); h != "" {
		_ = json.Unmarshal([]byte(h), &triggers) // best-effort merge
	}
	triggers["adminui:toast"] = detail
	merged, err := json.Marshal(triggers)
	if err != nil {
		return
	}
	w.Header().Set("Hx-Trigger", string(merged))
}

// redirect issues an HTMX-aware redirect: HX-Redirect for HTMX requests, a
// redirect issues an HTMX-aware redirect: HX-Redirect for HTMX requests, a
// standard 303 for normal navigation. The target must be a same-origin path:
// safeRedirect rejects anything that is not root-relative, preventing open-
// redirect attacks even when the path is derived from user-controlled input
// (e.g. a tenant id taken from the URL).
func redirect(w http.ResponseWriter, r *http.Request, path string) {
	cqrshtmx.HTMXRedirect(w, r, cqrshtmx.SafeRedirectPath(path))
}

// safeRedirectPath delegates to the shared cqrshtmx.SafeRedirectPath.
func safeRedirectPath(path string) string {
	return cqrshtmx.SafeRedirectPath(path)
}

// wantsFragment reports whether a request wants a bare fragment instead of a
// page: a targeted HTMX request does, a boosted navigation does not (hx-boost
// swaps the whole body and needs the page, although htmx.RenderPartial is
// true for it). The list pages decide with it, so a consumer shell that
// wraps the panel in hx-boost keeps its frame (see [Config.Layout]).
func wantsFragment(r *http.Request) bool {
	return htmx.RenderPartial(r) && !htmx.IsBoosted(r)
}
