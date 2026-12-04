package transport

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/larsartmann/go-sse"
)

// fakeSSEStore is a minimal sse.EventStore for testing ServeDomainEvents.
type fakeSSEStore struct {
	events []sse.Event
}

// failingSSEStore fails every replay read, for the cursor-logging test.
type failingSSEStore struct {
	err error
}

func (s *failingSSEStore) EventsAfter(sse.EventID) ([]sse.Event, error) {
	return nil, s.err
}

func (s *fakeSSEStore) EventsAfter(lastID sse.EventID) ([]sse.Event, error) {
	if lastID.Get() == "" {
		return s.events, nil
	}

	for i, evt := range s.events {
		if evt.ID.Get() == lastID.Get() {
			return s.events[i+1:], nil
		}
	}

	return nil, nil
}

func TestServeDomainEvents_NilBroadcaster_503(t *testing.T) {
	t.Parallel()

	h := ServeDomainEvents(nil, nil, 0)
	req := httptest.NewRequest(http.MethodGet, "/events", nil)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d", rec.Code)
	}

	if !strings.Contains(rec.Body.String(), "SSE not available") {
		t.Fatalf("expected default unavailable message, got %q", rec.Body.String())
	}
}

func TestServeDomainEvents_NilBroadcaster_CustomMessage(t *testing.T) {
	t.Parallel()

	h := ServeDomainEvents(nil, nil, 0, WithSSEUnavailableMessage("no bus"))
	req := httptest.NewRequest(http.MethodGet, "/events", nil)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d", rec.Code)
	}

	if !strings.Contains(rec.Body.String(), "no bus") {
		t.Fatalf("expected custom unavailable message, got %q", rec.Body.String())
	}
}

func TestServeDomainEvents_RetryHintFirstOnWire(t *testing.T) {
	t.Parallel()

	b := sse.NewBroadcaster[sse.Event]()
	defer b.Close()

	h := ServeDomainEvents(b, nil, 0)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	req := httptest.NewRequest(http.MethodGet, "/events", nil).WithContext(ctx)
	rec := newStreamRecorder()

	done := make(chan struct{})

	go func() {
		h.ServeHTTP(rec, req)
		close(done)
	}()

	waitUntilBodyContains(t, rec, "connected")
	cancel()
	<-done

	body := rec.Body.String()

	if !strings.HasPrefix(body, "retry: 5000\n\n") {
		t.Errorf("stream should start with the retry hint, got prefix %q", body[:min(len(body), 30)])
	}

	if !strings.Contains(body, "connected") {
		t.Error("body should still contain the connected event")
	}
}

func TestServeDomainEvents_ConnectedAndLivePump(t *testing.T) {
	t.Parallel()

	b := sse.NewBroadcaster[sse.Event]()
	defer b.Close()

	h := ServeDomainEvents(b, nil, 0)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	req := httptest.NewRequest(http.MethodGet, "/events", nil).WithContext(ctx)
	rec := newStreamRecorder()

	done := make(chan struct{})

	go func() {
		h.ServeHTTP(rec, req)
		close(done)
	}()

	// The handler subscribes before sending "connected", so a full
	// SubscriberCount proves the broadcast cannot be missed.
	waitForSubscribers(t, b, 1)

	b.Broadcast(sse.Event{Event: "ping", Data: "hello"})

	waitUntilBodyContains(t, rec, "hello")
	cancel()
	<-done

	body := rec.Body.String()

	if !strings.Contains(body, "connected") {
		t.Errorf("body should contain connected event\nbody:\n%s", body)
	}

	if !strings.Contains(body, "hello") {
		t.Errorf("body should contain live-pumped event data\nbody:\n%s", body)
	}
}

func TestServeDomainEvents_ReplayFromStore(t *testing.T) {
	t.Parallel()

	b := sse.NewBroadcaster[sse.Event]()
	defer b.Close()

	store := &fakeSSEStore{events: []sse.Event{
		{Event: "replayed", Data: "old-event", ID: sse.NewEventID("evt-1")},
	}}

	h := ServeDomainEvents(b, store, 0)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	req := httptest.NewRequest(http.MethodGet, "/events", nil).WithContext(ctx)
	rec := newStreamRecorder()

	done := make(chan struct{})

	go func() {
		h.ServeHTTP(rec, req)
		close(done)
	}()

	waitUntilBodyContains(t, rec, "old-event")
	cancel()
	<-done

	body := rec.Body.String()

	if !strings.Contains(body, "old-event") {
		t.Errorf("body should contain replayed event from store\nbody:\n%s", body)
	}
}

