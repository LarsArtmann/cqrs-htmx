package cqrshtmx_test

import (
	"context"
	"net/http"
	"time"

	cqrshtmx "github.com/larsartmann/cqrs-htmx/v4"
	"github.com/larsartmann/go-cqrs-lite/query/v4"
	search "github.com/larsartmann/go-cqrs-lite/search/v4"
	"github.com/larsartmann/httputil"
)

// This file is a compile-time contract test for the root package's public
// surface. It pins every symbol that the htmx, eventcatalog, and httperr
// subpackages now own, asserting the exact name and signature a consumer
// compiles against.
//
// It exists because those three packages were extracted from the root package
// and re-exported through *_reexport.go aliases: without this file, a forgotten
// alias would still pass every consumer build in this repo (nothing here
// imports the moved symbols under their old shape) and only surface when an
// external consumer upgraded. Breaking any line below is a breaking API change
// and belongs behind a major version, not in a refactor.

// HTMX request vocabulary.
var (
	_ func(context.Context, *cqrshtmx.HTMXRequest) context.Context = cqrshtmx.WithHTMX
	_ func(context.Context) *cqrshtmx.HTMXRequest                  = cqrshtmx.HTMXFromContext
	_ func(*http.Request) bool                                     = cqrshtmx.IsHTMXRequest
	_ func(*http.Request) bool                                     = cqrshtmx.IsBoosted
	_ func(*http.Request) bool                                     = cqrshtmx.IsHistoryRestore
	_ func(*http.Request) bool                                     = cqrshtmx.RenderPartial
	_ func(*http.Request) string                                   = cqrshtmx.HTMXTarget
	_ func(*http.Request) string                                   = cqrshtmx.HTMXTrigger
	_ func(*http.Request) string                                   = cqrshtmx.HTMXTriggerName
	_ func(*http.Request) string                                   = cqrshtmx.HTMXPrompt
	_ func(*http.Request) string                                   = cqrshtmx.HTMXCurrentURL
)

// Recommended middleware chains.
var (
	_ func() func(http.Handler) http.Handler                                   = cqrshtmx.RecommendedSecurityMiddleware
	_ func(cqrshtmx.CSPBuilder) func(http.Handler) http.Handler                = cqrshtmx.RecommendedSecurityMiddlewareWithCSP
	_ func() (*httputil.MiddlewareStack, error)                                = cqrshtmx.RecommendedSecurityStack
	_ func(cqrshtmx.CSPBuilder) (*httputil.MiddlewareStack, error)             = cqrshtmx.RecommendedSecurityStackWithCSP
	_ cqrshtmx.CSPBuilder                                                      = func(nonce string) string { return nonce }
	_ func(http.Handler) http.Handler                                          = cqrshtmx.RecoveryMiddleware
	_ func(...func(http.Handler) http.Handler) func(http.Handler) http.Handler = cqrshtmx.Chain
)

// HTMX script and extension serving.
var (
	_ func() string                     = cqrshtmx.HTMXVersion
	_ func() http.Handler               = cqrshtmx.HTMXScriptHandler
	_ func([]byte, string) http.Handler = cqrshtmx.HTMXScriptHandlerWith
	_ func(string) string               = cqrshtmx.HTMXScriptTag
	_ func(string) string               = cqrshtmx.HTMXCDNScriptTag
	_ func(string) http.Handler         = cqrshtmx.HTMXExtensionHandler
	_ func(...string) http.Handler      = cqrshtmx.HTMXExtensionsHandler
	_ func(string) string               = cqrshtmx.HTMXExtensionVersion
	_ func() []string                   = cqrshtmx.HTMXExtensionNames
	_ func(string) string               = cqrshtmx.HTMXExtensionCDNScriptTag
)

// Event catalog (Published Language).
var (
	_ func() *cqrshtmx.EventCatalog                          = cqrshtmx.NewEventCatalog
	_ func(*cqrshtmx.EventCatalog) (http.HandlerFunc, error) = cqrshtmx.EventCatalogHandler
	_                                                        = (*cqrshtmx.EventCatalog)(nil)
	_                                                        = (*cqrshtmx.EventMetadata)(nil)
	_                                                        = (*cqrshtmx.PayloadField)(nil)
)

