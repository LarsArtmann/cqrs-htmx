package cqrshtmx

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/larsartmann/cqrs-htmx/v4/htmx"
	"github.com/larsartmann/cqrs-htmx/v4/httperr"
	"github.com/larsartmann/go-cqrs-lite/query/v4"
	"github.com/larsartmann/go-cqrs-lite/search/v4"
)

func TestDecodeSearchSplitsRequestFromFacets(t *testing.T) {
	t.Parallel()

	request := httptest.NewRequest(http.MethodGet,
		`/users?q=+%09Ada+Lovelace&page=2&page_size=50&sort=name&dir=desc&role=admin&tenant=a&tenant=b`, nil)

	got, err := DecodeSearch(request)
	if err != nil {
		t.Fatalf("DecodeSearch: %v", err)
	}

	if got.Query != "Ada Lovelace" {
		t.Errorf("query = %q, want the trimmed and collapsed text", got.Query)
	}

	if got.Sort != "-name" {
		t.Errorf("sort = %q, want the descending form", got.Sort)
	}

	if got.Page != (query.Pagination{Page: 2, PageSize: 50}) {
		t.Errorf("page = %+v, want page 2 of 50", got.Page)
	}

	wantFacets := map[string][]string{"role": {"admin"}, "tenant": {"a", "b"}}
	if len(got.Filters) != len(wantFacets) {
		t.Fatalf("filters = %v, want only the facets", got.Filters)
	}

	for key, want := range wantFacets {
		if strings.Join(got.Filters[key], ",") != strings.Join(want, ",") {
			t.Errorf("filter %q = %v, want %v", key, got.Filters[key], want)
		}
	}
}

func TestDecodeSearchSortDirection(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name, url, want string
	}{
		{name: "no sort", url: "/", want: ""},
		{name: "key alone", url: "/?sort=name", want: "name"},
		{name: "leading minus", url: "/?sort=-name", want: "-name"},
		{name: "dir desc", url: "/?sort=name&dir=desc", want: "-name"},
		{name: "dir asc undoes the minus", url: "/?sort=-name&dir=asc", want: "name"},
		{name: "dir is case-insensitive", url: "/?sort=name&dir=DESC", want: "-name"},
		{name: "unknown dir leaves the key", url: "/?sort=name&dir=sideways", want: "name"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			got, err := DecodeSearch(httptest.NewRequest(http.MethodGet, test.url, nil))
			if err != nil {
				t.Fatalf("DecodeSearch: %v", err)
			}

			if got.Sort != test.want {
				t.Errorf("sort = %q, want %q", got.Sort, test.want)
			}
		})
	}
}

func TestDecodeSearchRejectsInvalidText(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name, url string
		want      error
	}{
		{
			name: "too long",
			url:  "/?q=" + strings.Repeat("a", search.MaxQueryRunes+1),
			want: search.ErrQueryTooLong,
		},
		{name: "control character", url: "/?q=bell%07", want: search.ErrQueryInvalid},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			_, err := DecodeSearch(httptest.NewRequest(http.MethodGet, test.url, nil))
			if !errors.Is(err, test.want) {
				t.Fatalf("error = %v, want %v", err, test.want)
			}

			if got := httperr.MapError(err); got != http.StatusBadRequest {
				t.Errorf("error %v maps to %d, want 400", err, got)
			}
		})
	}
}

func TestDecodeSearchUsesDefaultPagination(t *testing.T) {
	t.Parallel()

	got, err := DecodeSearch(httptest.NewRequest(http.MethodGet, "/?page=oops&page_size=9999", nil))
	if err != nil {
		t.Fatalf("DecodeSearch: %v", err)
	}

	if want := (query.Pagination{Page: 1, PageSize: 100}); got.Page != want {
		t.Errorf("page = %+v, want the clamped defaults %+v", got.Page, want)
	}
}

