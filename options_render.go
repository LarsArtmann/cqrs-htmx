package cqrshtmx

import (
	"bytes"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/larsartmann/cqrs-htmx/v4/htmx"
	"github.com/larsartmann/cqrs-htmx/v4/httperr"
	"github.com/larsartmann/cqrs-htmx/v4/internal/hx"
	errorfamily "github.com/larsartmann/go-error-family"
	etag "github.com/larsartmann/go-etag/server"
)

// Render sets a custom render function for query results.
// The function receives the query result and writes the HTTP response.
func Render(fn RenderFunc) HandlerOption {
	return func(config *handlerConfig) {
		config.render = fn
	}
}

// RenderTempl renders a fixed templ.Component for query results.
// The component is created before rendering and ignores the query result.
//
// Usage:
//
//	app.Query("GetPage", cqrshtmx.DecodeJSONQuery(...),
//	    cqrshtmx.RenderTempl(myPageComponent()),
//	)
func RenderTempl(component TemplComponent) HandlerOption {
	return func(config *handlerConfig) {
		config.render = func(w http.ResponseWriter, r *http.Request, _ any) error {
			return component.Render(r.Context(), w)
		}
	}
}

// RenderHTML renders a static HTML string as the query response.
// The HTML is written with Content-Type text/html; charset=utf-8.
// For dynamic HTML based on the query result, use Render with a custom function.
//
// Usage:
//
//	app.Query("GetSnippet", cqrshtmx.DecodeJSONQuery(...),
//	    cqrshtmx.RenderHTML("<div>Hello, HTMX!</div>"),
//	)
func RenderHTML(html string) HandlerOption {
	return func(config *handlerConfig) {
		config.render = func(w http.ResponseWriter, _ *http.Request, _ any) error {
			w.Header().Set("Content-Type", ContentTypeHTML)
			hx.WriteAll(w, []byte(html))

			return nil
		}
	}
}

// RenderTemplResult creates a templ.Component from the query result and renders it.
// The mapper function converts the query result into a TemplComponent.
//
// Usage:
//
//	app.Query("ListUsers", cqrshtmx.DecodeJSONQuery(...),
//	    cqrshtmx.RenderTemplResult(func(result any) cqrshtmx.TemplComponent {
//	        return userListPage(result.([]*User))
//	    }),
//	)
func RenderTemplResult[T any](mapper func(T) TemplComponent) HandlerOption {
	return func(config *handlerConfig) {
		config.render = func(w http.ResponseWriter, r *http.Request, result any) error {
			typed, ok := result.(T)
			if !ok {
				return errorfamily.NewRejection("unexpected_result_type",
					fmt.Sprintf("unexpected result type %T", result)).WithCause(httperr.ErrDecodeFailed)
			}

			component := mapper(typed)

			return component.Render(r.Context(), w)
		}
	}
}

// Redirect sets a redirect URL for successful execution.
func Redirect(url string) HandlerOption {
	return func(config *handlerConfig) {
		config.redirect = url
	}
}

// Trigger sets an HTMX client-side event to fire on success.
func Trigger(event string) HandlerOption {
	return func(config *handlerConfig) {
		config.trigger = event
	}
}

// TriggerWithDetail sets an HTMX client-side event with JSON detail.
func TriggerWithDetail(event string, detail any) HandlerOption {
	return func(config *handlerConfig) {
		if config.triggerDetail == nil {
			config.triggerDetail = make(map[string]any)
		}

		config.triggerDetail[event] = detail
	}
}

// PushURL pushes a URL into browser history on success.
func PushURL(url string) HandlerOption {
	return func(config *handlerConfig) {
		config.pushURL = url
	}
}

// ETagResults wraps the query-result renderer with conditional-request
// semantics (RFC 9110 §13.1): the rendered bytes are hashed (FNV-1a, the same
// family the immutable-JSON handlers use) into a strong ETag, and a request
// whose If-None-Match satisfies the tag is answered 304 Not Modified without
// sending the body again.
//
// Order matters: apply it AFTER the renderer option — it wraps whatever
// [handlerConfig.render] is set at that point ([RenderJSON], [RenderTempl],
// [Render], ...). Applied before any renderer it is a logged no-op (the
// renderer set later would replace the wrapper silently otherwise).
//
//	app.Query("SearchContacts", decoder,
//	    cqrshtmx.RenderJSON[[]contact](),
//	    cqrshtmx.ETagResults(),
//	)
//
// The ETag hashes the RENDERED bytes, so it is correct across renderers and
// stable for identical results; a changing result set changes the tag.
func ETagResults() HandlerOption {
	return func(config *handlerConfig) {
		inner := config.render

		if inner == nil {
			slog.Warn("cqrshtmx: ETagResults applied before a renderer — nothing to wrap",
				slog.String("hint", "place ETagResults after RenderJSON/RenderTempl/Render"))

			return
		}

		config.render = etagResponse(inner)
	}
}

