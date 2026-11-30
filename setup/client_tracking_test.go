package setup_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/larsartmann/cqrs-htmx/setup/v4"
	cqrshtmx "github.com/larsartmann/cqrs-htmx/v4"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
)

// The client-tracking seam: Config.TrackingSink mounts the root module's
// beacon endpoint behind the bundle's session middleware plus request
// enrichment, so a signed-in visitor's signals carry the user, every signal
// carries the device key and a request ID the server observed, and the
// identity is never read from the body.

const trackBeacon = `{"events":[{"kind":"pageview","path":"/pricing?x=1#top"}]}`

// recordingSink hands every batch to a channel, one event per slot.
type recordingSink struct {
	events chan cqrshtmx.TrackedEvent
}

func newRecordingSink() *recordingSink {
	return &recordingSink{events: make(chan cqrshtmx.TrackedEvent, 16)}
}

func (s *recordingSink) Record(_ context.Context, events []cqrshtmx.TrackedEvent) error {
	for _, event := range events {
		s.events <- event
	}

	return nil
}

// postBeacon posts one pageview beacon with the given cookie and device header.
func postBeacon(t *testing.T, server *httptest.Server, cookie *http.Cookie) *http.Response {
	t.Helper()

	req, err := http.NewRequest(http.MethodPost, server.URL+"/-/track", strings.NewReader(trackBeacon))
	if err != nil {
		t.Fatalf("build beacon request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(cqrshtmx.HeaderClientID, id.NewClientID().String())
	if cookie != nil {
		req.AddCookie(cookie)
	}

	resp, err := server.Client().Do(req)
	if err != nil {
		t.Fatalf("POST /-/track: %v", err)
	}

	return resp
}

func TestMount_Tracking_AttributesAnonymousAndSignedInVisitors(t *testing.T) {
	t.Parallel()

	sink := newRecordingSink()
	server := newMachineBundle(t, setup.Config{TrackingSink: sink})

	// Anonymous: no user, but the device key and a server-minted request ID.
	resp := postBeacon(t, server, nil)
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()

	if resp.StatusCode != http.StatusAccepted {
		t.Fatalf("anonymous beacon: got status %d, want 202", resp.StatusCode)
	}

	anonymous := <-sink.events
	if anonymous.Kind != cqrshtmx.TrackedPageview || anonymous.Path != "/pricing" {
		t.Errorf("anonymous signal: got %s %q, want pageview /pricing (query and fragment cut)", anonymous.Kind, anonymous.Path)
	}

	if !anonymous.UserID.IsZero() || !anonymous.ActorID.IsZero() {
		t.Errorf("anonymous signal must carry no user or actor, got user %s actor %s", anonymous.UserID, anonymous.ActorID)
	}

	if anonymous.ClientID.IsZero() || anonymous.RequestID.IsZero() {
		t.Errorf("anonymous signal must carry the device key and a request ID, got client %s request %s", anonymous.ClientID, anonymous.RequestID)
	}

	// Signed in: the session user rides the same chain.
	cookie := registerAndLogin(t, server)

	resp = postBeacon(t, server, cookie)
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()

	if resp.StatusCode != http.StatusAccepted {
		t.Fatalf("signed-in beacon: got status %d, want 202", resp.StatusCode)
	}

	signedIn := <-sink.events
	if signedIn.UserID.IsZero() {
		t.Fatal("signed-in signal must carry the session user, got none")
	}

	if signedIn.ActorID.IsZero() {
		t.Errorf("signed-in signal must carry the actor derived from the user, got %s", signedIn.ActorID)
	}
}

func TestMount_Tracking_ServesTheTrackerScriptAndTag(t *testing.T) {
	t.Parallel()

	server := newMachineBundle(t, setup.Config{TrackingSink: newRecordingSink()})

	resp, err := server.Client().Get(server.URL + "/-/tracker.js")
	if err != nil {
		t.Fatalf("GET /-/tracker.js: %v", err)
	}

	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()

	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), "cqrsTracker") {
		t.Fatalf("tracker script: got status %d, body %q", resp.StatusCode, body)
	}
}

func TestTrackerScriptTag_FollowsTheConfiguredPaths(t *testing.T) {
	t.Parallel()

	bundle, err := setup.New(setup.Config{TrackingSink: newRecordingSink()})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer func() { _ = bundle.Close() }()

	want := cqrshtmx.TrackerScriptTag("/-/tracker.js", "/-/track")
	if got := bundle.TrackerScriptTag(); got != want {
		t.Errorf("TrackerScriptTag: got %q, want %q", got, want)
	}
}

