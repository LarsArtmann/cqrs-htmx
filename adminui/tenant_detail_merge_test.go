package adminui

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	identitymodel "github.com/larsartmann/cqrs-htmx/identity-model/v4"
	"github.com/larsartmann/cqrs-htmx/usermgmt/v4"
)

// TestTenantDetail_MergeActionMovesTheRoster pins issue #47's tenant detail merge action: the
// page offers only the OTHER live tenants as survivor, POST /tenants/{id}/merge moves the roster
// onto the survivor and retires the loser, and /tenants afterwards keeps one row per name.
func TestTenantDetail_MergeActionMovesTheRoster(t *testing.T) {
	user := mustUser(t, "admin@example.com")
	h, svc := newTestPanel(t, user)
	ctx := t.Context()

	// excerpt keeps a failure message readable: the status and the Location
	// name the failure, the body is quoted only as a trimmed lead.
	excerpt := func(body string) string {
		lead := strings.Join(strings.Fields(body), " ")
		if len(lead) > 300 {
			return lead[:300] + "..."
		}
		return lead
	}

	// Tenant IDs are built the way production builds them: a slug string via
	// NewTenantID, never the display name. The display name is its own column.
	survivor, err := svc.CreateTenant(ctx, usermgmt.CreateTenantRequest{
		ID: identitymodel.NewTenantID("survivor-co"), Name: "survivor-co", DisplayName: "Survivor Co",
	})
	if err != nil {
		t.Fatalf("create survivor: %v", err)
	}
	loser, err := svc.CreateTenant(ctx, usermgmt.CreateTenantRequest{
		ID: identitymodel.NewTenantID("doomed-ltd"), Name: "doomed-ltd", DisplayName: "Doomed Ltd",
	})
	if err != nil {
		t.Fatalf("create loser: %v", err)
	}

	// One member on the loser's roster. The member holds the owner role on
	// purpose: the detail page's ownership-transfer picker (members.templ)
	// lists every NON-owner member as an <option value=...> as well, and the
	// merge picker's options are counted below.
	member, err := svc.Register(ctx, usermgmt.RegisterRequest{Email: "owner@example.com"})
	if err != nil {
		t.Fatalf("register member: %v", err)
	}
	mustAddMember(t, svc, member.User.ID, loser.ID, identitymodel.RoleOwner)

	// The loser's detail page offers the survivor, and only the survivor.
	loserPath := "/admin/tenants/" + loser.ID.Get()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, loserPath, nil))
	body := rec.Body.String()
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s: status = %d, want 200, body %s", loserPath, rec.Code, excerpt(body))
	}
	if !strings.Contains(body, `name="survivor"`) {
		t.Errorf("GET %s: the page has no survivor select, body %s", loserPath, excerpt(body))
	}
	if n := strings.Count(body, "<option value="); n != 1 {
		t.Errorf("GET %s: <option value= count = %d, want exactly 1 (the survivor, never the tenant itself), body %s",
			loserPath, n, excerpt(body))
	}
	if want := `<option value="` + survivor.ID.Get() + `">Survivor Co</option>`; !strings.Contains(body, want) {
		t.Errorf("GET %s: the survivor option %q is missing, body %s", loserPath, want, excerpt(body))
	}
	if strings.Contains(body, `<option value="`+loser.ID.Get()+`"`) {
		t.Errorf("GET %s: the tenant itself is offered as its own survivor, body %s", loserPath, excerpt(body))
	}
	if want := "/tenants/" + loser.ID.Get() + "/merge"; !strings.Contains(body, want) {
		t.Errorf("GET %s: the merge form does not post to %s, body %s", loserPath, want, excerpt(body))
	}

	// The merge action moves the roster and lands on the survivor's page.
	form := url.Values{
		"survivor": {survivor.ID.Get()},
		"reason":   {"issue #47: duplicate tenant"},
	}.Encode()
	req := httptest.NewRequest(http.MethodPost, loserPath+"/merge", strings.NewReader(form))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("POST %s/merge: status = %d, want 303, Location %q, body %s",
			loserPath, rec.Code, rec.Header().Get("Location"), excerpt(rec.Body.String()))
	}
	if want, loc := "/admin/tenants/"+survivor.ID.Get(), rec.Header().Get("Location"); loc != want {
		t.Errorf("POST %s/merge: Location = %q, want the survivor detail %q", loserPath, loc, want)
	}

	// The roster moved, read back the way the usermgmt merge scenario does:
	// the member now sits on the survivor, the loser's roster is empty and
	// the loser is no longer a live tenant.
	actor := identitymodel.ActorIDFromUser(member.User.ID)
	memberRoles := map[string][]identitymodel.Role{}
	for _, mem := range svc.TenantMembers(ctx, survivor.ID) {
		memberRoles[mem.ActorID.String()] = mem.Roles
	}
	if !slices.Contains(memberRoles[actor.String()], identitymodel.RoleOwner) {
		t.Errorf("the member's roles on the survivor = %v, want the owner role inherited", memberRoles)
	}
	if rows := svc.TenantMembers(ctx, loser.ID); len(rows) != 0 {
		t.Errorf("loser roster = %d rows, want 0", len(rows))
	}
	live := svc.AllTenants()
	if len(live) != 1 || live[0].ID.Get() != survivor.ID.Get() {
		ids := make([]string, 0, len(live))
		for _, tenant := range live {
			ids = append(ids, tenant.ID.Get())
		}
		t.Errorf("live tenants after the merge = %v, want exactly the survivor %q", ids, survivor.ID.Get())
	}

	// The list keeps one surviving row per name.
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin/tenants", nil))
	body = rec.Body.String()
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /admin/tenants: status = %d, want 200, body %s", rec.Code, excerpt(body))
	}
	if !strings.Contains(body, "Survivor Co") {
		t.Errorf("GET /admin/tenants: the survivor's row is missing, body %s", excerpt(body))
	}
	if strings.Contains(body, "Doomed Ltd") {
		t.Errorf("GET /admin/tenants: the merged loser still has a row, body %s", excerpt(body))
	}
}
