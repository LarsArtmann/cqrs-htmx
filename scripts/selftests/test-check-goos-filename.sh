#!/usr/bin/env bash
# test-check-goos-filename.sh — fixture self-test for check-goos-filename.sh.
#
# Cases:
#   1. a clean repo passes
#   2. a `*_js_test.go` file with no //go:build line fails and names file + token
#   3. the same file with `//go:build js` above the package clause passes
#   4. a `*_linux.go` file with no //go:build line fails
#   5. the same file with `//go:build linux` passes
#   6. an underscore token that is no GOOS/GOARCH value passes (config_test.go)
#   7. a compound build line naming the token passes (`//go:build js && !windows`)
#   8. a //go:build line naming ANOTHER token fails (`//go:build windows` on _js_test.go)
#   9. a //go:build line BELOW the package clause fails (Go does not read it)
#  10. a violation under testdata/ is ignored
#  11. an untracked misnamed file passes (only tracked files can ship the defect)
#  12. a non-repo directory exits 2 (never green)
#  13. an unknown argument exits 2 instead of scanning something else
#
# Usage: bash scripts/selftests/test-check-goos-filename.sh
set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
TOOL="$SCRIPT_DIR/../checks/check-goos-filename.sh"

WORK=$(mktemp -d /tmp/test-goos-filename-XXXXXX)
trap 'rm -rf "$WORK"' EXIT

pass=0
fail=0
ok() {
  echo "  ok $1"
  pass=$((pass + 1))
}
bad() {
  echo "  FAIL $1: $2" >&2
  fail=$((fail + 1))
}

run() {
  GOOS_FILENAME_ROOT="$1" bash "$TOOL" 2>&1
}

new_repo() {
  local r="$1"
  mkdir -p "$r"
  git -C "$r" init -q
  printf 'package app\n' >"$r/app.go"
  git -C "$r" add -A
}

expect_pass() {
  local name="$1" r="$2" out rc
  out="$(run "$r")"
  rc=$?
  if [ "$rc" -eq 0 ]; then ok "$name"; else bad "$name" "rc=$rc out=$out"; fi
}

expect_fail() {
  local name="$1" r="$2" needle="$3" out rc
  out="$(run "$r")"
  rc=$?
  if [ "$rc" -eq 1 ] && printf '%s' "$out" | grep -qF "$needle"; then
    ok "$name"
  else
    bad "$name" "rc=$rc out=$out"
  fi
}

# --- 1. clean repo passes ---------------------------------------------------
new_repo "$WORK/clean"
expect_pass "clean repo with a plain file passes" "$WORK/clean"

# --- 2. tracking_js_test.go with no build line fails ------------------------
r="$WORK/js-untagged"
new_repo "$r"
printf 'package app\n\nimport "testing"\n\nfunc TestX(t *testing.T) {}\n' >"$r/tracking_js_test.go"
git -C "$r" add -A
expect_fail "a _js_test.go file without //go:build fails" "$r" "implies js"

# --- 3. with //go:build js it passes ---------------------------------------
printf '//go:build js\n\npackage app\n' >"$r/tracking_js_test.go"
git -C "$r" add -A
expect_pass "the same file with //go:build js passes" "$r"

# --- 4. x_linux.go without a build line fails ------------------------------
r="$WORK/linux"
new_repo "$r"
printf 'package app\n' >"$r/sock_linux.go"
git -C "$r" add -A
expect_fail "a _linux.go file without //go:build fails" "$r" "implies linux"

# --- 5. with //go:build linux it passes ------------------------------------
printf '//go:build linux\n\npackage app\n' >"$r/sock_linux.go"
git -C "$r" add -A
expect_pass "the same file with //go:build linux passes" "$r"

# --- 6. a non-platform underscore token passes -----------------------------
r="$WORK/plain-token"
new_repo "$r"
printf 'package app\n' >"$r/config_test.go"
printf 'package app\n' >"$r/handler_windows_helper.go"
git -C "$r" add -A
expect_pass "non-platform and non-final platform tokens pass" "$r"

# --- 7. a compound build line naming the token passes ----------------------
r="$WORK/compound"
new_repo "$r"
printf '//go:build js && !windows\n\npackage app\n' >"$r/a_js_test.go"
git -C "$r" add -A
expect_pass "a compound //go:build line naming the token passes" "$r"

# --- 8. a build line naming another token fails ----------------------------
r="$WORK/other-token"
new_repo "$r"
printf '//go:build windows\n\npackage app\n' >"$r/a_js_test.go"
git -C "$r" add -A
expect_fail "a //go:build line naming another token fails" "$r" "implies js"

# --- 9. a build line below the package clause fails ------------------------
r="$WORK/late-tag"
new_repo "$r"
printf 'package app\n\n//go:build js\n' >"$r/a_js_test.go"
git -C "$r" add -A
expect_fail "a //go:build line below the package clause fails" "$r" "implies js"

# --- 10. testdata is ignored ------------------------------------------------
r="$WORK/testdata"
new_repo "$r"
mkdir -p "$r/internal/testdata"
printf 'package app\n' >"$r/internal/testdata/a_js_test.go"
git -C "$r" add -A
expect_pass "a misnamed file under testdata/ is ignored" "$r"

# --- 11. untracked file passes ---------------------------------------------
r="$WORK/untracked"
new_repo "$r"
printf 'package app\n' >"$r/b_js_test.go"
expect_pass "an untracked misnamed file passes" "$r"

# --- 12. non-repo exits 2 --------------------------------------------------
r="$WORK/notarepo"
mkdir -p "$r"
printf 'package app\n' >"$r/a_js_test.go"
out="$(run "$r")"
rc=$?
if [ "$rc" -eq 2 ]; then ok "non-repo exits 2"; else bad "non-repo" "rc=$rc out=$out"; fi

# --- 13. unknown argument exits 2 ------------------------------------------
out="$(bash "$TOOL" --bogus 2>&1)"
rc=$?
if [ "$rc" -eq 2 ]; then ok "unknown argument exits 2"; else bad "unknown argument" "rc=$rc out=$out"; fi

echo
if [ "$fail" -eq 0 ]; then
  echo "✓ goos-filename self-test: $pass/$pass cases passed"
  exit 0
fi
echo "✗ goos-filename self-test: $fail case(s) failed ($pass passed)" >&2
exit 1
