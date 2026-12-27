package cqrshtmx

import (
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/larsartmann/cqrs-htmx/v4/htmx"
	"github.com/larsartmann/cqrs-htmx/v4/httperr"
	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/query/v4"
	"github.com/larsartmann/go-cqrs-lite/search/v4"
	errorfamily "github.com/larsartmann/go-error-family"
)

// MaxSearchBody bounds the body [DecodeSearchBody] reads. The wire format is
// a urlencoded form with a handful of short fields; a larger body is refused,
// not parsed.
const MaxSearchBody = 64 << 10

// SearchTriggerEvent is the htmx event a search response fires after the
// results swapped. Its detail is a [SearchTriggerDetail].
const SearchTriggerEvent = "search-results"

// ErrSearchBody is the Rejection for an unreadable search body: oversized or
// malformed urlencoded data.
var ErrSearchBody error = errorfamily.NewRejection("cqrshtmx.search.body", "search body is malformed or too large")

// SearchTriggerDetail is the detail of the [SearchTriggerEvent].
type SearchTriggerDetail struct {
	Total uint   `json:"total"`
	Via   string `json:"via"`
}

// DecodeSearch reads a [search.Request] from the URL: the text, the sort, the
// page, and every other parameter as a facet, untouched. Missing pagination
// parameters take the go-cqrs-lite defaults, as in [DecodePagination].
//
// `dir` names the direction of `sort`: `desc` selects the descending form of
// the sort key, `asc` the ascending one. A text that is too long or carries
// control characters is a Rejection, which the App answers as 400.
// [DecodeSearchQuery] is the handler option over it.
//
//	app.Query("SearchUsers", cqrshtmx.DecodeSearchQuery("SearchUsers"), ...)
func DecodeSearch(r *http.Request) (search.Request, error) {
	return decodeSearchValues(r.URL.Query(), decodePaginationValues(r.URL.Query()))
}

// SearchQuery is a [search.Request] as a [query.Query]: the request itself,
// under the name it is dispatched as. [search.Request] is a plain value, so a
// handler registered on the dispatcher needs this envelope to receive it.
// The handler reads it back by type assertion:
//
//	req := qry.(cqrshtmx.SearchQuery).Request
type SearchQuery struct { //cqrs-lint:ignore(E007) runtime envelope: consumers register handlers under q.Name on their own dispatcher, so the registration is invisible to a per-module walk while the envelope itself IS dispatched
	search.Request

	Name query.Type
}

// Type is the name the query is dispatched under.
func (q SearchQuery) Type() query.Type { return q.Name }

// DecodeSearchQuery is the decoder for an `App.Query` search page: the
// request comes from the URL through [DecodeSearch], under name.
//
//	app.Query("SearchUsers", cqrshtmx.DecodeSearchQuery("SearchUsers"),
//	    cqrshtmx.RenderSearch(cqrshtmx.SearchViews[User]{...}),
//	)
func DecodeSearchQuery(name string) HandlerOption {
	return searchQueryDecoder(name, DecodeSearch)
}

// DecodeSearchBodyQuery is [DecodeSearchQuery] for the QUERY and POST rungs:
// the request comes from the body through [DecodeSearchBody].
func DecodeSearchBodyQuery(name string) HandlerOption {
	return searchQueryDecoder(name, DecodeSearchBody)
}

// searchQueryDecoder installs a decoder that wraps one request reader.
func searchQueryDecoder(name string, read func(*http.Request) (search.Request, error)) HandlerOption {
	return func(config *handlerConfig) {
		setQueryDecoder(config, func(r *http.Request) (query.Query, error) {
			req, err := read(r)
			if err != nil {
				return nil, err
			}

			return SearchQuery{Request: req, Name: query.Type(name)}, nil
		})
	}
}

// DecodeSearchBody is the [DecodeSearch] twin for the QUERY and POST methods:
// it reads the same parameters from a urlencoded body. URL parameters are the
// base and a body parameter replaces its URL twin, so a route can keep its
// facets in the link and carry only the text in the body.
func DecodeSearchBody(r *http.Request) (search.Request, error) {
	values, err := readSearchBody(r)
	if err != nil {
		return search.Request{}, err
	}

	return decodeSearchValues(values, decodePaginationValues(values))
}

