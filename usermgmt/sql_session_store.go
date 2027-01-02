//nolint:gosec // G202: parameterized placeholder substitution, not user input interpolation
package usermgmt

import (
	"context"
	"database/sql"
	"encoding/json/v2"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	identitymodel "github.com/larsartmann/cqrs-htmx/identity-model/v4"
	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
	"github.com/larsartmann/go-cqrs-lite/storage/v4"
	errorfamily "github.com/larsartmann/go-error-family"
)

// SQLSessionStore implements SessionStore using a SQL database.
// It works with any database/sql-compatible driver (Postgres, SQLite, MySQL).
//
// The token is never persisted: the primary key holds its SHA-256 digest
// ([identitymodel.SessionTokenHash]) — the same digest the audit journal records
// for the session — so a copy of the database is not a set of live sessions.
// [NewSQLSessionStore] migrates a table created by an earlier version in place.
//
// Call [NewSQLSessionStore] to create and auto-migrate the schema.
//
// Usage:
//
//	db, _ := sql.Open("pgx", "postgres://localhost/users")
//	store, _ := usermgmt.NewSQLSessionStore(ctx, db, "postgres")
//	svc, _ := usermgmt.NewService(usermgmt.ServiceConfig{
//	    SessionStore: store,
//	    // ... event store, config, etc.
//	})
type SQLSessionStore struct {
	db          *sql.DB
	placeholder placeholderFunc
}

// placeholderFunc returns the dialect-specific SQL placeholder for a given
// 1-based parameter index ($1 for Postgres, ? for SQLite/MySQL).
type placeholderFunc func(i int) string

// placeholderFor maps a dialect string to its placeholder function.
// Used only by SQLSessionStore — the event store delegates to
// go-cqrs-lite/storage/v4's Dialect abstraction.
func placeholderFor(dialect string) (placeholderFunc, error) {
	switch dialect {
	case dialectPostgres, dialectPgx:
		return func(i int) string { return fmt.Sprintf("$%d", i) }, nil
	case dialectSQLite, dialectSQLite3, dialectMySQL:
		return func(i int) string { return "?" }, nil
	default:
		return nil, errorfamily.Newf(event.Rejection, "usermgmt.sql_session.unsupported_dialect",
			"unsupported dialect %q: use postgres, pgx, sqlite, sqlite3, or mysql", dialect).
			WithContext("dialect", dialect)
	}
}

// OptimizeSQLiteDB applies production PRAGMAs to a SQLite *sql.DB:
// WAL mode, synchronous=NORMAL (3-10x faster writes, safe with WAL),
// busy_timeout=5000ms, 64 MB page cache, temp_store=MEMORY, and 256 MB mmap.
//
// Call this BEFORE creating any stores that share the connection:
//
//	db, _ := sql.Open("sqlite", "file:app.db?_pragma=foreign_keys(1)")
//	_ = usermgmt.OptimizeSQLiteDB(ctx, db)
//	sessionStore, _ := usermgmt.NewSQLSessionStore(ctx, db, "sqlite")
//	eventStore, _ := usermgmt.NewSQLEventStore(db, "sqlite")
//
// For Postgres or MySQL this function is a no-op.
func OptimizeSQLiteDB(ctx context.Context, db *sql.DB) error {
	if err := storage.SQLiteEnableWAL(ctx, db); err != nil {
		return errorfamily.WrapTransient(err, "usermgmt.sqlite.enable_wal", "enable SQLite WAL")
	}
	if err := storage.SQLiteApplyOptimizations(ctx, db); err != nil {
		return errorfamily.WrapTransient(err, "usermgmt.sqlite.apply_optimizations", "apply SQLite optimizations")
	}
	return nil
}

