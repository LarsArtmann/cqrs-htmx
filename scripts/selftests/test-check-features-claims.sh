#!/usr/bin/env bash
# test-check-features-claims.sh — fixture self-test for check-features-claims.sh.
#
# Fixture: a real git repo under the mktemp dir with a root api.go declaring
# exactly one exported symbol (Exists) and a FEATURES.md whose table names
# cqrshtmx.Exists and cqrshtmx.Gone, also mentions htmx.Target (another
# package) and carries a prose line outside any table naming cqrshtmx.Gone.
#
# Cases:
#   1. a table naming only existing symbols passes
#   2. an unknown symbol fails, naming it and its FEATURES.md line
#   3. a non-root mention (htmx.Target) in a row is ignored
#   4. a prose mention outside any table is ignored
#   5. a FEATURES.md with no cqrshtmx. mention in its tables exits 2
#   6. a missing FEATURES.md exits 2
#   7. FEATURES_CLAIM_SYMBOLS adds a candidate no row names: it fails,
#      naming the symbol
#
# Usage: bash scripts/selftests/test-check-features-claims.sh
# Env: FEATURES_CLAIMS_BIN  run this copy of the gate instead of
#                           scripts/checks/check-features-claims.sh
set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
TOOL="${FEATURES_CLAIMS_BIN:-$SCRIPT_DIR/../checks/check-features-claims.sh}"

WORK=$(mktemp -d /tmp/test-features-claims-XXXXXX)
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

run() { # root extra-env...
  local root="$1"
  shift
  env FEATURES_CLAIMS_ROOT="$root" "$@" bash "$TOOL" 2>&1
}

expect_pass() { # name root extra-env...
  local name="$1" root="$2" out rc
  shift 2
  out="$(run "$root" "$@")"
  rc=$?
  if [ "$rc" -eq 0 ]; then ok "$name"; else bad "$name" "rc=$rc out=$out"; fi
}

expect_fail() { # name root needle extra-env...
  local name="$1" root="$2" needle="$3" out rc
  shift 3
  out="$(run "$root" "$@")"
  rc=$?
  if [ "$rc" -eq 1 ] && grep -qF "$needle" <<<"$out"; then
    ok "$name"
  else
    bad "$name" "rc=$rc out=$out"
  fi
}

expect_rc2() { # name root extra-env...
  local name="$1" root="$2" out rc
  shift 2
  out="$(run "$root" "$@")"
  rc=$?
  if [ "$rc" -eq 2 ]; then ok "$name"; else bad "$name" "rc=$rc out=$out"; fi
}

commit() {
  git -C "$1" add -A &&
    git -C "$1" -c user.name=t -c user.email=t@t -c commit.gpgsign=false -c tag.gpgsign=false commit -q -m "$2"
}

# --- fixture repo: root api.go declares one exported symbol ------------------
r="$WORK/repo"
mkdir -p "$r"
git -C "$r" init -q
cat >"$r/api.go" <<'EOF'
package cqrshtmx

// Exists answers every request.
func Exists() {}
EOF
commit "$r" "first"

full_features() {
  cat >"$r/FEATURES.md" <<'EOF'
# FEATURES

| Feature | Status | Notes                                         |
| ------- | ------ | --------------------------------------------- |
| Exists  | 🟢     | `cqrshtmx.Exists` answers every request.      |
| Gone    | 🔴     | hand `htmx.Target` the `cqrshtmx.Gone` handle |

Belt and braces: `cqrshtmx.Gone` also shows up in prose.
EOF
}

clean_features() {
  cat >"$r/FEATURES.md" <<'EOF'
# FEATURES

| Feature | Status | Notes                                    |
| ------- | ------ | ---------------------------------------- |
| Exists  | 🟢     | `cqrshtmx.Exists` answers every request. |
EOF
}

bridge_features() {
  cat >"$r/FEATURES.md" <<'EOF'
# FEATURES

| Feature | Status | Notes                                    |
| ------- | ------ | ---------------------------------------- |
| Exists  | 🟢     | `cqrshtmx.Exists` answers every request. |
| Bridge  | 🟢     | hand `htmx.Target` the region            |
EOF
}

prose_features() {
  cat >"$r/FEATURES.md" <<'EOF'
# FEATURES

| Feature | Status | Notes                                    |
| ------- | ------ | ---------------------------------------- |
| Exists  | 🟢     | `cqrshtmx.Exists` answers every request. |

Belt and braces: `cqrshtmx.Gone` also shows up in prose.
EOF
}

noroot_features() {
  cat >"$r/FEATURES.md" <<'EOF'
# FEATURES

| Feature | Status | Notes                         |
| ------- | ------ | ----------------------------- |
| Bridge  | 🟢     | hand `htmx.Target` the region |
EOF
}

# --- 1. all named symbols exist ----------------------------------------------
clean_features "$r"
expect_pass "a table naming only existing symbols passes" "$r"

# --- 2. an unknown symbol fails ----------------------------------------------
full_features "$r"
expect_fail "an unknown symbol fails, naming it and its FEATURES line" \
  "$r" "FEATURES.md:6: cqrshtmx.Gone does not exist in the root package"

# --- 3. a non-root mention in a row is ignored -------------------------------
bridge_features "$r"
expect_pass "a non-root mention (htmx.Target) in a row is ignored" "$r"

# --- 4. a prose mention outside tables is ignored ----------------------------
prose_features "$r"
expect_pass "a prose mention outside tables is ignored" "$r"

# --- 5. no cqrshtmx. mention in any table row exits 2 ------------------------
noroot_features "$r"
expect_rc2 "a FEATURES without any cqrshtmx. mention in tables exits 2" "$r"

# --- 6. a missing FEATURES.md exits 2 ----------------------------------------
rm -f "$r/FEATURES.md"
expect_rc2 "a missing FEATURES.md exits 2" "$r"

# --- 7. FEATURES_CLAIM_SYMBOLS widens the candidate set ----------------------
clean_features "$r"
expect_fail "an env-listed symbol no row names still fails" \
  "$r" "cqrshtmx.Gone does not exist in the root package" FEATURES_CLAIM_SYMBOLS=Gone

echo
if [ "$fail" -eq 0 ]; then
  echo "✓ check-features-claims self-test: $pass/$pass cases passed"
  exit 0
fi
echo "✗ check-features-claims self-test: $fail case(s) failed ($pass passed)" >&2
exit 1
