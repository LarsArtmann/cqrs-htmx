package adminui

import (
	"net/http"
	"strconv"

	identitymodel "github.com/larsartmann/cqrs-htmx/identity-model/v4"
	"github.com/larsartmann/cqrs-htmx/usermgmt/v4"
	cqrshtmx "github.com/larsartmann/cqrs-htmx/v4"
	"github.com/larsartmann/templ-components/icons"
)

// Mode controls the scope of the admin panel.
type Mode int

const (
	// ModeSuperAdmin shows a global view: all users, tenants, and audit events.
	// Intended for platform operators.
	ModeSuperAdmin Mode = iota
	// ModeTenantAdmin shows a view scoped to a single tenant: dashboard,
	// members, and audit. Requires [Config.TenantID].
	ModeTenantAdmin
)

// DefaultAccentColor is the indigo used for buttons, links, and highlights when
// [Config.AccentColor] is empty.
const DefaultAccentColor = "#4f46e5"

// SSEHubStatsSource reports live health for the consumer's shared SSE hub:
// connected subscribers and the lifetime count of events dropped for slow
// consumers (silent data loss without reconnect replay — the count existing
// to be seen). Satisfied structurally by an adapter over the consumer's
// broadcaster and drop counter; setup wires one automatically when its
// shared SSE/DataStar hub is enabled.
type SSEHubStatsSource interface {
	// SubscriberCount is the number of live SSE connections right now.
	SubscriberCount() int
	// DroppedEvents is the lifetime total of events dropped for slow
	// consumers since process start.
	DroppedEvents() int64
}

// MaxListRows is the maximum number of rows rendered in a single list page. It
// bounds memory and response size for large datasets. The UI shows a "showing N
// of M" note when a list is truncated. (Real server-side pagination is a future
// enhancement — it needs paginated read-model query methods.)
const MaxListRows = 200

// defaultBasePath is the default URL prefix for the panel when Config.BasePath
// is empty.
const defaultBasePath = "/admin"

