package adminui

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"
	identitymodel "github.com/larsartmann/cqrs-htmx/identity-model/v4"
	"github.com/larsartmann/cqrs-htmx/usermgmt/v4"
)

// consumerShell is a test stand-in for a consumer-owned page frame. It writes
// a sentinel open tag carrying the title it was handed, one link per nav
// entry, then the panel's head payload, the content, the foot payload and a
// sentinel close tag.
type consumerShell struct {
	meta    PageMeta
	content templ.Component
}

func (s consumerShell) Render(ctx context.Context, w io.Writer) error {
	if _, err := io.WriteString(w, `<shell data-title="`+s.meta.FullTitle+`">`); err != nil {
		return err
	}

	for _, link := range s.meta.Nav {
		if _, err := io.WriteString(w, `<a href="`+link.Href+`">`+link.Label+`</a>`); err != nil {
			return err
		}
	}

	if err := s.meta.Head.Render(ctx, w); err != nil {
		return err
	}

	if err := s.content.Render(ctx, w); err != nil {
		return err
	}

	if err := s.meta.Foot.Render(ctx, w); err != nil {
		return err
	}

	_, err := io.WriteString(w, "</shell>")

	return err
}

// layoutPanel builds a panel whose pages render through a hook that records
// the meta it receives and returns consumerShell.
func layoutPanel(t *testing.T, user *identitymodel.User) (http.Handler, *PageMeta) {
	t.Helper()

	svc, err := usermgmt.NewService(usermgmt.ServiceConfig{AuditLog: usermgmt.NewAuditLog()})
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}

	var seen PageMeta
	h, _ := newTestPanel(t, user, Config{
		Service: svc,
		Title:   "Fleet Admin",
		Layout: func(meta PageMeta, content templ.Component) templ.Component {
			seen = meta

			return consumerShell{meta: meta, content: content}
		},
	})

	return h, &seen
}

// TestLayoutHook_ReceivesMetaAndContent (GitHub issue #50): with Config.Layout
// set, the hook owns the document and receives the page's metadata.
func TestLayoutHook_ReceivesMetaAndContent(t *testing.T) {
	t.Parallel()
	user := mustUser(t, "admin@example.com")
	h, seen := layoutPanel(t, user)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin/", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}

	body := rec.Body.String()
	for _, want := range []string{
		`<shell data-title="Dashboard · Fleet Admin">`,
		`<a href="/users">`,
		`name="htmx-config"`,
		"Recent activity",
		"/admin/-/admin.js",
		"</shell>",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("response is missing %q", want)
		}
	}

	lowerBody := strings.ToLower(body)
	for _, unwanted := range []string{"<!doctype html", "admin-sidebar-scope"} {
		if strings.Contains(lowerBody, unwanted) {
			t.Errorf("the panel's own document was rendered although Config.Layout is set: found %q", unwanted)
		}
	}

	if seen.Title != "Dashboard" || seen.Brand != "Fleet Admin" {
		t.Errorf("Title = %q, Brand = %q, want Dashboard and Fleet Admin", seen.Title, seen.Brand)
	}

	if seen.BasePath != "/admin" {
		t.Errorf("BasePath = %q, want /admin", seen.BasePath)
	}

	if got := strings.Join(seen.CSSURLs, ","); got != "/admin/-/admin-tw.css" {
		t.Errorf("CSSURLs = %q, want the panel stylesheet", got)
	}

	if got := strings.Join(seen.ScriptURLs, ","); got != "/admin/-/htmx.js" {
		t.Errorf("ScriptURLs = %q, want the htmx script", got)
	}

	if seen.Head == nil || seen.Foot == nil {
		t.Error("Head and Foot must be rendered components, got a nil one")
	}

	if seen.User == nil || seen.User.Email != user.Email {
		t.Errorf("User = %+v, want the signed-in user", seen.User)
	}

	if len(seen.Nav) == 0 || seen.Nav[0].Href != "/" || !seen.Nav[0].Active || seen.Nav[0].Verbatim {
		t.Errorf("first nav entry = %+v, want the active built-in dashboard entry", seen.Nav[0])
	}
}

// TestLayoutHook_ZeroValueKeepsThePanelDocument: without Config.Layout the
// panel renders its own complete document, as before.
func TestLayoutHook_ZeroValueKeepsThePanelDocument(t *testing.T) {
	t.Parallel()
	user := mustUser(t, "admin@example.com")
	h, _ := newTestPanel(t, user)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin/", nil))

	body := rec.Body.String()
	if !strings.Contains(strings.ToLower(body), "<!doctype html") || !strings.Contains(body, "admin-sidebar-scope") {
		t.Error("the panel's own document is missing although Config.Layout is not set")
	}

	if strings.Contains(body, "<shell") {
		t.Error("a layout hook ran although Config.Layout is not set")
	}
}

// TestLayoutHook_PartialRendersBypassTheHook: a targeted HTMX request gets
// its fragment and never reaches the layout hook.
func TestLayoutHook_PartialRendersBypassTheHook(t *testing.T) {
	t.Parallel()
	user := mustUser(t, "admin@example.com")
	h, _ := layoutPanel(t, user)

	req := httptest.NewRequest(http.MethodGet, "/admin/users", nil)
	req.Header.Set("Hx-Request", "true")
	req.Header.Set("Hx-Target", "#users-table")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}

	if strings.Contains(rec.Body.String(), "<shell") {
		t.Error("a partial render went through the layout hook")
	}
}

// TestPageDataMeta_NavIsACopy: a shell cannot mutate the panel's navigation.
func TestPageDataMeta_NavIsACopy(t *testing.T) {
	t.Parallel()
	p := pageData{
		BasePath: "/admin",
		Nav:      []NavLink{{Href: "/users", Label: "Users", Icon: "users", Active: true}},
	}

	meta := p.meta()
	meta.Nav[0].Href = "/changed"

	if p.Nav[0].Href != "/users" {
		t.Errorf("meta() handed out the panel's own nav slice: it now reads %q", p.Nav[0].Href)
	}

	if len(meta.Nav) != 1 || meta.Nav[0].Label != "Users" || meta.Nav[0].Icon != "users" ||
		!meta.Nav[0].Active || meta.Nav[0].Verbatim {
		t.Errorf("nav entry was not converted one to one: %+v", meta.Nav[0])
	}
}
