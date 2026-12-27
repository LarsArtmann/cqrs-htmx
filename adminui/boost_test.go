package adminui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestListPages_BoostedNavigationGetsThePage pins the fragment-or-page rule
// of the four list pages: a boosted navigation swaps the whole body and needs
// the page (the sidebar shell is in the response); a targeted HTMX request
// gets the fragment alone.
func TestListPages_BoostedNavigationGetsThePage(t *testing.T) {
	t.Parallel()
	user := mustUser(t, "admin@example.com")
	h, _ := newTestPanel(t, user)

	for _, path := range []string{"/admin/users", "/admin/tenants", "/admin/audit", "/admin/members"} {
		t.Run(path, func(t *testing.T) {
			t.Parallel()
			boosted := httptest.NewRequest(http.MethodGet, path, nil)
			boosted.Header.Set("Hx-Request", "true")
			boosted.Header.Set("Hx-Boosted", "true")
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, boosted)

			if rec.Code != http.StatusOK {
				t.Fatalf("boosted %s: status = %d, body %s", path, rec.Code, rec.Body.String())
			}

			if !strings.Contains(rec.Body.String(), "admin-sidebar-scope") {
				t.Errorf("boosted %s: the page shell is missing, the navigation got a fragment", path)
			}

			targeted := httptest.NewRequest(http.MethodGet, path, nil)
			targeted.Header.Set("Hx-Request", "true")
			targeted.Header.Set("Hx-Target", "#table")
			rec = httptest.NewRecorder()
			h.ServeHTTP(rec, targeted)

			if strings.Contains(rec.Body.String(), "admin-sidebar-scope") {
				t.Errorf("targeted %s: a targeted request got the whole page", path)
			}
		})
	}
}