// TestServeDomainEvents_ReplayFailureLogsCursor mechanizes the erraudit
// boundary annotation on replayAdjustedStore.EventsAfter: a failing store's
// error propagates verbatim (the adapter is a pass-through), and the cursor
// context the linter believes lost is logged at the handler boundary with the
// replay-failure warning. This test drives the UNFILTERED branch; the
// filtered branch (WithSSEFilter) has its own twin below.
func TestServeDomainEvents_ReplayFailureLogsCursor(t *testing.T) {
	failing := &failingSSEStore{err: errors.New("journal read failed")}

	logBuf := &lockedBuffer{}

	prevLog := slog.Default()

	slog.SetDefault(slog.New(slog.NewTextHandler(logBuf, &slog.HandlerOptions{Level: slog.LevelWarn})))
	t.Cleanup(func() { slog.SetDefault(prevLog) })

	b := sse.NewBroadcaster[sse.Event]()
	defer b.Close()

	h := ServeDomainEvents(b, failing, 0)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	req := httptest.NewRequest(http.MethodGet, "/events", nil).WithContext(ctx)
	req.Header.Set("Last-Event-ID", "evt-42")

	rec := httptest.NewRecorder()

	done := make(chan struct{})

	go func() {
		h.ServeHTTP(rec, req)
		close(done)
	}()

	// The warning is written by the handler goroutine into the shared log
	// buffer; poll under its lock instead of sleeping past the write.
	waitUntilCondition(t, "SSE replay failure logged", func() bool {
		return strings.Contains(logBuf.String(), "SSE replay failed")
	})
	cancel()
	<-done

	logs := logBuf.String()
	if !strings.Contains(logs, "SSE replay failed") {
		t.Fatalf("expected a replay-failure warning, got:\n%s", logs)
	}

	if !strings.Contains(logs, "lastEventID=evt-42") {
		t.Errorf("replay-failure warning must carry the cursor context, got:\n%s", logs)
	}

	if !strings.Contains(rec.Body.String(), "connected") {
		t.Errorf("replay failure must not kill the stream, body:\n%s", rec.Body.String())
	}
}

// TestServeDomainEvents_ReplayFailureLogsCursor_FilteredPath is the filtered
// twin: WithSSEFilter routes replay through filteredReplayStore, whose
// EventsAfterFiltered propagates the store error verbatim (the second
// //nolint:erraudit boundary), and the handler's filter != nil branch must
// warn with the same cursor context.
func TestServeDomainEvents_ReplayFailureLogsCursor_FilteredPath(t *testing.T) {
	failing := &failingSSEStore{err: errors.New("journal read failed")}

	logBuf := &lockedBuffer{}

	prevLog := slog.Default()

	slog.SetDefault(slog.New(slog.NewTextHandler(logBuf, &slog.HandlerOptions{Level: slog.LevelWarn})))
	t.Cleanup(func() { slog.SetDefault(prevLog) })

	b := sse.NewBroadcaster[sse.Event]()
	defer b.Close()

	h := ServeDomainEvents(b, failing, 0, WithSSEFilter(func(sse.Event) bool { return true }))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	req := httptest.NewRequest(http.MethodGet, "/events", nil).WithContext(ctx)
	req.Header.Set("Last-Event-ID", "evt-42")

	rec := httptest.NewRecorder()

	done := make(chan struct{})

	go func() {
		h.ServeHTTP(rec, req)
		close(done)
	}()

	// The warning is written by the handler goroutine into the shared log
	// buffer; poll under its lock instead of sleeping past the write.
	waitUntilCondition(t, "SSE replay failure logged", func() bool {
		return strings.Contains(logBuf.String(), "SSE replay failed")
	})
	cancel()
	<-done

	logs := logBuf.String()
	if !strings.Contains(logs, "SSE replay failed") {
		t.Fatalf("expected a replay-failure warning on the filtered path, got:\n%s", logs)
	}

	if !strings.Contains(logs, "lastEventID=evt-42") {
		t.Errorf("filtered replay-failure warning must carry the cursor context, got:\n%s", logs)
	}

	if !strings.Contains(rec.Body.String(), "connected") {
		t.Errorf("replay failure must not kill the stream, body:\n%s", rec.Body.String())
	}
}

func TestServeDomainEvents_HeartbeatEmission(t *testing.T) {
	t.Parallel()

	b := sse.NewBroadcaster[sse.Event]()
	defer b.Close()

	h := ServeDomainEvents(b, nil, 10*time.Millisecond)

	// Under load the stream goroutine can miss a whole window before it is
	// scheduled once, so the stream gets a few windows before a missing
	// heartbeat counts as a regression.
	const attempts = 5

	var body string

	for range attempts {
		body = captureStreamFor(t, h)

		if heartbeatFrames(body) > 0 {
			return
		}
	}

	t.Errorf("expected at least 1 heartbeat comment frame in %d streams, got 0\nlast body:\n%s", attempts, body)
}

// captureStreamFor serves one event stream until its first heartbeat comment
// frame has been flushed (5s deadline) and returns the bytes it wrote.
func captureStreamFor(t *testing.T, h http.Handler) string {
	t.Helper()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	req := httptest.NewRequest(http.MethodGet, "/events", nil).WithContext(ctx)
	rec := newStreamRecorder()

	done := make(chan struct{})

	go func() {
		h.ServeHTTP(rec, req)
		close(done)
	}()

	waitUntilCondition(t, "heartbeat comment frame flushed", func() bool {
		return heartbeatFrames(rec.body()) > 0
	})

	cancel()
	<-done

	return rec.body()
}

// heartbeatFrames counts the comment frames of a stream body: the lines that
// start with ":".
func heartbeatFrames(body string) int {
	count := 0

	for line := range strings.SplitSeq(body, "\n") {
		if strings.HasPrefix(line, ":") {
			count++
		}
	}

	return count
}

