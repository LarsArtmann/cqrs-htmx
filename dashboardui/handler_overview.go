package dashboardui

import (
	"fmt"
	"html"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"unicode/utf8"

	"github.com/larsartmann/templ-components/display"
)

// Display truncation widths for IDs shown in the dashboard UI.
const (
	titleIDWidth      = 12
	listIDWidth       = 24
	eventIDWidth      = 20
	eventTypeWidth    = 30
	snapshotIDWidth   = 16
	errorDisplayWidth = 60
)

func (d *Dashboard) overviewHandler(w http.ResponseWriter, r *http.Request) {
	p := d.page("Overview", "/", r)
	stats := d.overviewStats(r.Context())
	renderPage(w, r, overviewPage(p, stats))
}

// projectionHealthPartialHandler returns just the projection health panel
// for HTMX polling. Registered at GET /partials/projection-health.
func (d *Dashboard) projectionHealthPartialHandler(w http.ResponseWriter, r *http.Request) {
	projs := buildProjectionStats(d.config.ProjectionHost)
	writeHTML(w, r, projectionHealthPanel(d.config.BasePath, projs), "projection health partial")
}

// statusKindToStatus maps an internal health kind to the status word the
// library's display.StatusBadge understands ("healthy"/"degraded"/"error").
// The empty result means "unknown kind" — the statusBadge component keeps
// the raw status text as an explicitly neutral badge.
func statusKindToStatus(kind string) string {
	switch kind {
	case statusGood:
		return "healthy"
	case statusWarn:
		return "degraded"
	case statusBad:
		return "error"
	default:
		return ""
	}
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}

	cut := s[:n]
	// Back off while the cut would split a multi-byte rune: a mid-rune cut
	// is invalid UTF-8 and renders as mojibake in the truncated cell.
	for len(cut) > 0 {
		r, size := utf8.DecodeLastRuneInString(cut)
		if r != utf8.RuneError || size != 1 {
			break
		}

		cut = cut[:len(cut)-1]
	}

	return cut + "..."
}

// shortenStreamID shortens a stream id for a fixed-width cell while keeping
// the part that tells streams apart: the tail. Stream ids carry their
// identity at the end — `balance:<provider>:<balanceID>` keys, and ULIDs
// whose leading characters are only a millisecond timestamp — so a head cut
// renders two streams of one provider or one millisecond as the same text.
// A `:`-separated kind prefix that fits in half of keepRunes stays in front of the
// ellipsis (`balance:...<tail>`); the tail takes the rest, preferring whole
// trailing segments and otherwise keeping the last runes of the id. Like
// truncate, keepRunes counts the id's kept runes and the ellipsis is added on top.
func shortenStreamID(id string, keepRunes int) string {
	r := []rune(id)
	if len(r) <= keepRunes {
		return id
	}

	kind := streamIDKindRunes(r, keepRunes/2)

	return string(r[:kind]) + "..." + trailingSegments(r[kind:], keepRunes-kind)
}

// streamIDKindRunes returns the length of the longest `:`-terminated leading
// segment run of r that fits in maxRunes runes (`balance:wise:` before
// `balance:`), or 0 when r has no separator or none fits.
func streamIDKindRunes(r []rune, maxRunes int) int {
	for i, c := range slices.Backward(r) {
		if c == ':' && i+1 <= maxRunes {
			return i + 1
		}
	}

	return 0
}

// trailingSegments returns the longest suffix of r that starts right after a
// `:` separator and fits in budget runes, so a cut falls between segments;
// when the final segment alone is longer, the last budget runes of r.
func trailingSegments(r []rune, budget int) string {
	if budget <= 0 {
		return ""
	}

	if budget >= len(r) {
		return string(r)
	}

	for i := len(r) - budget - 1; i < len(r); i++ {
		if r[i] == ':' {
			return string(r[i+1:])
		}
	}

	return string(r[len(r)-budget:])
}

// pathSeg escapes a free-text URL path segment (projection name, stream
// name). Go's ServeMux decodes the escape again in PathValue, so names with
// spaces or slashes round-trip through routes that would otherwise 404 or
// mis-split.
func pathSeg(s string) string {
	return url.PathEscape(s)
}

func esc(s string) string {
	return html.EscapeString(s)
}

// projectionsActiveText builds the "active/total" value for the projections
// stat card (healthy projections over total).
func projectionsActiveText(stats overviewStats) string {
	active := 0

	for _, pr := range stats.Projections {
		if pr.StatusKind == statusGood {
			active++
		}
	}

	return fmt.Sprintf("%d/%d", active, len(stats.Projections))
}

// sseHubValue picks the SSE-clients stat value: subscriber count, or the
// lifecycle state when the hub is closing down. Slow-consumer drops append
// a "· N dropped" suffix so a client that fell behind is visible at a
// glance (drops count per-subscriber per broadcast since dashboard start).
func sseHubValue(stats overviewStats) string {
	switch {
	case stats.SSEHub.Closed:
		return "closed"
	case stats.SSEHub.Draining:
		return "draining"
	default:
		value := strconv.Itoa(stats.SSEHub.Subscribers)
		if stats.SSEHub.Drops > 0 {
			value += fmt.Sprintf(" · %d dropped", stats.SSEHub.Drops)
		}

		return value
	}
}

// sseHubTone maps the SSE hub lifecycle state to a stat tone. Drops that
// already happened downgrade an otherwise-green card to amber: the hub is
// alive, but at least one consumer's buffer overflowed since start.
func sseHubTone(stats overviewStats) display.StatTone {
	switch {
	case stats.SSEHub.Closed:
		return display.StatToneRed
	case stats.SSEHub.Draining:
		return display.StatToneYellow
	case stats.SSEHub.Drops > 0:
		return display.StatToneYellow
	default:
		return display.StatToneGreen
	}
}
