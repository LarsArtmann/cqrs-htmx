package setup

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	identitymodel "github.com/larsartmann/cqrs-htmx/identity-model/v4"
	"github.com/larsartmann/cqrs-htmx/usermgmt/v4"
)

// Bundle-half coverage for the IdP-driven role mapping of cqrs-htmx#49
// ([Config.OAuth2RoleMapper]). The usermgmt half — the mapper runs on every
// OAuth2 login and its result replaces the user's global roles — is pinned in
// usermgmt/service_oauth2_rolemapper_test.go. This file proves the wiring end
// to end through a real [New] bundle served over HTTP: the flattened mapper
// reaches the service, and the EXISTING role-based Config.AdminAuthorizer
// (left nil here, so the admin panel runs its default) admits exactly the
// users the IdP marks as admins. A setup consumer needs no custom authorizer.

const (
	// idpRoleMapperProvider is the provider name the login flow asks for.
	idpRoleMapperProvider = "idp"
	// idpRoleMapperBodyExcerpt caps the body excerpt printed in failure messages.
	idpRoleMapperBodyExcerpt = 240
)

// idpRoleMapperOAuth2Stub is the bundle's OAuth2 provider: the begin route
// redirects to it carrying the state token, and its user-info JSON carries
// the Pocket ID style "groups" claim under "claims" — the shape the bundled
// oauth2 provider returns (same as usermgmt's claimsOAuth2Stub).
type idpRoleMapperOAuth2Stub struct{}

func (idpRoleMapperOAuth2Stub) BeginLogin(_ context.Context, _, state string) (string, string, error) {
	return "https://provider.example.com/auth?state=" + state, "pkce", nil
}

func (idpRoleMapperOAuth2Stub) FinishLogin(context.Context, string, string, string) ([]byte, error) {
	return []byte(`{"subject":"sub-1","email":"admin@oauth.test","email_verified":true,` +
		`"display_name":"Admin","claims":{"groups":["admins"],"email":"admin@oauth.test"}}`), nil
}

// idpRoleMapperByGroups maps the IdP's "groups" claim onto usermgmt roles: a
// member of "admins" holds the admin role.
func idpRoleMapperByGroups(_ context.Context, claims map[string]any) ([]identitymodel.Role, error) {
	groups, _ := claims["groups"].([]any)
	for _, group := range groups {
		if group == "admins" {
			return []identitymodel.Role{identitymodel.RoleAdmin}, nil
		}
	}

	return nil, nil
}

// bundleAnswer is what one request against the mounted bundle answered.
type bundleAnswer struct {
	status   int
	location string
	body     string
}

// describe renders the answer for failure messages: the status, the Location
// header, and a trimmed excerpt of the body.
func (a bundleAnswer) describe() string {
	excerpt := strings.TrimSpace(a.body)
	if len(excerpt) > idpRoleMapperBodyExcerpt {
		excerpt = excerpt[:idpRoleMapperBodyExcerpt] + "..."
	}

	return fmt.Sprintf("status %d, Location %q, body %q", a.status, a.location, excerpt)
}

// bundleBrowser is the HTTP side of one signed-in browser: a single cookie
// jar shared by a client that follows redirects and one that reports the
// redirect itself as the answer, so a route's exact status stays observable.
type bundleBrowser struct {
	follow     *http.Client
	noRedirect *http.Client
}

