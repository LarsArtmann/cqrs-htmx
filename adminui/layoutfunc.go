package adminui

import (
	"github.com/a-h/templ"
	identitymodel "github.com/larsartmann/cqrs-htmx/identity-model/v4"
)

// LayoutFunc renders one full admin page inside a consumer-owned document.
// It is the embed seam: set [Config.Layout] and the panel stops owning the
// document. Instead, every full-page render hands the page metadata and the
// ready-rendered content to this function, and whatever it returns IS the
// HTTP response.
//
// A minimal integration into a consumer app shell:
//
//	cfg.Layout = func(meta adminui.PageMeta, content templ.Component) templ.Component {
//	    return myShell(myPage{Title: meta.FullTitle, User: currentUser}, meta, content)
//	}
//
// Contract:
//   - The function owns the ENTIRE document (html/head/body).
//   - Render meta.Head inside <head> and meta.Foot at the end of <body>.
//     Head carries the pieces the panel needs to work (the CSRF meta tag,
//     the htmx-config meta, the theme script, the accent style and the
//     cqrs-query extension); Foot carries the toast host, the confirm
//     dialog, the command palette and admin.js.
//   - Load the panel's stylesheet from meta.CSSURLs.
//   - meta.ScriptURLs names the htmx core script. Load it with a plain
//     script tag BEFORE meta.Head renders (the cqrs-query extension needs
//     the htmx global), and skip it when the shell already serves htmx:
//     never load htmx twice.
//   - meta.Nav is the panel's sidebar navigation plus the consumer's
//     [Config.ExtraNav] entries. Render it, drop it or replace it: all
//     valid. Prefix NavLink.Href with meta.BasePath only when
//     NavLink.Verbatim is false.
//   - Write actions surface toasts through the toast host in meta.Foot.
//   - HTMX partial renders (search, filter, pagination) never reach this
//     function; a boosted navigation does and gets the full page.
//
// Error responses keep the panel's built-in error shell; they do not flow
// through LayoutFunc.
type LayoutFunc func(meta PageMeta, content templ.Component) templ.Component

// PageMeta describes one admin page render handed to a [LayoutFunc].
type PageMeta struct {
	// Title is the page name without the brand ("Users").
	Title string

	// FullTitle is the built-in browser-tab text ("Users · Brand").
	FullTitle string

	// Brand is the panel brand ([Config.Title]).
	Brand string

	// BasePath is the trimmed mount path ("/admin").
	BasePath string

	// Nav is the panel's sidebar navigation for the page: the mode's
	// built-in items, then the [Config.ExtraNav] entries, then the
	// [Config.DashboardURL] cross-link when set. Active marks the current
	// page; Icon is an icon key of the panel's icon set.
	Nav []NavLink

	// User is the signed-in user the page is rendered for. Never nil on a
	// page render: the panel's pages are authenticated.
	User *identitymodel.User

	// LogoutURL is [Config.LogoutURL]; empty when the panel has none.
	LogoutURL string

	// CSRFToken is the rendered hidden input for CSRF protection (empty when
	// no CSRF middleware is active). Render it inside every POST form.
	CSRFToken string

	// CSRFMeta is a <meta name="csrf-token"> tag for the document head. It
	// is also part of Head. Empty when no CSRF middleware is active.
	CSRFMeta string

	// Nonce is the per-request CSP nonce for inline scripts ("" when no
	// nonce middleware is active).
	Nonce string

	// AccentColor is the configured highlight color.
	AccentColor string

	// ReadOnly mirrors [Config.ReadOnly].
	ReadOnly bool

	// SSEURL is [Config.SSEURL], the SSE endpoint admin.js listens to. When
	// set, the panel's own shell puts it in a data-sse-url attribute on the
	// body. Empty disables live updates.
	SSEURL string

	// Lang is the page language tag ("en"), Dir the writing direction
	// ("ltr" or "rtl"): the values for the <html lang> and <html dir>
	// attributes.
	Lang string
	Dir  string

	// CSSURLs are the absolute stylesheet URLs the content markup requires.
	// A consumer shell must link them or the panel renders unstyled.
	CSSURLs []string

	// ScriptURLs are the absolute URLs of the scripts the shell itself has to
	// place: the htmx core script. Every other script the panel needs rides
	// in Head or Foot.
	ScriptURLs []string

	// Head is the panel's payload for the document head. Render it inside
	// <head>, after the htmx script tag.
	Head templ.Component

	// Foot is the panel's payload for the end of the body: toast host,
	// confirm dialog, command palette and admin.js. Render it as the last
	// child of <body>, after the content.
	Foot templ.Component
}

// NavLink is one sidebar navigation entry: the type the panel's own sidebar
// renders from AND the type a [LayoutFunc] receives in [PageMeta.Nav].
type NavLink struct {
	// Href is the link target. Panel entries are relative to BasePath
	// ("/users", "/tenants"); consumer [Config.ExtraNav] entries and the
	// [Config.DashboardURL] cross-link are absolute as written, see Verbatim.
	Href string

	// Label is the display text.
	Label string

	// Icon is an icon key of the panel's icon set, resolved by the panel's
	// svgIcon component (for example "dashboard", "users", "tenants",
	// "members", "audit").
	Icon string

	// Active marks the entry matching the current page.
	Active bool

	// Verbatim reports that Href is rendered as-is: do NOT prefix it with
	// BasePath. Built-in entries are false and get the prefix; consumer
	// [Config.ExtraNav] entries and the [Config.DashboardURL] cross-link are
	// true.
	Verbatim bool
}

// assetURLs are the per-page asset URLs a custom layout needs, built from
// BasePath so the consumer shell can link the panel's stylesheet and the
// htmx script regardless of where the panel is mounted.
func assetURLs(basePath string) (css []string, scripts []string) {
	return []string{basePath + "/-/admin-tw.css"}, []string{basePath + "/-/htmx.js"}
}

// meta converts the page data into the exported shape a [LayoutFunc]
// receives. The nav list is a fresh slice, so a shell cannot mutate the
// panel's own navigation.
func (p pageData) meta() PageMeta {
	nav := make([]NavLink, len(p.Nav))
	copy(nav, p.Nav)

	css, scripts := assetURLs(p.BasePath)

	return PageMeta{
		Title:       p.Title,
		FullTitle:   p.Title + " · " + p.Brand,
		Brand:       p.Brand,
		BasePath:    p.BasePath,
		Nav:         nav,
		User:        p.User,
		LogoutURL:   p.LogoutURL,
		CSRFToken:   p.CSRFToken,
		CSRFMeta:    p.CSRFMeta,
		Nonce:       p.Nonce,
		AccentColor: p.Accent,
		ReadOnly:    p.ReadOnly,
		SSEURL:      p.SSEURL,
		Lang:        p.Lang,
		Dir:         p.Dir,
		CSSURLs:     css,
		ScriptURLs:  scripts,
		Head:        headExtras(p),
		Foot:        pageFoot(p),
	}
}