// EncodeSearch turns a [search.Request] back into a URL query, without the
// leading "?". [DecodeSearch] reads the result unchanged.
func EncodeSearch(req search.Request) string {
	values := make(url.Values)
	for key, facets := range req.Filters {
		values[key] = slices.Clone(facets)
	}

	if req.Query != "" {
		values.Set(search.ParamQuery, req.Query)
	}

	if req.Sort != "" {
		key, descending := strings.CutPrefix(req.Sort, "-")
		values.Set(search.ParamSort, key)

		if descending {
			values.Set(search.ParamDir, "desc")
		}
	}

	if req.Page.Page > 1 {
		values.Set(search.ParamPage, strconv.FormatUint(uint64(req.Page.Page), 10))
	}

	if req.Page.PageSize > 0 {
		values.Set(search.ParamPageSize, strconv.FormatUint(uint64(req.Page.PageSize), 10))
	}

	return values.Encode()
}

// SearchURL joins a path and a [search.Request] into the address of that
// search: the path, then "?"", then [EncodeSearch] when the request carries
// anything.
func SearchURL(path string, req search.Request) string {
	encoded := EncodeSearch(req)
	if encoded == "" {
		return path
	}

	return path + "?" + encoded
}

// readSearchBody reads the urlencoded body and layers it over the URL query.
func readSearchBody(r *http.Request) (url.Values, error) {
	body, err := io.ReadAll(io.LimitReader(r.Body, MaxSearchBody+1))
	if err != nil {
		return nil, errorfamily.WrapTransient(err, "cqrshtmx.search.body_read", "read search body")
	}

	if len(body) > MaxSearchBody {
		return nil, ErrSearchBody
	}

	if len(body) == 0 {
		return r.URL.Query(), nil
	}

	fromBody, err := url.ParseQuery(string(body))
	if err != nil {
		return nil, ErrSearchBody
	}

	values := r.URL.Query()
	if values == nil {
		values = make(url.Values, len(fromBody))
	}

	maps.Copy(values, fromBody)

	return values, nil
}

// decodePaginationValues reads the page out of parameter values, which may
// come from the URL alone or from the URL and a body together.
func decodePaginationValues(values url.Values) query.Pagination {
	page, _ := strconv.ParseUint(values.Get(search.ParamPage), 10, 32)
	pageSize, _ := strconv.ParseUint(values.Get(search.ParamPageSize), 10, 32)

	return query.NewPagination(uint(page), uint(pageSize))
}

// isSearchReservedKey reports whether a parameter carries the request itself
// instead of a facet.
func isSearchReservedKey(key string) bool {
	return key == search.ParamQuery || key == search.ParamPage || key == search.ParamPageSize ||
		key == search.ParamSort || key == search.ParamDir
}

// decodeSearchValues splits the parameters into the request and normalizes it.
func decodeSearchValues(values url.Values, page query.Pagination) (search.Request, error) {
	facets := make(url.Values, len(values))
	for key, facetValues := range values {
		if !isSearchReservedKey(key) {
			facets[key] = facetValues
		}
	}

	req := search.Request{
		Query:   values.Get(search.ParamQuery),
		Filters: facets,
		Sort:    searchSort(values),
		Page:    page,
	}

	normalized, err := req.Normalize(0)
	if err != nil {
		return search.Request{}, errorfamily.Wrapf(err, event.Rejection,
			"cqrshtmx.search.query", "the search text was rejected")
	}

	return normalized, nil
}

// searchSort joins the sort key and its direction into the form the search
// module reads: a leading minus selects the descending order.
func searchSort(values url.Values) string {
	key, descending := strings.CutPrefix(values.Get(search.ParamSort), "-")

	switch strings.ToLower(values.Get(search.ParamDir)) {
	case "desc":
		descending = true
	case "asc":
		descending = false
	}

	if key == "" {
		return ""
	}

	if descending {
		return "-" + key
	}

	return key
}

