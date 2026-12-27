package cqrshtmx

import (
	"net/http"
	"testing"

	"github.com/larsartmann/cqrs-htmx/v4/htmx"
)

// BenchmarkSearchRender measures RenderSearch alone: the branch between the
// region and the page, the out-of-band envelopes, the trigger and the pushed
// URL, and the ETag on a GET. The views are the trivial test components, so
// the numbers are the seam and not a template engine.
//
//	GOEXPERIMENT=jsonv2 go test ./ -run '^$' -bench 'SearchRender' -benchmem -benchtime=2s -count=5
func BenchmarkSearchRender(b *testing.B) {
	var config handlerConfig

	RenderSearch(searchViewsForTest())(&config)

	result := searchResultForTest(42, "Ada", "Bob")

	region := func() *http.Request {
		return seamRequest(map[string]string{
			htmx.HeaderRequest: HeaderTrue,
			htmx.HeaderTarget:  "users-results",
		})
	}()

	cases := []struct {
		name   string
		r      *http.Request
		method string
	}{
		{"page", seamRequest(nil), http.MethodGet},
		{"page+etag-miss", seamRequest(nil), http.MethodGet},
		{"region", region, http.MethodGet},
		{"region/unetagged", region, MethodQuery},
	}

	cases[1].r.Header.Set("If-None-Match", `W/"search-bench"`)

	for _, bc := range cases {
		bc.r.Method = bc.method

		b.Run(bc.name, func(b *testing.B) {
			w := &discardResponse{header: http.Header{}}

			b.ReportAllocs()

			for b.Loop() {
				if err := config.render(w, bc.r, result); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