// NewSQLSessionStore creates a SQLSessionStore and auto-migrates the sessions table.
// The dialect must be "postgres", "pgx", "sqlite", "sqlite3", or "mysql".
//
// For SQLite, call [OptimizeSQLiteDB] before this constructor to enable WAL mode
// and production-safe PRAGMAs (3-10x write throughput improvement).
func NewSQLSessionStore(ctx context.Context, db *sql.DB, dialect string) (*SQLSessionStore, error) {
	pf, err := placeholderFor(dialect)
	if err != nil {
		return nil, err
	}
	s := &SQLSessionStore{db: db, placeholder: pf}
	if err := s.migrateSessions(ctx, dialect); err != nil {
		return nil, errorfamily.WrapTransient(err, "usermgmt.sql_session.migrate_failed", "migrate sql session store")
	}
	if err := s.migrateOriginColumns(ctx, dialect); err != nil {
		return nil, errorfamily.WrapTransient(
			err,
			"usermgmt.sql_session.migrate_failed",
			"migrate session origin columns",
		)
	}
	if err := s.migrateTokenHashColumn(ctx, dialect); err != nil {
		return nil, errorfamily.WrapTransient(
			err,
			"usermgmt.sql_session.migrate_failed",
			"migrate session token hashes",
		)
	}
	return s, nil
}

func (s *SQLSessionStore) migrateSessions(ctx context.Context, dialect string) error {
	var ddl string
	switch dialect {
	case dialectPostgres, dialectPgx:
		ddl = `
		CREATE TABLE IF NOT EXISTS user_sessions (
			token_hash  TEXT PRIMARY KEY,
			user_id     TEXT NOT NULL,
			created_at  TIMESTAMPTZ NOT NULL,
			expires_at  TIMESTAMPTZ NOT NULL,
			origin_type TEXT,
			origin_data TEXT
		);
		CREATE INDEX IF NOT EXISTS idx_user_sessions_user ON user_sessions (user_id);
		CREATE INDEX IF NOT EXISTS idx_user_sessions_expires ON user_sessions (expires_at);`
	case dialectSQLite, dialectSQLite3:
		ddl = `
		CREATE TABLE IF NOT EXISTS user_sessions (
			token_hash  TEXT PRIMARY KEY,
			user_id     TEXT NOT NULL,
			created_at  DATETIME NOT NULL,
			expires_at  DATETIME NOT NULL,
			origin_type TEXT,
			origin_data TEXT
		);
		CREATE INDEX IF NOT EXISTS idx_user_sessions_user ON user_sessions (user_id);
		CREATE INDEX IF NOT EXISTS idx_user_sessions_expires ON user_sessions (expires_at);`
	case dialectMySQL:
		ddl = `
		CREATE TABLE IF NOT EXISTS user_sessions (
			token_hash  VARCHAR(255) PRIMARY KEY,
			user_id     VARCHAR(255) NOT NULL,
			created_at  DATETIME(3) NOT NULL,
			expires_at  DATETIME(3) NOT NULL,
			origin_type TEXT,
			origin_data TEXT,
			INDEX idx_user_sessions_user (user_id),
			INDEX idx_user_sessions_expires (expires_at)
		);`
	default:
		return errorfamily.Newf(
			event.Rejection,
			"usermgmt.sql_session.unsupported_dialect",
			"unsupported dialect %q",
			dialect,
		).WithContext("dialect", dialect)
	}
	_, err := s.db.ExecContext(ctx, ddl)
	return wrapTransientOrOK(err, "usermgmt.sql_session.exec_ddl_failed", "exec ddl")
}

// origin_type discriminator values persisted in the user_sessions table, and
// the column names holding the discriminator and its JSON payload.
const (
	originTypeDirect        = "direct"
	originTypeImpersonation = "impersonation"

	originColType = "origin_type"
	originColData = "origin_data"
)

