package htmx_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/larsartmann/cqrs-htmx/v4/htmx"
	gohtmx "github.com/larsartmann/go-htmx"
)

type parityRequest struct {
	name        string
	method      string
	target      string
	headers     map[string]string
	wantHTMX    bool
	wantPartial bool
}

func parityRequests() []parityRequest {
	return []parityRequest{
		{
			name:   "browser GET",
			method: http.MethodGet,
			target: "/items",
		},
		{
			name:   "HTMX fragment",
			method: http.MethodGet,
			target: "/items",
			headers: map[string]string{
				htmx.HeaderRequest:     "true",
				htmx.HeaderTarget:      "#items",
				htmx.HeaderTriggerName: "save",
				htmx.HeaderCurrentURL:  "http://example.test/items?page=2",
			},
			wantHTMX:    true,
			wantPartial: true,
		},
		{
			name:   "boosted navigation",
			method: http.MethodGet,
			target: "/items/42",
			headers: map[string]string{
				htmx.HeaderRequest: "true",
				htmx.HeaderBoosted: "true",
				htmx.HeaderTrigger: "boost",
			},
			wantHTMX:    true,
			wantPartial: true,
		},
		{
			name:   "history restore",
			method: http.MethodGet,
			target: "/items",
			headers: map[string]string{
				htmx.HeaderRequest:        "true",
				htmx.HeaderHistoryRestore: "true",
			},
			wantHTMX:    true,
			wantPartial: false,
		},
		{
			name:   "prompt",
			method: http.MethodDelete,
			target: "/items/42",
			headers: map[string]string{
				htmx.HeaderRequest: "true",
				htmx.HeaderPrompt:  "Delete item 42?",
			},
			wantHTMX:    true,
			wantPartial: true,
		},
		{
			name:   "trigger event with detail",
			method: http.MethodPost,
			target: "/items",
			headers: map[string]string{
				htmx.HeaderRequest: "true",
				htmx.HeaderTrigger: `{"name":"save","id":"save-button"}`,
			},
			wantHTMX:    true,
			wantPartial: true,
		},
	}
}

func (testCase parityRequest) build(t *testing.T) *http.Request {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), testCase.method, testCase.target, nil)

	for name, value := range testCase.headers {
		req.Header.Set(name, value)
	}

	return req
}

func TestHeaderConstantsMatchGoHtmx(t *testing.T) {
	pairs := []struct {
		name   string
		local  string
		ported string
	}{
		{"HeaderRequest", htmx.HeaderRequest, gohtmx.HeaderRequest},
		{"HeaderBoosted", htmx.HeaderBoosted, gohtmx.HeaderBoosted},
		{"HeaderCurrentURL", htmx.HeaderCurrentURL, gohtmx.HeaderCurrentURL},
		{"HeaderHistoryRestore", htmx.HeaderHistoryRestore, gohtmx.HeaderHistoryRestore},
		{"HeaderPrompt", htmx.HeaderPrompt, gohtmx.HeaderPrompt},
		{"HeaderTarget", htmx.HeaderTarget, gohtmx.HeaderTarget},
		{"HeaderTriggerName", htmx.HeaderTriggerName, gohtmx.HeaderTriggerName},
		{"HeaderLocation", htmx.HeaderLocation, gohtmx.HeaderLocation},
		{"HeaderPushURL", htmx.HeaderPushURL, gohtmx.HeaderPushURL},
		{"HeaderRedirect", htmx.HeaderRedirect, gohtmx.HeaderRedirect},
		{"HeaderRefresh", htmx.HeaderRefresh, gohtmx.HeaderRefresh},
		{"HeaderReplaceURL", htmx.HeaderReplaceURL, gohtmx.HeaderReplaceURL},
		{"HeaderReswap", htmx.HeaderReswap, gohtmx.HeaderReswap},
		{"HeaderRetarget", htmx.HeaderRetarget, gohtmx.HeaderRetarget},
		{"HeaderReselect", htmx.HeaderReselect, gohtmx.HeaderReselect},
		{"HeaderTrigger", htmx.HeaderTrigger, gohtmx.HeaderTrigger},
		{
			"HeaderTriggerAfterSettle",
			htmx.HeaderTriggerAfterSettle,
			gohtmx.HeaderTriggerAfterSettle,
		},
		{"HeaderTriggerAfterSwap", htmx.HeaderTriggerAfterSwap, gohtmx.HeaderTriggerAfterSwap},
		{"HeaderTrue", htmx.HeaderTrue, gohtmx.HeaderTrue},
	}
	for _, pair := range pairs {
		t.Run(pair.name, func(t *testing.T) {
			if pair.local != pair.ported {
				t.Fatalf(
					"%s: this package says %q, go-htmx says %q",
					pair.name,
					pair.local,
					pair.ported,
				)
			}
		})
	}
}