func TestServeDomainEvents_ReplayCursored(t *testing.T) {
	t.Parallel()

	b := sse.NewBroadcaster[sse.Event]()
	defer b.Close()

	store := &fakeSSEStore{events: []sse.Event{
		{Event: "a", Data: "one", ID: sse.NewEventID("1")},
		{Event: "b", Data: "two", ID: sse.NewEventID("2")},
		{Event: "c", Data: "three", ID: sse.NewEventID("3")},
	}}

	h := ServeDomainEvents(b, store, 0)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	req := httptest.NewRequest(http.MethodGet, "/events", nil).WithContext(ctx)
	req.Header.Set("Last-Event-ID", "1")

	rec := newStreamRecorder()

	done := make(chan struct{})

	go func() {
		h.ServeHTTP(rec, req)
		close(done)
	}()

	// The last replayed frame on the wire proves the cursored backfill is
	// fully flushed before the stream is torn down.
	waitUntilBodyContains(t, rec, "three")
	cancel()
	<-done

	body := rec.Body.String()

	if !strings.Contains(body, "two") {
		t.Errorf("body should contain replayed event after cursor\nbody:\n%s", body)
	}

	if !strings.Contains(body, "three") {
		t.Errorf("body should contain replayed event after cursor\nbody:\n%s", body)
	}

	if strings.Contains(body, "one") {
		t.Errorf("body should NOT contain the cursor event\nbody:\n%s", body)
	}
}

func TestServeDomainEvents_FilteredLive(t *testing.T) {
	t.Parallel()

	b := sse.NewBroadcaster[sse.Event]()
	defer b.Close()

	match := func(evt sse.Event) bool { return strings.Contains(evt.Data, `"streamType":"user"`) }
	h := ServeDomainEvents(b, nil, 0, WithSSEFilter(match))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	req := httptest.NewRequest(http.MethodGet, "/events", nil).WithContext(ctx)
	rec := newStreamRecorder()

	done := make(chan struct{})

	go func() {
		h.ServeHTTP(rec, req)
		close(done)
	}()

	// Subscribe ran before the connected frame, so a full subscriber count
	// proves the filtered broadcasts cannot be missed.
	waitForSubscribers(t, b, 1)

	b.Broadcast(sse.Event{Event: "domain", Data: `{"streamType":"tenant","version":1}`})
	b.Broadcast(sse.Event{Event: "domain", Data: `{"streamType":"user","version":2}`})

	waitUntilBodyContains(t, rec, `"streamType":"user"`)
	cancel()
	<-done

	body := rec.Body.String()

	if !strings.Contains(body, `"streamType":"user"`) {
		t.Errorf("filtered subscriber must receive the matching event\nbody:\n%s", body)
	}

	if strings.Contains(body, `"streamType":"tenant"`) {
		t.Errorf("filtered subscriber must NOT receive the non-matching event\nbody:\n%s", body)
	}
}

func TestServeDomainEvents_FilteredReplay(t *testing.T) {
	t.Parallel()

	b := sse.NewBroadcaster[sse.Event]()
	defer b.Close()

	store := &fakeSSEStore{events: []sse.Event{
		{ID: sse.NewEventID("1"), Event: "domain", Data: `{"streamType":"user","version":1}`},
		{ID: sse.NewEventID("2"), Event: "domain", Data: `{"streamType":"tenant","version":1}`},
		{ID: sse.NewEventID("3"), Event: "domain", Data: `{"streamType":"user","version":2}`},
	}}

	match := func(evt sse.Event) bool { return strings.Contains(evt.Data, `"streamType":"user"`) }
	h := ServeDomainEvents(b, store, 0, WithSSEFilter(match))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	req := httptest.NewRequest(http.MethodGet, "/events", nil).WithContext(ctx)
	rec := newStreamRecorder()

	done := make(chan struct{})

	go func() {
		h.ServeHTTP(rec, req)
		close(done)
	}()

	// Both matching replay events on the wire prove the filtered replay has
	// finished — then disconnect.
	waitUntilCondition(t, "both filtered replay events flushed", func() bool {
		return strings.Count(rec.body(), `"streamType":"user"`) == 2
	})
	cancel()

	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("handler did not return")
	}

	body := rec.Body.String()

	if got := strings.Count(body, `"streamType":"user"`); got != 2 {
		t.Errorf("filtered replay must deliver exactly the 2 matching events, got %d\nbody:\n%s", got, body)
	}

	if strings.Contains(body, `"streamType":"tenant"`) {
		t.Errorf("filtered replay must NOT deliver the non-matching event\nbody:\n%s", body)
	}
}

// blockingSSEStore holds the first-connect replay window open so a live event
// can be broadcast mid-replay — the exact race the subscribe-before-replay
// order in ServeDomainEvents exists to win.
type blockingSSEStore struct {
	events  []sse.Event
	started chan struct{}
	release chan struct{}
}

func (s *blockingSSEStore) EventsAfter(lastID sse.EventID) ([]sse.Event, error) {
	if lastID.Get() == "" {
		close(s.started)
		<-s.release

		return s.events, nil
	}

	return nil, nil
}