// migrateOriginColumns adds the origin_type/origin_data columns to tables
// created by earlier versions of this store (which lacked them). Fresh tables
// already include the columns via migrateSessions, but CREATE TABLE IF NOT
// EXISTS is a no-op for pre-existing tables, so an explicit ALTER is required.
//
// Only Postgres supports ADD COLUMN IF NOT EXISTS. SQLite and MySQL reject the
// syntax, so for them a plain ADD COLUMN is attempted and the resulting
// duplicate-column error (which both emit as "duplicate column name") is
// tolerated.
func (s *SQLSessionStore) migrateOriginColumns(ctx context.Context, dialect string) error {
	cols := [2]string{originColType, originColData}
	postgres := dialect == dialectPostgres || dialect == dialectPgx
	for _, col := range cols {
		stmt := fmt.Sprintf("ALTER TABLE user_sessions ADD COLUMN %s TEXT", col)
		if postgres {
			stmt = "ALTER TABLE user_sessions ADD COLUMN IF NOT EXISTS " + col + " TEXT"
		}
		if _, err := s.db.ExecContext(ctx, stmt); err != nil {
			if !postgres && isDuplicateColumnErr(err) {
				continue
			}
			return errorfamily.WrapTransient(err, "usermgmt.sql_session.add_origin_column_failed",
				"add column "+col)
		}
	}
	return nil
}

func isDuplicateColumnErr(err error) bool {
	return err != nil && strings.Contains(strings.ToLower(err.Error()), "duplicate column")
}

// Key-column names of the user_sessions table. The NAME of the key column is
// the token-hash migration's state: a table has either the legacy sessionTokenCol
// or the current sessionTokenHashCol, never an ambiguous row.
// sessionTokenHashedCol is the per-row progress marker that exists only while
// the migration is running.
const (
	sessionTokenCol       = "token"
	sessionTokenHashCol   = "token_hash"
	sessionTokenHashedCol = "token_hashed"
)

// sessionTokenHash is the storage key for a session token: the base64url
// SHA-256 digest from [identitymodel.SessionTokenHash], the same value the audit
// journal records for the session. Routing every key through this one name is
// what keeps a row and the journal correlated by construction.
func sessionTokenHash(token string) string {
	return identitymodel.SessionTokenHash(token)
}

// migrateTokenHashColumn upgrades a user_sessions table created before the store
// stopped persisting clear tokens, in place and without logging anybody out:
// each legacy row's key becomes the digest of the token it held, and because the
// digest is deterministic a lookup by that same token finds the same row before
// and after.
//
// The NAME of the key column is the migration state — a table has either the
// legacy `token` column or the current `token_hash` column, never an ambiguous
// row — so no version table is needed and every step is re-run safe. That is
// what makes the migration survivable on MySQL, which cannot roll back DDL:
// instead of one transaction, rows are hashed one guarded UPDATE at a time
// (`token_hashed IS NULL` in both the selection and the write), so an
// interrupted, concurrent or repeated run can never double-hash a row and simply
// resumes where it stopped. The token_hashed progress column exists only between
// the first step and the last one.
//
// Rolling deploys must finish the migration with a single writer version: an
// older binary sharing the table keeps inserting clear tokens until the rename,
// after which its INSERT fails loudly with a SQL error instead of storing a
// session that no lookup could ever find.
func (s *SQLSessionStore) migrateTokenHashColumn(ctx context.Context, dialect string) error {
	hasHash, err := s.hasSessionColumn(ctx, dialect, sessionTokenHashCol)
	if err != nil {
		return err
	}
	if hasHash {
		// The table is current; only the progress column of a run that stopped
		// between the rename and the drop may be left over.
		return s.dropTokenHashedColumnIfPresent(ctx, dialect)
	}
	hasLegacy, err := s.hasSessionColumn(ctx, dialect, sessionTokenCol)
	if err != nil {
		return err
	}
	if !hasLegacy {
		return errorfamily.Newf(event.Rejection, "usermgmt.sql_session.token_column_missing",
			"user_sessions has neither a token nor a token_hash column")
	}
	if err := s.hashLegacySessionTokens(ctx, dialect); err != nil {
		return err
	}

	// The rename carries the primary key with it.
	rename := "ALTER TABLE user_sessions RENAME COLUMN " + sessionTokenCol + " TO " + sessionTokenHashCol
	if dialect == dialectMySQL {
		rename = "ALTER TABLE user_sessions CHANGE COLUMN " + sessionTokenCol + " " + sessionTokenHashCol +
			" VARCHAR(255) NOT NULL"
	}
	if _, err := s.db.ExecContext(ctx, rename); err != nil {
		return errorfamily.WrapTransient(err, "usermgmt.sql_session.rename_token_column_failed",
			"rename session token column")
	}
	return s.dropTokenHashedColumn(ctx)
}