// Error mapping and the RFC 9457 payload.
var (
	_ func(error) int                                                          = cqrshtmx.MapError
	_ func(error, int, bool) string                                            = cqrshtmx.SafeDetail
	_ func(error, int, cqrshtmx.Audience) string                               = cqrshtmx.SafeDetailFor
	_ func(error) string                                                       = cqrshtmx.ErrorCode
	_ func(error, int) error                                                   = cqrshtmx.WithHTTPStatus
	_ func(error, time.Duration) error                                         = cqrshtmx.WithRetryAfter
	_ func(error, *http.Request) cqrshtmx.StructuredError                      = cqrshtmx.NewStructuredError
	_ func(error, context.Context) cqrshtmx.StructuredError                    = cqrshtmx.NewStructuredErrorWithContext
	_ func(error, *http.Request, cqrshtmx.Audience) cqrshtmx.StructuredError   = cqrshtmx.NewStructuredErrorForAudience
	_ func(error, context.Context, cqrshtmx.Audience) cqrshtmx.StructuredError = cqrshtmx.NewStructuredErrorForAudienceWithContext
	_                                                                          = (*cqrshtmx.StructuredError)(nil)
	_ cqrshtmx.Audience                                                        = cqrshtmx.AudiencePublic
	_ cqrshtmx.Audience                                                        = cqrshtmx.AudienceOperator
	_ func(cqrshtmx.HTTPStatusCarrier)                                         = func(cqrshtmx.HTTPStatusCarrier) {}
	_ func(cqrshtmx.RetryAfterCarrier)                                         = func(cqrshtmx.RetryAfterCarrier) {}
)

// Ready-made error handlers.
var (
	_ func(http.ResponseWriter, *http.Request, error)                                                     = cqrshtmx.DefaultErrorHandler
	_ func(http.ResponseWriter, *http.Request, error, string)                                             = cqrshtmx.DefaultErrorHandlerWithRedirect
	_ func(http.ResponseWriter, *http.Request, error)                                                     = cqrshtmx.DefaultErrorHandlerWithRequestID
	_ func(http.ResponseWriter, *http.Request, error, string)                                             = cqrshtmx.DefaultErrorHandlerWithRedirectAndRequestID
	_ func(http.ResponseWriter, *http.Request, error)                                                     = cqrshtmx.JSONErrorHandler
	_ func(http.ResponseWriter, *http.Request, error, string)                                             = cqrshtmx.JSONErrorHandlerWithRedirect
	_ func(http.ResponseWriter, *http.Request, error)                                                     = cqrshtmx.ProblemDetailsErrorHandler
	_ func(http.ResponseWriter, *http.Request, error, string)                                             = cqrshtmx.ProblemDetailsErrorHandlerWithRedirect
	_ func(func(*http.Request) cqrshtmx.Audience, string) func(http.ResponseWriter, *http.Request, error) = cqrshtmx.ProblemDetailsAudienceErrorHandler
)

// Constants and sentinel errors.
var (
	_ cqrshtmx.SwapStrategy = cqrshtmx.SwapInnerHTML
	_ cqrshtmx.SwapStrategy = cqrshtmx.SwapOuterHTML
	_ cqrshtmx.SwapStrategy = cqrshtmx.SwapBeforeBegin
	_ cqrshtmx.SwapStrategy = cqrshtmx.SwapAfterBegin
	_ cqrshtmx.SwapStrategy = cqrshtmx.SwapBeforeEnd
	_ cqrshtmx.SwapStrategy = cqrshtmx.SwapAfterEnd
	_ cqrshtmx.SwapStrategy = cqrshtmx.SwapDelete
	_ cqrshtmx.SwapStrategy = cqrshtmx.SwapNone

	_ string        = cqrshtmx.HeaderTrue
	_ string        = cqrshtmx.HTMXCDNBaseURL
	_ string        = cqrshtmx.HTMXExtSSE
	_ string        = cqrshtmx.HTMXExtIdiomorph
	_ string        = cqrshtmx.DefaultLoginRedirect
	_ string        = cqrshtmx.CodeUnauthorized
	_ string        = cqrshtmx.CodeForbidden
	_ time.Duration = cqrshtmx.DefaultRetryAfter

	_ error = cqrshtmx.ErrUnauthorized
	_ error = cqrshtmx.ErrForbidden
	_ error = cqrshtmx.ErrDecodeFailed
	_ error = cqrshtmx.ErrDispatchFailed
	_ error = cqrshtmx.ErrEnforcerNil
	_ error = cqrshtmx.ErrValidationFailed
	_ error = cqrshtmx.ErrRequestTooLarge
	_ error = cqrshtmx.ErrMethodNotAllowed
)

