package setup

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/larsartmann/cqrs-htmx/usermgmt/v4"
	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/event/v4/eventtest"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
	memorystorage "github.com/larsartmann/go-cqrs-lite/storage/memory/v4"
	"github.com/larsartmann/go-sse"
)

func TestBundle_SSEHandlerFilterScopesReplay(t *testing.T) {
	t.Parallel()

	store := memorystorage.NewMemoryStore()
	bus := eventtest.NewFakeBus()

	aggID := id.NewStreamID()
	ref := id.NewStreamRef("User", aggID)

	evtKeep, err := event.New("user.created", aggID, "User", event.Version(1), struct{}{})
	if err != nil {
		t.Fatalf("create event 1: %v", err)
	}

	evtDrop, err := event.New("audit.noise", aggID, "User", event.Version(2), struct{}{})
	if err != nil {
		t.Fatalf("create event 2: %v", err)
	}

	if err := store.Save(context.Background(), ref, []event.Event{evtKeep, evtDrop}, event.Version(0)); err != nil {
		t.Fatalf("Save: %v", err)
	}

	bundle, err := New(Config{
		Title:      "Filtered",
		SSEPath:    "/sse",
		EventStore: store,
		EventBus:   bus,
		SSEFilter: func(e sse.Event) bool {
			// The domain event type rides inside the JSON envelope (see
			// transport.DomainEventToSSE); consumers filter on whatever
			// dimension they need. This test keeps only user-created events.
			return strings.Contains(e.Data, `"type":"user.created"`)
		},
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer func() { _ = bundle.Close() }()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	req := httptest.NewRequest(http.MethodGet, "/sse", nil)
	req = req.WithContext(ctx)
	req = req.WithContext(usermgmt.WithUser(req.Context(), &usermgmt.User{ID: usermgmt.GenerateUserID()}))

	rec := newStreamRecorder()

	done := make(chan struct{})
	go func() {
		bundle.sseHandler().ServeHTTP(rec, req)
		close(done)
	}()

	// The handler replays on its own goroutine: poll until the matching frame
	// has flushed instead of sleeping past the write (5s deadline, 10ms tick).
	waitUntilBodyContains(t, rec, evtKeep.ID().String())
	cancel()
	<-done

	body := rec.Body.String()

	if !strings.Contains(body, evtKeep.ID().String()) {
		t.Errorf("body should contain the matching event ID %q\nbody:\n%s", evtKeep.ID().String(), body)
	}

	if strings.Contains(body, evtDrop.ID().String()) {
		t.Errorf("body should NOT contain the filtered-out event ID %q — replay must filter fail-closed\nbody:\n%s",
			evtDrop.ID().String(), body)
	}
}

func TestBundle_SSEHandlerReplay(t *testing.T) {
	t.Parallel()

	store := memorystorage.NewMemoryStore()
	bus := eventtest.NewFakeBus()

	aggID := id.NewStreamID()
	ref := id.NewStreamRef("User", aggID)

	evt1, err := event.New("user.created", aggID, "User", event.Version(1), struct{}{})
	if err != nil {
		t.Fatalf("create event 1: %v", err)
	}

	evt2, err := event.New("user.updated", aggID, "User", event.Version(2), struct{}{})
	if err != nil {
		t.Fatalf("create event 2: %v", err)
	}

	if err := store.Save(context.Background(), ref, []event.Event{evt1, evt2}, event.Version(0)); err != nil {
		t.Fatalf("Save: %v", err)
	}

	bundle, err := New(Config{
		Title:      "Replay",
		SSEPath:    "/sse",
		EventStore: store,
		EventBus:   bus,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer func() { _ = bundle.Close() }()

	if bundle.sseStore == nil {
		t.Fatal("sseStore must be built when EventStore implements event.Journal")
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	req := httptest.NewRequest(http.MethodGet, "/sse", nil)
	req = req.WithContext(ctx)
	req.Header.Set("Last-Event-ID", evt1.ID().String())

	// Inject an authenticated user so requireSession passes.
	req = req.WithContext(usermgmt.WithUser(req.Context(), &usermgmt.User{ID: usermgmt.GenerateUserID()}))

	rec := newStreamRecorder()

	done := make(chan struct{})
	go func() {
		bundle.sseHandler().ServeHTTP(rec, req)
		close(done)
	}()

	// The handler replays on its own goroutine: poll until the replayed frame
	// has flushed instead of sleeping past the write (5s deadline, 10ms tick).
	waitUntilBodyContains(t, rec, evt2.ID().String())
	cancel()
	<-done

	body := rec.Body.String()

	if !strings.Contains(body, evt2.ID().String()) {
		t.Errorf("body should contain replayed event 2 ID %q\nbody:\n%s", evt2.ID().String(), body)
	}

	if strings.Contains(body, evt1.ID().String()) {
		t.Errorf("body should NOT contain the cursor event 1 ID %q\nbody:\n%s", evt1.ID().String(), body)
	}
}

func TestBundle_SSEHandlerInitialBackfill(t *testing.T) {
	t.Parallel()

	store := memorystorage.NewMemoryStore()
	bus := eventtest.NewFakeBus()

	aggID := id.NewStreamID()
	ref := id.NewStreamRef("User", aggID)

	evt, err := event.New("user.created", aggID, "User", event.Version(1), struct{}{})
	if err != nil {
		t.Fatalf("create event: %v", err)
	}

	if err := store.Save(context.Background(), ref, []event.Event{evt}, event.Version(0)); err != nil {
		t.Fatalf("Save: %v", err)
	}

	bundle, err := New(Config{
		Title:      "Backfill",
		SSEPath:    "/sse",
		EventStore: store,
		EventBus:   bus,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer func() { _ = bundle.Close() }()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	req := httptest.NewRequest(http.MethodGet, "/sse", nil)
	req = req.WithContext(ctx)
	req = req.WithContext(usermgmt.WithUser(req.Context(), &usermgmt.User{ID: usermgmt.GenerateUserID()}))

	rec := newStreamRecorder()

	done := make(chan struct{})
	go func() {
		bundle.sseHandler().ServeHTTP(rec, req)
		close(done)
	}()

	// The handler backfills on its own goroutine: poll until the backfilled
	// frame has flushed instead of sleeping past the write (5s deadline).
	waitUntilBodyContains(t, rec, evt.ID().String())
	cancel()
	<-done

	body := rec.Body.String()

	if !strings.Contains(body, evt.ID().String()) {
		t.Errorf("body should contain backfilled event ID %q\nbody:\n%s", evt.ID().String(), body)
	}
}

// TestBundle_SSEHeartbeatEmission asserts keep-alive comment frames are sent
// while the SSE handler runs, so reverse proxies do not kill idle connections.
func TestBundle_SSEHeartbeatEmission(t *testing.T) {
	t.Parallel()

	store := memorystorage.NewMemoryStore()
	bus := eventtest.NewFakeBus()

	bundle, err := New(Config{
		Title:                "Heartbeat",
		SSEPath:              "/sse",
		SSEHeartbeatInterval: 10 * time.Millisecond,
		EventStore:           store,
		EventBus:             bus,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer func() { _ = bundle.Close() }()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	req := httptest.NewRequest(http.MethodGet, "/sse", nil)
	req = req.WithContext(ctx)
	req = req.WithContext(usermgmt.WithUser(req.Context(), &usermgmt.User{ID: usermgmt.GenerateUserID()}))

	rec := httptest.NewRecorder()

	done := make(chan struct{})
	go func() {
		bundle.sseHandler().ServeHTTP(rec, req)
		close(done)
	}()

	time.Sleep(50 * time.Millisecond)
	cancel()
	<-done

	body := rec.Body.String()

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

// TestBundle_SSESubscribeAllFails asserts that New returns an error when the
// event bus cannot accept the SSE bridge subscription — a dead feed answering
// 200 is worse than failing fast at construction.
func TestBundle_SSESubscribeAllFails(t *testing.T) {
	t.Parallel()

	store := memorystorage.NewMemoryStore()
	bus := eventtest.NewFakeBus().
		SubscribeAllFn(func(_ event.Handler) error {
			return errors.New("bus subscription refused")
		})

	bundle, err := New(Config{
		Title:      "FailFast",
		SSEPath:    "/sse",
		EventStore: store,
		EventBus:   bus,
	})
	if err == nil {
		t.Fatal("expected New to return an error when SubscribeAll fails")
	}

	if bundle != nil {
		t.Fatal("expected nil bundle when SubscribeAll fails")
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