// hasSessionColumn reports whether the user_sessions table has the named column.
// It is the probe migrateTokenHashColumn reads the migration state with.
func (s *SQLSessionStore) hasSessionColumn(ctx context.Context, dialect, column string) (bool, error) {
	var query string
	switch dialect {
	case dialectSQLite, dialectSQLite3:
		query = `SELECT COUNT(*) FROM pragma_table_info('user_sessions') WHERE name = ` + s.placeholder(1)
	case dialectPostgres, dialectPgx:
		query = `SELECT COUNT(*) FROM information_schema.columns
			WHERE table_schema = current_schema() AND table_name = 'user_sessions'
				AND column_name = ` + s.placeholder(1)
	case dialectMySQL:
		query = `SELECT COUNT(*) FROM information_schema.columns
			WHERE table_schema = DATABASE() AND table_name = 'user_sessions'
				AND column_name = ` + s.placeholder(1)
	default:
		return false, errorfamily.Newf(event.Rejection, "usermgmt.sql_session.unsupported_dialect",
			"unsupported dialect %q: use postgres, pgx, sqlite, sqlite3, or mysql", dialect).
			WithContext("dialect", dialect)
	}
	var found int
	if err := s.db.QueryRowContext(ctx, query, column).Scan(&found); err != nil {
		return false, errorfamily.WrapTransient(err, "usermgmt.sql_session.inspect_column_failed",
			"inspect session column")
	}
	return found > 0, nil
}

// hashLegacySessionTokens rewrites every still-clear key of a legacy table to
// its digest: add the progress column, hash each pending row with a guarded
// UPDATE, then prove nothing was left behind. A row that is still clear after
// the pass was inserted by another writer (an older binary) meanwhile, and the
// rename is withheld — it would turn that row into a session no lookup finds.
func (s *SQLSessionStore) hashLegacySessionTokens(ctx context.Context, dialect string) error {
	if err := s.addTokenHashedColumn(ctx, dialect); err != nil {
		return err
	}
	clearTokens, err := s.loadUnhashedTokens(ctx)
	if err != nil {
		return err
	}

	p1 := s.placeholder(1)
	p2 := s.placeholder(2)
	for _, clearToken := range clearTokens {
		digest := sessionTokenHash(clearToken)
		if _, err := s.db.ExecContext(ctx,
			`UPDATE user_sessions SET `+sessionTokenCol+` = `+p1+`, `+sessionTokenHashedCol+` = 1
				WHERE `+sessionTokenCol+` = `+p2+` AND `+sessionTokenHashedCol+` IS NULL`,
			digest, clearToken,
		); err != nil {
			return errorfamily.WrapTransient(err, "usermgmt.sql_session.hash_session_token_failed",
				"hash session token")
		}
	}

	var remaining int
	if err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM user_sessions WHERE `+sessionTokenHashedCol+` IS NULL`).Scan(&remaining); err != nil {
		return errorfamily.WrapTransient(err, "usermgmt.sql_session.count_unhashed_tokens_failed",
			"count unhashed session tokens")
	}
	if remaining > 0 {
		return errorfamily.Newf(event.Transient, "usermgmt.sql_session.token_hash_incomplete",
			"%d user_sessions rows still hold a clear token after the hashing pass; "+
				"the key column was not renamed — stop other writers and restart to retry",
			remaining)
	}
	return nil
}

// loadUnhashedTokens returns the clear token of every legacy row that has not
// been hashed yet. The rows are drained — and their connection returned to the
// pool — before the caller issues its first UPDATE: a Rows holds its connection
// until it closes, so writing while iterating would wait forever on a
// single-connection pool.
func (s *SQLSessionStore) loadUnhashedTokens(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT `+sessionTokenCol+` FROM user_sessions WHERE `+sessionTokenHashedCol+` IS NULL`)
	if err != nil {
		return nil, errorfamily.WrapTransient(err, "usermgmt.sql_session.load_unhashed_tokens_failed",
			"load unhashed session tokens")
	}
	defer rows.Close()

	var clearTokens []string
	for rows.Next() {
		var clearToken string
		if err := rows.Scan(&clearToken); err != nil {
			return nil, errorfamily.WrapTransient(err, "usermgmt.sql_session.load_unhashed_tokens_failed",
				"load unhashed session tokens")
		}
		clearTokens = append(clearTokens, clearToken)
	}
	if err := rows.Err(); err != nil {
		return nil, errorfamily.WrapTransient(err, "usermgmt.sql_session.load_unhashed_tokens_failed",
			"load unhashed session tokens")
	}
	return clearTokens, nil
}

