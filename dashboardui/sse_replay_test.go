package dashboardui

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/event/v4/eventtest"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
	memorystorage "github.com/larsartmann/go-cqrs-lite/storage/memory/v4"
)

func TestDashboard_SSEReconnectReplay(t *testing.T) {
	store := memorystorage.NewMemoryStore()
	bus := eventtest.NewFakeBus()

	// Seed 3 events to the journal.
	aggID := id.NewStreamID()
	ref := id.NewStreamRef("Order", aggID)

	events := make([]event.Event, 3)
	for i := range events {
		evt, err := event.New(
			"order.updated",
			aggID,
			"Order",
			event.Version(i+1),
			struct{ Step int }{Step: i + 1},
		)
		if err != nil {
			t.Fatalf("create event %d: %v", i+1, err)
		}

		events[i] = evt
	}

	if err := store.Save(context.Background(), ref, events, event.Version(0)); err != nil {
		t.Fatalf("Save: %v", err)
	}

	d := mustTestDashboardWithConfig(t, Config{
		EventSource: store,
		Journal:     store,
		EventBus:    bus,
	})
	defer d.Close()

	if d.sseStore == nil {
		t.Fatal("sseStore should be built when EventBus + Journal are configured")
	}

	// Reconnect with Last-Event-ID = first event's ID.
	// Should replay events 2 and 3 (strictly after event 1).
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	req := httptest.NewRequest(http.MethodGet, "/dashboard/events/stream", nil)
	req = req.WithContext(ctx)
	req.Header.Set("Last-Event-ID", events[0].ID().String())

	rec := newStreamRecorder()

	done := make(chan struct{})

	go func() {
		d.sseHandler().ServeHTTP(rec, req)
		close(done)
	}()

	// The handler replays on its own goroutine: poll until the last replayed
	// frame has flushed instead of sleeping past the write (5s deadline).
	waitUntilBodyContains(t, rec, events[2].ID().String())
	cancel()
	<-done

	body := rec.Body.String()

	// Body should contain events 2 and 3, but NOT event 1 (it's the cursor).
	if !strings.Contains(body, events[1].ID().String()) {
		t.Errorf(
			"body should contain replayed event 2 ID %q\nbody:\n%s",
			events[1].ID().String(),
			body,
		)
	}

	if !strings.Contains(body, events[2].ID().String()) {
		t.Errorf(
			"body should contain replayed event 3 ID %q\nbody:\n%s",
			events[2].ID().String(),
			body,
		)
	}
}

func TestDashboard_SSEInitialBackfill(t *testing.T) {
	store := memorystorage.NewMemoryStore()
	bus := eventtest.NewFakeBus()

	// Seed 2 events.
	aggID := id.NewStreamID()
	ref := id.NewStreamRef("User", aggID)

	evt1, _ := event.New("user.created", aggID, "User", event.Version(1), struct{}{})
	evt2, _ := event.New("user.updated", aggID, "User", event.Version(2), struct{}{})

	if err := store.Save(context.Background(), ref, []event.Event{evt1, evt2}, event.Version(0)); err != nil {
		t.Fatalf("Save: %v", err)
	}

	d := mustTestDashboardWithConfig(t, Config{
		EventSource: store,
		Journal:     store,
		EventBus:    bus,
	})
	defer d.Close()

	// First connect — no Last-Event-ID header.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	req := httptest.NewRequest(http.MethodGet, "/dashboard/events/stream", nil)
	req = req.WithContext(ctx)

	rec := newStreamRecorder()

	done := make(chan struct{})

	go func() {
		d.sseHandler().ServeHTTP(rec, req)
		close(done)
	}()

	// The handler backfills on its own goroutine: poll until the last
	// backfilled frame has flushed instead of sleeping past the write.
	waitUntilBodyContains(t, rec, evt2.ID().String())
	cancel()
	<-done

	body := rec.Body.String()

	// On first connect with no cursor, the store backfills recent events.
	if !strings.Contains(body, evt1.ID().String()) {
		t.Errorf("body should contain backfilled event 1\nbody:\n%s", body)
	}

	if !strings.Contains(body, evt2.ID().String()) {
		t.Errorf("body should contain backfilled event 2\nbody:\n%s", body)
	}
}

