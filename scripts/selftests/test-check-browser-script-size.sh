#!/usr/bin/env bash
# test-check-browser-script-size.sh — fixture self-test for
# check-browser-script-size.sh.
#
# Cases:
#   1. an embedded script within budget passes
#   2. the table row carries the exact raw size and the budget ceiling
#   3. an embedded script over budget fails and names script, size and ceiling
#   4. an embedded script with no budget row fails
#   5. a budget row for a script nothing embeds fails as stale
#   6. a vendored *.min.js is neither reported nor required to be budgeted
#   7. a .js that no Go file embeds is ignored
#   8. --report prints the table and exits 0 even when over budget
#   9. an unknown argument, or two arguments, exits 2
#  10. a non-repo directory exits 2 (never green)
#  11. a directory token embeds every .js beneath it
#  12. comments and blank lines in the budget file are ignored
#  13. a go:embed in a _test.go file does not put its script in scope
#  14. a non-numeric ceiling exits 2
#  15. a missing budget file exits 2 in gate mode
#  16. a glob token expands to every matching script
#  17. an embed in a root-level Go file lists its script without a ./ prefix
#
# Usage: bash scripts/selftests/test-check-browser-script-size.sh
set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
TOOL="$SCRIPT_DIR/../checks/check-browser-script-size.sh"

WORK=$(mktemp -d /tmp/test-browser-script-size-XXXXXX)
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

# js_of writes a JavaScript file of exactly $2 bytes.
js_of() {
  yes 'console.log("x");' | head -c "$2" >"$1"
}

new_repo() {
  local r="$1"
  mkdir -p "$r/pkg/assets"
  git -C "$r" init -q
  printf 'package pkg\n\n//go:embed assets/app.js\nvar app []byte\n' >"$r/pkg/assets.go"
  js_of "$r/pkg/assets/app.js" 200
  git -C "$r" add -A
}

budget() {
  local r="$1"
  shift
  : >"$r/budget.tsv"
  local line
  for line in "$@"; do
    printf '%b\n' "$line" >>"$r/budget.tsv"
  done
}

run() {
  local r="$1"
  shift
  SCRIPT_SIZE_ROOT="$r" SCRIPT_SIZE_BUDGET="$r/budget.tsv" bash "$TOOL" "$@" 2>&1
}

expect() {
  local name="$1" r="$2" want_rc="$3" needle="$4" out rc
  out="$(run "$r" "${@:5}")"
  rc=$?
  if [ "$rc" -eq "$want_rc" ] && printf '%s' "$out" | grep -qF -- "$needle"; then
    ok "$name"
  else
    bad "$name" "rc=$rc (want $want_rc) out=$out"
  fi
}

APP_ROW='pkg/assets/app.js\t300\tfixture'

# --- 1 + 2. within budget passes, row carries raw size and ceiling ---------
r="$WORK/in-budget"
new_repo "$r"
budget "$r" "$APP_ROW"
expect "embedded script within budget passes" "$r" 0 "✓ browser-script-size: 1 script(s) within budget"
out="$(run "$r")"
if printf '%s\n' "$out" | grep -Eq '^ +200 +[0-9]+ +[-0-9]+ +300 +pkg/assets/app\.js$'; then
  ok "table row carries the exact raw size (200) and the ceiling (300)"
else
  bad "table row carries the exact raw size (200) and the ceiling (300)" "out=$out"
fi

# --- 3. over budget --------------------------------------------------------
r="$WORK/over"
new_repo "$r"
budget "$r" 'pkg/assets/app.js\t199\tfixture'
expect "script over budget fails naming script, size and ceiling" "$r" 1 "over budget: pkg/assets/app.js: 200 bytes over a budget of 199"

# --- 4. no budget row ------------------------------------------------------
r="$WORK/unbudgeted"
new_repo "$r"
budget "$r"
expect "embedded script with no budget row fails" "$r" 1 "no budget row: pkg/assets/app.js"

# --- 5. stale row ----------------------------------------------------------
r="$WORK/stale"
new_repo "$r"
budget "$r" "$APP_ROW" 'pkg/assets/gone.js\t100\tremoved long ago'
expect "budget row for a script nothing embeds fails as stale" "$r" 1 "pkg/assets/gone.js"

# --- 6. vendored min.js ----------------------------------------------------
r="$WORK/vendored"
new_repo "$r"
printf '//go:embed assets/vendor.min.js\nvar vendor []byte\n' >>"$r/pkg/assets.go"
js_of "$r/pkg/assets/vendor.min.js" 5000
git -C "$r" add -A
budget "$r" "$APP_ROW"
expect "vendored *.min.js is neither reported nor budgeted" "$r" 0 "1 embedded first-party script(s)"

