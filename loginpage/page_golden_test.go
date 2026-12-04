package loginpage

import (
	"context"
	"flag"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// update regenerates the committed golden artifact
// testdata/page.golden.html:
// go test . -run TestPage_FullRenderGolden -update
var updateGolden = flag.Bool("update", false, "regenerate golden artifacts") //nolint:gochecknoglobals

// TestPage_FullRenderGolden pins the WHOLE rendered login page against
// testdata/page.golden.html: the full-document HTML exactly as production
// mounts it — the layout.Base shell (title, stylesheet link, brand SVG
// favicon, light-theme body class, noindex), the card with the passkey form,
// the OAuth2 buttons, and the registration section, plus the nonce-stamped
// config-JSON and inline WebAuthn scripts. The render is deterministic by
// construction: a constant CSP nonce, the fixed light theme, and no request
// (empty CSRF meta/field, no ?error message). Markup drift here means a
// change that can break the JS contract (lp-* IDs), the CSP nonce
// attributes, or the compiled Tailwind class coverage — review the diff,
// then regenerate with -update.
func TestPage_FullRenderGolden(t *testing.T) {
	const golden = "testdata/page.golden.html"

	data := buildPageData(Config{
		Title:          "Sign in",
		Brand:          "Example App",
		Redirect:       "/dashboard",
		CSSPath:        "/app.css",
		CredentialName: "Passkey",
		AuthPrefix:     "/auth",
		OAuth2Buttons: []OAuth2Button{
			OAuth2ButtonFromProvider("google"),
			OAuth2ButtonFromProvider("github"),
		},
	}, nil)
	// A nil Service has no WebAuthn provider, so the passkey form and the
	// registration section are enabled by hand — the richest page shape,
	// matching what renderWithWebAuthn pins piecemeal. The per-request
	// fields are fixed constants for byte-identical output.
	data.WebAuthn = true
	data.ShowReg = true
	data.Nonce = "golden-test-nonce"
	data.Theme = ThemeLight

	w := httptest.NewRecorder()
	if err := Page(data).Render(context.Background(), w); err != nil {
		t.Fatalf("render: %v", err)
	}
	got := w.Body.String()

	if *updateGolden {
		if err := os.MkdirAll(filepath.Dir(golden), 0o750); err != nil {
			t.Fatalf("create testdata directory: %v", err)
		}
		if err := os.WriteFile(golden, []byte(got), 0o600); err != nil {
			t.Fatalf("rewrite %s: %v", golden, err)
		}
		return
	}

	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("read %s (run go test . -run TestPage_FullRenderGolden -update to create): %v", golden, err)
	}
	if got != string(want) {
		const fix = "regenerate with: go test . -run TestPage_FullRenderGolden -update"
		t.Fatalf("%s drifted — %s\nreview the diff, then %s",
			golden, firstDiffLine(got, string(want)), fix)
	}
}

// firstDiffLine describes the first line where got and want diverge, for
// golden-drift failure messages. Line numbers are 1-based; a side that ends
// early is reported as "<missing>".
func firstDiffLine(got, want string) string {
	gotLines := strings.Split(got, "\n")
	wantLines := strings.Split(want, "\n")
	line, gotText, wantText := 0, "", ""
	n := min(len(gotLines), len(wantLines))
	for i := range n {
		if gotLines[i] != wantLines[i] {
			line, gotText, wantText = i+1, gotLines[i], wantLines[i]
			break
		}
	}
	if line == 0 && len(gotLines) != len(wantLines) {
		line = n + 1
		gotText, wantText = "<missing>", "<missing>"
		if len(gotLines) < len(wantLines) {
			wantText = wantLines[n]
		} else {
			gotText = gotLines[n]
		}
	}
	const maxLine = 160
	if len(gotText) > maxLine {
		gotText = gotText[:maxLine] + "..."
	}
	if len(wantText) > maxLine {
		wantText = wantText[:maxLine] + "..."
	}
	return "first difference at line " + strconv.Itoa(line) +
		"\n  got:  " + gotText + "\n  want: " + wantText
}
