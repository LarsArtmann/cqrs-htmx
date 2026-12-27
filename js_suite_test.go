package cqrshtmx

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// runJSSuite runs one zero-dependency Node test suite (node:test, TAP
// reporter) against a shipped script and fails the Go test when the run
// fails or any subtest fails. Without a JS runtime it skips locally but is
// FATAL under CI=true: a suite that silently never ran is the gotcha-74 class
// (tracking_js_test.go was skipped for days behind a GOOS=js file name). The
// Playwright e2e lane covers the browser paths.
func runJSSuite(t *testing.T, path string) {
	t.Helper()

	node, err := exec.LookPath("node")
	if err != nil {
		if missingNodeIsFatal(os.Getenv) {
			t.Fatalf("node not found in PATH; CI must run the JS suite for %s (pin a Node toolchain in the job)", path)
		}

		t.Skip("node not found in PATH; JS suite skipped")
	}

	out, err := exec.Command(node, "--test", "--test-reporter=tap", path).CombinedOutput()
	if err != nil {
		t.Fatalf("node --test %s failed: %v\n%s", path, err, out)
	}

	passed, failed := judgeJSSuite(string(out))
	for _, line := range failed {
		t.Errorf("JS subtest failed: %s", line)
	}

	if len(failed) == 0 && passed == 0 {
		t.Fatalf("node --test %s reported no TAP results:\n%s", path, out)
	}

	t.Logf("node --test %s: %d subtests ok", path, passed)
}

// missingNodeIsFatal decides whether an absent Node runtime is fatal: under
// CI it is, everywhere else the suite degrades to a skip.
func missingNodeIsFatal(env func(string) string) bool {
	return env("CI") == "true"
}

// judgeJSSuite reads a TAP stream and returns the passed count and the failed
// test lines (`ok 3 name` / `not ok 3 name`, top level and nested).
func judgeJSSuite(out string) (int, []string) {
	passed := 0

	var failed []string

	for line := range strings.SplitSeq(out, "\n") {
		trimmed := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(trimmed, "not ok "):
			failed = append(failed, trimmed)
		case strings.HasPrefix(trimmed, "ok "):
			passed++
		}
	}

	return passed, failed
}

func TestMissingNodeIsFatal(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		env  map[string]string
		want bool
	}{
		"CI=true is fatal":         {map[string]string{"CI": "true"}, true},
		"no CI variable is a skip": {map[string]string{}, false},
		"CI=false is a skip":       {map[string]string{"CI": "false"}, false},
		"CI=True is a skip":        {map[string]string{"CI": "True"}, false},
	}

	for name, tc := range cases {
		if got := missingNodeIsFatal(func(key string) string { return tc.env[key] }); got != tc.want {
			t.Errorf("%s: missingNodeIsFatal = %v, want %v", name, got, tc.want)
		}
	}
}

func TestJudgeJSSuite(t *testing.T) {
	t.Parallel()

	const tap = `TAP version 13
ok 1 - loads
    ok 1 - nested pass
    not ok 2 - nested fail
ok 2 - batches
not ok 3 - flush
1..3
# 23 subtests
`

	passed, failed := judgeJSSuite(tap)
	if passed != 3 {
		t.Errorf("passed = %d, want 3 (top level and nested ok lines)", passed)
	}

	if len(failed) != 2 || !strings.HasPrefix(failed[0], "not ok 2 - nested fail") ||
		!strings.HasPrefix(failed[1], "not ok 3 - flush") {
		t.Errorf("failed = %q, want the nested and the top-level failure with indentation trimmed", failed)
	}

	if passed, failed := judgeJSSuite(""); passed != 0 || len(failed) != 0 {
		t.Errorf("empty stream judged as passed=%d failed=%q, want 0/none", passed, failed)
	}
}