func TestServeDomainEvents_ReplayBeforeSubscribe_Ordering(t *testing.T) {
	t.Parallel()

	b := sse.NewBroadcaster[sse.Event]()
	defer b.Close()

	store := &blockingSSEStore{
		events: []sse.Event{
			{Event: "replay", Data: "replay-1"},
			{Event: "replay", Data: "replay-2"},
		},
		started: make(chan struct{}),
		release: make(chan struct{}),
	}

	h := ServeDomainEvents(b, store, 0)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	req := httptest.NewRequest(http.MethodGet, "/events", nil).WithContext(ctx)
	rec := newStreamRecorder()

	done := make(chan struct{})

	go func() {
		h.ServeHTTP(rec, req)
		close(done)
	}()

	<-store.started

	// A live event committed while the replay window is still open must not
	// be lost (the subscription already buffers it) and must be delivered
	// after the older replayed events.
	b.Broadcast(sse.Event{Event: "live", Data: "live-during-replay"})
	close(store.release)

	// The live event on the wire proves replay + live delivery drained the
	// open replay window — then it is safe to disconnect.
	waitUntilBodyContains(t, rec, "live-during-replay")
	cancel()
	<-done

	body := rec.Body.String()

	for _, want := range []string{"replay-1", "replay-2", "live-during-replay"} {
		if !strings.Contains(body, want) {
			t.Fatalf("body missing %q — live event must survive the replay window\nbody:\n%s", want, body)
		}
	}

	if strings.Index(body, "replay-2") > strings.Index(body, "live-during-replay") {
		t.Fatalf("ordering violated: replayed events must precede the live event\nbody:\n%s", body)
	}
}

func TestServeDomainEvents_HeartbeatJoinOnExit(t *testing.T) {
	t.Parallel()

	b := sse.NewBroadcaster[sse.Event]()
	defer b.Close()

	h := ServeDomainEvents(b, nil, 5*time.Millisecond)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	req := httptest.NewRequest(http.MethodGet, "/events", nil).WithContext(ctx)
	rec := newStreamRecorder()

	done := make(chan struct{})

	go func() {
		h.ServeHTTP(rec, req)
		close(done)
	}()

	// At least one heartbeat frame on the wire proves the heartbeat
	// goroutine is live before the join is exercised below.
	waitUntilCondition(t, "first heartbeat frame flushed", func() bool {
		return heartbeatFrames(rec.body()) > 0
	})
	cancel()
	// heartbeat write racing handler teardown is a data race, and net/http
	// forbids touching the ResponseWriter after return. A missing join hangs
	// here until the test timeout; the -race detector catches the write.
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("handler did not return after cancel — heartbeat goroutine not joined")
	}
}

func TestServeDomainEvents_BroadcasterCloseMidStream(t *testing.T) {
	t.Parallel()

	b := sse.NewBroadcaster[sse.Event]()

	h := ServeDomainEvents(b, nil, 0)

	req := httptest.NewRequest(http.MethodGet, "/events", nil).WithContext(t.Context())
	rec := newStreamRecorder()

	done := make(chan struct{})

	go func() {
		h.ServeHTTP(rec, req)
		close(done)
	}()

	// The handler subscribes before sending "connected"; a full subscriber
	// count makes the close below race an actually-connected client.
	waitForSubscribers(t, b, 1)

	// Server shutdown closes the broadcaster while the client is connected:
	// the subscriber channel closes, the handler must return promptly and
	// cleanly (no panic, no hang).
	b.Close()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("handler did not return after broadcaster close")
	}

	if !strings.Contains(rec.Body.String(), "connected") {
		t.Errorf("body should still contain the connected event\nbody:\n%s", rec.Body.String())
	}
}

const fanoutBroadcastMarker = "to-everyone"

func TestServeDomainEvents_ConcurrentClients(t *testing.T) {
	t.Parallel()

	b := sse.NewBroadcaster[sse.Event]()
	defer b.Close()

	h := ServeDomainEvents(b, nil, 0)

	const clients = 16

	recorders := make([]*httptest.ResponseRecorder, clients)
	delivered := make([]chan struct{}, clients)
	dones := make([]chan struct{}, clients)

	for i := range clients {
		req := httptest.NewRequest(http.MethodGet, "/events", nil).WithContext(t.Context())
		rec := httptest.NewRecorder()
		recorders[i] = rec

		delivered[i] = make(chan struct{})
		signal := &deliverySignalWriter{ResponseRecorder: rec, delivered: delivered[i]}

		done := make(chan struct{})
		dones[i] = done

		go func() {
			h.ServeHTTP(signal, req)
			close(done)
		}()
	}

	// The handler subscribes before sending "connected", so a full
	// SubscriberCount proves every client receives the fan-out. The former
	// fixed sleep raced slow goroutines under load: they subscribed after
	// the broadcast and legitimately missed it.
	waitForSubscribers(t, b, clients)

	b.Broadcast(sse.Event{Event: "fanout", Data: fanoutBroadcastMarker})

	for i := range clients {
		select {
		case <-delivered[i]:
		case <-time.After(5 * time.Second):
			t.Fatalf("client %d never received the broadcast", i)
		}
	}

	for i := range clients {
		select {
		case <-dones[i]:
			t.Fatalf("client %d disconnected early", i)
		default:
		}
	}

	// Cancel all clients by closing the broadcaster — every handler returns.
	b.Close()

	for i := range clients {
		select {
		case <-dones[i]:
		case <-time.After(5 * time.Second):
			t.Fatalf("client %d did not return after broadcaster close", i)
		}

		body := recorders[i].Body.String()
		if !strings.Contains(body, fanoutBroadcastMarker) {
			t.Errorf("client %d missed the broadcast\nbody:\n%s", i, body)
		}
	}
}