func TestEncodeSearchRoundTripsThroughDecodeSearch(t *testing.T) {
	t.Parallel()

	want := search.Request{
		Query:   `"Ada Lovelace" analy`,
		Filters: map[string][]string{"role": {"admin"}, "tenant": {"a", "b"}},
		Sort:    "-name",
		Page:    query.Pagination{Page: 3, PageSize: 50},
	}

	encoded := EncodeSearch(want)

	got, err := DecodeSearch(httptest.NewRequest(http.MethodGet, "/users?"+encoded, nil))
	if err != nil {
		t.Fatalf("DecodeSearch: %v", err)
	}

	if got.Query != want.Query || got.Sort != want.Sort || got.Page != want.Page {
		t.Errorf("round trip = query %q sort %q page %+v, want %q %q %+v",
			got.Query, got.Sort, got.Page, want.Query, want.Sort, want.Page)
	}

	if strings.Join(got.Filters["tenant"], ",") != "a,b" || got.Filters["role"][0] != "admin" {
		t.Errorf("round trip filters = %v, want %v", got.Filters, want.Filters)
	}
}

func TestEncodeSearchIsEmptyForTheUnfilteredFirstPage(t *testing.T) {
	t.Parallel()

	if got := EncodeSearch(search.Request{}); got != "" {
		t.Errorf("EncodeSearch of the zero request = %q, want empty", got)
	}

	if got := SearchURL("/users", search.Request{}); got != "/users" {
		t.Errorf("SearchURL of the zero request = %q, want the bare path", got)
	}

	if got := SearchURL("/users", search.Request{Query: "ada"}); got != "/users?q=ada" {
		t.Errorf("SearchURL = %q, want /users?q=ada", got)
	}
}

func TestDecodeSearchBodyMatchesTheURLForm(t *testing.T) {
	t.Parallel()

	const parameters = "q=ada&page=3&page_size=10&sort=name&dir=desc&role=admin"

	fromURL, err := DecodeSearch(httptest.NewRequest(http.MethodGet, "/users?"+parameters, nil))
	if err != nil {
		t.Fatalf("DecodeSearch: %v", err)
	}

	request := httptest.NewRequest(MethodQuery, "/users",
		strings.NewReader(parameters))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	fromBody, err := DecodeSearchBody(request)
	if err != nil {
		t.Fatalf("DecodeSearchBody: %v", err)
	}

	if fromBody.Query != fromURL.Query || fromBody.Sort != fromURL.Sort ||
		fromBody.Page != fromURL.Page || len(fromBody.Filters) != 1 {
		t.Errorf("body form = %+v, want the URL form %+v", fromBody, fromURL)
	}
}

// TestDecodeSearchBodyAgreesWithTheURLOnDir pins the one value the parity
// test above does not name: the direction, alone and against the sort key.
func TestDecodeSearchBodyAgreesWithTheURLOnDir(t *testing.T) {
	t.Parallel()

	for _, parameters := range []string{
		"sort=name&dir=desc",
		"sort=name&dir=asc",
		"sort=-name&dir=asc",
		"sort=-name",
		"q=ada&dir=DESC",
	} {
		t.Run(parameters, func(t *testing.T) {
			t.Parallel()

			fromURL, err := DecodeSearch(httptest.NewRequest(http.MethodGet, "/users?"+parameters, nil))
			if err != nil {
				t.Fatalf("DecodeSearch: %v", err)
			}

			request := httptest.NewRequest(MethodQuery, "/users", strings.NewReader(parameters))
			request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

			fromBody, err := DecodeSearchBody(request)
			if err != nil {
				t.Fatalf("DecodeSearchBody: %v", err)
			}

			if fromBody.Sort != fromURL.Sort || fromBody.Query != fromURL.Query {
				t.Errorf("body form = %+v, want the URL form %+v", fromBody, fromURL)
			}
		})
	}
}