// Config configures an admin panel. Only [Config.Service] is required; every
// other field has a sensible default applied by [New].
type Config struct {
	// Service backs the panel. Required.
	Service *usermgmt.Service

	// Title is shown in the sidebar and the browser tab. Default "Admin".
	Title string

	// BasePath is the URL prefix the panel is mounted under, without a trailing
	// slash (e.g. "/admin"). Used for every internal link. Default "/admin".
	BasePath string

	// Mode selects the panel scope. Default [ModeSuperAdmin].
	Mode Mode

	// TenantID scopes a [ModeTenantAdmin] panel to one tenant. Ignored in
	// [ModeSuperAdmin] mode. Required when Mode == [ModeTenantAdmin].
	TenantID identitymodel.TenantID

	// AccentColor overrides the highlight color. Must be a CSS color literal
	// — #hex (3/4/6/8 digits), rgb()/rgba()/hsl()/hsla() with numeric
	// components, or a named CSS color; the value is interpolated into an
	// inline <style> block, so anything outside that grammar is rejected at
	// [New]. Default [DefaultAccentColor].
	AccentColor string

	// PageSize is the number of rows per page on the paginated lists (users,
	// tenants, audit, search). Zero (the default) keeps the historical 50 —
	// [DefaultPageSize] — so existing mounts render identically; any other
	// value is clamped into [MinPageSize]..[MaxListRows] (10..200) at [New],
	// so a mistuned config can neither shrink a page below the pager's
	// design nor balloon a single render.
	PageSize int

	// ReadOnly mounts the panel without its write routes. Every route-table
	// row marked write:true (creation, deletion, role grants, tenant
	// lifecycle, merges) is skipped at registration, so a mutating request
	// finds no POST route and the mux's method catch-all answers 405 — the
	// refusal is structural, not a check a handler can forget. The manifest
	// ([Handler.Routes]) reflects the same skip, so a reverse-proxy
	// allowlist built from it never names a route this instance refuses,
	// and the sidebar renders a "Read-only" notice chip instead of implying
	// the write forms are live. Reads (lists, detail pages, exports, the
	// audit trail) are unaffected. Zero value (the default) mounts the full
	// surface: existing consumers change nothing.
	ReadOnly bool

	// Authorizer decides whether the authenticated user may use the panel.
	// Return a non-nil error to deny access (HTTP 403). When nil, a default
	// role-based authorizer is used — see [defaultAuthorizer]. Override this to
	// match your own role model.
	Authorizer func(user *identitymodel.User) error

	// AuthorizerPosture declares what Config.Authorizer enforces, so the
	// route manifest ([Handler.Routes]) can report the truth. Empty (the
	// default) means role-gated — correct for the default authorizer and for
	// role-based custom authorizers. Set it to
	// [cqrshtmx.PostureAuthenticated] when your custom authorizer admits
	// every authenticated user (e.g. built from [RequireAuthenticated]).
	// Anything else is rejected at [New]: the guard always refuses anonymous
	// callers (401), so public and ungated would be lies.
	AuthorizerPosture cqrshtmx.Posture

	// LogoutURL is the destination of the "Sign out" link. Empty hides the link.
	LogoutURL string

	// SSEURL is the Server-Sent Events endpoint URL. When set, the panel
	// layout includes a data-sse-url attribute and renders the global sync
	// indicator (.sync-bar). Empty disables honest UI sync tracking.
	SSEURL string

	// SSEHubStats, when set, adds two operational cards to the dashboard
	// stats region (and its 30s polled refresh): live SSE subscribers and
	// the lifetime slow-consumer drop count (amber tone when any occurred —
	// drops are silent data loss, so nonzero deserves attention). Nil (the
	// default) adds nothing; wire it only when a hub exists.
	SSEHubStats SSEHubStatsSource

	// NonceFunc returns a per-request CSP nonce for inline scripts (used by
	// ToastContainer and GlobalErrorHandling). Return "" if CSP is not active.
	// When nil, the nonce is read from the request context via
	// httputil.NonceFromRequest, which works automatically when the consumer
	// adds httputil.Nonce middleware (included in [Handler.Middleware]).
	// Set this only to override the default behavior with a custom nonce source.
	NonceFunc func(*http.Request) string

	// ExtraNav appends consumer-owned entries after the built-in sidebar
	// items, so surfaces mounted next door stay discoverable from the panel
	// navigation (the same seam dashboardui ships). Href is rendered
	// VERBATIM — no BasePath prefix. Empty (the default) changes nothing.
	ExtraNav []NavEntry

	// DashboardURL cross-links the sibling dashboardui panel (event-store
	// introspection: journal, projections, time-travel) as a sidebar entry.
	// The two dashboards are complementary — most apps mount both — and this
	// makes the pair one click apart. Empty (the default) hides the entry.
	// For anything more than one link, prefer [Config.ExtraNav].
	DashboardURL string

	// Layout, when set, replaces the panel's built-in page shell (sidebar,
	// header, theme toggle, stylesheet links) with a consumer-owned document:
	// every full-page render calls it with the page metadata and the
	// ready-rendered content, and its component becomes the response. This is
	// the embed seam for applications that want the panels INSIDE their own
	// app chrome; see [LayoutFunc] for the contract. When nil (the default),
	// the panel renders its own complete standalone document.
	Layout LayoutFunc

	// Labels overrides display strings from the panel's label table by KEY —
	// see labels.go for the full inventory (nav, chrome, confirm dialogs,
	// empty states, page headers, table headers, primary actions). An
	// override REPLACES the table value for a known key; an UNKNOWN key is
	// REJECTED at [New]: an accepted-but-inert override would hide a typo
	// forever, because the page would silently render the default string
	// with no signal that the override never landed. This seam is
	// deliberately NOT a translation engine — no locale files, no
	// pluralization — it is one table plus an override map for deployments
	// that need to rename or reword the covered set. Nil (the default)
	// leaves every label at its table value.
	Labels map[string]string

	// Locale sets the panel's language tag, rendered as the <html lang>
	// attribute and used to pick date shapes (see localeDateLayouts). Must be
	// a BCP-47-shaped tag ("en", "de", "pt-BR"); anything else is rejected at
	// [New]. Empty (the default) renders lang="en". The date-shape table is
	// deliberately tiny (the "en" default keeps the historical shapes, "de"
	// ships its dotted day-first shape, everything else falls back to ISO) —
	// this seam is not a locale/formatting engine.
	Locale string

	// Dir sets the writing direction rendered as the <html dir> attribute.
	// Only "ltr" and "rtl" are valid; anything else is rejected at [New].
	// Empty (the default) renders dir="ltr". The layout is not mirrored
	// automatically — rtl is a starting point for a right-to-left deployment,
	// not a full bi-directional design.
	Dir string

	// CSPBuilder builds the Content-Security-Policy that [Handler.Middleware]
	// serves, replacing the recommended default (self + per-request nonce,
	// img-src data:). The canonical use is CSP's narrow hash carve-out for a
	// documented inline style attribute a dependency renders (e.g. the
	// templ-components auto-fit grid's `--tc-grid-min` width): grant
	// 'unsafe-hashes' plus that exact sha256, never 'unsafe-inline'. When nil
	// (the default), the panel serves the same policy as
	// [cqrshtmx.RecommendedSecurityMiddleware]. Only [Handler.Middleware] is
	// affected — consumers wrapping the panel in their own security layer are
	// unchanged.
	CSPBuilder cqrshtmx.CSPBuilder
}