// deliverySignalWriter closes delivered once the broadcast marker has
// streamed through. The sniff buffer is written and read only by the handler
// goroutine; the channel close is the only cross-goroutine handoff, so the
// test can wait on it race-free.
type deliverySignalWriter struct {
	*httptest.ResponseRecorder

	delivered chan struct{}
	seen      []byte
	once      sync.Once
}

func (w *deliverySignalWriter) Write(p []byte) (int, error) {
	w.seen = append(w.seen, p...)
	if bytes.Contains(w.seen, []byte(fanoutBroadcastMarker)) {
		w.once.Do(func() { close(w.delivered) })
	}

	return w.ResponseRecorder.Write(p)
}

func waitForSubscribers(t *testing.T, b *sse.Broadcaster[sse.Event], want int) {
	t.Helper()

	deadline := time.Now().Add(5 * time.Second)
	for b.SubscriberCount() < want {
		if time.Now().After(deadline) {
			t.Fatalf("only %d/%d clients subscribed within 5s", b.SubscriberCount(), want)
		}

		time.Sleep(2 * time.Millisecond)
	}
}

// streamRecorder wraps the recorder a handler goroutine streams into so the
// test can poll the body while the stream is still open: bytes.Buffer is not
// safe for concurrent use and (in the current toolchain) carries no lock of
// its own, so — like deliverySignalWriter below — the wrapper is the
// synchronization point: one mutex around every handler-side write and every
// test-side read.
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

// waitUntilBodyContains replaces the fixed flush sleeps: the handler runs on
// its own goroutine, so instead of sleeping past the write, poll (5s
// deadline, 10ms tick) until the wanted frame has been flushed to the body.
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

// waitUntilCondition polls a stream condition that is not a plain body
// substring (heartbeat frame counts, logged warnings, deadline flags) with
// the same 5s deadline as waitUntilBodyContains.
func waitUntilCondition(t *testing.T, what string, cond func() bool) {
	t.Helper()

	deadline := time.Now().Add(5 * time.Second)

	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("stream condition %q not met within 5s", what)
		}

		time.Sleep(10 * time.Millisecond)
	}
}

// lockedBuffer collects slog output written by a handler goroutine while the
// test polls it — a plain bytes.Buffer would race.
type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.buf.String()
}

func TestServeDomainEvents_MaxReplayCapsBackfill(t *testing.T) {
	t.Parallel()

	b := sse.NewBroadcaster[sse.Event]()
	defer b.Close()

	events := make([]sse.Event, 0, 10)
	for i := range 10 {
		events = append(events, sse.Event{
			Event: "replayed",
			Data:  fmt.Sprintf("evt-%d", i),
			ID:    sse.NewEventID(fmt.Sprintf("id-%d", i)),
		})
	}

	h := ServeDomainEvents(b, &fakeSSEStore{events: events}, 0, WithSSEMaxReplay(3))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	req := httptest.NewRequest(http.MethodGet, "/events", nil).WithContext(ctx)
	rec := newStreamRecorder()

	done := make(chan struct{})

	go func() {
		h.ServeHTTP(rec, req)
		close(done)
	}()

	// The newest capped frame on the wire proves the tail-cap replay is
	// fully flushed.
	waitUntilBodyContains(t, rec, "evt-9")
	cancel()
	<-done

	body := rec.Body.String()

	// The cap keeps the MOST RECENT 3 events (tail semantics).
	for _, want := range []string{"evt-7", "evt-8", "evt-9"} {
		if !strings.Contains(body, want) {
			t.Errorf("capped replay missing the recent event %q\nbody:\n%s", want, body)
		}
	}

	for _, dropped := range []string{"evt-0", "evt-6"} {
		if strings.Contains(body, dropped) {
			t.Errorf("capped replay must drop the old event %q\nbody:\n%s", dropped, body)
		}
	}
}