// searchQueryServer is one App with a search page on both decoders, wired as
// a consumer wires it: a registered handler, the decoder, RenderSearch.
func searchQueryServer(t *testing.T) http.Handler {
	t.Helper()

	const name = "SearchPeople"

	dispatcher := query.NewDispatcher()

	searchPeople := func(_ context.Context, qry query.Query) (any, error) {
		got, ok := qry.(SearchQuery)
		if !ok {
			return nil, fmt.Errorf("unexpected query type %T", qry)
		}

		return searchResultForTest(got.Page.Page, "Ada", "Bob"), nil
	}

	if err := dispatcher.Register(name, searchPeople); err != nil {
		t.Fatalf("register: %v", err)
	}

	app := MustNew(Config{Queries: dispatcher})

	views := SearchViews[searchPageRow]{
		Results: func(search.Result[searchPageRow]) TemplComponent { return searchTestComponent("rows") },
		Page:    func(search.Result[searchPageRow]) TemplComponent { return searchTestComponent("page") },
	}

	page := func(read HandlerOption) http.Handler {
		return app.Query(name, read, RenderSearch(views))
	}

	mux := http.NewServeMux()
	mux.Handle("GET /people", page(DecodeSearchQuery(name)))
	mux.Handle(MethodQuery+" /people", page(DecodeSearchBodyQuery(name)))
	mux.Handle("POST /people", page(DecodeSearchBodyQuery(name)))

	return mux
}

func TestDecodeSearchQueryHandsTheRequestToTheHandler(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name, method, target, body string
	}{
		{name: "URL", method: http.MethodGet, target: "/people?q=ada&page=2"},
		{name: "QUERY body", method: MethodQuery, target: "/people", body: "q=ada&page=2"},
		{name: "POST body", method: http.MethodPost, target: "/people", body: "q=ada&page=2"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			var body io.Reader
			if test.body != "" {
				body = strings.NewReader(test.body)
			}

			recorder := httptest.NewRecorder()
			searchQueryServer(t).ServeHTTP(recorder, httptest.NewRequest(test.method, test.target, body))

			if recorder.Code != http.StatusOK || recorder.Body.String() != "page" {
				t.Errorf("response = %d %q, want 200 with the full page", recorder.Code, recorder.Body.String())
			}
		})
	}
}

func TestDecodeSearchQueryAnswersARejectedTextAs400(t *testing.T) {
	t.Parallel()

	recorder := httptest.NewRecorder()
	searchQueryServer(t).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/people?q=bell%07", nil))

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400 for a rejected text", recorder.Code)
	}
}

func TestDecodeSearchBodyLayersOverTheURL(t *testing.T) {
	t.Parallel()

	request := httptest.NewRequest(http.MethodPost, "/users?role=admin&tenant=a&q=old",
		strings.NewReader("q=ada&tenant=b"))

	got, err := DecodeSearchBody(request)
	if err != nil {
		t.Fatalf("DecodeSearchBody: %v", err)
	}

	if got.Query != "ada" {
		t.Errorf("query = %q, want the body to replace the URL text", got.Query)
	}

	if got.Filters["role"][0] != "admin" {
		t.Errorf("facet role = %v, want the URL facet kept", got.Filters["role"])
	}

	if strings.Join(got.Filters["tenant"], ",") != "b" {
		t.Errorf("facet tenant = %v, want the body to replace the URL values", got.Filters["tenant"])
	}
}

func TestDecodeSearchBodyAcceptsAnEmptyBody(t *testing.T) {
	t.Parallel()

	got, err := DecodeSearchBody(httptest.NewRequest(http.MethodPost, "/users?q=ada", nil))
	if err != nil {
		t.Fatalf("DecodeSearchBody: %v", err)
	}

	if got.Query != "ada" {
		t.Errorf("query = %q, want the URL text", got.Query)
	}
}

func TestDecodeSearchBodyRefusesWhatItCannotRead(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name, body, want string
	}{
		{name: "malformed", body: "q=%zz&role=admin", want: "cqrshtmx.search.body"},
		{name: "oversized", body: "q=" + strings.Repeat("a", MaxSearchBody), want: "cqrshtmx.search.body"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			request := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(test.body))

			_, err := DecodeSearchBody(request)
			if !errors.Is(err, ErrSearchBody) || httperr.MapError(err) != http.StatusBadRequest {
				t.Fatalf("error = %v, want the bad-request rejection %v", err, ErrSearchBody)
			}

			if !strings.Contains(err.Error(), test.want) {
				t.Errorf("error %v does not name the search body rejection", err)
			}
		})
	}
}

type (
	searchPageRow struct{ Name string }
	searchPageHit = search.Hit[searchPageRow]
)

