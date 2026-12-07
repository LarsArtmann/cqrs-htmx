package setup_test

import (
	"context"
	"database/sql"
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/larsartmann/cqrs-htmx/setup/v4"
	"github.com/larsartmann/cqrs-htmx/usermgmt/v4"
	"github.com/larsartmann/go-cqrs-lite/command/v4"
	"github.com/larsartmann/go-cqrs-lite/middleware/v4"
	cqrsotel "github.com/larsartmann/go-cqrs-lite/otel/v4"
	"github.com/larsartmann/go-cqrs-lite/watermill/v4"
	errorfamily "github.com/larsartmann/go-error-family"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	_ "modernc.org/sqlite"
)

// Black-box helpers of the setup BDD suite. Everything here drives the
// module the way a consumer does (setup.New, Bundle, HTTP), so a spec can
// only fail for a reason a consumer could hit.

// newSpecBundle builds the bundle the way a consumer does and closes it
// when the spec ends.
func newSpecBundle(cfg setup.Config) *setup.Bundle {
	GinkgoHelper()

	bundle, err := setup.New(cfg)
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(func() { Expect(bundle.Close()).To(Succeed()) })

	return bundle
}

// mountSpecBundle mounts the bundle on a bare mux, the README quick start's
// shape, and serves it until the spec ends.
func mountSpecBundle(bundle *setup.Bundle) *httptest.Server {
	GinkgoHelper()

	mux := http.NewServeMux()
	bundle.Mount(mux)
	server := httptest.NewServer(mux)
	DeferCleanup(server.Close)

	return server
}

// newSpecAdoptedService builds the service a consumer constructs itself and
// adopts through Config.Service, and closes it when the spec ends.
func newSpecAdoptedService() *usermgmt.Service {
	GinkgoHelper()

	svc, err := usermgmt.NewService(usermgmt.ServiceConfig{})
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(func() { Expect(svc.Close()).To(Succeed()) })

	return svc
}

// specObservabilityBundle builds the tracing-only OTel bundle a consumer
// wires through Config.Observability. It records no spans.
func specObservabilityBundle() *middleware.OTelBundle {
	GinkgoHelper()

	bundle, err := middleware.NewOTelBundle(
		cqrsotel.NewTracer("setup-spec"), nil, middleware.WithMetricsDisabled(),
	)
	Expect(err).NotTo(HaveOccurred())

	return bundle
}

// openSpecSQLite opens a file-backed SQLite database, the read model the
// flattened path documents, and closes it when the spec ends.
func openSpecSQLite() *sql.DB {
	GinkgoHelper()

	return openSpecSQLiteFile(filepath.Join(GinkgoT().TempDir(), "spec-readmodel.sqlite"))
}

// openSpecSQLiteFile opens the SQLite database at file. One connection keeps
// every read on the same view of the data (database/sql pools otherwise).
func openSpecSQLiteFile(file string) *sql.DB {
	GinkgoHelper()

	db, err := sql.Open("sqlite", "file:"+file)
	Expect(err).NotTo(HaveOccurred())
	db.SetMaxOpenConns(1)
	DeferCleanup(func() { Expect(db.Close()).To(Succeed()) })

	return db
}

// specResponse is a finished exchange: the status, the headers, the cookies
// the response set, and the whole body.
type specResponse struct {
	status  int
	header  http.Header
	cookies []*http.Cookie
	body    string
}

// specGet performs a GET against the mounted server. cookie is the caller's
// session, or nil for an anonymous visitor.
func specGet(server *httptest.Server, path string, cookie *http.Cookie) specResponse {
	GinkgoHelper()

	return specSend(server.Client().Do, specRequest(server, path, cookie))
}

// specRequest builds a GET for the mounted server.
func specRequest(server *httptest.Server, path string, cookie *http.Cookie) *http.Request {
	GinkgoHelper()

	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, server.URL+path, nil)
	Expect(err).NotTo(HaveOccurred())
	if cookie != nil {
		req.AddCookie(cookie)
	}

	return req
}

