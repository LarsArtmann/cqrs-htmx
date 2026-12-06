package cqrshtmx

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/larsartmann/cqrs-htmx/v4/htmx"
	gohtmx "github.com/larsartmann/go-htmx"
)

// TestSanitizeRedirectURLKeepsQueryString (GitHub issue #52): a safe local
// redirect comes back exactly as it went in, query string and fragment
// included.
func TestSanitizeRedirectURLKeepsQueryString(t *testing.T) {
	for _, raw := range []string{
		"/login?next=%2Fitems&page=2",
		"/account?tab=billing",
		"/items",
		"/items#top",
		"/?next=/x",
	} {
		got, ok := sanitizeRedirectURL(raw)
		if !ok || got != raw {
			t.Errorf("sanitizeRedirectURL(%q) = (%q, %v), want it unchanged and true", raw, got, ok)
		}
	}
}

// TestSanitizeRedirectURLRejectsBackslash (GitHub issue #51): browsers read a
// backslash as a path separator, so "/\evil.example" would leave the origin.
func TestSanitizeRedirectURLRejectsBackslash(t *testing.T) {
	for _, raw := range []string{`/\evil.example`, `/foo\bar`, `/a/\evil.example`} {
		got, ok := sanitizeRedirectURL(raw)
		if ok || got != "" {
			t.Errorf("sanitizeRedirectURL(%q) = (%q, %v), want (\"\", false)", raw, got, ok)
		}
	}

	if got, ok := sanitizeRedirectURL("/items/42"); !ok || got != "/items/42" {
		t.Errorf("sanitizeRedirectURL(%q) = (%q, %v), want it unchanged and true", "/items/42", got, ok)
	}
}

// TestSanitizeRedirectURLRejectsOtherOrigins pins every shape a browser would
// follow off-site or into a script.
func TestSanitizeRedirectURLRejectsOtherOrigins(t *testing.T) {
	for _, raw := range []string{
		"",
		"https://evil.example/x",
		"//evil.example",
		"///evil.example",
		"javascript:alert(1)",
		" javascript:alert(1)",
		" //evil.example",
		"/\t/evil.example",
		`\\evil.example`,
		"relative/path",
		"/../../etc/passwd",
		"data:text/html,<script>alert(1)</script>",
	} {
		if got, ok := sanitizeRedirectURL(raw); ok || got != "" {
			t.Errorf("sanitizeRedirectURL(%q) = (%q, %v), want (\"\", false)", raw, got, ok)
		}
	}
}

// TestSanitizeRedirectURLMatchesGoHtmx pins the guard against its port in
// go-htmx: the two libraries must agree on every input.
func TestSanitizeRedirectURLMatchesGoHtmx(t *testing.T) {
	inputs := []string{
		"", "/", "/items", "/items/42", "/a/../b", "/?next=/x", "/login?next=%2Fitems&page=2",
		"/items#top", "//evil.example", "///evil.example", "https://evil.example", "javascript:alert(1)",
		`/\evil.example`, `/foo\bar`, `\\evil.example`, "relative/path", "/../../etc/passwd",
		"/\t/evil.example", " //evil.example", " javascript:alert(1)", "%zz", "/%zz", "/a%2Fb",
	}

	for _, raw := range inputs {
		localURL, localOK := sanitizeRedirectURL(raw)
		portURL, portOK := gohtmx.SafeRedirectPath(raw)

		if localURL != portURL || localOK != portOK {
			t.Errorf("sanitizeRedirectURL(%q) = (%q, %v), go-htmx says (%q, %v)",
				raw, localURL, localOK, portURL, portOK)
		}
	}
}

// TestResponseLocationUsesTheGuard pins that Hx-Location cannot carry a
// target off this origin, and that a safe target keeps its query string.
func TestResponseLocationUsesTheGuard(t *testing.T) {
	unsafe := httptest.NewRecorder()
	unsafeRequest := httptest.NewRequest(http.MethodGet, "/", nil)
	unsafeRequest.Header.Set(htmx.HeaderRequest, htmx.HeaderTrue)

	NewResponse(unsafe, unsafeRequest).Location(`/login?next=/\evil.example`)

	if got := unsafe.Header().Get(htmx.HeaderLocation); got != "" {
		t.Errorf("Hx-Location = %q for an unsafe target, want no header", got)
	}

	safe := httptest.NewRecorder()
	safeRequest := httptest.NewRequest(http.MethodGet, "/", nil)
	safeRequest.Header.Set(htmx.HeaderRequest, htmx.HeaderTrue)

	NewResponse(safe, safeRequest).Location("/login?next=%2Fitems&page=2")

	if got := safe.Header().Get(htmx.HeaderLocation); got != "/login?next=%2Fitems&page=2" {
		t.Errorf("Hx-Location = %q, want the query string kept", got)
	}
}

// TestResponseRedirectKeepsQueryString pins the Hx-Redirect header on the
// HTMX path of Response.Redirect (GitHub issue #52).
func TestResponseRedirectKeepsQueryString(t *testing.T) {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set(htmx.HeaderRequest, htmx.HeaderTrue)

	NewResponse(w, r).Redirect("/login?next=%2Fitems&page=2")

	if got := w.Header().Get(htmx.HeaderRedirect); got != "/login?next=%2Fitems&page=2" {
		t.Errorf("Hx-Redirect = %q, want the query string kept", got)
	}

	if strings.Contains(w.Header().Get(htmx.HeaderRedirect), "\\") {
		t.Error("Hx-Redirect carries a backslash")
	}
}
