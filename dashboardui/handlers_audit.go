package dashboardui

import (
	"context"
	"fmt"
	"net/http"

	"github.com/larsartmann/go-cqrs-lite/command/v4"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
	"github.com/larsartmann/go-cqrs-lite/query/v4"
	errorfamily "github.com/larsartmann/go-error-family"
)

// ===== Command/Query Audit =====

// auditCursor is the cursor a journal pages by: comparable, so the zero value
// can address the head of the journal, and printable, so the last row of a
// page can become its Next link.
type auditCursor interface {
	comparable
	fmt.Stringer
}

// auditJournal is one persisted journal (commands or queries) reduced to what
// the audit pages and exports share: how to read everything, how to page past
// a cursor (nil when the journal cannot seek), how to read a row's cursor,
// and the code and message of each error a full walk reports. A zero cursor
// addresses the head of the journal in both reads.
type auditJournal[T any, C auditCursor] struct {
	readAll  func(context.Context) ([]T, error)
	readPage func(ctx context.Context, after C, limit int) ([]T, error)
	cursorOf func(T) C

	readAllFailedCode string
	readAllFailedDesc string
	readFailedCode    string
	readFailedDesc    string
	cursorStalledCode string
	cursorStalledDesc string
}

// exportBatch is the page size when walking a seekable journal for an
// export: small enough to bound each read, large enough to keep the walk
// cheap.
const exportBatch = 500

// commandAuditJournal adapts the command journal to the audit seam.
func commandAuditJournal(journal command.CommandJournal) auditJournal[*command.PersistedCommand, id.CommandID] {
	var readPage func(ctx context.Context, after id.CommandID, limit int) ([]*command.PersistedCommand, error)

	if seekable, ok := journal.(command.SeekableCommandJournal); ok {
		readPage = seekable.ReadFrom
	}

	return auditJournal[*command.PersistedCommand, id.CommandID]{
		readAll:  journal.ReadAll,
		readPage: readPage,
		cursorOf: (*command.PersistedCommand).ID,

		readAllFailedCode: "dashboardui.audit.commands_read_all_failed",
		readAllFailedDesc: "read command journal for export",
		readFailedCode:    "dashboardui.audit.commands_read_failed",
		readFailedDesc:    "read command journal for export",
		cursorStalledCode: "dashboardui.audit.commands_cursor_stalled",
		cursorStalledDesc: "command journal cursor did not advance while paging the export",
	}
}

// queryAuditJournal adapts the query journal to the audit seam.
func queryAuditJournal(journal query.QueryJournal) auditJournal[*query.PersistedQuery, id.RequestID] {
	var readPage func(ctx context.Context, after id.RequestID, limit int) ([]*query.PersistedQuery, error)

	if seekable, ok := journal.(query.SeekableQueryJournal); ok {
		readPage = seekable.ReadQueriesFrom
	}

	return auditJournal[*query.PersistedQuery, id.RequestID]{
		readAll:  journal.ReadAllQueries,
		readPage: readPage,
		cursorOf: (*query.PersistedQuery).ID,

		readAllFailedCode: "dashboardui.audit.queries_read_all_failed",
		readAllFailedDesc: "read query journal for export",
		readFailedCode:    "dashboardui.audit.queries_read_failed",
		readFailedDesc:    "read query journal for export",
		cursorStalledCode: "dashboardui.audit.queries_cursor_stalled",
		cursorStalledDesc: "query journal cursor did not advance while paging the export",
	}
}

// loadAll walks the journal from the head to the tail. A seekable journal is
// paged by cursor, because a single zero-cursor page returns only the OLDEST
// batch and would silently truncate the result; a journal that cannot seek
// falls back to one ReadAll, the only shape it offers. A cursor that stalls
// (a full batch whose last cursor never moves) fails fast instead of hanging
// the walk.
func (j auditJournal[T, C]) loadAll(ctx context.Context) ([]T, error) {
	if j.readPage == nil {
		rows, err := j.readAll(ctx)
		if err != nil {
			return nil, errorfamily.WrapInfrastructure(err, j.readAllFailedCode, j.readAllFailedDesc)
		}

		return rows, nil
	}

	var (
		all   []T
		after C
	)

	for {
		batch, err := j.readPage(ctx, after, exportBatch)
		if err != nil {
			return nil, errorfamily.WrapInfrastructure(err, j.readFailedCode, j.readFailedDesc).
				WithContextAny("batch_size", exportBatch)
		}

		all = append(all, batch...)

		if len(batch) < exportBatch {
			break
		}

		next := j.cursorOf(batch[len(batch)-1])
		if next == after {
			return nil, errorfamily.NewInfrastructure(j.cursorStalledCode, j.cursorStalledDesc)
		}

		after = next
	}

	return all, nil
}

