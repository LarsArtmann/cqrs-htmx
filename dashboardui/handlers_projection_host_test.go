package dashboardui

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
	"github.com/larsartmann/go-cqrs-lite/projectionhost/v4"
	"github.com/larsartmann/go-cqrs-lite/storage/memory/v4"
)

// countingProjection is a minimal projection.Projection implementation for
// testing the dashboard's projection-host integration. It processes events
// without error, so the worker stays in a healthy state.
type countingProjection struct {
	name  string
	count int64
}

func (p *countingProjection) Name() string { return p.name }
func (p *countingProjection) Handle(_ context.Context, _ event.Event) error {
	p.count++

	return nil
}
func (p *countingProjection) EventTypes() []event.Type { return nil }

// newTestProjectionHost creates a real projectionhost.Host with one
// registered projection and a pre-seeded event in the journal.
func newTestProjectionHost(t *testing.T) *projectionhost.Host {
	t.Helper()

	store := memory.NewMemoryStore()

	aggID := id.NewStreamID()

	evt, err := event.New(
		event.Type("test.event"),
		aggID,
		"TestAggregate",
		1,
		map[string]string{"k": "v"},
	)
	if err != nil {
		t.Fatalf("event.New: %v", err)
	}

	ref := id.StreamRef{Type: "TestAggregate", ID: aggID}
	if err := store.AppendBatch(context.Background(), ref, []event.Event{evt}); err != nil {
		t.Fatalf("AppendBatch: %v", err)
	}

	host, err := projectionhost.New(store, memory.NewMemoryCheckpointStore())
	if err != nil {
		t.Fatalf("projectionhost.New: %v", err)
	}

	if err := host.Register(&countingProjection{name: "test-projection", count: 0}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	return host
}

// TestOverviewStats_WithProjectionHost exercises the ProjectionHost branch
// of overviewStats, which classifies projection health from WorkerState data.
func TestOverviewStats_WithProjectionHost(t *testing.T) {
	t.Parallel()

	host := newTestProjectionHost(t)

	ctx := t.Context()

	if err := host.Start(ctx); err != nil {
		t.Fatalf("Start: %v", err)
	}

	defer func() { _ = host.Stop() }()

	eventually(t, 5*time.Second, func() bool { return workersStarted(host) })

	d := MustNew(Config{Journal: stubJournal{}, ProjectionHost: host})

	stats := d.overviewStats(ctx)

	if len(stats.Projections) == 0 {
		t.Fatal("expected at least 1 projection in stats")
	}

	if stats.HealthStatus == "" {
		t.Fatal("expected non-empty HealthStatus when ProjectionHost is set")
	}

	pr := stats.Projections[0]
	if pr.Name != "test-projection" {
		t.Errorf("expected projection name 'test-projection', got %q", pr.Name)
	}
}

// TestOverviewStats_ProjectionHostHealthClassification verifies that
// overviewStats correctly classifies health based on projection worker status.
// After stopping the host, workers are "stopped" — a healthy terminal state
// (journal-only hosts drain to "stopped" once fully caught up, matching the
// root library's live/stopped=ready readiness semantics), so the overview
// reports Healthy with StatusGood.
func TestOverviewStats_ProjectionHostHealthClassification(t *testing.T) {
	t.Parallel()

	host := newTestProjectionHost(t)

	ctx := t.Context()

	if err := host.Start(ctx); err != nil {
		t.Fatalf("Start: %v", err)
	}

	eventually(t, 5*time.Second, func() bool { return workersStarted(host) })

	_ = host.Stop()

	d := MustNew(Config{Journal: stubJournal{}, ProjectionHost: host})
	stats := d.overviewStats(ctx)

	if len(stats.Projections) == 0 {
		t.Fatal("expected at least 1 projection")
	}

	// After Stop, worker status is "stopped" → statusGood → Healthy.
	if stats.HealthStatus != "Healthy" {
		t.Errorf("expected HealthStatus 'Healthy' after stop, got %q", stats.HealthStatus)
	}

	if stats.HealthKind != statusGood {
		t.Errorf("expected HealthKind %q, got %q", statusGood, stats.HealthKind)
	}
}

// TestDLQIndexHandler_WithProjectionHost verifies that dlqIndexHandler
// renders projection links when ProjectionHost is populated.
func TestDLQIndexHandler_WithProjectionHost(t *testing.T) {
	t.Parallel()

	host := newTestProjectionHost(t)

	ctx := t.Context()

	if err := host.Start(ctx); err != nil {
		t.Fatalf("Start: %v", err)
	}

	defer func() { _ = host.Stop() }()

	eventually(t, 5*time.Second, func() bool { return workersStarted(host) })

	d := MustNew(Config{Journal: stubJournal{}, ProjectionHost: host})

	req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/dead-letters", nil)
	rr := httptest.NewRecorder()
	d.dlqIndexHandler(rr, req)

	body := rr.Body.String()

	if !strings.Contains(body, "test-projection") {
		t.Errorf("expected body to contain projection link 'test-projection', got:\n%s", body)
	}

	if !strings.Contains(body, "/dead-letters/test-projection") {
		t.Errorf("expected body to contain link href, got:\n%s", body)
	}
}

// TestDLQIndexHandler_ShowsDeadLetterCounts verifies that the DLQ index
// displays the dead-letter count per projection.
func TestDLQIndexHandler_ShowsDeadLetterCounts(t *testing.T) {
	t.Parallel()

	host := newTestProjectionHost(t)

	ctx := t.Context()

	if err := host.Start(ctx); err != nil {
		t.Fatalf("Start: %v", err)
	}

	defer func() { _ = host.Stop() }()

	eventually(t, 5*time.Second, func() bool { return workersStarted(host) })

	entries := []projectionhost.DeadLetterEntry{
		{ProjectionName: "test-projection", EventID: "evt-1", EventType: "test.event"},
		{ProjectionName: "test-projection", EventID: "evt-2", EventType: "test.event"},
	}

	d := MustNew(Config{
		Journal:         stubJournal{},
		ProjectionHost:  host,
		DeadLetterStore: &populatedDeadLetterStore{entries: entries},
	})

	req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/dead-letters", nil)
	rr := httptest.NewRecorder()
	d.dlqIndexHandler(rr, req)

	body := rr.Body.String()

	if !strings.Contains(body, "Dead Letters") {
		t.Fatalf("expected count column header, got:\n%s", body)
	}

	// The count (2) should appear as the library badge's text content.
	if !strings.Contains(body, "2</span>") {
		t.Errorf("expected dead-letter count '2' in body, got:\n%s", body)
	}
}

// TestOverview_HealthStatCard verifies that the overview shows a System Health
// stat card when projections are configured.
func TestOverview_HealthStatCard(t *testing.T) {
	t.Parallel()

	host := newTestProjectionHost(t)

	ctx := t.Context()

	if err := host.Start(ctx); err != nil {
		t.Fatalf("Start: %v", err)
	}

	defer func() { _ = host.Stop() }()

	eventually(t, 5*time.Second, func() bool { return workersStarted(host) })

	d := MustNew(Config{Journal: stubJournal{}, ProjectionHost: host})

	req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()
	d.overviewHandler(rr, req)

	body := rr.Body.String()

	if !strings.Contains(body, "System Health") {
		t.Errorf("expected System Health stat card, got:\n%s", body)
	}

	value, ok := statValueByHTMLID(body, "stat-system-health")
	if !ok {
		t.Fatalf("expected stat-system-health card, got:\n%s", body)
	}

	if value != "Healthy" {
		t.Errorf(
			"expected healthy stat card for drained journal-only host (stopped = ready), got %q",
			value,
		)
	}
}

// TestProjectionDetailHandler_Renders verifies that the projection detail
// page renders with checkpoint, processed count, and DLQ link.
func TestProjectionDetailHandler_Renders(t *testing.T) {
	t.Parallel()

	host := newTestProjectionHost(t)

	ctx := t.Context()

	if err := host.Start(ctx); err != nil {
		t.Fatalf("Start: %v", err)
	}

	defer func() { _ = host.Stop() }()

	eventually(t, 5*time.Second, func() bool { return workersStarted(host) })

	d := MustNew(Config{Journal: stubJournal{}, ProjectionHost: host})

	req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/projections/test-projection", nil)
	req.SetPathValue("name", "test-projection")

	rr := httptest.NewRecorder()
	d.projectionDetailHandler(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body: %s)", rr.Code, rr.Body.String())
	}

	body := rr.Body.String()

	if !strings.Contains(body, "test-projection") {
		t.Error("expected projection name in detail page")
	}

	if !strings.Contains(body, "Processed") {
		t.Error("expected Processed stat card")
	}

	if !strings.Contains(body, "Checkpoint") {
		t.Error("expected Checkpoint metadata row")
	}
}