func newBundleBrowser(t *testing.T) bundleBrowser {
	t.Helper()

	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("cookiejar: %v", err)
	}

	return bundleBrowser{
		follow: &http.Client{Jar: jar},
		noRedirect: &http.Client{
			Jar: jar,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

// getThroughBundle performs GET on target with client, drains and closes the
// body, and returns what was answered.
func getThroughBundle(t *testing.T, client *http.Client, target string) bundleAnswer {
	t.Helper()

	resp, err := client.Get(target)
	if err != nil {
		t.Fatalf("GET %s: %v", target, err)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("GET %s: read body: %v", target, err)
	}

	if err := resp.Body.Close(); err != nil {
		t.Errorf("GET %s: close body: %v", target, err)
	}

	return bundleAnswer{
		status:   resp.StatusCode,
		location: resp.Header.Get("Location"),
		body:     string(body),
	}
}

// oauthStateFromRedirect extracts the OAuth2 state token from the provider
// redirect the begin route answered with.
func oauthStateFromRedirect(t *testing.T, redirect string) string {
	t.Helper()

	parsed, err := url.Parse(redirect)
	if err != nil {
		t.Fatalf("parse the provider redirect %q: %v", redirect, err)
	}

	state := parsed.Query().Get("state")
	if state == "" {
		t.Fatalf("the provider redirect carries no state token: %q", redirect)
	}

	return state
}

// signInThroughBundle drives the browser's side of the OAuth2 dance the
// bundle serves: the begin route redirects to the provider carrying the state
// token, the IdP then bounces back to the callback (code + state), which
// signs the user in and sets the session cookie into the client's jar. Both
// answers are asserted exactly; a deviation fails the test with the status,
// the Location header and the body the bundle gave.
func signInThroughBundle(t *testing.T, client *http.Client, serverURL string) {
	t.Helper()

	const route = "/auth/oauth/" + idpRoleMapperProvider

	begin := getThroughBundle(t, client, serverURL+route+"/begin")
	if begin.status != http.StatusFound {
		t.Fatalf("GET %s/begin must redirect to the provider (%d), got %s",
			route, http.StatusFound, begin.describe())
	}

	state := oauthStateFromRedirect(t, begin.location)
	callbackQuery := url.Values{"code": {"stub-code"}, "state": {state}}.Encode()

	callback := getThroughBundle(t, client, serverURL+route+"/callback?"+callbackQuery)
	if callback.status != http.StatusOK {
		t.Fatalf("GET %s/callback must sign the user in (%d: no success URL is configured, "+
			"so the callback answers JSON), got %s",
			route, http.StatusOK, callback.describe())
	}
}

// signedInUserID reads the signed-in user's ID out of the /auth/me JSON.
func signedInUserID(t *testing.T, meBody string) identitymodel.UserID {
	t.Helper()

	var me struct {
		ID string `json:"id"`
	}

	if err := json.Unmarshal([]byte(meBody), &me); err != nil {
		t.Fatalf("decode the /auth/me body: %v", err)
	}

	userID, err := identitymodel.ParseUserID(me.ID)
	if err != nil {
		t.Fatalf("the /auth/me body carries the user ID %q: %v", me.ID, err)
	}

	return userID
}

// newIdpRoleMapperBundle builds a real Bundle with the stub OAuth2 provider,
// the given IdP role mapper (nil = none) and every other default — in
// particular NO custom AdminAuthorizer, so the admin panel runs its
// role-based default — and serves it from an httptest server.
func newIdpRoleMapperBundle(t *testing.T, mapper usermgmt.OAuth2RoleMapper) (*Bundle, *httptest.Server) {
	t.Helper()

	bundle, err := New(Config{
		Title:            "IdP Role Mapper",
		OAuth2:           idpRoleMapperOAuth2Stub{},
		OAuth2RoleMapper: mapper,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	t.Cleanup(func() {
		if err := bundle.Close(); err != nil {
			t.Errorf("Bundle.Close: %v", err)
		}
	})

	mux := http.NewServeMux()
	bundle.Mount(mux)
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	return bundle, server
}

// TestOAuth2RoleMapper_AdminAuthorizerSeesIdpRoles proves the bundle half of
// cqrs-htmx#49 end to end: an OAuth2 login against a real bundle makes the
// IdP's claims decide the user's roles, and the admin panel's default
// role-based authorizer acts on them — 200 for a user the IdP marks as admin
// (Config.OAuth2RoleMapper set), 403 for the plain user the same login
// yields without a mapper. The control is signed in too (its /auth/me
// answers 200), so its 403 is the authorizer's refusal, not a missing
// session (which would answer 401).
func TestOAuth2RoleMapper_AdminAuthorizerSeesIdpRoles(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name       string
		mapper     usermgmt.OAuth2RoleMapper
		wantRoles  []identitymodel.Role
		wantStatus int
	}{
		{
			name:       "IdP group admins becomes an admin the default authorizer admits",
			mapper:     idpRoleMapperByGroups,
			wantRoles:  []identitymodel.Role{identitymodel.RoleAdmin},
			wantStatus: http.StatusOK,
		},
		{
			name:       "without a mapper the login yields a plain user the default authorizer refuses",
			wantStatus: http.StatusForbidden,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			bundle, server := newIdpRoleMapperBundle(t, tc.mapper)
			browser := newBundleBrowser(t)

			signInThroughBundle(t, browser.noRedirect, server.URL)

			me := getThroughBundle(t, browser.follow, server.URL+"/auth/me")
			if me.status != http.StatusOK {
				t.Fatalf("after the OAuth2 login GET /auth/me must answer %d with the session cookie, got %s",
					http.StatusOK, me.describe())
			}

			userID := signedInUserID(t, me.body)

			roles, err := bundle.Service.Authz().RolesForUser(
				userID, identitymodel.NewTenantID(identitymodel.WildcardDomain),
			)
			if err != nil {
				t.Fatalf("RolesForUser after the OAuth2 login: %v", err)
			}

			slices.Sort(roles)

			if !slices.Equal(roles, tc.wantRoles) {
				t.Fatalf("global roles after the OAuth2 login = %v, want %v", roles, tc.wantRoles)
			}

			admin := getThroughBundle(t, browser.follow, server.URL+bundle.config.AdminPath)
			if admin.status != tc.wantStatus {
				t.Fatalf("GET %s must answer %d, got %s",
					bundle.config.AdminPath, tc.wantStatus, admin.describe())
			}
		})
	}
}
