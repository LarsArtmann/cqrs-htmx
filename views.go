package cqrshtmx

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/larsartmann/cqrs-htmx/v4/htmx"
	"github.com/larsartmann/cqrs-htmx/v4/httperr"
	errorfamily "github.com/larsartmann/go-error-family"
)

// viewKind classifies a [View]: the full page, a swappable region, or an
// out-of-band fragment. The zero value is invalid on purpose, so a zero-value
// View can never pass declaration as a page with a nil component.
type viewKind int

const (
	viewKindInvalid viewKind = iota
	viewKindPage
	viewKindRegion
	viewKindOOB
)

func (k viewKind) String() string {
	switch k {
	case viewKindPage:
		return "page"
	case viewKindRegion:
		return "region"
	case viewKindOOB:
		return "oob"
	case viewKindInvalid:
		return "invalid"
	default:
		return "invalid"
	}
}

// View is one renderable shape over a props struct T. Construct views with
// [Page], [Region] and [OOB]; the zero value is rejected at declaration.
//
// A view is pure presentation: it never dispatches a query and never loads
// data. That is the invariant the whole seam rests on — data arrives in the
// props struct, a view only decides what to draw.
type View[T any] struct {
	kind      viewKind
	selector  string
	isDefault bool
	id        string
	swap      string
	component func(T) TemplComponent
}

// String names the view for diagnostics and test failure messages: its kind
// and, for a region or an out-of-band view, the selector or element id it is
// addressed by.
func (v View[T]) String() string {
	switch v.kind {
	case viewKindRegion:
		return v.kind.String() + " " + v.selector
	case viewKindOOB:
		return v.kind.String() + " " + v.id
	case viewKindPage:
		return v.kind.String()
	case viewKindInvalid:
		return v.kind.String() + " view"
	default:
		return v.kind.String() + " view"
	}
}

// Page declares the full-document view: the shape a direct browser visit, a
// boosted navigation, and a history restore all render.
func Page[T any](component func(T) TemplComponent) View[T] {
	return View[T]{kind: viewKindPage, component: component}
}

// Region declares a swappable fragment addressed by selector. The selector is
// matched against the request's HX-Target value; a leading "#" is optional on
// both sides, so Region("#rows", …) matches htmx's raw "rows" target id.
//
// A region is selected only for a targeted HTMX request. When the request is
// an HTMX partial whose target matches no region, a region marked [View.Default]
// catches it; without a default the request fails loudly (see [Views]).
func Region[T any](selector string, component func(T) TemplComponent) View[T] {
	return View[T]{kind: viewKindRegion, selector: selector, component: component}
}

// Default marks a region as the fallback for HTMX partial requests whose
// target matches no declared region. At most one region may be the default,
// and only a region can be: marking a Page or an OOB view is a declaration
// error.
func (v View[T]) Default() View[T] {
	v.isDefault = true

	return v
}

// OOB declares an out-of-band swap fragment rendered alongside the primary
// view. The id is the element to update; the strategy defaults to innerHTML.
//
// Out-of-band fragments are emitted only on fragment responses (targeted HTMX
// requests); a full page never carries them, so a direct visit cannot leak a
// stray hx-swap-oob element into the document.
func OOB[T any](id string, component func(T) TemplComponent, swapStrategy ...SwapStrategy) View[T] {
	return View[T]{
		kind:      viewKindOOB,
		id:        id,
		swap:      oobSwapAttribute(swapStrategy),
		component: component,
	}
}

// Views is the render option that turns one props struct into the three view
// shapes an HTMX page actually needs. It replaces the per-handler
// `if htmx.RenderPartial(r)` branch with one declaration:
//
//	app.Query("ListTenants", decoder,
//	    cqrshtmx.Views(
//	        cqrshtmx.Region("#tenant-rows", tenantsRows),
//	        cqrshtmx.Page(tenantsPage),
//	        cqrshtmx.OOB("tenant-count", tenantCount),
//	    ))
//
// Selection is deterministic and request-derived:
//
//   - a boosted navigation or a history restore renders the Page;
//   - a targeted HTMX request renders the region whose selector matches
//     HX-Target (a leading "#" is optional on either side);
//   - a partial HTMX request that matches no region renders the region marked
//     Default, or fails with an "unroutable_view" rejection when none exists —
//     never a silent full-page fallback;
//   - every other request renders the Page.
//
// Exactly one Page is required, at most one region may be Default, and every
// view needs a component. All of it is validated when the option is built, so
// a misdeclaration panics at registration instead of surprising a caller per
// request.
//
// Inside a QuerySet handler the selection also runs BEFORE the loaders: an
// unroutable request is refused without paying for a single read, and the
// selected view is recorded on the LoadReport the OnLoad hooks receive.
func Views[T any](views ...View[T]) HandlerOption {
	set := newViewSet(views)

	return func(config *handlerConfig) {
		config.render = set.render
		config.beforeLoad = set.requireRoutable
		config.viewSelection = set.selection
	}
}