// etagResponse wraps one renderer with the conditional-request semantics
// [ETagResults] documents. It is the single implementation; [RenderSearch]
// shares it.
func etagResponse(inner RenderFunc) RenderFunc {
	return func(w http.ResponseWriter, r *http.Request, result any) error {
		buffered := &etagBufferedResponse{header: http.Header{}, body: bytes.Buffer{}}
		if err := inner(buffered, r, result); err != nil {
			return err
		}

		tag := `"` + hx.HashTag(buffered.body.Bytes()) + `"`
		for key, values := range buffered.header {
			for _, value := range values {
				w.Header().Add(key, value)
			}
		}

		w.Header().Set("ETag", tag)

		if current, ok := etag.ParseETag(tag); ok &&
			etag.MatchesIfNoneMatch(current, r.Header.Get("If-None-Match")) {
			w.WriteHeader(http.StatusNotModified)

			return nil
		}

		hx.WriteAll(w, buffered.body.Bytes())

		return nil
	}
}

// etagBufferedResponse captures the headers and body of one render pass so the
// ETag wrapper can hash the complete response before committing it. The status
// code is ignored: the wrapper owns the final status (200 implicit, or 304 on
// revalidation).
type etagBufferedResponse struct {
	header http.Header
	body   bytes.Buffer
}

func (b *etagBufferedResponse) Header() http.Header {
	return b.header
}

func (b *etagBufferedResponse) Write(p []byte) (int, error) {
	written, err := b.body.Write(p)
	if err != nil {
		return written, errorfamily.WrapInfrastructure(err, "etag_buffer_write", "buffering rendered response bytes")
	}

	return written, nil
}

func (b *etagBufferedResponse) WriteHeader(int) {}

// RenderIf selects between two render functions based on a request predicate.
// When check returns true, match is used; otherwise noMatch is used.
//
// This is the composable primitive behind [RenderPartialOrFullFunc]. Use it
// directly when you need a custom predicate beyond partial-vs-full-page:
//
//	app.Query("GetProfile", decoder,
//	    cqrshtmx.RenderIf(
//	        func(r *http.Request) bool { return cqrshtmx.HTMXTarget(r) == "#avatar" },
//	        avatarPartial,
//	        fullProfile,
//	    ),
//	)
func RenderIf(check func(*http.Request) bool, match, noMatch RenderFunc) HandlerOption {
	return func(config *handlerConfig) {
		config.render = func(w http.ResponseWriter, r *http.Request, result any) error {
			if check(r) {
				return match(w, r, result)
			}

			return noMatch(w, r, result)
		}
	}
}

// RenderPartialOrFullFunc selects between two render functions by load scope
// ([htmx.LoadScopeFor]): a targeted HTMX request uses partial; a boosted
// navigation, a history restore and a plain browser request use full.
//
// This is the non-generic version for consumers who use html/template, raw
// string building, or any non-templ rendering. For templ users, prefer
// [RenderPartialOrFull].
func RenderPartialOrFullFunc(partial, full RenderFunc) HandlerOption {
	return RenderIf(wantsFragment, partial, full)
}

// RenderPartialOrFull renders a partial templ fragment for a targeted HTMX
// request and a full-page templ component for everything else, a boosted
// navigation and a history restore included (the decision is
// [htmx.LoadScopeFor]). It removes the manual partial-vs-full branching that
// every HTMX handler otherwise needs.
//
// Both mappers receive the same typed query result. The partial mapper should
// return just the fragment that changed (e.g. a table body); the full mapper
// should return the complete page with that fragment embedded.
//
// Usage:
//
//	app.Query("ListUsers", decoder,
//	    cqrshtmx.RenderPartialOrFull(
//	        func(users []*User) cqrshtmx.TemplComponent { return userListPartial(users) },
//	        func(users []*User) cqrshtmx.TemplComponent { return usersPage(users) },
//	    ),
//	)
func RenderPartialOrFull[T any](partial, full func(T) TemplComponent) HandlerOption {
	return func(config *handlerConfig) {
		config.render = func(w http.ResponseWriter, r *http.Request, result any) error {
			typed, ok := result.(T)
			if !ok {
				return errorfamily.NewRejection("unexpected_result_type",
					fmt.Sprintf("unexpected result type %T", result)).WithCause(httperr.ErrDecodeFailed)
			}

			w.Header().Set("Content-Type", ContentTypeHTML)

			if wantsFragment(r) {
				return partial(typed).Render(r.Context(), w)
			}

			return full(typed).Render(r.Context(), w)
		}
	}
}

// wantsFragment reports whether the request wants a fragment rather than a
// full page. It is the one decision behind the partial-or-full render
// helpers: a boosted navigation swaps the whole body and needs the page.
func wantsFragment(r *http.Request) bool {
	return htmx.LoadScopeFor(r) == htmx.ScopeFragment
}