func TestSwapConstantsMatchGoHtmx(t *testing.T) {
	pairs := []struct {
		name   string
		local  htmx.SwapStrategy
		ported gohtmx.SwapStrategy
	}{
		{"SwapInnerHTML", htmx.SwapInnerHTML, gohtmx.SwapInnerHTML},
		{"SwapOuterHTML", htmx.SwapOuterHTML, gohtmx.SwapOuterHTML},
		{"SwapBeforeBegin", htmx.SwapBeforeBegin, gohtmx.SwapBeforeBegin},
		{"SwapAfterBegin", htmx.SwapAfterBegin, gohtmx.SwapAfterBegin},
		{"SwapBeforeEnd", htmx.SwapBeforeEnd, gohtmx.SwapBeforeEnd},
		{"SwapAfterEnd", htmx.SwapAfterEnd, gohtmx.SwapAfterEnd},
		{"SwapDelete", htmx.SwapDelete, gohtmx.SwapDelete},
		{"SwapNone", htmx.SwapNone, gohtmx.SwapNone},
	}
	for _, pair := range pairs {
		t.Run(pair.name, func(t *testing.T) {
			if string(pair.local) != string(pair.ported) {
				t.Fatalf(
					"%s: this package says %q, go-htmx says %q",
					pair.name,
					pair.local,
					pair.ported,
				)
			}
		})
	}
}

func TestParseRequestMatchesGoHtmx(t *testing.T) {
	for _, testCase := range parityRequests() {
		t.Run(testCase.name, func(t *testing.T) {
			local := htmx.ParseRequest(testCase.build(t))
			ported := gohtmx.ParseRequest(testCase.build(t))

			if local.IsHTMX != testCase.wantHTMX {
				t.Fatalf("IsHTMX = %v, want %v", local.IsHTMX, testCase.wantHTMX)
			}

			if local.IsHTMX != ported.IsHTMX ||
				local.IsBoosted != ported.IsBoosted ||
				local.IsHistoryRestore != ported.IsHistoryRestore ||
				local.Target != ported.Target ||
				local.TriggerID != ported.TriggerID ||
				local.TriggerName != ported.TriggerName ||
				local.Prompt != ported.Prompt ||
				local.CurrentURL != ported.CurrentURL {
				t.Fatalf(
					"ParseRequest differs:\nthis package: %+v\ngo-htmx:      %+v",
					*local,
					*ported,
				)
			}
		})
	}
}

func TestRequestFactsMatchGoHtmx(t *testing.T) {
	for _, testCase := range parityRequests() {
		t.Run(testCase.name, func(t *testing.T) {
			local, ported := testCase.build(t), testCase.build(t)
			localIsRequest, portedIsRequest := htmx.IsRequest(local), gohtmx.IsRequest(ported)

			if localIsRequest != portedIsRequest || localIsRequest != testCase.wantHTMX {
				t.Fatalf(
					"IsRequest: this package %v, go-htmx %v, want %v",
					localIsRequest,
					portedIsRequest,
					testCase.wantHTMX,
				)
			}

			localPartial, portedPartial := htmx.RenderPartial(local), gohtmx.RenderPartial(ported)

			if localPartial != portedPartial || localPartial != testCase.wantPartial {
				t.Fatalf(
					"RenderPartial: this package %v, go-htmx %v, want %v",
					localPartial,
					portedPartial,
					testCase.wantPartial,
				)
			}
		})
	}
}

// TestLoadScopeForMatchesGoHtmx pins the load-scope split against the
// successor library: a boosted navigation is a page in both, although
// RenderPartial stays true for it in both.
func TestLoadScopeForMatchesGoHtmx(t *testing.T) {
	for _, testCase := range parityRequests() {
		t.Run(testCase.name, func(t *testing.T) {
			local, ported := testCase.build(t), testCase.build(t)

			localScope, portedScope := htmx.LoadScopeFor(local), gohtmx.LoadScopeFor(ported)

			if localScope.String() != portedScope.String() {
				t.Fatalf(
					"LoadScopeFor: this package says %q, go-htmx says %q",
					localScope,
					portedScope,
				)
			}
		})
	}

	boosted := func() *http.Request {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/items/42", nil)
		req.Header.Set(htmx.HeaderRequest, "true")
		req.Header.Set(htmx.HeaderBoosted, "true")

		return req
	}

	if !htmx.RenderPartial(boosted()) || htmx.LoadScopeFor(boosted()) != htmx.ScopePage {
		t.Fatalf("a boosted navigation must be RenderPartial=true and ScopePage")
	}
}