// specSend performs the request and reads the whole response.
func specSend(do func(*http.Request) (*http.Response, error), req *http.Request) specResponse {
	GinkgoHelper()

	resp, err := do(req)
	Expect(err).NotTo(HaveOccurred())
	defer func() { Expect(resp.Body.Close()).To(Succeed()) }()

	body, err := io.ReadAll(resp.Body)
	Expect(err).NotTo(HaveOccurred())

	return specResponse{
		status:  resp.StatusCode,
		header:  resp.Header,
		cookies: resp.Cookies(),
		body:    string(body),
	}
}

// specRegister signs a brand-new user up through the real registration route
// and returns the session cookie it issues.
func specRegister(server *httptest.Server, email string) *http.Cookie {
	GinkgoHelper()

	reply := specTryRegister(server, email)
	Expect(reply.status).To(Equal(http.StatusCreated), reply.body)

	return specSessionCookie(reply, "registration")
}

// specTryRegister posts one registration and returns the whole response.
func specTryRegister(server *httptest.Server, email string) specResponse {
	GinkgoHelper()

	payload := fmt.Sprintf(`{"email":%q,"display_name":"Spec User"}`, email)
	req, err := http.NewRequestWithContext(
		context.Background(), http.MethodPost, server.URL+"/auth/register", strings.NewReader(payload),
	)
	Expect(err).NotTo(HaveOccurred())
	req.Header.Set("Content-Type", "application/json")

	return specSend(server.Client().Do, req)
}

// specOAuthLogin plays the browser's side of one OAuth2 login against the
// stub provider: the begin redirect, then the provider's callback. It
// returns the session cookie the callback issues.
func specOAuthLogin(server *httptest.Server, provider string) *http.Cookie {
	GinkgoHelper()

	client := server.Client()
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

	begin := specSend(client.Do, specRequest(server, "/auth/oauth/"+provider+"/begin", nil))
	Expect(begin.status).To(Equal(http.StatusFound), begin.body)

	redirect, err := url.Parse(begin.header.Get("Location"))
	Expect(err).NotTo(HaveOccurred())
	state := redirect.Query().Get("state")
	Expect(state).NotTo(BeEmpty(), "the begin redirect must carry the state the callback echoes")

	callback := "/auth/oauth/" + provider + "/callback?code=spec-code&state=" + state
	finish := specSend(client.Do, specRequest(server, callback, nil))
	Expect(finish.status).To(Equal(http.StatusOK), finish.body)

	return specSessionCookie(finish, "OAuth2 callback")
}

func specSessionCookie(reply specResponse, flow string) *http.Cookie {
	GinkgoHelper()

	for _, cookie := range reply.cookies {
		if cookie.Name == "session" {
			return cookie
		}
	}

	Fail("the " + flow + " issued no session cookie")

	return nil
}

// expectSpecConflict asserts the contract every consumer relies on: New
// refuses the config as a rejection under the one setup code, names the
// flattened field it would otherwise ignore, and carries the remedy.
func expectSpecConflict(err error, field, remedy string) {
	GinkgoHelper()

	Expect(err).To(HaveOccurred())
	Expect(errorfamily.Classify(err)).To(Equal(errorfamily.Rejection))
	Expect(errorfamily.Code(err)).To(Equal("setup.invalid_config"))
	Expect(err.Error()).To(ContainSubstring(field))
	Expect(err.Error()).To(ContainSubstring(remedy))
}

// exportedFieldNames lists the exported struct fields of T in declaration
// order.
func exportedFieldNames[T any]() []string {
	fields := reflect.VisibleFields(reflect.TypeFor[T]())
	names := make([]string, 0, len(fields))
	for _, field := range fields {
		if field.IsExported() {
			names = append(names, field.Name)
		}
	}

	return names
}