func searchResultForTest(total uint, names ...string) search.Result[searchPageRow] {
	result := search.Result[searchPageRow]{
		//nolint:modernize // keyed: the page is named beside the flags
		PaginatedResult: query.PaginatedResult[searchPageHit]{TotalCount: total},
		Via:             search.ViaScan,
	}

	for _, name := range names {
		result.Data = append(result.Data, search.Hit[searchPageRow]{Item: searchPageRow{Name: name}})
	}

	return result
}

// searchTestComponent renders one tagged fragment.
func searchTestComponent(fragment string) TemplComponent {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		_, err := io.WriteString(w, fragment)

		return err
	})
}

func searchViewsForTest() SearchViews[searchPageRow] {
	return SearchViews[searchPageRow]{
		Results: func(result search.Result[searchPageRow]) TemplComponent {
			return searchTestComponent(`<section id="users-results">` +
				strconv.Itoa(len(result.Data)) + ` rows</section>`)
		},
		Page: func(search.Result[searchPageRow]) TemplComponent {
			return searchTestComponent(`<main><section id="users-results">rows</section></main>`)
		},
		Count:   func(result search.Result[searchPageRow]) TemplComponent { return searchTestComponent("count") },
		CountID: "users-count",
		Pager:   func(search.Result[searchPageRow]) TemplComponent { return searchTestComponent("pager") },
		PagerID: "users-pager",
		Path:    "/admin/users",
	}
}

// renderSearchForTest runs one RenderSearch response and returns the recorder.
func renderSearchForTest(t *testing.T, request *http.Request) *httptest.ResponseRecorder {
	t.Helper()

	var config handlerConfig

	RenderSearch(searchViewsForTest())(&config)

	recorder := httptest.NewRecorder()
	if err := config.render(recorder, request, searchResultForTest(42, "Ada", "Bob")); err != nil {
		t.Fatalf("render: %v", err)
	}

	return recorder
}