func TestServeDomainEvents_ReplayedEventsCarryRetry(t *testing.T) {
	t.Parallel()

	b := sse.NewBroadcaster[sse.Event]()
	defer b.Close()

	store := &fakeSSEStore{events: []sse.Event{
		{Event: "replayed", Data: "backfill", ID: sse.NewEventID("r-1")},
		{Event: "replayed", Data: "backfill", ID: sse.NewEventID("r-2"), Retry: 9999},
	}}

	h := ServeDomainEvents(b, store, 0)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	req := httptest.NewRequest(http.MethodGet, "/events", nil).WithContext(ctx)
	rec := newStreamRecorder()

	done := make(chan struct{})

	go func() {
		h.ServeHTTP(rec, req)
		close(done)
	}()

	// The explicit-retry frame is the last replayed write; seeing it proves
	// both backfill frames (and their retry hints) are flushed.
	waitUntilBodyContains(t, rec, "retry: 9999")
	cancel()
	<-done

	body := rec.Body.String()

	// Unset retry gets the handler default; an explicit retry survives.
	if got := strings.Count(body, "retry: 5000\n"); got < 1 {
		t.Errorf("replayed events without a retry hint must carry the default\nbody:\n%s", body)
	}

	if !strings.Contains(body, "retry: 9999\n") {
		t.Errorf("an explicitly set retry must survive the replay wrapper\nbody:\n%s", body)
	}
}

func TestSSEOptions_MatchesFunctionalOptions(t *testing.T) {
	t.Parallel()

	match := func(sse.Event) bool { return true }
	derive := func(*http.Request) (func(sse.Event) bool, error) { return nil, nil }

	structCfg := serveDomainEventsConfig{}
	structOpts := SSEOptions{
		LogPrefix:          "app",
		UnavailableMessage: "gone",
		Filter:             match,
		RequestFilter:      derive,
		MaxReplay:          7,
	}.Options()

	for _, opt := range structOpts {
		opt(&structCfg)
	}

	funcCfg := serveDomainEventsConfig{}
	for _, opt := range []ServeDomainEventsOption{
		WithSSELogPrefix("app"),
		WithSSEUnavailableMessage("gone"),
		WithSSEFilter(match),
		WithRequestFilter(derive),
		WithSSEMaxReplay(7),
	} {
		opt(&funcCfg)
	}

	if structCfg.logPrefix != funcCfg.logPrefix ||
		structCfg.unavailableMessage != funcCfg.unavailableMessage ||
		structCfg.maxReplay != funcCfg.maxReplay {
		t.Fatalf("struct and functional options diverged: %+v vs %+v", structCfg, funcCfg)
	}

	// Function values are not comparable; both must be non-nil.
	if structCfg.filter == nil || funcCfg.filter == nil {
		t.Fatal("both configurations must carry the filter predicate")
	}

	// The per-request filter derivation must survive the conversion too.
	if structCfg.requestFilter == nil || funcCfg.requestFilter == nil {
		t.Fatal("both configurations must carry the request-filter derivation")
	}

	// The zero struct contributes no options at all.
	if got := len(SSEOptions{}.Options()); got != 0 {
		t.Fatalf("zero SSEOptions must produce no options, got %d", got)
	}
}

func TestServeDomainEvents_FilterCapCountsMatchesOnly(t *testing.T) {
	t.Parallel()

	b := sse.NewBroadcaster[sse.Event]()
	defer b.Close()

	// A burst of 8 non-matching events, then 3 matching ones. With a cap of 3
	// applied BEFORE the filter, the entire budget would be consumed by the
	// non-matching burst and the scoped feed would receive zero backfill.
	events := make([]sse.Event, 0, 11)
	for i := range 8 {
		events = append(events, sse.Event{
			Event: "other",
			Data:  fmt.Sprintf("other-%d", i),
			ID:    sse.NewEventID(fmt.Sprintf("id-o-%d", i)),
		})
	}

	for i := range 3 {
		events = append(events, sse.Event{
			Event: "wanted",
			Data:  fmt.Sprintf("want-%d", i),
			ID:    sse.NewEventID(fmt.Sprintf("id-w-%d", i)),
		})
	}

	h := ServeDomainEvents(b, &fakeSSEStore{events: events}, 0,
		WithSSEFilter(func(evt sse.Event) bool { return evt.Event == "wanted" }),
		WithSSEMaxReplay(3),
	)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	req := httptest.NewRequest(http.MethodGet, "/events", nil).WithContext(ctx)
	rec := newStreamRecorder()

	done := make(chan struct{})

	go func() {
		h.ServeHTTP(rec, req)
		close(done)
	}()

	// The last matching frame on the wire proves the whole scoped backfill
	// is flushed before teardown.
	waitUntilBodyContains(t, rec, "want-2")
	cancel()
	<-done

	body := rec.Body.String()

	for _, want := range []string{"want-0", "want-1", "want-2"} {
		if !strings.Contains(body, want) {
			t.Errorf("scoped backfill missing %q — cap was consumed by non-matching events\nbody:\n%s", want, body)
		}
	}

	if strings.Contains(body, "other-") {
		t.Errorf("non-matching event leaked into filtered backfill\nbody:\n%s", body)
	}
}

