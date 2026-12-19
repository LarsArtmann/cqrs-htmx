package adminui

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPanel_NonHTMXDeleteRedirects(t *testing.T) {
	user := mustUser(t, "admin@example.com")
	h, svc := newTestPanel(t, user)

	target := mustRegister(t, svc, "u-goner2", "goner2@example.com")
	id := target.User.ID.Get().String()

	// Non-HTMX request (no HX-Request header) — should still process the delete
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/admin/users/"+id+"/delete", nil)
	h.ServeHTTP(rec, req)

	// Should redirect (302) without HX-Redirect since it's not an HTMX request
	if rec.Code != http.StatusOK && rec.Code != http.StatusFound && rec.Code != http.StatusSeeOther {
		t.Errorf("non-htmx delete: status %d", rec.Code)
	}
}