// addTokenHashedColumn adds the per-row progress marker to a legacy table. Only
// Postgres supports ADD COLUMN IF NOT EXISTS; SQLite and MySQL reject the syntax,
// so the plain statement is attempted and its duplicate-column error — the trace
// of an earlier interrupted run — is tolerated.
func (s *SQLSessionStore) addTokenHashedColumn(ctx context.Context, dialect string) error {
	postgres := dialect == dialectPostgres || dialect == dialectPgx
	var stmt string
	switch dialect {
	case dialectPostgres, dialectPgx:
		stmt = "ALTER TABLE user_sessions ADD COLUMN IF NOT EXISTS " + sessionTokenHashedCol + " BOOLEAN"
	case dialectSQLite, dialectSQLite3:
		stmt = "ALTER TABLE user_sessions ADD COLUMN " + sessionTokenHashedCol + " INTEGER"
	case dialectMySQL:
		stmt = "ALTER TABLE user_sessions ADD COLUMN " + sessionTokenHashedCol + " BOOLEAN"
	default:
		return errorfamily.Newf(event.Rejection, "usermgmt.sql_session.unsupported_dialect",
			"unsupported dialect %q: use postgres, pgx, sqlite, sqlite3, or mysql", dialect).
			WithContext("dialect", dialect)
	}
	if _, err := s.db.ExecContext(ctx, stmt); err != nil {
		if !postgres && isDuplicateColumnErr(err) {
			return nil
		}
		return errorfamily.WrapTransient(err, "usermgmt.sql_session.add_token_hashed_column_failed",
			"add column "+sessionTokenHashedCol)
	}
	return nil
}

// dropTokenHashedColumnIfPresent removes the progress marker from a table that
// already carries token_hash — the state a run leaves behind when it stops
// between the rename and the drop.
func (s *SQLSessionStore) dropTokenHashedColumnIfPresent(ctx context.Context, dialect string) error {
	present, err := s.hasSessionColumn(ctx, dialect, sessionTokenHashedCol)
	if err != nil {
		return err
	}
	if !present {
		return nil
	}
	return s.dropTokenHashedColumn(ctx)
}

func (s *SQLSessionStore) dropTokenHashedColumn(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, "ALTER TABLE user_sessions DROP COLUMN "+sessionTokenHashedCol); err != nil {
		return errorfamily.WrapTransient(err, "usermgmt.sql_session.drop_token_hashed_column_failed",
			"drop column "+sessionTokenHashedCol)
	}
	return nil
}

// directLoginRow and impersonationRow are the JSON payloads stored in
// origin_data for the corresponding SessionOrigin variants.
type directLoginRow struct {
	AuthenticatedAs string `json:"authenticated_as"`
}

type impersonationRow struct {
	By     string    `json:"by"`
	Reason string    `json:"reason"`
	At     time.Time `json:"at"`
}