func TestServeDomainEvents_PanickingFilterPredicateDoesNotKillReplay(t *testing.T) {
	t.Parallel()

	b := sse.NewBroadcaster[sse.Event]()
	defer b.Close()

	events := []sse.Event{
		{Event: "boom", Data: "panics-the-predicate", ID: sse.NewEventID("id-1")},
		{Event: "safe", Data: "fine", ID: sse.NewEventID("id-2")},
	}

	pred := func(evt sse.Event) bool {
		if evt.Event == "boom" {
			panic("consumer predicate bug")
		}

		return evt.Event == "safe"
	}

	h := ServeDomainEvents(b, &fakeSSEStore{events: events}, 0, WithSSEFilter(pred))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	req := httptest.NewRequest(http.MethodGet, "/events", nil).WithContext(ctx)
	rec := newStreamRecorder()

	done := make(chan struct{})

	go func() {
		h.ServeHTTP(rec, req)
		close(done)
	}()

	// The surviving event on the wire proves the recovered replay continued
	// past the panicking predicate — then it is safe to disconnect.
	waitUntilBodyContains(t, rec, "fine")
	cancel()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("handler did not return — panicking replay predicate killed the goroutine")
	}

	if !strings.Contains(rec.Body.String(), "fine") {
		t.Errorf("non-panicking event missing from backfill\nbody:\n%s", rec.Body.String())
	}
}

func TestServeDomainEvents_RequestFilter_PerRequestScoping(t *testing.T) {
	t.Parallel()

	b := sse.NewBroadcaster[sse.Event]()
	defer b.Close()

	derive := func(r *http.Request) (func(sse.Event) bool, error) {
		typ := r.URL.Query().Get("type")
		if typ == "" {
			return nil, nil
		}

		return func(evt sse.Event) bool { return strings.Contains(evt.Data, `"type":"`+typ+`"`) }, nil
	}

	h := ServeDomainEvents(b, nil, 0, WithRequestFilter(derive))

	runStream := func(typ string) (*streamRecorder, context.CancelFunc, chan struct{}) {
		ctx, cancel := context.WithCancel(context.Background())
		req := httptest.NewRequest(http.MethodGet, "/events?type="+typ, nil).WithContext(ctx)
		rec := newStreamRecorder()
		done := make(chan struct{})

		go func() {
			h.ServeHTTP(rec, req)
			close(done)
		}()

		return rec, cancel, done
	}

	recUser, cancelUser, doneUser := runStream("user")
	recTenant, cancelTenant, doneTenant := runStream("tenant")

	// Both derived-filter streams must have subscribed before the fan-out.
	waitForSubscribers(t, b, 2)

	// One broadcast fan-outs to both streams — each must see only its own
	// derived-filter matches.
	b.Broadcast(sse.Event{Event: "domain", Data: `{"type":"user","n":1}`})
	b.Broadcast(sse.Event{Event: "domain", Data: `{"type":"tenant","n":2}`})

	waitUntilBodyContains(t, recUser, `"type":"user"`)
	waitUntilBodyContains(t, recTenant, `"type":"tenant"`)
	cancelUser()
	cancelTenant()
	<-doneUser
	<-doneTenant

	for _, tc := range []struct {
		name string
		body *streamRecorder
		want string
		not  string
	}{
		{name: "user stream", body: recUser, want: `"type":"user"`, not: `"type":"tenant"`},
		{name: "tenant stream", body: recTenant, want: `"type":"tenant"`, not: `"type":"user"`},
	} {
		if !strings.Contains(tc.body.Body.String(), tc.want) {
			t.Errorf("%s must receive its matching event\nbody:\n%s", tc.name, tc.body.Body.String())
		}

		if strings.Contains(tc.body.Body.String(), tc.not) {
			t.Errorf("%s must NOT receive the other stream's event\nbody:\n%s", tc.name, tc.body.Body.String())
		}
	}
}

func TestServeDomainEvents_RequestFilter_LiveDuringReplayExactlyOnce(t *testing.T) {
	t.Parallel()

	b := sse.NewBroadcaster[sse.Event]()
	defer b.Close()

	store := &blockingSSEStore{
		events: []sse.Event{
			{Event: "domain", Data: `{"type":"user","n":1}`, ID: sse.NewEventID("1")},
			{Event: "domain", Data: `{"type":"other","n":2}`, ID: sse.NewEventID("2")},
		},
		started: make(chan struct{}),
		release: make(chan struct{}),
	}

	derive := func(r *http.Request) (func(sse.Event) bool, error) {
		typ := r.URL.Query().Get("type")

		return func(evt sse.Event) bool { return strings.Contains(evt.Data, `"type":"`+typ+`"`) }, nil
	}

	h := ServeDomainEvents(b, store, 0, WithRequestFilter(derive))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	req := httptest.NewRequest(http.MethodGet, "/events?type=user", nil).WithContext(ctx)
	rec := newStreamRecorder()

	done := make(chan struct{})

	go func() {
		h.ServeHTTP(rec, req)
		close(done)
	}()

	<-store.started

	// Broadcast DURING the replay window: the subscribe-before-replay order
	// must deliver it exactly once, and only because it matches the derived
	// filter.
	b.Broadcast(sse.Event{Event: "domain", Data: `{"type":"user","n":3}`})
	b.Broadcast(sse.Event{Event: "domain", Data: `{"type":"user","n":4}`})
	close(store.release)

	// The last live event on the wire proves replay + live delivery drained
	// before the stream is torn down.
	waitUntilBodyContains(t, rec, `"n":4`)
	cancel()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("handler did not return")
	}

	body := rec.Body.String()

	if got := strings.Count(body, `"n":3`); got != 1 {
		t.Errorf("live event during replay must land exactly once, got %d\nbody:\n%s", got, body)
	}

	if strings.Contains(body, `"n":2`) {
		t.Errorf("non-matching replayed event must be filtered from backfill\nbody:\n%s", body)
	}

	if !strings.Contains(body, `"n":1`) || !strings.Contains(body, `"n":4`) {
		t.Errorf("matching replay + live events missing\nbody:\n%s", body)
	}
}

