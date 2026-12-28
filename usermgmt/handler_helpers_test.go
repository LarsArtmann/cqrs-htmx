package usermgmt

import (
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func setupMux(t *testing.T) (*Service, *http.ServeMux) {
	t.Helper()
	svc := newTestServiceWithAuthz(t)
	h := NewAuthHandler(svc, HandlerConfig{Secure: new(bool)})
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)
	return svc, mux
}

func registerUser(t *testing.T, mux *http.ServeMux) *RegisterResponse {
	t.Helper()
	w := postJSON(t, mux, "/auth/register",
		fmt.Sprintf(`{"id":%q,"email":"a@b.com","display_name":"Test"}`, NewUserID("u1").Get().String()))
	if w.Code != http.StatusCreated {
		t.Fatalf("register: expected 201, got %d: %s", w.Code, w.Body.String())
	}
	resp := decodeJSON[RegisterResponse](t, w)
	return &resp
}

func assertCookie(
	t *testing.T,
	w *httptest.ResponseRecorder,
	name string,
	check func(*http.Cookie) bool,
) {
	t.Helper()
	for _, c := range w.Result().Cookies() {
		if c.Name == name && check(c) {
			return
		}
	}
	t.Errorf("expected cookie %q matching condition", name)
}

func assertStatusCode(t *testing.T, w *httptest.ResponseRecorder, expected int) {
	t.Helper()
	if w.Code != expected {
		t.Errorf("expected %d, got %d: %s", expected, w.Code, w.Body.String())
	}
}

func mustOAuth2State(t *testing.T, mux *http.ServeMux) string {
	t.Helper()

	beginReq := httptest.NewRequest(http.MethodGet, "/auth/oauth/github/begin", nil)
	beginW := httptest.NewRecorder()
	mux.ServeHTTP(beginW, beginReq)
	assertStatusCode(t, beginW, http.StatusFound)

	parsedURL, err := url.Parse(beginW.Header().Get("Location"))
	if err != nil {
		t.Fatalf("parse redirect URL: %v", err)
	}
	state := parsedURL.Query().Get("state")
	if state == "" {
		t.Fatal("redirect URL missing state")
	}

	return state
}

// mustOAuth2Callback serves the provider callback for a state that
// mustOAuth2State began, asserts the status and returns the recorder for
// cookie and header reads.
func mustOAuth2Callback(t *testing.T, mux *http.ServeMux, state string, wantStatus int) *httptest.ResponseRecorder {
	t.Helper()

	cbReq := httptest.NewRequest(http.MethodGet, "/auth/oauth/github/callback?code=test-code&state="+state, nil)
	cbW := httptest.NewRecorder()
	mux.ServeHTTP(cbW, cbReq)
	assertStatusCode(t, cbW, wantStatus)
	return cbW
}

func decodeJSON[T any](t *testing.T, w *httptest.ResponseRecorder) T {
	t.Helper()
	var result T
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return result
}

// newJar returns a cookie jar for real-client flow tests (the HTTP-level
// equivalent of a browser's credentials: "same-origin" fetch posture).
func newJar(t *testing.T) http.CookieJar {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("cookiejar: %v", err)
	}
	return jar
}

// postJSONStatus posts a JSON body via a real client (cookie jar attached)
// and returns the response status and fully-drained body. The body is closed
// before returning.
func postJSONStatus(t *testing.T, client *http.Client, url, body string) (int, []byte) {
	t.Helper()
	resp, err := client.Post(url, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("POST %s: %v", url, err)
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body of POST %s: %v", url, err)
	}
	return resp.StatusCode, data
}
