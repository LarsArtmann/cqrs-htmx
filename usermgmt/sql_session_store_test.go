package usermgmt

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	errorfamily "github.com/larsartmann/go-error-family"
	_ "modernc.org/sqlite"
)

func newTestSQLiteSessionStore(t *testing.T) *SQLSessionStore {
	t.Helper()
	db, err := sql.Open("sqlite", "file::memory:?cache=shared")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	db.SetMaxOpenConns(1) // SQLite :memory: is per-connection — single conn for shared state
	if err := OptimizeSQLiteDB(context.Background(), db); err != nil {
		t.Fatalf("OptimizeSQLiteDB: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	store, err := NewSQLSessionStore(context.Background(), db, "sqlite")
	if err != nil {
		t.Fatalf("NewSQLSessionStore: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	return store
}

func TestSQLSessionStore_Contract(t *testing.T) {
	runSessionStoreContract(t, func(t *testing.T) SessionStore {
		t.Helper()
		return newTestSQLiteSessionStore(t)
	})
}

func TestSQLSessionStore_FindFailureDoesNotExposeBearerToken(t *testing.T) {
	store := newTestSQLiteSessionStore(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	const token = "fixture-session-bearer"
	_, err := store.Find(ctx, token)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled database lookup, got %v", err)
	}
	failure, ok := errors.AsType[*errorfamily.Error](err)
	if !ok || failure.Code() != "usermgmt.sql_session.find_failed" {
		t.Fatal("expected the classified SQL session lookup failure")
	}
	if strings.Contains(err.Error(), token) {
		t.Error("session bearer token leaked into the error message")
	}
	for _, value := range failure.ErrorContext() {
		if strings.Contains(value, token) {
			t.Fatal("session bearer token leaked into structured error context")
		}
	}
}

func TestInMemorySessionStore_Contract(t *testing.T) {
	runSessionStoreContract(t, func(_ *testing.T) SessionStore {
		return NewInMemorySessionStore()
	})
}

func TestSQLSessionStore_EvictExpired(t *testing.T) {
	store := newTestSQLiteSessionStore(t)
	ctx := context.Background()
	uid := NewUserID("expire-test")

	s1, err := NewSession(uid, -1*time.Second)
	if err != nil {
		t.Fatalf("NewSession expired: %v", err)
	}
	if err := store.Create(ctx, s1); err != nil {
		t.Fatalf("Create expired session: %v", err)
	}
	s2, err := NewSession(uid, 1*time.Hour)
	if err != nil {
		t.Fatalf("NewSession live: %v", err)
	}
	if err := store.Create(ctx, s2); err != nil {
		t.Fatalf("Create live session: %v", err)
	}

	n, err := store.EvictExpired(ctx)
	if err != nil {
		t.Fatalf("EvictExpired: %v", err)
	}
	if n != 1 {
		t.Fatalf("EvictExpired removed %d, want 1", n)
	}
}

func TestSQLSessionStore_UnsupportedDialect(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer func() { _ = db.Close() }()

	_, err = NewSQLSessionStore(context.Background(), db, "oracle")
	if err == nil {
		t.Fatal("expected error for unsupported dialect")
	}
}

func TestSQLSessionStore_MigratesLegacySchema(t *testing.T) {
	db, err := sql.Open("sqlite", "file::memory:?cache=shared")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	db.SetMaxOpenConns(1) // SQLite :memory: is per-connection — single conn for shared state
	t.Cleanup(func() { _ = db.Close() })

	// Legacy schema predating the origin_type/origin_data columns.
	const legacyDDL = `
	CREATE TABLE user_sessions (
		token      TEXT PRIMARY KEY,
		user_id    TEXT NOT NULL,
		created_at DATETIME NOT NULL,
		expires_at DATETIME NOT NULL
	);`
	if _, err := db.Exec(legacyDDL); err != nil {
		t.Fatalf("create legacy table: %v", err)
	}

	// Legacy row written by old code (no origin columns).
	now := time.Now().UTC()
	if _, err := db.Exec(
		`INSERT INTO user_sessions (token, user_id, created_at, expires_at) VALUES (?, ?, ?, ?)`,
		"legacy-token", "legacy-user", now, now.Add(time.Hour),
	); err != nil {
		t.Fatalf("insert legacy row: %v", err)
	}

	// Constructing the store must add the origin columns to the legacy table.
	store, err := NewSQLSessionStore(context.Background(), db, "sqlite")
	if err != nil {
		t.Fatalf("NewSQLSessionStore over legacy schema: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })

	// Legacy row reads back as DirectLogin (NULL origin -> default).
	found, err := store.Find(context.Background(), "legacy-token")
	if err != nil {
		t.Fatalf("Find legacy row: %v", err)
	}
	if _, ok := found.Origin.(DirectLogin); !ok {
		t.Fatalf("legacy row origin = %T, want DirectLogin", found.Origin)
	}
	if found.UserID.Get().String() == "" {
		t.Fatal("legacy row UserID empty")
	}

	// A post-migration impersonation session must round-trip its origin.
	target := ActorIDFromUser(NewUserID("mig-target"))
	admin := ActorIDFromUser(NewUserID("mig-admin"))
	imp, err := NewImpersonationSession(target, admin, "migration check", time.Hour)
	if err != nil {
		t.Fatalf("NewImpersonationSession: %v", err)
	}
	if err := store.Create(context.Background(), imp); err != nil {
		t.Fatalf("Create post-migration: %v", err)
	}
	foundImp, err := store.Find(context.Background(), imp.Token)
	if err != nil {
		t.Fatalf("Find post-migration: %v", err)
	}
	if _, ok := foundImp.Origin.(Impersonation); !ok {
		t.Fatalf("post-migration origin = %T, want Impersonation", foundImp.Origin)
	}
}

func TestSQLSessionStore_StartCleanupSweeper(t *testing.T) {
	store := newTestSQLiteSessionStore(t)
	ctx := t.Context()

	uid := NewUserID("sweeper-test")
	expired, err := NewSession(uid, -1*time.Second)
	if err != nil {
		t.Fatalf("NewSession expired: %v", err)
	}
	if err := store.Create(ctx, expired); err != nil {
		t.Fatalf("Create expired session: %v", err)
	}

	stop := store.StartCleanupSweeper(ctx, 10*time.Millisecond)
	defer stop()

	waitCtx, waitCancel := context.WithTimeout(ctx, 500*time.Millisecond)
	defer waitCancel()
	<-waitCtx.Done()

	n, err := store.EvictExpired(ctx)
	if err != nil {
		t.Fatalf("EvictExpired after sweeper: %v", err)
	}
	if n != 0 {
		t.Fatalf("sweeper should have evicted expired sessions, found %d remaining", n)
	}
}

func TestOptimizeSQLiteDB(t *testing.T) {
	t.Parallel()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	if err := OptimizeSQLiteDB(context.Background(), db); err != nil {
		t.Fatalf("OptimizeSQLiteDB: %v", err)
	}

	var mode string
	if err := db.QueryRow("PRAGMA journal_mode").Scan(&mode); err != nil {
		t.Fatalf("read journal_mode: %v", err)
	}
	t.Logf("journal_mode=%s", mode)
}

// TestSharedSQLiteDB_EventAndSessionStores proves that SQLEventStore and
// SQLSessionStore can coexist on a single WAL-tuned SQLite database.
// This is the deployment pattern consumers use for embedded SQLite.
func TestSharedSQLiteDB_EventAndSessionStores(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	db, err := sql.Open("sqlite", "file::memory:?cache=shared")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })

	if err := OptimizeSQLiteDB(ctx, db); err != nil {
		t.Fatalf("OptimizeSQLiteDB: %v", err)
	}

	eventStore, err := NewSQLEventStore(ctx, db, dialectSQLite)
	if err != nil {
		t.Fatalf("NewSQLEventStore: %v", err)
	}
	t.Cleanup(func() { _ = eventStore.Close() })

	sessionStore, err := NewSQLSessionStore(ctx, db, dialectSQLite)
	if err != nil {
		t.Fatalf("NewSQLSessionStore: %v", err)
	}
	t.Cleanup(func() { _ = sessionStore.Close() })

	var mode string
	if err := db.QueryRow("PRAGMA journal_mode").Scan(&mode); err != nil {
		t.Fatalf("read journal_mode: %v", err)
	}
	if mode != "wal" && mode != "memory" {
		t.Fatalf("expected WAL or memory journal mode, got %q", mode)
	}

	sess, err := NewSession(NewUserID("01JTESTUSERID0001"), 24*time.Hour)
	if err != nil {
		t.Fatalf("NewSession: %v", err)
	}
	if err := sessionStore.Create(ctx, sess); err != nil {
		t.Fatalf("Create session: %v", err)
	}
	found, err := sessionStore.Find(ctx, sess.Token)
	if err != nil || found == nil {
		t.Fatalf("Find session: err=%v found=%v", err, found != nil)
	}
}