// rowsAfter seeks a ReadAll result past the cursor. The non-seekable fallback
// must honor the after cursor or the Next link re-serves page one forever; a
// cursor that no longer exists restarts from the head.
func (j auditJournal[T, C]) rowsAfter(rows []T, after C) []T {
	var zero C

	if after == zero {
		return rows
	}

	for i, row := range rows {
		if j.cursorOf(row) == after {
			return rows[i+1:]
		}
	}

	return rows
}

// page returns the rows after the cursor, cut to pageSize, whether a next
// page exists and, when it does, the cursor of the last returned row. A
// journal that cannot seek reads everything once and seeks in memory instead.
func (j auditJournal[T, C]) page(
	ctx context.Context,
	after C,
	pageSize int,
) ([]T, bool, string, error) {
	var rows []T

	if j.readPage == nil {
		all, err := j.readAll(ctx)
		if err != nil {
			return nil, false, "", errorfamily.WrapInfrastructure(err, j.readAllFailedCode, j.readAllFailedDesc).
				WithContextAny("page_size", pageSize)
		}

		rows = j.rowsAfter(all, after)
	} else {
		read, err := j.readPage(ctx, after, pageSize+1)
		if err != nil {
			return nil, false, "", errorfamily.WrapInfrastructure(err, j.readFailedCode, j.readFailedDesc).
				WithContextAny("page_size", pageSize)
		}

		rows = read
	}

	hasNext := len(rows) > pageSize
	if hasNext {
		rows = rows[:pageSize]
	}

	var nextCursor string
	if hasNext && len(rows) > 0 {
		nextCursor = j.cursorOf(rows[len(rows)-1]).String()
	}

	return rows, hasNext, nextCursor, nil
}

// loadAllCommands returns every command in the journal, head to tail.
func loadAllCommands(
	ctx context.Context,
	journal command.CommandJournal,
) ([]*command.PersistedCommand, error) {
	return commandAuditJournal(journal).loadAll(ctx)
}

// loadAllQueries returns every query in the journal, head to tail.
func loadAllQueries(
	ctx context.Context,
	journal query.QueryJournal,
) ([]*query.PersistedQuery, error) {
	return queryAuditJournal(journal).loadAll(ctx)
}

// commandsIndexHandler is the deliberate parallel twin of queriesIndexHandler
// (the reasoning is on that handler): the journal access is shared through
// auditJournal, while the page builder, the exporters and the ID parser stay
// two-typed.
//
//nolint:dupl // deliberate parallel twin, see queriesIndexHandler
func (d *Dashboard) commandsIndexHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	p := d.page("Commands", "/commands", r)

	if format := parseFormat(r); format != formatHTML {
		if d.config.CommandJournal == nil {
			d.renderError(w, r, http.StatusInternalServerError, "no command journal configured")

			return
		}

		cmds, err := loadAllCommands(r.Context(), d.config.CommandJournal)
		if err != nil {
			d.renderError(w, r, http.StatusInternalServerError, "failed to load commands for export")

			return
		}

		switch format {
		case formatCSV:
			exportCommandsCSV(w, cmds)
		case formatJSON:
			exportCommandsJSON(w, cmds)
		case formatHTML:
			// handled below
		}

		return
	}

	pageSize := parsePageSize(r, d.config.PageSize)
	afterCursor, prevHistory, hasPrev := parseCursorParams(r)

	after, okCursor := parseAfterCursor(d, w, r, afterCursor, id.ParseCommandID)
	if !okCursor {
		return
	}

	var (
		cmds       []*command.PersistedCommand
		hasNext    bool
		nextCursor string
	)

	if d.config.CommandJournal != nil {
		var err error

		journal := commandAuditJournal(d.config.CommandJournal)

		cmds, hasNext, nextCursor, err = journal.page(r.Context(), after, pageSize)
		if err != nil {
			d.renderError(w, r, http.StatusInternalServerError, "failed to load commands")

			return
		}
	}

	renderPage(w, r, commandsPage(p, cmds, paginationState{
		HasNext: hasNext, NextCursor: nextCursor, PageSize: pageSize, HasPrev: hasPrev,
		After: afterCursor, PrevHistory: prevHistory,
	}.WithCountInfo(len(cmds))))
}