// TestProjectionDetailHandler_NotFound verifies 404 for unknown projection.
func TestProjectionDetailHandler_NotFound(t *testing.T) {
	t.Parallel()

	host := newTestProjectionHost(t)

	ctx := t.Context()

	if err := host.Start(ctx); err != nil {
		t.Fatalf("Start: %v", err)
	}

	defer func() { _ = host.Stop() }()

	eventually(t, 5*time.Second, func() bool { return workersStarted(host) })

	d := MustNew(Config{Journal: stubJournal{}, ProjectionHost: host})

	req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/projections/unknown", nil)
	req.SetPathValue("name", "unknown")

	rr := httptest.NewRecorder()
	d.projectionDetailHandler(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rr.Code)
	}
}

// eventually replaces the fixed startup sleeps with a condition poll: it
// fails the test if the condition does not hold within the timeout (10ms
// tick). Timeout is a few seconds so a wedged worker fails fast with a
// marker instead of hanging the suite.
//
//nolint:unparam // timeout kept as a parameter for signature parity with the setup module's helper; call sites use 5s today
func eventually(t *testing.T, timeout time.Duration, cond func() bool) {
	t.Helper()

	deadline := time.Now().Add(timeout)

	for !cond() {
		if time.Now().After(deadline) {
			t.Fatal("condition never held within timeout")
		}

		time.Sleep(10 * time.Millisecond)
	}
}

// workersStarted reports whether every registered worker has left idle —
// Start's per-worker goroutines are up (a journal-only worker settles at
// live while subscribed or stopped once fully drained; idle means the
// goroutine has not started yet). This is the observable the old fixed
// 200ms waits approximated.
func workersStarted(host *projectionhost.Host) bool {
	states := host.Status()
	if len(states) == 0 {
		return false
	}

	for _, s := range states {
		if s.Status == projectionhost.WorkerIdle {
			return false
		}
	}

	return true
}