// specEventBus builds the event bus a consumer would hand the bundle and
// closes it when the spec ends. Close is idempotent, so a bundle that owns
// the bus closes it again without harm.
func specEventBus() *watermill.EventBus {
	GinkgoHelper()

	bus := watermill.NewEventBus()
	DeferCleanup(func() { _ = bus.Close() })

	return bus
}

// specTOTP satisfies identitymodel.TOTPProvider without cryptography: the
// contract specs only need the flattened field to carry a provider.
type specTOTP struct{}

func (specTOTP) GenerateSecret(string) ([]byte, string, string, error) { return nil, "", "", nil }

func (specTOTP) ValidateCode([]byte, string) bool { return false }

// specCommandSpy is command middleware that records every command type that
// reaches it and can be told to refuse a write instead of passing it on.
type specCommandSpy struct {
	mu      sync.Mutex
	seen    []command.Type
	refusal error
}

func (s *specCommandSpy) middleware(next command.Handler) command.Handler {
	return func(ctx context.Context, cmd command.Command) error {
		s.mu.Lock()
		s.seen = append(s.seen, cmd.Type())
		refusal := s.refusal
		s.mu.Unlock()

		if refusal != nil {
			return refusal
		}

		return next(ctx, cmd)
	}
}

// refuseWith makes the middleware answer err from now on.
func (s *specCommandSpy) refuseWith(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.refusal = err
}

func (s *specCommandSpy) types() []command.Type {
	s.mu.Lock()
	defer s.mu.Unlock()

	return slices.Clone(s.seen)
}

// specOAuthProvider stands in for an OAuth2 identity provider. Its
// authorization URL echoes the state so a spec can play the callback, and
// its token exchange answers one fixed identity that carries the configured
// claims.
type specOAuthProvider struct {
	email  string
	claims map[string]any
}

func (specOAuthProvider) BeginLogin(_ context.Context, _, state string) (string, string, error) {
	return "https://idp.example/authorize?state=" + state, "spec-pkce-verifier", nil
}

func (p specOAuthProvider) FinishLogin(_ context.Context, _, _, _ string) ([]byte, error) {
	return json.Marshal(map[string]any{
		"subject":        "spec-subject",
		"email":          p.email,
		"email_verified": true,
		"display_name":   "Provider User",
		"claims":         p.claims,
	})
}

// specRolePolicy is an OAuth2 role mapper a spec can re-program between
// logins, and the record of the claims each login handed it.
type specRolePolicy struct {
	mu         sync.Mutex
	roles      []usermgmt.Role
	claimsSeen []map[string]any
}

// grant makes every later login map exactly these roles.
func (p *specRolePolicy) grant(roles ...usermgmt.Role) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.roles = roles
}

func (p *specRolePolicy) mapper(_ context.Context, claims map[string]any) ([]usermgmt.Role, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.claimsSeen = append(p.claimsSeen, claims)

	return slices.Clone(p.roles), nil
}

// logins returns the claims of every login the mapper has seen, in order.
func (p *specRolePolicy) logins() []map[string]any {
	p.mu.Lock()
	defer p.mu.Unlock()

	return slices.Clone(p.claimsSeen)
}

// specMetricsRecorder is a projectionhost.MetricsRecorder that counts, by
// event type, the events the projection host reports as processed.
type specMetricsRecorder struct {
	mu          sync.Mutex
	processedBy map[string]int
}

func (r *specMetricsRecorder) EventProcessed(_ string, eventType string, _ time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.processedBy == nil {
		r.processedBy = make(map[string]int)
	}

	r.processedBy[eventType]++
}

func (r *specMetricsRecorder) EventErrored(string, string)              {}
func (r *specMetricsRecorder) EventDeadLettered(string, string)         {}
func (r *specMetricsRecorder) WorkerRestarted(string)                   {}
func (r *specMetricsRecorder) WorkerFailed(string)                      {}
func (r *specMetricsRecorder) CheckpointAdvanced(string, time.Duration) {}

// processed is how often the host reported eventType as handled.
func (r *specMetricsRecorder) processed(eventType string) int {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.processedBy[eventType]
}