// queriesIndexHandler is a deliberate parallel twin of commandsIndexHandler
// (accepted duplication, art-dupl round 2026-10-07): journal access is
// shared through auditJournal, but the page builders (commandsPage and
// queriesPage), the exporters (exportCommands* and exportQueries*), and the
// ID parsers (id.ParseCommandID and id.ParseRequestID) stay two-typed, and a
// handler template over those would need about six callbacks, more machinery
// than the mirrored lines save. dupl is suppressed on both handlers; change
// one, then mirror the change deliberately.
//
//nolint:dupl // deliberate parallel twin, see commandsIndexHandler
func (d *Dashboard) queriesIndexHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	p := d.page("Queries", "/queries", r)

	if format := parseFormat(r); format != formatHTML {
		if d.config.QueryJournal == nil {
			d.renderError(w, r, http.StatusInternalServerError, "no query journal configured")

			return
		}

		queries, err := loadAllQueries(r.Context(), d.config.QueryJournal)
		if err != nil {
			d.renderError(w, r, http.StatusInternalServerError, "failed to load queries for export")

			return
		}

		switch format {
		case formatCSV:
			exportQueriesCSV(w, queries)
		case formatJSON:
			exportQueriesJSON(w, queries)
		case formatHTML:
			// handled below
		}

		return
	}

	pageSize := parsePageSize(r, d.config.PageSize)
	afterCursor, prevHistory, hasPrev := parseCursorParams(r)

	after, okCursor := parseAfterCursor(d, w, r, afterCursor, id.ParseRequestID)
	if !okCursor {
		return
	}

	var (
		queries    []*query.PersistedQuery
		hasNext    bool
		nextCursor string
	)

	if d.config.QueryJournal != nil {
		var err error

		journal := queryAuditJournal(d.config.QueryJournal)

		queries, hasNext, nextCursor, err = journal.page(r.Context(), after, pageSize)
		if err != nil {
			d.renderError(w, r, http.StatusInternalServerError, "failed to load queries")

			return
		}
	}

	renderPage(w, r, queriesPage(p, queries, paginationState{
		HasNext: hasNext, NextCursor: nextCursor, PageSize: pageSize, HasPrev: hasPrev,
		After: afterCursor, PrevHistory: prevHistory,
	}.WithCountInfo(len(queries))))
}

// ===== Command Detail =====

func (d *Dashboard) commandDetailHandler(w http.ResponseWriter, r *http.Request) {
	cmdIDStr := r.PathValue("id")

	cmdID, err := id.ParseCommandID(cmdIDStr)
	if err != nil {
		d.renderError(w, r, http.StatusBadRequest, "invalid command ID")

		return
	}

	cmd, err := d.loadCommandByID(r.Context(), cmdID)
	if err != nil {
		d.renderLoadError(w, r, "command", err)

		return
	}

	p := d.page("Command: "+truncate(string(cmd.Type()), eventTypeWidth), "/commands", r)
	renderPage(w, r, commandDetailPage(p, cmd))
}