// viewSet is the validated, partitioned form of a Views declaration.
type viewSet[T any] struct {
	page         *View[T]
	regions      []View[T]
	defaultIndex int
	oobs         []View[T]
	// pageName and regionNames are the views' diagnostic names, computed
	// once here so a LoadReport can record a selection without allocating.
	pageName    string
	regionNames []string
}

func newViewSet[T any](views []View[T]) *viewSet[T] {
	set := &viewSet[T]{defaultIndex: -1}

	problems := declareViews(views, set)
	if len(problems) > 0 {
		//cqrs-lint:ignore(C009) programmer error: a misdeclared view set cannot be repaired per request
		panic("cqrs-htmx: Views declaration is invalid: " + strings.Join(problems, "; "))
	}

	set.pageName = set.page.String()
	set.regionNames = make([]string, len(set.regions))

	for index, region := range set.regions {
		set.regionNames[index] = region.String()
	}

	return set
}

// declareViews partitions the views and collects EVERY declaration problem, so
// a misdeclared set reports all of them at once instead of the first.
func declareViews[T any](views []View[T], set *viewSet[T]) []string {
	var problems []string

	pages := 0

	for _, view := range views {
		problems = append(problems, declareView(view, set, &pages)...)
	}

	if problem := pageCountProblem(pages); problem != "" {
		problems = append(problems, problem)
	}

	return problems
}

// declareView validates one view and files it into the set. pages counts the
// Page declarations so the "exactly one Page" verdict is reported once.
func declareView[T any](view View[T], set *viewSet[T], pages *int) []string {
	problems := set.admit(view, pages)

	if view.kind != viewKindInvalid && view.component == nil {
		problems = append(problems, view.String()+" requires a component")
	}

	return problems
}

// admit files one view into its partition and returns its declaration
// problems; a view that was never built by Page, Region or OOB is refused.
func (s *viewSet[T]) admit(view View[T], pages *int) []string {
	switch view.kind {
	case viewKindInvalid:
		return []string{zeroViewMessage}
	case viewKindPage:
		*pages++

		return s.admitPage(view)
	case viewKindRegion:
		return s.admitRegion(view)
	case viewKindOOB:
		return s.admitOOB(view)
	default:
		return []string{zeroViewMessage}
	}
}

// zeroViewMessage is the one problem a hand-built View can have that no
// constructor can produce.
const zeroViewMessage = "zero-value View (use Page, Region or OOB)"

func (s *viewSet[T]) admitPage(view View[T]) []string {
	if s.page == nil {
		page := view
		s.page = &page
	}

	if view.isDefault {
		return []string{"Page cannot be Default; mark a Region instead"}
	}

	return nil
}

func (s *viewSet[T]) admitRegion(view View[T]) []string {
	var problems []string

	if view.selector == "" {
		problems = append(problems, "Region requires a non-empty selector")
	}

	if view.isDefault {
		if s.defaultIndex >= 0 {
			problems = append(problems, "at most one Region may be Default")
		} else {
			s.defaultIndex = len(s.regions)
		}
	}

	s.regions = append(s.regions, view)

	return problems
}

func (s *viewSet[T]) admitOOB(view View[T]) []string {
	var problems []string

	if view.id == "" {
		problems = append(problems, "OOB requires a non-empty element id")
	}

	if view.isDefault {
		problems = append(problems, "OOB cannot be Default; mark a Region instead")
	}

	s.oobs = append(s.oobs, view)

	return problems
}

// pageCountProblem states the "exactly one Page" rule once per declaration.
func pageCountProblem(pages int) string {
	switch pages {
	case 0:
		return "exactly one Page is required, found none"
	case 1:
		return ""
	default:
		return "exactly one Page is required, found more than one"
	}
}

func (s *viewSet[T]) render(w http.ResponseWriter, r *http.Request, result any) error {
	props, ok := result.(T)
	if !ok {
		return errorfamily.NewRejection("unexpected_result_type",
			fmt.Sprintf("unexpected result type %T", result)).WithCause(httperr.ErrDecodeFailed)
	}

	// The scope is read once per render: it decides the primary shape and
	// whether out-of-band views ride along.
	scope := LoadScopeFor(r)

	primary, err := s.selectView(r, scope)
	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", ContentTypeHTML)

	if err := primary.component(props).Render(r.Context(), w); err != nil {
		return err //nolint:wrapcheck // component error passthrough, matching RenderTempl
	}

	if scope != ScopeFragment {
		return nil
	}

	for _, view := range s.oobs {
		if err := OOBTempl(view.id, view.component(props), SwapStrategy(view.swap)).
			Render(r.Context(), w); err != nil {
			return err //nolint:wrapcheck // component error passthrough
		}
	}

	return nil
}