func TestTracking_OffByDefaultAndOptOut(t *testing.T) {
	t.Parallel()

	// The login page owns "/" as a catch-all, so an unmounted path still
	// answers 200 — the honest off-by-default proof is the route manifest.
	bundle := newDefaultBundle(t)

	for _, row := range bundle.RoutePostures() {
		if strings.HasPrefix(row.Pattern, "/-/") {
			t.Errorf("default bundle must declare no tracking route, got %s", row.Pattern)
		}
	}

	if got := bundle.TrackerScriptTag(); got != "" {
		t.Errorf("default bundle TrackerScriptTag: got %q, want empty", got)
	}

	// "-" opts the script mount out while the endpoint stays.
	optOut, err := setup.New(setup.Config{
		TrackingSink:      newRecordingSink(),
		TrackerScriptPath: "-",
	})
	if err != nil {
		t.Fatalf("New with TrackerScriptPath -: %v", err)
	}
	defer func() { _ = optOut.Close() }()

	if got := optOut.TrackerScriptTag(); got != "" {
		t.Errorf("TrackerScriptTag with the script opted out: got %q, want empty", got)
	}

	rows := map[string]bool{}
	for _, row := range optOut.RoutePostures() {
		rows[row.Pattern] = true
	}

	if rows["/-/tracker.js"] || !rows["/-/track"] {
		t.Errorf("TrackerScriptPath \"-\": want only /-/track in the manifest, got %v", rows)
	}
}

func TestTracking_Validation_RejectsPathWithoutSink(t *testing.T) {
	t.Parallel()

	for name, cfg := range map[string]setup.Config{
		"TrackPath without a sink":         {TrackPath: "/t"},
		"TrackerScriptPath without a sink": {TrackerScriptPath: "/tracker.js"},
	} {
		_, err := setup.New(cfg)
		if err == nil || !strings.Contains(err.Error(), "TrackingSink") {
			t.Errorf("%s: New must name TrackingSink, got %v", name, err)
		}
	}
}

// The shell has no service to authenticate against, so the chain is the
// enrichment alone — anonymous tracking still works there.
func TestTracking_ShellBundleTracksAnonymousVisitors(t *testing.T) {
	t.Parallel()

	sink := newRecordingSink()

	bundle, err := setup.New(setup.Config{
		Title:             "Shell",
		DisableService:    true,
		DisableAdmin:      true,
		DisableDashboard:  true,
		DisableLogin:      true,
		TrackingSink:      sink,
		TrackerScriptPath: "-",
		TrackPath:         "/beacon",
	})
	if err != nil {
		t.Fatalf("New shell with a tracking sink: %v", err)
	}
	defer func() { _ = bundle.Close() }()

	mux := http.NewServeMux()
	bundle.Mount(mux)
	shell := httptest.NewServer(mux)
	defer shell.Close()

	req, err := http.NewRequest(http.MethodPost, shell.URL+"/beacon", strings.NewReader(trackBeacon))
	if err != nil {
		t.Fatalf("build beacon: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(cqrshtmx.HeaderClientID, id.NewClientID().String())

	resp, err := shell.Client().Do(req)
	if err != nil {
		t.Fatalf("POST /beacon: %v", err)
	}

	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()

	if resp.StatusCode != http.StatusAccepted {
		t.Fatalf("shell beacon: got status %d, want 202", resp.StatusCode)
	}

	event := <-sink.events
	if !event.UserID.IsZero() || event.ClientID.IsZero() || event.RequestID.IsZero() {
		t.Errorf("shell signal: want no user plus device key and request ID, got user %s client %s request %s",
			event.UserID, event.ClientID, event.RequestID)
	}
}

func TestRoutePostures_TrackingRows(t *testing.T) {
	t.Parallel()

	bundle, err := setup.New(setup.Config{TrackingSink: newRecordingSink()})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer func() { _ = bundle.Close() }()

	got := map[string]string{}
	for _, row := range bundle.RoutePostures() {
		got[row.Method+" "+row.Pattern] = string(row.Posture)
	}

	for _, row := range []string{"POST /-/track", "GET /-/tracker.js"} {
		if got[row] != "public" {
			t.Errorf("%s: got posture %q, want public", row, got[row])
		}
	}
}
