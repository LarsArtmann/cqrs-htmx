#!/usr/bin/env bash
# test-check-readme-unreleased.sh — fixture self-test for check-readme-unreleased.sh.
#
# Fixture: a real git repo under the mktemp dir with a root api.go, a
# README.md, a first commit tagged v1.0.0 and a second commit that adds a new
# exported symbol (New), so "declared at the tag" and "declared at HEAD only"
# differ by construction. A newer tag v2.0.0 is cut on that second commit
# part-way through, and a second, tagless repo covers the no-tag case.
#
# Cases:
#   1. a bullet naming a symbol present at the tag passes
#   2. a bullet naming a symbol that exists only after the tag, no marker:
#      fails and the finding names the symbol and the tag
#   3. the same bullet containing the word "unreleased" passes
#   4. a bullet naming cqrshtmx.NoSuchThing (declared nowhere) fails, naming it
#   5. a bare backticked word declared nowhere (HTMX) is ignored: passes
#   6. README_UNRELEASED_TAG pinned to the newer tag: the formerly
#      unreleased symbol passes
#   7. a README without the "## What you get" heading exits 2
#   8. a repo without any tag exits 2
#   9. a mention of another package's symbol (htmx.Target) is ignored
#  10. README_UNRELEASED_SYMBOLS adds a candidate the backtick regex misses
#      (a `New()` call span): the unmarked bullet fails, naming the symbol
#
# Usage: bash scripts/selftests/test-check-readme-unreleased.sh
set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
TOOL="$SCRIPT_DIR/../checks/check-readme-unreleased.sh"

WORK=$(mktemp -d /tmp/test-readme-unreleased-XXXXXX)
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
  env README_UNRELEASED_ROOT="$root" "$@" bash "$TOOL" 2>&1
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
    git -C "$1" -c user.name=t -c user.email=t@t -c commit.gpgsign=false commit -q -m "$2"
}

# The developer's global git config sets tag.gpgsign=true (annotated signed
# tags, editor required); fixture tags must stay lightweight and editor-free.
tag_fix() {
  git -C "$1" -c tag.gpgsign=false tag "$2"
}

stable_readme() {
  cat >"$1/README.md" <<'EOF'
# cqrs-htmx

## What you get

- **Stable** — `Old` answers every request

## Install

go get example.com/cqrs-htmx
EOF
}

# --- fixture repo: v1.0.0 ships Old; HEAD adds New --------------------------
r="$WORK/tagged"
mkdir -p "$r"
git -C "$r" init -q
cat >"$r/api.go" <<'EOF'
package cqrshtmx

// Old has shipped since the first tag.
func Old() {}
EOF
stable_readme "$r"
commit "$r" "first"
tag_fix "$r" v1.0.0
cat >"$r/api.go" <<'EOF'
package cqrshtmx

// Old has shipped since the first tag.
func Old() {}

// New lands after v1.0.0.
func New() {}
EOF
commit "$r" "second"

seam_readme() { # $1 = extra bullet text
  cat >"$r/README.md" <<EOF
# cqrs-htmx

## What you get

- **Stable** — \`Old\` answers every request
- **Seam** — the new \`New\` helper fills the gap$1

## Install

go get example.com/cqrs-htmx
EOF
}

# --- 1. tag-shipped symbol passes -------------------------------------------
stable_readme "$r"
expect_pass "a bullet naming a symbol present at the tag passes" "$r"

# --- 2. HEAD-only symbol without a marker fails -----------------------------
seam_readme ""
expect_fail "a HEAD-only symbol without a marker fails, naming symbol and tag" \
  "$r" "New is not in the newest tag v1.0.0"

# --- 3. the same bullet marked unreleased passes ----------------------------
seam_readme " (unreleased)"
expect_pass "the same bullet containing the word unreleased passes" "$r"

# --- 4. a cqrshtmx-qualified mention declared nowhere is a lie ---------------
cat >"$r/README.md" <<'EOF'
# cqrs-htmx

## What you get

- **Stable** — `Old` answers every request
- **Lie** — use `cqrshtmx.NoSuchThing` today

## Install

go get example.com/cqrs-htmx
EOF
expect_fail "a cqrshtmx.NoSuchThing mention declared nowhere fails, naming it" \
  "$r" "cqrshtmx.NoSuchThing"

# --- 5. a bare backticked word declared nowhere is ignored ------------------
cat >"$r/README.md" <<'EOF'
# cqrs-htmx

## What you get

- **Stable** — `Old` answers every request
- **Casing** — `HTMX` all the way down

## Install

go get example.com/cqrs-htmx
EOF
expect_pass "a bare backticked word declared nowhere is ignored" "$r"

# --- 10. README_UNRELEASED_SYMBOLS widens the candidate set -----------------
cat >"$r/README.md" <<'EOF'
# cqrs-htmx

## What you get

- **Stable** — `Old` answers every request
- **Seam** — call `New()` early

## Install

go get example.com/cqrs-htmx
EOF
expect_fail "an env-listed symbol the backtick regex misses still fails" \
  "$r" "New is not in the newest tag v1.0.0" README_UNRELEASED_TAG=v1.0.0 README_UNRELEASED_SYMBOLS=New

# --- 6. README_UNRELEASED_TAG pinned to the newer tag -----------------------
tag_fix "$r" v2.0.0
seam_readme ""
expect_pass "README_UNRELEASED_TAG pinned to the newer tag passes" "$r" README_UNRELEASED_TAG=v2.0.0

# --- 7. README without the section exits 2 ----------------------------------
printf '# cqrs-htmx\n\nNo promises here.\n' >"$r/README.md"
expect_rc2 "a README without the What you get heading exits 2" "$r"

# --- 8. a repo without any tag exits 2 --------------------------------------
r2="$WORK/untagged"
mkdir -p "$r2"
git -C "$r2" init -q
printf 'package cqrshtmx\n\nfunc Old() {}\n\nfunc New() {}\n' >"$r2/api.go"
stable_readme "$r2"
commit "$r2" "first"
expect_rc2 "a repo without any tag exits 2" "$r2"

# --- 9. another package's symbol is ignored ---------------------------------
cat >"$r/README.md" <<'EOF'
# cqrs-htmx

## What you get

- **Stable** — `Old` answers every request
- **Bridge** — hand `htmx.Target` the region

## Install

go get example.com/cqrs-htmx
EOF
expect_pass "a mention of another package's symbol is ignored" "$r"

echo
if [ "$fail" -eq 0 ]; then
  echo "✓ check-readme-unreleased self-test: $pass/$pass cases passed"
  exit 0
fi
echo "✗ check-readme-unreleased self-test: $fail case(s) failed ($pass passed)" >&2
exit 1
