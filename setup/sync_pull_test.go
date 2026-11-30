package setup_test

import (
	"encoding/json/v2"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	identitymodel "github.com/larsartmann/cqrs-htmx/identity-model/v4"
	"github.com/larsartmann/cqrs-htmx/setup/v4"
	cqrshtmx "github.com/larsartmann/cqrs-htmx/v4"
	"github.com/larsartmann/go-cqrs-lite/event/v4"
)

// The frontend-sync read half (ADR-0056): Config.SyncPullPath mounts the root
// module's cursor pull over the bundle's shared journal, session-gated and
// filtered by the consumer's permission predicate. The filter is mandatory —
// the identity journal carries payloads.

func newSyncBundle(t *testing.T, visible func(event.Type) bool) *httptest.Server {
	t.Helper()

	server := newMachineBundle(t, setup.Config{
		SyncPullPath: "/sync/pull",
		SyncPullFilter: func(_ *http.Request, evt event.Event) bool {
			return visible == nil || visible(evt.Type())
		},
		SyncBackendID: "test-backend",
	})

	return server
}

func getSyncPull(t *testing.T, server *httptest.Server, cookie *http.Cookie) (int, cqrshtmx.SyncPullResponse) {
	t.Helper()

	req, err := http.NewRequest(http.MethodGet, server.URL+"/sync/pull", nil)
	if err != nil {
		t.Fatalf("build pull request: %v", err)
	}

	if cookie != nil {
		req.AddCookie(cookie)
	}

	resp, err := server.Client().Do(req)
	if err != nil {
		t.Fatalf("GET /sync/pull: %v", err)
	}

	defer func() { _ = resp.Body.Close() }()

	body, _ := io.ReadAll(resp.Body)

	var pulled cqrshtmx.SyncPullResponse
	if resp.StatusCode == http.StatusOK {
		if err := json.Unmarshal(body, &pulled); err != nil {
			t.Fatalf("decode pull response %s: %v", body, err)
		}
	}

	return resp.StatusCode, pulled
}

func TestMount_SyncPull_SessionGatedAndFiltered(t *testing.T) {
	t.Parallel()

	server := newSyncBundle(t, func(eventType event.Type) bool {
		return eventType == identitymodel.EventUserRegistered
	})

	// No session: 401, nothing leaks to an anonymous caller.
	status, _ := getSyncPull(t, server, nil)
	if status != http.StatusUnauthorized {
		t.Fatalf("anonymous pull: got status %d, want 401", status)
	}

	cookie := registerAndLogin(t, server)

	status, pulled := getSyncPull(t, server, cookie)
	if status != http.StatusOK {
		t.Fatalf("signed-in pull: got status %d, want 200", status)
	}

	if pulled.BackendID != "test-backend" {
		t.Errorf("backendId: got %q, want %q", pulled.BackendID, "test-backend")
	}

	if len(pulled.Events) == 0 {
		t.Fatal("registration wrote at least one event; the pull returned none")
	}

	for _, evt := range pulled.Events {
		if evt.Type != string(identitymodel.EventUserRegistered) {
			t.Errorf("filter must hide %q from the pull", evt.Type)
		}
	}
}

func TestMount_SyncPull_ServesBothSyncScripts(t *testing.T) {
	t.Parallel()

	server := newSyncBundle(t, nil)

	for path, marker := range map[string]string{
		"/sync-client.js": "SharedWorker",
		"/sync-worker.js": "IndexedDB",
	} {
		resp, err := server.Client().Get(server.URL + path)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}

		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()

		if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), marker) {
			t.Errorf("%s: got status %d, want 200 with %q in the body", path, resp.StatusCode, marker)
		}
	}
}

func TestSyncPull_OffByDefault(t *testing.T) {
	t.Parallel()

	// The login page owns "/" as a catch-all, so an unmounted path still
	// answers 200 — the honest off-by-default proof is the route manifest.
	bundle := newDefaultBundle(t)

	for _, row := range bundle.RoutePostures() {
		if strings.HasPrefix(row.Pattern, "/sync") {
			t.Errorf("default bundle must declare no sync route, got %s", row.Pattern)
		}
	}

	if got := bundle.SyncClientScriptTag(); got != "" {
		t.Errorf("default bundle SyncClientScriptTag: got %q, want empty", got)
	}
}

func TestSyncClientScriptTag_FollowsTheConfiguredPath(t *testing.T) {
	t.Parallel()

	bundle, err := setup.New(setup.Config{
		SyncPullPath:   "/sync/pull",
		SyncPullFilter: func(*http.Request, event.Event) bool { return false },
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer func() { _ = bundle.Close() }()

	want := cqrshtmx.SyncClientScriptTag("/sync-client.js")
	if got := bundle.SyncClientScriptTag(); got != want {
		t.Errorf("SyncClientScriptTag: got %q, want %q", got, want)
	}
}

func TestSyncPull_Validation(t *testing.T) {
	t.Parallel()

	// The filter is mandatory: the identity journal carries payloads.
	_, err := setup.New(setup.Config{SyncPullPath: "/sync/pull"})
	if err == nil || !strings.Contains(err.Error(), "SyncPullFilter") {
		t.Errorf("SyncPullPath without a filter: New must name SyncPullFilter, got %v", err)
	}

	// The shell has no session to gate with.
	shell := newShellConfig()
	shell.SyncPullPath = "/sync/pull"
	shell.SyncPullFilter = func(*http.Request, event.Event) bool { return false }

	_, err = setup.New(shell)
	if err == nil || !strings.Contains(err.Error(), "SyncPullPath") {
		t.Errorf("shell bundle with a sync pull: New must name SyncPullPath, got %v", err)
	}
}

func TestRoutePostures_SyncPullRows(t *testing.T) {
	t.Parallel()

	bundle, err := setup.New(setup.Config{
		SyncPullPath:   "/sync/pull",
		SyncPullFilter: func(*http.Request, event.Event) bool { return false },
		SyncWorkerPath: "-",
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer func() { _ = bundle.Close() }()

	got := map[string]string{}
	for _, row := range bundle.RoutePostures() {
		got[row.Method+" "+row.Pattern] = string(row.Posture)
	}

	want := map[string]string{
		"GET /sync/pull":      "authenticated",
		"GET /sync-client.js": "public",
	}

	for row, posture := range want {
		if got[row] != posture {
			t.Errorf("%s: got posture %q, want %q", row, got[row], posture)
		}
	}

	if _, mounted := got["GET /sync-worker.js"]; mounted {
		t.Error("GET /sync-worker.js: a \"-\" mount must declare no row")
	}
}