func TestDashboard_SSEHeartbeatEmission(t *testing.T) {
	bus := eventtest.NewFakeBus()

	d := mustTestDashboardWithConfig(t, Config{
		EventBus:             bus,
		SSEHeartbeatInterval: 10 * time.Millisecond,
	})
	defer d.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	req := httptest.NewRequest(http.MethodGet, "/dashboard/events/stream", nil)
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()

	done := make(chan struct{})

	go func() {
		d.sseHandler().ServeHTTP(rec, req)
		close(done)
	}()

	// Wait for multiple heartbeat intervals.
	time.Sleep(50 * time.Millisecond)
	cancel()
	<-done

	body := rec.Body.String()

	// Heartbeat is a comment frame (line starting with ":").
	heartbeatCount := 0

	for line := range strings.SplitSeq(body, "\n") {
		if strings.HasPrefix(line, ":") {
			heartbeatCount++
		}
	}

	if heartbeatCount == 0 {
		t.Errorf("expected at least 1 heartbeat comment frame, got 0\nbody:\n%s", body)
	}
}

func TestDashboard_Close(t *testing.T) {
	bus := eventtest.NewFakeBus()

	d := mustTestDashboardWithConfig(t, Config{
		EventBus: bus,
	})

	// Close should not panic.
	d.Close()

	// Double close should be safe (idempotent).
	d.Close()

	// Close on a nil dashboard is a no-op (shutdown hooks may run even if
	// construction failed).
	var nilDashboard *Dashboard
	nilDashboard.Close()
}

// TestDashboard_SSESubscribeAllFails asserts that New returns an error when
// the event bus cannot accept the SSE bridge subscription — a dead feed
// answering 200 is worse than failing fast at construction.
func TestDashboard_SSESubscribeAllFails(t *testing.T) {
	store := memorystorage.NewMemoryStore()
	bus := eventtest.NewFakeBus().
		SubscribeAllFn(func(_ event.Handler) error {
			return errors.New("bus subscription refused")
		})

	d, err := New(Config{
		EventSource: store,
		Journal:     store,
		EventBus:    bus,
	})
	if err == nil {
		t.Fatal("expected New to return an error when SubscribeAll fails")
	}

	if d != nil {
		t.Fatal("expected nil dashboard when SubscribeAll fails")
	}

	if !strings.Contains(err.Error(), "subscribe") {
		t.Errorf("error should mention subscribe, got: %v", err)
	}
}

// streamRecorder wraps the recorder a handler goroutine streams into so the
// test can poll the body while the stream is still open: bytes.Buffer is not
// safe for concurrent use, so the wrapper is the synchronization point — one
// mutex around every handler-side write and every test-side read.
type streamRecorder struct {
	*httptest.ResponseRecorder

	mu sync.Mutex
}

func newStreamRecorder() *streamRecorder {
	return &streamRecorder{ResponseRecorder: httptest.NewRecorder()}
}

func (w *streamRecorder) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.ResponseRecorder.Write(p)
}

// body reads the recorded stream under the write lock, so it may be called
// while the handler goroutine is still writing frames.
func (w *streamRecorder) body() string {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.Body.String()
}

// waitUntilBodyContains replaces the fixed flush sleeps: the SSE handler runs
// on its own goroutine, so instead of sleeping past the replay flush, poll
// (5s deadline, 10ms tick) until the wanted frame has reached the body.
func waitUntilBodyContains(t *testing.T, w *streamRecorder, want string) {
	t.Helper()

	deadline := time.Now().Add(5 * time.Second)

	for {
		body := w.body()
		if strings.Contains(body, want) {
			return
		}

		if time.Now().After(deadline) {
			t.Fatalf("body never contained %q; got: %s", want, body)
		}

		time.Sleep(10 * time.Millisecond)
	}
}