// marshalSessionOrigin serializes a SessionOrigin into a type discriminator
// and a JSON payload suitable for the origin_type/origin_data columns.
func marshalSessionOrigin(origin SessionOrigin) (originType, data string, err error) {
	switch o := origin.(type) {
	case DirectLogin:
		b, mErr := json.Marshal(directLoginRow{AuthenticatedAs: o.AuthenticatedAs.PrefixedString()})
		if mErr != nil {
			return "", "", errorfamily.Wrapf(mErr, event.Infrastructure,
				"usermgmt.sql_session.marshal_origin_failed", "marshal direct-login origin")
		}
		return originTypeDirect, string(b), nil
	case Impersonation:
		b, mErr := json.Marshal(impersonationRow{
			By:     o.By.PrefixedString(),
			Reason: o.Reason,
			At:     o.At,
		})
		if mErr != nil {
			return "", "", errorfamily.Wrapf(mErr, event.Infrastructure,
				"usermgmt.sql_session.marshal_origin_failed", "marshal impersonation origin")
		}
		return originTypeImpersonation, string(b), nil
	default:
		return "", "", errorfamily.NewRejection("usermgmt.sql_session.unknown_origin_type",
			fmt.Sprintf("unsupported session origin type %T", origin))
	}
}

// unmarshalSessionOrigin reconstructs a SessionOrigin from the stored
// discriminator and JSON payload. An empty originType (NULL or missing column
// on a legacy row) is treated as DirectLogin.
func unmarshalSessionOrigin(originType, data string) (SessionOrigin, error) {
	switch originType {
	case originTypeDirect, "":
		var row directLoginRow
		if data != "" && data != "null" {
			if err := json.Unmarshal([]byte(data), &row); err != nil {
				return nil, errorfamily.Wrapf(err, event.Rejection,
					"usermgmt.sql_session.unmarshal_origin_failed", "unmarshal direct-login origin")
			}
		}
		return DirectLogin{AuthenticatedAs: parseActorIDPrefixed(row.AuthenticatedAs)}, nil
	case originTypeImpersonation:
		var row impersonationRow
		if err := json.Unmarshal([]byte(data), &row); err != nil {
			return nil, errorfamily.Wrapf(err, event.Rejection,
				"usermgmt.sql_session.unmarshal_origin_failed", "unmarshal impersonation origin")
		}
		return Impersonation{
			By:     parseActorIDPrefixed(row.By),
			Reason: row.Reason,
			At:     row.At,
		}, nil
	default:
		return nil, errorfamily.NewRejection("usermgmt.sql_session.unknown_origin_type",
			fmt.Sprintf("unknown session origin type %q", originType))
	}
}

// parseActorIDPrefixed reconstructs an ActorID from its prefixed string form
// ("user:<id>" / "bot:<id>" / "system:<name>" / "service:<id>"),
// the inverse of ActorID.PrefixedString.
func parseActorIDPrefixed(s string) ActorID {
	a, err := id.ParseActorID(s)
	if err != nil {
		return ActorID{}
	}
	return a
}

// Close closes the underlying database connection.
func (s *SQLSessionStore) Close() error {
	if err := s.db.Close(); err != nil {
		return errorfamily.WrapTransient(err, "usermgmt.sql_session.close_failed", "close sql session store db")
	}
	return nil
}

// Create persists a pre-built session, including its SessionOrigin. Only the
// token's digest reaches the table (see the type doc), never the token itself.
func (s *SQLSessionStore) Create(ctx context.Context, session *Session) error {
	originType, originData, err := marshalSessionOrigin(session.Origin)
	if err != nil {
		return err
	}

	p1 := s.placeholder(1)
	p2 := s.placeholder(2)
	p3 := s.placeholder(3)
	p4 := s.placeholder(4)
	p5 := s.placeholder(5)
	p6 := s.placeholder(6)

	_, err = s.db.ExecContext(
		ctx,
		`INSERT INTO user_sessions (token_hash, user_id, created_at, expires_at, origin_type, origin_data)
		 VALUES (`+p1+`, `+p2+`, `+p3+`, `+p4+`, `+p5+`, `+p6+`)`,
		sessionTokenHash(session.Token), session.UserID.Get().String(), session.CreatedAt, session.ExpiresAt,
		originType, originData,
	)
	if err != nil {
		return errorfamily.WrapTransient(err, "usermgmt.sql_session.insert_failed", "insert session")
	}
	return nil
}

