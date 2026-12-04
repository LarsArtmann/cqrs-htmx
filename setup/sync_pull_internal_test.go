package setup

import (
	"net/http"
	"strings"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/event/v4"
)

// storeWithoutJournal hides the memory store's ReadAll behind an embedded
// interface, so it is an event.Store that cannot replay history: not an
// event.Journal. New cannot produce one (its SeekableJournal floor rejects
// it first), so the branch below is reachable only through an adopted
// service over a non-replaying store.
type storeWithoutJournal struct {
	event.Store
}

// TestAttachSyncPull_RejectsNonJournalStore pins the rejection branch of
// attachSyncPull: SyncPullPath over a store that is not an event.Journal
// must fail with the named rejection instead of building a half-working
// pull handler.
func TestAttachSyncPull_RejectsNonJournalStore(t *testing.T) {
	t.Parallel()

	bundle := &Bundle{
		config: Config{
			SyncPullPath:   "/sync/pull",
			SyncPullFilter: func(*http.Request, event.Event) bool { return false },
		},
		Stores: &Stores{EventStore: storeWithoutJournal{}},
	}

	err := bundle.attachSyncPull()
	if err == nil {
		t.Fatal("attachSyncPull succeeded over a non-Journal store; want the sync_pull_requires_journal rejection")
	}

	if !strings.Contains(err.Error(), "sync_pull_requires_journal") {
		t.Errorf("attachSyncPull error = %q, want it to name sync_pull_requires_journal", err)
	}

	if bundle.syncPull != nil {
		t.Error("attachSyncPull must not build the pull handler when the store cannot replay")
	}
}