func TestServeDomainEvents_RequestFilter_DerivationError_BadRequest(t *testing.T) {
	t.Parallel()

	b := sse.NewBroadcaster[sse.Event]()
	defer b.Close()

	derive := func(r *http.Request) (func(sse.Event) bool, error) {
		if r.URL.Query().Get("bad") != "" {
			return nil, errors.New("unknown filter param")
		}

		return nil, nil
	}

	h := ServeDomainEvents(b, nil, 0, WithRequestFilter(derive))

	req := httptest.NewRequest(http.MethodGet, "/events?bad=1", nil)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("derivation error must abort with 400, got %d", rec.Code)
	}

	if !strings.Contains(rec.Body.String(), "unknown filter param") {
		t.Errorf("400 body should carry the derivation error, got %q", rec.Body.String())
	}
}

func TestServeDomainEvents_RequestFilter_NilFallsBackToConstructionFilter(t *testing.T) {
	t.Parallel()

	b := sse.NewBroadcaster[sse.Event]()
	defer b.Close()

	derive := func(_ *http.Request) (func(sse.Event) bool, error) { return nil, nil }
	match := func(evt sse.Event) bool { return evt.Event == "wanted" }

	h := ServeDomainEvents(b, nil, 0, WithSSEFilter(match), WithRequestFilter(derive))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	req := httptest.NewRequest(http.MethodGet, "/events", nil).WithContext(ctx)
	rec := newStreamRecorder()

	done := make(chan struct{})

	go func() {
		h.ServeHTTP(rec, req)
		close(done)
	}()

	waitForSubscribers(t, b, 1)

	b.Broadcast(sse.Event{Event: "wanted", Data: "yes"})
	b.Broadcast(sse.Event{Event: "unwanted", Data: "no"})

	waitUntilBodyContains(t, rec, "yes")
	cancel()
	<-done

	body := rec.Body.String()

	if !strings.Contains(body, "yes") || strings.Contains(body, "no") {
		t.Errorf("(nil, nil) derivation must fall back to WithSSEFilter\nbody:\n%s", body)
	}
}

// gatedSSEStore delays its EventsAnswer until released, so a test can
// broadcast into the live channel DURING the replay window — exactly the
// replay/live seam double-delivery window.
type gatedSSEStore struct {
	events  []sse.Event
	release chan struct{}
}

func (s *gatedSSEStore) EventsAfter(lastID sse.EventID) ([]sse.Event, error) {
	<-s.release

	if lastID.Get() == "" {
		return s.events, nil
	}

	for i, evt := range s.events {
		if evt.ID.Get() == lastID.Get() {
			return s.events[i+1:], nil
		}
	}

	return nil, nil
}

// TestServeDomainEvents_ReplayLiveSeamNoDuplicate pins S39/w03.1: an event
// published while the replay pass is still writing (it sits in BOTH the
// store's replay window and the live subscription buffer) is delivered
// exactly once. Pre-fix, the replay wrote it and the live pump wrote it
// again — every client that connected during a publish burst saw doubles.
func TestServeDomainEvents_ReplayLiveSeamNoDuplicate(t *testing.T) {
	t.Parallel()

	b := sse.NewBroadcaster[sse.Event]()
	defer b.Close()

	e1 := sse.Event{Event: "domain", Data: "one", ID: sse.NewEventID("id-1")}
	e2 := sse.Event{Event: "domain", Data: "two", ID: sse.NewEventID("id-2")}
	e3 := sse.Event{Event: "domain", Data: "three", ID: sse.NewEventID("id-3")}

	store := &gatedSSEStore{events: []sse.Event{e1, e2}, release: make(chan struct{})}
	h := ServeDomainEvents(b, store, 0)

	ctx, cancel := context.WithCancel(context.Background())
	req := httptest.NewRequest(http.MethodGet, "/events", nil).WithContext(ctx)
	rec := newStreamRecorder()

	done := make(chan struct{})

	go func() {
		h.ServeHTTP(rec, req)
		close(done)
	}()

	// Let the handler subscribe, then publish e2 into the LIVE channel while
	// the replay is still gated — e2 is now in both delivery paths.
	waitForSubscribers(t, b, 1)
	b.Broadcast(e2)
	close(store.release)

	// The replayed pair on the wire proves the seam resolved before the
	// post-replay live event must flow normally.
	waitUntilBodyContains(t, rec, "two")
	b.Broadcast(e3)

	waitUntilBodyContains(t, rec, "three")
	cancel()
	<-done

	body := rec.Body.String()
	for data, want := range map[string]int{
		"one": 1, "two": 1, "three": 1,
	} {
		if got := strings.Count(body, "data: "+data+"\n"); got != want {
			t.Errorf("event %q delivered %d times, want %d\nbody:\n%s", data, got, want, body)
		}
	}
}
