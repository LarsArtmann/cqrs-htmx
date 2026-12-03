package adminui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestRender_DashboardTenantFleetCardsOnce pins the tenant-fleet cards at one
// pair per dashboard: a duplicated append once rendered "Tenants" and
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
		">Tenants<":              1,
		">Suspended tenants<":    1,
		">Platform operators<":   1,
	} {
		if got := strings.Count(rec.Body.String(), label); got != want {
			t.Errorf("stat card %q rendered %d times, want %d", label, got, want)
		}
	}
}

// TestSuperAdminStats_TenantFleetValues pins the fleet values off the one
// tenant slice the stats read: total and suspended count must agree.
func TestSuperAdminStats_TenantFleetValues(t *testing.T) {
	t.Parallel()

	h, svc := newTestPanel(t, nil)
	mustCreateTenant(t, svc, "acme")
	mustCreateTenant(t, svc, "ghost")
	if err := svc.SuspendTenant(t.Context(), identitymodel.NewTenantID("ghost"), "test"); err != nil {
		t.Fatalf("SuspendTenant: %v", err)
	}

	cards := h.superAdminStats(pageData{})
	byLabel := map[string]statCard{}
	for _, c := range cards {
		byLabel[c.Label] = c
		if strings.HasSuffix(c.Label, "tenants") || c.Label == "Tenants" {
			t.Logf("%s=%s", c.Label, c.Value)
		}
	}
	if got := byLabel["Tenants"].Value; got != "3" {
		t.Errorf("Tenants = %q, want 3 (acme + ghost + the default tenant)", got)
	}
	if got := byLabel["Suspended tenants"].Value; got != "1" {
		t.Errorf("Suspended tenants = %q, want 1", got)
	}
}
