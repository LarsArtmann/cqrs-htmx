package cqrshtmx_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/a-h/templ"
	cqrshtmx "github.com/larsartmann/cqrs-htmx/v4"
	"github.com/larsartmann/cqrs-htmx/v4/htmx"
	"github.com/larsartmann/go-cqrs-lite/query/v4"
	"github.com/larsartmann/go-cqrs-lite/search/v4"
)

// examplePerson is the row one search page lists.
type examplePerson struct{ Name string }

// examplePeople is the whole index the example search reads.
var examplePeople = []examplePerson{{"Ada Lovelace"}, {"Alan Turing"}, {"Grace Hopper"}}

// exampleSearchPeople answers a [search.Request] with a [search.Result]: the
// one shape RenderSearch renders.
func exampleSearchPeople(_ context.Context, req query.Query) (any, error) {
	request, ok := req.(cqrshtmx.SearchQuery)
	if !ok {
		return nil, fmt.Errorf("unexpected query type %T", req)
	}

	result := search.Result[examplePerson]{Via: search.ViaScan}

	for _, person := range examplePeople {
		if request.Query == "" || strings.Contains(strings.ToLower(person.Name), strings.ToLower(request.Query)) {
			result.Data = append(result.Data, search.Hit[examplePerson]{Item: person})
		}
	}

	result.TotalCount = uint(len(result.Data))

	return result, nil
}

// exampleRows draws the results region and the count for one result.
func exampleRows(result search.Result[examplePerson], page bool) templ.Component {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		if page {
			_, err := io.WriteString(w, "<main>")

			return err
		}

		_, err := fmt.Fprintf(w, `<section id="people">%d rows</section>`, len(result.Data))

		return err
	})
}

// ExampleRenderSearch is the whole search page on the published API: one
// decoded request in, one region or one page out, behind the App.
func ExampleRenderSearch() {
	dispatcher := query.NewDispatcher()
	_ = dispatcher.Register("SearchPeople", exampleSearchPeople)

	app := cqrshtmx.MustNew(cqrshtmx.Config{Queries: dispatcher})

	handler := app.Query("SearchPeople",
		cqrshtmx.DecodeSearchQuery("SearchPeople"),
		cqrshtmx.RenderSearch(cqrshtmx.SearchViews[examplePerson]{
			Results: func(result search.Result[examplePerson]) cqrshtmx.TemplComponent {
				return exampleRows(result, false)
			},
			Page: func(result search.Result[examplePerson]) cqrshtmx.TemplComponent {
				return exampleRows(result, true)
			},
			Count: func(search.Result[examplePerson]) cqrshtmx.TemplComponent {
				return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
					_, err := io.WriteString(w, `<b id="people-count">3</b>`)

					return err
				})
			},
			CountID: "people-count",
			Path:    "/people",
		}),
	)

	fragment := httptest.NewRequest(http.MethodGet, "/people?q=ada", nil)
	fragment.Header.Set(htmx.HeaderRequest, "true")

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, fragment)

	fmt.Println(recorder.Code, recorder.Header().Get("ETag") != "", recorder.Header().Get(htmx.HeaderPushURL) != "")
	fmt.Println(recorder.Body.String())

	// Output:
	// 200 true true
	// <section id="people">1 rows</section><div id="people-count" hx-swap-oob="true"><b id="people-count">3</b></div>
}