// requireRoutable is the pre-load half of the selection: a QuerySet handler
// runs it before any loader starts, so a request whose shape the set cannot
// render is refused without paying for the reads.
func (s *viewSet[T]) requireRoutable(r *http.Request) error {
	_, err := s.selectView(r, LoadScopeFor(r))

	return err
}

// selectView picks the one view a request of the given scope renders.
func (s *viewSet[T]) selectView(r *http.Request, scope LoadScope) (View[T], error) {
	if scope == ScopePage {
		return *s.page, nil
	}

	target := htmx.Target(r)
	if region, ok := s.regionFor(target); ok {
		return region, nil
	}

	if region, ok := s.defaultRegion(); ok {
		return region, nil
	}

	return View[T]{}, errorfamily.NewRejection("unroutable_view",
		fmt.Sprintf("no view matches target %q and no Default region is declared (routable: %s)",
			target, s.describe())).
		WithContext("target", target)
}

// describe lists the shapes a request can be routed to, for the
// unroutable-view rejection: the error names what WOULD have matched.
func (s *viewSet[T]) describe() string {
	names := make([]string, 0, len(s.regions)+1)
	names = append(names, s.page.String())

	for _, region := range s.regions {
		names = append(names, region.String())
	}

	return strings.Join(names, ", ")
}

func (s *viewSet[T]) regionFor(target string) (View[T], bool) {
	if index, ok := s.regionIndexFor(target); ok {
		return s.regions[index], true
	}

	return View[T]{}, false
}

// regionIndexFor is the position of the region whose selector matches the
// request's HX-Target, if any.
func (s *viewSet[T]) regionIndexFor(target string) (int, bool) {
	for index, region := range s.regions {
		if selectorsMatch(region.selector, target) {
			return index, true
		}
	}

	return 0, false
}

// selection names the view that answers the request and reports whether the
// Default region stands in for a target that matched no region. It is the
// one decision selectView makes, read through the names computed once per
// set, so a LoadReport can record it before the render without allocating.
// A request the set cannot route names no view.
func (s *viewSet[T]) selection(r *http.Request) (string, bool) {
	view, err := s.selectView(r, LoadScopeFor(r))
	if err != nil {
		return "", false
	}

	switch view.kind {
	case viewKindPage:
		return s.pageName, false
	case viewKindRegion:
		if index, ok := s.regionIndexFor(view.selector); ok {
			return s.regionNames[index], view.isDefault
		}
	case viewKindOOB, viewKindInvalid:
		// selectView returns a page or a region only.
	}

	return "", false
}

func (s *viewSet[T]) defaultRegion() (View[T], bool) {
	if s.defaultIndex < 0 || s.defaultIndex >= len(s.regions) {
		return View[T]{}, false
	}

	return s.regions[s.defaultIndex], true
}

// selectorsMatch compares a declared selector with the request's HX-Target,
// tolerating one optional leading "#" on either side.
func selectorsMatch(selector, target string) bool {
	return strings.TrimPrefix(selector, "#") == strings.TrimPrefix(target, "#")
}

// LoadScope tells a [QuerySet] which loaders a request actually needs.
//
// It is the QuerySet spelling of [htmx.LoadScope]: the same two values as a
// distinct type, so a caller never converts between them inside this package.
// The values and the String form derive from htmx, the owner of the decision,
// which keeps the two spellings from drifting before v5 collapses them.
type LoadScope int

const (
	// ScopePage is a full-page render: every loader runs, including the
	// page-only ones.
	ScopePage LoadScope = LoadScope(htmx.ScopePage)
	// ScopeFragment is a region or out-of-band render: page-only loaders are
	// skipped.
	ScopeFragment LoadScope = LoadScope(htmx.ScopeFragment)
)

// String names the scope for logs and test failure messages.
func (s LoadScope) String() string {
	return htmx.LoadScope(s).String()
}

// LoadScopeFor derives the load scope from the request, using the same rules
// [Views] uses to pick a shape:
//
//   - a boosted navigation or a history restore is a page;
//   - a targeted HTMX request is a fragment;
//   - everything else is a page.
//
// The decision is [htmx.LoadScopeFor], the one the partial-or-full render
// helpers use, so a page's view selection and its loaders always agree.
//
// It is exported so a consumer can reason about (and test) the cost model of
// page-only loaders without going through the handler.
//
// The scope is the page-or-fragment half of the selection only. WHICH fragment
// renders is decided by the view set: a partial request whose HX-Target is
// empty or matches no region renders the Default region, and is refused when
// none exists — in a QuerySet handler that refusal happens before any loader
// runs, so an unroutable request never pays for reads.
func LoadScopeFor(r *http.Request) LoadScope {
	if htmx.LoadScopeFor(r) == htmx.ScopeFragment {
		return ScopeFragment
	}

	return ScopePage
}
