package cqrshtmx

import (
	"net/http"

	"github.com/larsartmann/cqrs-htmx/v4/htmx"
)

// HTMXRedirect issues an HTMX-aware redirect: HX-Redirect for HTMX requests
// (so the browser replaces the page without a full navigation round-trip), or
// a standard 303 See Other for normal navigation. The path should already be
// sanitized via [SafeRedirectPath] when it originates from user-controlled
// input.
func HTMXRedirect(w http.ResponseWriter, r *http.Request, path string) {
	if htmx.IsRequest(r) {
		w.Header().Set("Hx-Redirect", path)
		w.WriteHeader(http.StatusOK)

		return
	}

	http.Redirect(
		w,
		r,
		path,
		http.StatusSeeOther,
	)
}

// SafeRedirectPath returns path when it is a safe same-origin redirect target
// and "/" otherwise. It applies the rule [Response.Redirect] uses
// (sanitizeRedirectURL): path starts with "/" but not with "//", contains no
// backslash anywhere, parses without a scheme, a host or an opaque part and
// does not escape the root. A safe target comes back unchanged, its query
// string included. Backslashes and control characters are rejected because
// browsers drop or reinterpret them before parsing (WHATWG URL parsing
// treats "\" as "/" in special schemes and removes tabs and newlines), which
// would turn the target into another origin.
func SafeRedirectPath(path string) string {
	if target, safe := sanitizeRedirectURL(path); safe {
		return target
	}

	return "/"
}