func TestRenderSearchFragmentCarriesTheRegionAndItsOutOfBandViews(t *testing.T) {
	t.Parallel()

	request := httptest.NewRequest(http.MethodGet, "/admin/users?q=ada", nil)
	request.Header.Set(htmx.HeaderRequest, htmx.HeaderTrue)
	request.Header.Set(htmx.HeaderTarget, "users-results")

	recorder := renderSearchForTest(t, request)
	body := recorder.Body.String()

	for _, want := range []string{
		`<section id="users-results">2 rows</section>`,
		`<div id="users-count" hx-swap-oob="true">count</div>`,
		`<div id="users-pager" hx-swap-oob="true">pager</div>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("fragment lacks %s:\n%s", want, body)
		}
	}

	if strings.Contains(body, "<main>") {
		t.Errorf("fragment response carries the full page:\n%s", body)
	}

	if got, want := recorder.Header().Get("Content-Type"), ContentTypeHTML; got != want {
		t.Errorf("Content-Type = %q, want %q", got, want)
	}
}

func TestRenderSearchFragmentFiresTheEventAndPushesTheURL(t *testing.T) {
	t.Parallel()

	request := httptest.NewRequest(http.MethodGet, "/admin/users?q=%22Ada+Lovelace%22&page=2&role=admin", nil)
	request.Header.Set(htmx.HeaderRequest, htmx.HeaderTrue)
	request.Header.Set(htmx.HeaderTarget, "users-results")

	recorder := renderSearchForTest(t, request)

	if got, want := recorder.Header().Get(htmx.HeaderTrigger),
		`{"search-results":{"total":42,"via":"scan"}}`; got != want {
		t.Errorf("trigger = %s, want %s", got, want)
	}

	pushed := recorder.Header().Get(htmx.HeaderPushURL)
	if !strings.HasPrefix(pushed, "/admin/users?") {
		t.Fatalf("pushed URL = %q, want the search page address", pushed)
	}

	got, err := DecodeSearch(httptest.NewRequest(http.MethodGet, pushed, nil))
	if err != nil {
		t.Fatalf("the pushed URL does not decode: %v", err)
	}

	if got.Query != `"Ada Lovelace"` || got.Page.Page != 2 || got.Filters["role"][0] != "admin" {
		t.Errorf("pushed URL decodes to %+v, want the request that was answered", got)
	}
}

func TestRenderSearchFragmentWithoutPathPushesNothing(t *testing.T) {
	t.Parallel()

	views := searchViewsForTest()
	views.Path = ""

	var config handlerConfig

	RenderSearch(views)(&config)

	request := httptest.NewRequest(http.MethodGet, "/admin/users?q=ada", nil)
	request.Header.Set(htmx.HeaderRequest, htmx.HeaderTrue)
	request.Header.Set(htmx.HeaderTarget, "users-results")

	recorder := httptest.NewRecorder()
	if err := config.render(recorder, request, searchResultForTest(1, "Ada")); err != nil {
		t.Fatalf("render: %v", err)
	}

	if got := recorder.Header().Get(htmx.HeaderPushURL); got != "" {
		t.Errorf("pushed URL = %q, want none without a path", got)
	}
}

func TestRenderSearchFullPageHasNoFragmentHeaders(t *testing.T) {
	t.Parallel()

	recorder := renderSearchForTest(t, httptest.NewRequest(http.MethodGet, "/admin/users?q=ada", nil))
	body := recorder.Body.String()

	if !strings.Contains(body, "<main>") || strings.Contains(body, "hx-swap-oob") {
		t.Errorf("full page = %q, want the page without out-of-band views", body)
	}

	for _, header := range []string{htmx.HeaderTrigger, htmx.HeaderPushURL} {
		if got := recorder.Header().Get(header); got != "" {
			t.Errorf("%s = %q on a full page, want empty", header, got)
		}
	}

	if recorder.Header().Get("ETag") == "" {
		t.Errorf("a GET carries no ETag")
	}
}

func TestRenderSearchAnswersAMatchingRevalidationWith304(t *testing.T) {
	t.Parallel()

	request := httptest.NewRequest(http.MethodGet, "/admin/users?q=ada", nil)

	first := renderSearchForTest(t, request)
	tag := first.Header().Get("ETag")

	if tag == "" {
		t.Fatal("the first GET carries no ETag")
	}

	revalidate := httptest.NewRequest(http.MethodGet, "/admin/users?q=ada", nil)
	revalidate.Header.Set("If-None-Match", tag)

	second := renderSearchForTest(t, revalidate)
	if second.Code != http.StatusNotModified || second.Body.Len() != 0 {
		t.Errorf("revalidation = %d with %d bytes, want 304 without a body", second.Code, second.Body.Len())
	}
}

func TestRenderSearchFragmentIsTaggedAndSkipsTheTagOnQuery(t *testing.T) {
	t.Parallel()

	fragment := func(method string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(method, "/admin/users?q=ada", nil)
		request.Header.Set(htmx.HeaderRequest, htmx.HeaderTrue)
		request.Header.Set(htmx.HeaderTarget, "users-results")

		return renderSearchForTest(t, request)
	}

	if got := fragment(http.MethodGet).Header().Get("ETag"); got == "" {
		t.Errorf("a GET fragment carries no ETag")
	}

	if got := fragment(http.MethodHead).Header().Get("ETag"); got == "" {
		t.Errorf("a HEAD fragment carries no ETag")
	}

	if got := fragment(MethodQuery).Header().Get("ETag"); got != "" {
		t.Errorf("a QUERY fragment carries ETag %q; only GET and HEAD are tagged", got)
	}
}

func TestRenderSearchRejectsWhatItCannotRender(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name, want string
		option     HandlerOption
		result     any
	}{
		{
			name:   "another result type",
			option: RenderSearch(searchViewsForTest()),
			result: search.Result[int]{},
			want:   "unexpected_result_type",
		},
		{
			name: "missing views",
			option: RenderSearch(
				SearchViews[searchPageRow]{
					Page: func(search.Result[searchPageRow]) TemplComponent { return searchTestComponent("") },
				},
			),
			result: searchResultForTest(1, "Ada"),
			want:   "cqrshtmx.search.views",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			var config handlerConfig

			test.option(&config)

			err := config.render(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil), test.result)
			if err == nil || httperr.MapError(err) != http.StatusBadRequest ||
				!strings.Contains(err.Error(), test.want) {
				t.Fatalf("error = %v, want the bad-request rejection naming %s", err, test.want)
			}
		})
	}
}