// Client tracking: the endpoint, its records, and the embedded tracker.
var (
	_ func(cqrshtmx.TrackingSink, ...cqrshtmx.TrackOption) http.Handler          = cqrshtmx.TrackHandler
	_ func(int64) cqrshtmx.TrackOption                                           = cqrshtmx.WithTrackBodyLimit
	_ func(int) cqrshtmx.TrackOption                                             = cqrshtmx.WithTrackBatchLimit
	_ func(func(http.ResponseWriter, *http.Request, error)) cqrshtmx.TrackOption = cqrshtmx.WithTrackErrorHandler
	_ cqrshtmx.TrackingSink                                                      = (*recordingSink)(nil)
	_ cqrshtmx.TrackedEventKind                                                  = cqrshtmx.TrackedPageview
	_ cqrshtmx.TrackedEventKind                                                  = cqrshtmx.TrackedEngagement
	_ cqrshtmx.TrackedEventKind                                                  = cqrshtmx.TrackedClick
	_ cqrshtmx.TrackedEventKind                                                  = cqrshtmx.TrackedImpression
	_ int64                                                                      = cqrshtmx.MaxTrackBodyBytes
	_ int                                                                        = cqrshtmx.MaxTrackBatch
	_ func() http.Handler                                                        = cqrshtmx.TrackerScriptHandler
	_ func(string, ...string) string                                             = cqrshtmx.TrackerScriptTag
	_ func() string                                                              = cqrshtmx.TrackingVersion
	_ string                                                                     = cqrshtmx.HeaderClientID
	_                                                                            = (*cqrshtmx.TrackReceipt)(nil)
	_ trackingSinkShape                                                          = cqrshtmx.TrackingSink(nil)
)

// Search page: one decoded request and one rendered region.
var (
	_ func(*http.Request) (search.Request, error)            = cqrshtmx.DecodeSearch
	_ func(*http.Request) (search.Request, error)            = cqrshtmx.DecodeSearchBody
	_ func(search.Request) string                            = cqrshtmx.EncodeSearch
	_ func(string, search.Request) string                    = cqrshtmx.SearchURL
	_ func(cqrshtmx.SearchViews[int]) cqrshtmx.HandlerOption = cqrshtmx.RenderSearch[int]
	_ string                                                 = cqrshtmx.SearchTriggerEvent
	_ int                                                    = cqrshtmx.MaxSearchBody
	_ error                                                  = cqrshtmx.ErrSearchBody
	_ uint                                                   = cqrshtmx.SearchTriggerDetail{}.Total
	_ string                                                 = cqrshtmx.SearchTriggerDetail{}.Via
	_ func(search.Result[int]) cqrshtmx.TemplComponent       = cqrshtmx.SearchViews[int]{}.Results
	_ func(search.Result[int]) cqrshtmx.TemplComponent       = cqrshtmx.SearchViews[int]{}.Page
	_ func(search.Result[int]) cqrshtmx.TemplComponent       = cqrshtmx.SearchViews[int]{}.Count
	_ string                                                 = cqrshtmx.SearchViews[int]{}.CountID
	_ func(search.Result[int]) cqrshtmx.TemplComponent       = cqrshtmx.SearchViews[int]{}.Pager
	_ string                                                 = cqrshtmx.SearchViews[int]{}.PagerID
	_ string                                                 = cqrshtmx.SearchViews[int]{}.Path
	_ func(string) cqrshtmx.HandlerOption                    = cqrshtmx.DecodeSearchQuery
	_ func(string) cqrshtmx.HandlerOption                    = cqrshtmx.DecodeSearchBodyQuery
	_ func(cqrshtmx.SearchQuery) query.Type                  = cqrshtmx.SearchQuery.Type
	_ search.Request                                         = cqrshtmx.SearchQuery{}.Request
	_ query.Type                                             = cqrshtmx.SearchQuery{}.Name
)

// trackingSinkShape is the exact method set a cqrshtmx.TrackingSink must have.
type trackingSinkShape = interface {
	Record(ctx context.Context, events []cqrshtmx.TrackedEvent) error
}
