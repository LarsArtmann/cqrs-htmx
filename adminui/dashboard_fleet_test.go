package adminui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	identitymodel "github.com/larsartmann/cqrs-htmx/identity-model/v4"
	"github.com/larsartmann/cqrs-htmx/usermgmt/v4"
)

// TestRender_DashboardTenantFleetCardsOnce pins the stat cards (matched on
// their <dt> label, so the sidebar nav link does not count) at one card each: a duplicated append once rendered "Tenants" and
// "Suspended tenants" twice in the super-admin grid.
func TestRender_DashboardTenantFleetCardsOnce(t *testing.T) {
	t.Parallel()

	user := mustUser(t, "admin@example.com")
	h, svc := newTestPanel(t, user)
	mustCreateTenant(t, svc, "acme")
	mustCreateTenant(t, svc, "ghost")
	if err := svc.SuspendTenant(t.Context(), identitymodel.NewTenantID("ghost"), "test"); err != nil {
		t.Fatalf("SuspendTenant: %v", err)
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	for label, want := range map[string]int{
		">Tenants</dt>":            1,
		">Suspended tenants</dt>":  1,
		">Platform operators</dt>": 1,
	} {
		if got := strings.Count(rec.Body.String(), label); got != want {
			t.Errorf("stat card %q rendered %d times, want %d", label, got, want)
		}
	}
}

// TestSuperAdminStats_TenantFleetValues pins the fleet values off the one
// tenant slice the stats read: total and suspended count must agree, and the
// whole-fleet read happens exactly once.
func TestSuperAdminStats_TenantFleetValues(t *testing.T) {
	t.Parallel()

	_, svc := newTestPanel(t, nil)
	mustCreateTenant(t, svc, "acme")
	mustCreateTenant(t, svc, "ghost")
	if err := svc.SuspendTenant(t.Context(), identitymodel.NewTenantID("ghost"), "test"); err != nil {
		t.Fatalf("SuspendTenant: %v", err)
	}

	h, err := New(Config{Service: svc, Authorizer: RequireAuthenticated()})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	reads := 0
	h.allTenants = func() []*usermgmt.Tenant {
		reads++
		return svc.AllTenants()
	}
	cards := h.superAdminStats(pageData{})
	if reads != 1 {
		t.Errorf("AllTenants read %d times for the platform stats, want exactly once", reads)
	}
	byLabel := map[string]statCard{}
	for _, c := range cards {
		byLabel[c.Label] = c
	}
	if got, want := byLabel["Tenants"].Value, "2"; got != want {
		t.Errorf("Tenants = %q, want %s", got, want)
	}
	if got := byLabel["Suspended tenants"].Value; got != "1" {
		t.Errorf("Suspended tenants = %q, want 1", got)
	}
}