// SearchViews declares the views of one search page over a result type. The
// zero value is not usable: [RenderSearch] needs Results and Page.
type SearchViews[T any] struct {
	// Results draws the results region: the fragment an htmx search request
	// swaps into its target.
	Results func(search.Result[T]) TemplComponent
	// Page draws the whole page with the results embedded: what a direct
	// visit, a boosted navigation and a history restore render.
	Page func(search.Result[T]) TemplComponent
	// Count optionally draws the result count for an element updated out of
	// band; CountID addresses it. Both are omitted together.
	Count   func(search.Result[T]) TemplComponent
	CountID string
	// Pager optionally draws the pager for an element updated out of band;
	// PagerID addresses it. Both are omitted together.
	Pager   func(search.Result[T]) TemplComponent
	PagerID string
	// Path is the address of the page; the pushed URL is [SearchURL] over it
	// and the request. Empty means no push.
	Path string
}

// RenderSearch renders a search page from a [search.Result]: the results
// region with its out-of-band count and pager for an htmx request, the full
// page otherwise. A fragment response fires [SearchTriggerEvent] with the
// total and the tier that answered, and pushes the URL of the request, so the
// address bar, history and the shareable link stay the search the visitor
// sees. A GET or HEAD response carries a strong ETag and answers a matching
// If-None-Match with 304, on both shapes.
//
// It composes [RenderPartialOrFull], the out-of-band envelopes and
// [ETagResults]; it adds no second rendering path.
//
//	app.Query("SearchUsers", cqrshtmx.DecodeSearchQuery("SearchUsers"),
//	    cqrshtmx.RenderSearch(cqrshtmx.SearchViews[User]{
//	        Results: usersResults,
//	        Page:    usersPage,
//	        Count:   usersCount, CountID: "users-count",
//	        Path:    "/admin/users",
//	    }),
//	)
func RenderSearch[T any](views SearchViews[T]) HandlerOption {
	inner := renderSearchViews(views)

	return func(config *handlerConfig) {
		config.render = func(w http.ResponseWriter, r *http.Request, result any) error {
			if !etagApplies(r) {
				return inner(w, r, result)
			}

			return etagResponse(inner)(w, r, result)
		}
	}
}

// renderSearchViews is the renderer behind [RenderSearch], without the ETag.
func renderSearchViews[T any](views SearchViews[T]) RenderFunc {
	if views.Results == nil || views.Page == nil {
		return func(w http.ResponseWriter, _ *http.Request, _ any) error {
			return errorfamily.NewRejection("cqrshtmx.search.views",
				"RenderSearch needs Results and Page views")
		}
	}

	return func(w http.ResponseWriter, r *http.Request, result any) error {
		typed, ok := result.(search.Result[T])
		if !ok {
			return errorfamily.NewRejection("unexpected_result_type",
				fmt.Sprintf("unexpected result type %T", result)).WithCause(httperr.ErrDecodeFailed)
		}

		w.Header().Set("Content-Type", ContentTypeHTML)

		if !htmx.RenderPartial(r) {
			return views.Page(typed).Render(r.Context(), w)
		}

		resp := NewResponse(w, r)
		resp.TriggerWithDetail(
			SearchTriggerEvent,
			SearchTriggerDetail{Total: typed.TotalCount, Via: typed.Via.String()},
		)

		if views.Path != "" {
			if req, err := DecodeSearch(r); err == nil {
				resp.PushURL(SearchURL(views.Path, req))
			}
		}

		resp.Apply()

		return renderSearchFragment(r, w, views, typed)
	}
}

// renderSearchFragment writes the results region and its out-of-band views.
func renderSearchFragment[T any](
	r *http.Request,
	w http.ResponseWriter,
	views SearchViews[T],
	result search.Result[T],
) error {
	if err := views.Results(result).Render(r.Context(), w); err != nil {
		return err //nolint:wrapcheck // component error passthrough, matching RenderPartialOrFull
	}

	if views.Count != nil && views.CountID != "" {
		if err := OOBTempl(views.CountID, views.Count(result)).Render(r.Context(), w); err != nil {
			return err //nolint:wrapcheck // component error passthrough
		}
	}

	if views.Pager != nil && views.PagerID != "" {
		if err := OOBTempl(views.PagerID, views.Pager(result)).Render(r.Context(), w); err != nil {
			return err //nolint:wrapcheck // component error passthrough
		}
	}

	return nil
}

// etagApplies reports whether the request method allows an ETag response.
func etagApplies(r *http.Request) bool {
	return r.Method == http.MethodGet || r.Method == http.MethodHead
}