// NavEntry is one consumer-owned sidebar navigation entry, appended after
// the built-in items via [Config.ExtraNav].
type NavEntry struct {
	// Label is the display text ("Support").
	Label string

	// Href is the link target, rendered VERBATIM: unlike built-in nav
	// entries it is NOT prefixed with BasePath. Point it at a sibling
	// surface outside the mounted subtree ("/dashboard"), an absolute URL
	// ("https://docs.example.com"), or build a panel-internal path yourself
	// with Config.BasePath.
	Href string

	// Icon is the sidebar icon (e.g. icons.Link). The zero value renders
	// the link icon.
	Icon icons.Name
}

// withDefaults returns a copy of config with empty fields replaced by defaults and
// validates the result.
func (config Config) withDefaults() (Config, error) {
	if config.Service == nil {
		return config, errConfig("Config.Service is required")
	}
	config = config.applyBaseDefaults()
	if config.AccentColor == "" {
		config.AccentColor = DefaultAccentColor
	}
	if !isValidAccentColor(config.AccentColor) {
		return config, errConfig(
			"Config.AccentColor must be a CSS color literal (#hex, rgb()/rgba()/hsl()/hsla() with numeric components, or a named color); got " + config.AccentColor,
		)
	}
	if err := config.validateI18n(); err != nil {
		return config, err
	}
	if config.Locale == "" {
		config.Locale = "en"
	}
	if config.Dir == "" {
		config.Dir = dirLTR
	}
	if config.Mode == ModeTenantAdmin && config.TenantID.Get() == "" {
		return config, errConfig("Config.TenantID is required for ModeTenantAdmin")
	}
	if err := validateAuthorizerPosture(config.AuthorizerPosture); err != nil {
		return config, err
	}
	if err := validateExtraNav(config.ExtraNav); err != nil {
		return config, err
	}
	return config, nil
}

// validateAuthorizerPosture admits only the truthful postures: the panel's
// session guard always refuses anonymous callers, so a public/ungated
// declaration would be a lie about the surface; empty keeps the role-gated
// default.
func validateAuthorizerPosture(posture cqrshtmx.Posture) error {
	switch posture {
	case "", cqrshtmx.PostureAuthenticated, cqrshtmx.PostureRoleGated:
		return nil
	case cqrshtmx.PosturePublic, cqrshtmx.PostureUngated:
		return errConfig(
			"Config.AuthorizerPosture may not be public or ungated — the guard always refuses anonymous callers, so both would be lies",
		)
	default:
		return errConfig(
			"Config.AuthorizerPosture must be empty (role-gated default), cqrshtmx.PostureAuthenticated, or cqrshtmx.PostureRoleGated",
		)
	}
}

// validateExtraNav rejects consumer nav entries without a label or href — a
// sidebar link with empty text or no destination is a silent lie.
func validateExtraNav(entries []NavEntry) error {
	for i, entry := range entries {
		if entry.Label == "" {
			return errConfig("Config.ExtraNav[" + strconv.Itoa(i) + "].Label must not be empty")
		}
		if entry.Href == "" {
			return errConfig("Config.ExtraNav[" + strconv.Itoa(i) + "].Href must not be empty")
		}
	}
	return nil
}

// validateI18n validates the label-override and locale/direction seam fields
// (T16) and applies their defaults, so withDefaults stays readable: overrides
// must name existing keys, Locale must be a well-formed tag, Dir must be a
// real direction, and the empty defaults render lang="en" dir="ltr".
func (config Config) validateI18n() error {
	if err := validateLabels(config.Labels); err != nil {
		return err
	}
	if err := validateLocale(config.Locale); err != nil {
		return err
	}
	if err := validateDir(config.Dir); err != nil {
		return err
	}
	return nil
}

// applyBaseDefaults fills the shell fields (Service presence check aside):
// title, base path, and the page size with its 10..[MaxListRows] clamp.
// Extracted from withDefaults to keep both readable (cyclop).
func (config Config) applyBaseDefaults() Config {
	if config.Title == "" {
		config.Title = "Admin"
	}
	if config.BasePath == "" {
		config.BasePath = defaultBasePath
	}
	config.BasePath = trimTrailingSlash(config.BasePath)
	if config.PageSize == 0 {
		config.PageSize = DefaultPageSize
	}
	// Clamp, don't reject: a page size outside 10..[MaxListRows] is a tuning
	// mistake, not an invalid panel — snap to the boundary instead of
	// failing construction.
	config.PageSize = min(max(config.PageSize, MinPageSize), MaxListRows)
	return config
}