// loadCommandByID scans the command journal for a specific command.
//
//nolint:dupl // structurally mirrors loadQueryByID, different types
func (d *Dashboard) loadCommandByID(
	ctx context.Context,
	cmdID id.CommandID,
) (*command.PersistedCommand, error) {
	if seekable, ok := d.config.CommandJournal.(command.SeekableCommandJournal); ok {
		return scanJournalByID(ctx,
			func(c context.Context, after string, limit int) ([]*command.PersistedCommand, error) {
				cursor, _ := id.ParseCommandID(after)

				return seekable.ReadFrom(c, cursor, limit)
			},
			func(cmd *command.PersistedCommand) string { return cmd.ID().String() },
			cmdID.String(),
			fmt.Sprintf("command %s not found", cmdID),
			"dashboardui.command_detail.scan_failed", "scan command journal",
		)
	}

	return findInAll(ctx,
		d.config.CommandJournal.ReadAll,
		func(cmd *command.PersistedCommand) string { return cmd.ID().String() },
		cmdID.String(),
		fmt.Sprintf("command %s not found", cmdID),
		"dashboardui.command_detail.read_failed", "read command journal",
	)
}

// ===== Query Detail =====

func (d *Dashboard) queryDetailHandler(w http.ResponseWriter, r *http.Request) {
	queryIDStr := r.PathValue("id")

	queryID, err := id.ParseRequestID(queryIDStr)
	if err != nil {
		d.renderError(w, r, http.StatusBadRequest, "invalid query ID")

		return
	}

	q, err := d.loadQueryByID(r.Context(), queryID)
	if err != nil {
		d.renderLoadError(w, r, "query", err)

		return
	}

	p := d.page("Query: "+truncate(string(q.Type()), eventTypeWidth), "/queries", r)
	renderPage(w, r, queryDetailPage(p, q))
}

// loadQueryByID scans the query journal for a specific query.
//
//nolint:dupl // structurally mirrors loadCommandByID, different types
func (d *Dashboard) loadQueryByID(
	ctx context.Context,
	queryID id.RequestID,
) (*query.PersistedQuery, error) {
	if seekable, ok := d.config.QueryJournal.(query.SeekableQueryJournal); ok {
		return scanJournalByID(ctx,
			func(c context.Context, after string, limit int) ([]*query.PersistedQuery, error) {
				cursor, _ := id.ParseRequestID(after)

				return seekable.ReadQueriesFrom(c, cursor, limit)
			},
			func(q *query.PersistedQuery) string { return q.ID().String() },
			queryID.String(),
			fmt.Sprintf("query %s not found", queryID),
			"dashboardui.query_detail.scan_failed", "scan query journal",
		)
	}

	return findInAll(ctx,
		d.config.QueryJournal.ReadAllQueries,
		func(q *query.PersistedQuery) string { return q.ID().String() },
		queryID.String(),
		fmt.Sprintf("query %s not found", queryID),
		"dashboardui.query_detail.read_failed", "read query journal",
	)
}

// scanJournalByID scans a seekable journal in batches looking for an entry
// whose ID matches targetID. Returns a rejection error if not found.
func scanJournalByID[T any](
	ctx context.Context,
	read func(ctx context.Context, after string, limit int) ([]T, error),
	idOf func(T) string,
	targetID string,
	notFoundMsg string,
	errCode, errDesc string,
) (T, error) {
	const scanLimit = 5000

	var after string

	for {
		batch, err := read(ctx, after, scanLimit)
		if err != nil {
			var zero T

			return zero, errorfamily.WrapInfrastructure(err, errCode, errDesc).
				WithContext("target_id", targetID)
		}

		for _, item := range batch {
			if idOf(item) == targetID {
				return item, nil
			}
		}

		if len(batch) < scanLimit {
			break
		}

		after = idOf(batch[len(batch)-1])
	}

	var zero T

	return zero, errorfamily.NewRejection(
		"dashboardui.detail.not_found", notFoundMsg).WithContext("target_id", targetID)
}

// findInAll loads all entries and searches linearly for one whose ID matches.
func findInAll[T any](
	ctx context.Context,
	readAll func(ctx context.Context) ([]T, error),
	idOf func(T) string,
	targetID string,
	notFoundMsg string,
	errCode, errDesc string,
) (T, error) {
	all, err := readAll(ctx)
	if err != nil {
		var zero T

		return zero, errorfamily.WrapInfrastructure(err, errCode, errDesc).
			WithContext("target_id", targetID)
	}

	for _, item := range all {
		if idOf(item) == targetID {
			return item, nil
		}
	}

	var zero T

	return zero, errorfamily.NewRejection(
		"dashboardui.detail.not_found", notFoundMsg).WithContext("target_id", targetID)
}
