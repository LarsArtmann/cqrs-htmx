package cqrshtmx_test

import (
	"context"
	"net/http"
	"time"

	cqrshtmx "github.com/larsartmann/cqrs-htmx/v4"
	"github.com/larsartmann/cqrs-htmx/v4/htmx"
	errorfamily "github.com/larsartmann/go-error-family"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// reportViewsSet is the view set the LoadReport specs select from: one page,
// one addressed region, and a default region that catches an unknown target.
func reportViewsSet() cqrshtmx.HandlerOption {
	return cqrshtmx.Views(
		cqrshtmx.Region("#rows", viewsTestComponent("rows")),
		cqrshtmx.Region("#fallback", viewsTestComponent("fallback")).Default(),
		cqrshtmx.Page(viewsTestComponent("page")),
	)
}

// reportLabelLoader is the one loader the selection specs need.
func reportLabelLoader() cqrshtmx.Loader[viewsTestProps] {
	return cqrshtmx.Load("label", func(_ context.Context) (string, error) {
		return "labels", nil
	}, func(props *viewsTestProps, value string) { props.Label = value })
}

// targetedHeaders is a targeted HTMX request aimed at the given region id.
func targetedHeaders(target string) map[string]string {
	return map[string]string{
		htmx.HeaderRequest: htmx.HeaderTrue,
		htmx.HeaderTarget:  target,
	}
}

var _ = Describe("LoadReport", func() {
	Describe("Timings", func() {
		It("records one entry per loader that ran, in declaration order", func() {
			set := cqrshtmx.NewQuerySet(
				reportLabelLoader(),
				cqrshtmx.Load("skipped", func(_ context.Context) (string, error) {
					return "never read", nil
				}, func(props *viewsTestProps, value string) { props.Label = value }).PageOnly(),
				cqrshtmx.Load("last", func(_ context.Context) (string, error) {
					return "last", nil
				}, func(_ *viewsTestProps, _ string) {}),
			)

			var report cqrshtmx.LoadReport

			handler := cqrshtmx.QuerySetHandler(set, cqrshtmx.OnLoad(
				func(_ *http.Request, got cqrshtmx.LoadReport) { report = got }))

			Expect(serve(handler, querySetFragmentRequest("#rows")).code()).To(Equal(http.StatusNoContent))

			Expect(report.Skipped).To(Equal([]string{"skipped"}))
			Expect(report.Timings).To(HaveLen(2))
			Expect(report.Timings[0].Name).To(Equal("label"))
			Expect(report.Timings[1].Name).To(Equal("last"))
			Expect(report.Timings[0].Duration).To(BeNumerically(">=", 0))
		})

		It("measures how long a loader blocked", func() {
			released := make(chan struct{})

			time.AfterFunc(20*time.Millisecond, func() { close(released) })

			set := cqrshtmx.NewQuerySet(
				cqrshtmx.Load("slow", func(_ context.Context) (string, error) {
					<-released

					return "slow", nil
				}, func(props *viewsTestProps, value string) { props.Label = value }),
			)

			var report cqrshtmx.LoadReport

			handler := cqrshtmx.QuerySetHandler(set, cqrshtmx.OnLoad(
				func(_ *http.Request, got cqrshtmx.LoadReport) { report = got }))

			Expect(serve(handler, querySetPageRequest()).code()).To(Equal(http.StatusNoContent))

			Expect(report.Timings).To(HaveLen(1))
			Expect(report.Timings[0].Duration).To(BeNumerically(">=", 20*time.Millisecond))
		})

		It("keeps the entry of an optional loader that failed", func() {
			set := cqrshtmx.NewQuerySet(
				cqrshtmx.Load("degraded", func(_ context.Context) (string, error) {
					return "", errorfamily.NewRejection("read_failed", "counter read failed")
				}, func(_ *viewsTestProps, _ string) {}).Optional(),
			)

			var report cqrshtmx.LoadReport

			handler := cqrshtmx.QuerySetHandler(set,
				cqrshtmx.OnLoadError(func(_ *http.Request, _ cqrshtmx.LoadReport) {}),
				cqrshtmx.OnLoad(func(_ *http.Request, got cqrshtmx.LoadReport) { report = got }))

			Expect(serve(handler, querySetPageRequest()).code()).To(Equal(http.StatusNoContent))

			Expect(report.Failures).To(HaveLen(1))
			Expect(report.Timings).To(HaveLen(1))
			Expect(report.Timings[0].Name).To(Equal("degraded"))
		})

		It("stays empty when no loader ran", func() {
			set := cqrshtmx.NewQuerySet(
				cqrshtmx.Load("skipped", func(_ context.Context) (string, error) {
					return "never read", nil
				}, func(props *viewsTestProps, value string) { props.Label = value }).PageOnly(),
			)

			var report cqrshtmx.LoadReport

			handler := cqrshtmx.QuerySetHandler(set, cqrshtmx.OnLoad(
				func(_ *http.Request, got cqrshtmx.LoadReport) { report = got }))

			Expect(serve(handler, querySetFragmentRequest("#rows")).code()).To(Equal(http.StatusNoContent))

			Expect(report.Ran).To(BeEmpty())
			Expect(report.Timings).To(BeEmpty())
		})
	})

	Describe("the selected view", func() {
		DescribeTable("names the view that answers the request",
			func(headers map[string]string, wantScope cqrshtmx.LoadScope, wantView string, wantDefaulted bool) {
				var report cqrshtmx.LoadReport

				handler := cqrshtmx.QuerySetHandler(cqrshtmx.NewQuerySet(reportLabelLoader()),
					reportViewsSet(),
					cqrshtmx.OnLoad(func(_ *http.Request, got cqrshtmx.LoadReport) { report = got }))

				Expect(serve(handler, viewsRequest(headers)).code()).To(Equal(http.StatusOK))

				Expect(report.Scope).To(Equal(wantScope))
				Expect(report.View).To(Equal(wantView))
				Expect(report.Defaulted).To(Equal(wantDefaulted))
			},
			Entry("a direct visit renders the page", nil,
				cqrshtmx.ScopePage, "page", false),
			Entry("a boosted navigation renders the page", map[string]string{htmx.HeaderBoosted: htmx.HeaderTrue},
				cqrshtmx.ScopePage, "page", false),
			Entry("a targeted request renders its region", targetedHeaders("#rows"),
				cqrshtmx.ScopeFragment, "region #rows", false),
			Entry("an unknown target is caught by the default region", targetedHeaders("#elsewhere"),
				cqrshtmx.ScopeFragment, "region #fallback", true),
		)

		It("leaves the view empty when the renderer is not a Views set", func() {
			var report cqrshtmx.LoadReport

			handler := cqrshtmx.QuerySetHandler(cqrshtmx.NewQuerySet(reportLabelLoader()),
				cqrshtmx.RenderTemplResult(func(props viewsTestProps) cqrshtmx.TemplComponent {
					return viewsTestComponent("plain")(props)
				}),
				cqrshtmx.OnLoad(func(_ *http.Request, got cqrshtmx.LoadReport) { report = got }))

			Expect(serve(handler, querySetFragmentRequest("#rows")).code()).To(Equal(http.StatusOK))

			Expect(report.Scope).To(Equal(cqrshtmx.ScopeFragment))
			Expect(report.View).To(BeEmpty())
			Expect(report.Defaulted).To(BeFalse())
		})

		It("reports the same through App.QuerySet as through the bare handler", func() {
			var fromApp, fromBare cqrshtmx.LoadReport

			app := newQuerySetTestApp(nil)
			bare := cqrshtmx.QuerySetHandler(cqrshtmx.NewQuerySet(reportLabelLoader()),
				reportViewsSet(),
				cqrshtmx.OnLoad(func(_ *http.Request, got cqrshtmx.LoadReport) { fromBare = got }))
			mounted := app.QuerySet(cqrshtmx.NewQuerySet(reportLabelLoader()),
				reportViewsSet(),
				cqrshtmx.OnLoad(func(_ *http.Request, got cqrshtmx.LoadReport) { fromApp = got }))

			Expect(serve(mounted, querySetFragmentRequest("#elsewhere")).code()).To(Equal(http.StatusOK))
			Expect(serve(bare, querySetFragmentRequest("#elsewhere")).code()).To(Equal(http.StatusOK))

			Expect(fromApp.Scope).To(Equal(cqrshtmx.ScopeFragment))
			Expect(fromApp.View).To(Equal("region #fallback"))
			Expect(fromBare.Scope).To(Equal(fromApp.Scope))
			Expect(fromBare.View).To(Equal(fromApp.View))
			Expect(fromBare.Defaulted).To(Equal(fromApp.Defaulted))
			Expect(fromBare.Ran).To(Equal(fromApp.Ran))
			Expect(fromApp.Defaulted).To(BeTrue())
			Expect(fromBare.Timings).To(HaveLen(1))
			Expect(fromBare.Timings[0].Name).To(Equal("label"))
		})
	})
})