# --- 7. non-embedded js ----------------------------------------------------
r="$WORK/not-embedded"
new_repo "$r"
mkdir -p "$r/tools"
js_of "$r/tools/build.js" 9000
git -C "$r" add -A
budget "$r" "$APP_ROW"
expect "a .js no Go file embeds is ignored" "$r" 0 "✓ browser-script-size: 1 script(s)"

# --- 8. --report -----------------------------------------------------------
r="$WORK/report"
new_repo "$r"
budget "$r" 'pkg/assets/app.js\t199\tfixture'
expect "--report prints the row and exits 0 while over budget" "$r" 0 "pkg/assets/app.js" "--report"

# --- 9. arguments ----------------------------------------------------------
r="$WORK/args"
new_repo "$r"
budget "$r" "$APP_ROW"
expect "an unknown argument exits 2" "$r" 2 "usage:" "--strict"
expect "two arguments exit 2" "$r" 2 "usage:" "--report --report"

# --- 10. non-repo ----------------------------------------------------------
r="$WORK/not-a-repo"
mkdir -p "$r"
expect "a non-repo directory exits 2" "$r" 2 "is not a git working tree"

# --- 11. directory token ---------------------------------------------------
r="$WORK/dir-token"
new_repo "$r"
mkdir -p "$r/pkg/assets/nested"
printf 'package pkg\n\n//go:embed assets\nvar all []byte\n' >"$r/pkg/assets.go"
js_of "$r/pkg/assets/nested/deep.js" 100
git -C "$r" add -A
budget "$r" "$APP_ROW" 'pkg/assets/nested/deep.js\t100\tfixture'
expect "a directory token embeds every .js beneath it" "$r" 0 "2 embedded first-party script(s)"

# --- 12. comments and blanks ----------------------------------------------
r="$WORK/comments"
new_repo "$r"
budget "$r" "# path<TAB>max raw bytes<TAB>note" "" "   " "$APP_ROW"
expect "comments and blank lines in the budget are ignored" "$r" 0 "✓ browser-script-size: 1 script(s)"

# --- 13. _test.go embed ----------------------------------------------------
r="$WORK/test-embed"
new_repo "$r"
printf 'package pkg\n\n//go:embed assets/test-only.js\nvar fixture []byte\n' >"$r/pkg/assets_test.go"
js_of "$r/pkg/assets/test-only.js" 8000
git -C "$r" add -A
budget "$r" "$APP_ROW"
expect "a go:embed in a _test.go file stays out of scope" "$r" 0 "1 embedded first-party script(s)"

# --- 14. non-numeric ceiling ----------------------------------------------
r="$WORK/non-numeric"
new_repo "$r"
budget "$r" 'pkg/assets/app.js\tabout-300\tfixture'
expect "a non-numeric ceiling exits 2" "$r" 2 "non-numeric ceiling"

# --- 15. missing budget ----------------------------------------------------
r="$WORK/no-budget-file"
new_repo "$r"
expect "a missing budget file exits 2 in gate mode" "$r" 2 "budget file"
expect "a missing budget file is fine in --report mode" "$r" 0 "pkg/assets/app.js" "--report"

# --- 16. glob token --------------------------------------------------------
r="$WORK/glob"
new_repo "$r"
js_of "$r/pkg/assets/extra.js" 150
printf 'package pkg\n\n//go:embed assets/*.js\nvar all []byte\n' >"$r/pkg/assets.go"
git -C "$r" add -A
budget "$r" "$APP_ROW" 'pkg/assets/extra.js\t150\tfixture'
expect "a glob token expands to every matching script" "$r" 0 "2 embedded first-party script(s)"
budget "$r" "$APP_ROW"
expect "a script a glob pulls in without a budget row fails" "$r" 1 "no budget row: pkg/assets/extra.js"

# --- 17. root-level Go file -----------------------------------------------
r="$WORK/root-level"
new_repo "$r"
printf 'package fixture\n\n//go:embed app.js\nvar root []byte\n' >"$r/embed.go"
js_of "$r/app.js" 120
git -C "$r" add -A
budget "$r" "$APP_ROW" 'app.js\t120\tfixture'
expect "an embed in a root-level Go file is listed without a ./ prefix" "$r" 0 "app.js"

echo
echo "pass=$pass fail=$fail"
[ "$fail" -eq 0 ]
