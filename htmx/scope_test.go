package htmx_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/larsartmann/cqrs-htmx/v4/htmx"
)

func TestLoadScopeFor(t *testing.T) {
	tests := []struct {
		name    string
		headers map[string]string
		want    htmx.LoadScope
	}{
		{
			name: "browser GET is a page",
			want: htmx.ScopePage,
		},
		{
			name: "targeted HTMX request is a fragment",
			headers: map[string]string{
				htmx.HeaderRequest: htmx.HeaderTrue,
				htmx.HeaderTarget:  "#items",
			},
			want: htmx.ScopeFragment,
		},
		{
			name: "boosted navigation is a page",
			headers: map[string]string{
				htmx.HeaderRequest: htmx.HeaderTrue,
				htmx.HeaderBoosted: htmx.HeaderTrue,
				htmx.HeaderTarget:  "#items",
			},
			want: htmx.ScopePage,
		},
		{
			name: "history restore is a page",
			headers: map[string]string{
				htmx.HeaderRequest:        htmx.HeaderTrue,
				htmx.HeaderHistoryRestore: htmx.HeaderTrue,
			},
			want: htmx.ScopePage,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/items/42", nil)
			for name, value := range tt.headers {
				req.Header.Set(name, value)
			}

			if got := htmx.LoadScopeFor(req); got != tt.want {
				t.Fatalf("LoadScopeFor = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestLoadScopeForReadsTheParsedContext pins the middleware path: when
// HTMXMiddleware stored a parsed Request in the context, the scope comes from
// that value, not from the headers.
func TestLoadScopeForReadsTheParsedContext(t *testing.T) {
	boosted := httptest.NewRequest(http.MethodGet, "/items/42", nil)

	boosted = boosted.WithContext(htmx.WithRequest(
		boosted.Context(),
		&htmx.Request{IsHTMX: true, IsBoosted: true},
	))
	if got := htmx.LoadScopeFor(boosted); got != htmx.ScopePage {
		t.Fatalf("LoadScopeFor(boosted context) = %v, want %v", got, htmx.ScopePage)
	}

	targeted := httptest.NewRequest(http.MethodGet, "/items/42", nil)

	targeted = targeted.WithContext(htmx.WithRequest(
		targeted.Context(),
		&htmx.Request{IsHTMX: true, Target: "#items"},
	))
	if got := htmx.LoadScopeFor(targeted); got != htmx.ScopeFragment {
		t.Fatalf("LoadScopeFor(targeted context) = %v, want %v", got, htmx.ScopeFragment)
	}
}

func TestLoadScopeString(t *testing.T) {
	if got := htmx.ScopePage.String(); got != "page" {
		t.Errorf("ScopePage.String() = %q, want %q", got, "page")
	}

	if got := htmx.ScopeFragment.String(); got != "fragment" {
		t.Errorf("ScopeFragment.String() = %q, want %q", got, "fragment")
	}
}
