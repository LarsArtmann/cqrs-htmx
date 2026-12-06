package htmx

import "net/http"

// LoadScope says whether a request renders a full page or a fragment, so a
// handler can decide which view to render and which data it has to load.
// It is the go-htmx `LoadScope` (github.com/larsartmann/go-htmx, scope.go):
// the two must stay identical, the parity test in this package pins them.
type LoadScope int

const (
	// ScopePage is a full-page render: load everything, including the
	// page-only data.
	ScopePage LoadScope = iota
	// ScopeFragment is a region or out-of-band render: page-only data is
	// skipped.
	ScopeFragment
)

// String names the scope for logs and test failure messages.
func (s LoadScope) String() string {
	if s == ScopeFragment {
		return "fragment"
	}

	return "page"
}

// LoadScopeFor derives the load scope from the request:
//
//   - a boosted navigation or a history restore is a page;
//   - a targeted HTMX request is a fragment;
//   - everything else is a page.
//
// Use it to pick a view. [RenderPartial] stays "HTMX and not a history
// restore", which includes boosted navigations, so a handler that renders a
// fragment for RenderPartial answers a boosted navigation without its page.
//
// The scope is the page-or-fragment half of the decision only; which fragment
// renders is up to the handler.
func LoadScopeFor(r *http.Request) LoadScope {
	if IsBoosted(r) || IsHistoryRestore(r) {
		return ScopePage
	}

	if RenderPartial(r) {
		return ScopeFragment
	}

	return ScopePage
}