// Find returns the session for the given token, or ErrSessionNotFound.
// Expired sessions are still returned — callers should check [Session.IsExpired].
// The lookup goes through the token's digest, and the returned Session carries
// the token the caller presented — the key column is never read back.
func (s *SQLSessionStore) Find(ctx context.Context, token string) (*Session, error) {
	p1 := s.placeholder(1)
	var (
		dbUserID   string
		createdAt  time.Time
		expiresAt  time.Time
		originType sql.NullString
		originData sql.NullString
	)
	err := s.db.QueryRowContext(
		ctx,
		`SELECT user_id, created_at, expires_at, origin_type, origin_data FROM user_sessions WHERE token_hash = `+p1,
		sessionTokenHash(token),
	).Scan(&dbUserID, &createdAt, &expiresAt, &originType, &originData)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrSessionNotFound
	}
	if err != nil {
		return nil, errorfamily.WrapTransient(err, "usermgmt.sql_session.find_failed", "find session")
	}

	origin, err := unmarshalSessionOrigin(originType.String, originData.String)
	if err != nil {
		return nil, errorfamily.WrapTransient(err, "usermgmt.sql_session.origin_decode_failed", "decode session origin").
			WithContextAny("user_id", dbUserID)
	}

	return &Session{
		Token:     token,
		UserID:    NewUserID(dbUserID),
		ActorID:   ActorIDFromUser(NewUserID(dbUserID)),
		Origin:    origin,
		CreatedAt: createdAt,
		ExpiresAt: expiresAt,
	}, nil
}

// Delete removes the session with the given token. It is idempotent — deleting a
// non-existent token is not an error.
func (s *SQLSessionStore) Delete(ctx context.Context, token string) error {
	p1 := s.placeholder(1)
	_, err := s.db.ExecContext(
		ctx,
		`DELETE FROM user_sessions WHERE token_hash = `+p1,
		sessionTokenHash(token),
	)
	return wrapTransientOrOK(err, "usermgmt.sql_session.delete_failed", "delete session")
}

// DeleteByUserID removes all sessions belonging to the given user.
func (s *SQLSessionStore) DeleteByUserID(ctx context.Context, userID UserID) error {
	p1 := s.placeholder(1)
	_, err := s.db.ExecContext(
		ctx,
		`DELETE FROM user_sessions WHERE user_id = `+p1,
		userID.Get().String(),
	)
	return wrapTransientOrOK(err, "usermgmt.sql_session.delete_by_user_failed", "delete sessions by user")
}

// EvictExpired removes all expired sessions and returns the count evicted.
// Call periodically to keep the table small.
func (s *SQLSessionStore) EvictExpired(ctx context.Context) (int64, error) {
	p1 := s.placeholder(1)
	res, err := s.db.ExecContext(
		ctx,
		`DELETE FROM user_sessions WHERE expires_at < `+p1,
		time.Now().UTC(),
	)
	if err != nil {
		return 0, errorfamily.WrapTransient(err, "usermgmt.sql_session.evict_failed", "evict expired sessions")
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, errorfamily.WrapTransient(err, "usermgmt.sql_session.rows_affected_failed", "rows affected")
	}
	return n, nil
}

// StartCleanupSweeper launches a background goroutine that periodically calls
// EvictExpired. Call Close to stop it. The returned function can be used for
// early shutdown (e.g., defer in tests or context-cancellation in main) and
// is safe to call multiple times.
func (s *SQLSessionStore) StartCleanupSweeper(ctx context.Context, interval time.Duration) func() {
	ticker := time.NewTicker(interval)
	done := make(chan struct{})
	var once sync.Once
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-done:
				return
			case <-ticker.C:
				_, _ = s.EvictExpired(ctx)
			}
		}
	}()
	return func() { once.Do(func() { close(done) }) }
}
