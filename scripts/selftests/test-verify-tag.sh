#!/usr/bin/env bash
# test-verify-tag.sh — fixture self-test for verify-tag.sh
#
# Runs every guard of verify-tag.sh against a corpus of fixture go.mods
# (scripts/testdata/verify-tag/) inside a throwaway git clone with a local
# bare remote as `origin`. Everything is off-line; --dry-run means the
# corpus cases never create a tag and never need a signing key.
#
# The corpus includes the REAL poisoned go.mod of setup/v4.8.1 — the
# regression anchor for the incident that produced this protocol.
#
# Subject pins (real annotated tags, off-line — a fake gpg program signs,
# nothing is ever pushed):
#   root tag subject    -> "root", never the directory name "." (2026-11-28)
#   nested tag subject  -> the import-path suffix, usermgmt/totp, by
#                          decision 2026-12-04 (no mapping arm, so no second
#                          display-name vocabulary is minted)
#
# Usage: ./scripts/selftests/test-verify-tag.sh
# Exit: 0 = all tests pass, 1 = at least one test fails

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
VERIFY="$SCRIPT_DIR/../tools/verify-tag.sh"
FIXTURES="$SCRIPT_DIR/../testdata/verify-tag"

WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

pass=0
fail=0

echo ""
echo "=== Test Suite: verify-tag.sh (fixture corpus: $FIXTURES) ==="
echo ""

git init --bare -q "$WORK/origin.git"
git clone -q "$WORK/origin.git" "$WORK/repo"
cd "$WORK/repo"
git config user.email fixture@example.com
git config user.name fixture
git config commit.gpgsign false
git config tag.gpgsign false

cp -R "$FIXTURES" ./fixtures
git add fixtures
git commit -q -m fixtures

# Seed the fixture origin with a tag for every cqrs-htmx require in the
# corpus EXCEPT the deliberately-unpublished version, so each poisoned
# fixture fails ONLY the guard it exists to test.
while read -r dep ver; do
  [ -n "$dep" ] || continue
  sub="${dep#github.com/larsartmann/cqrs-htmx}"
  sub="${sub#/}"
  case "$sub" in
  v*) ref="$ver" ;;
  *) ref="${sub%/v*}/$ver" ;;
  esac
  git tag "$ref" HEAD
  git push -q origin "refs/tags/$ref"
  git tag -d "$ref" >/dev/null
done <<EOF
$(cat fixtures/*/go.mod |
  awk '/^\s*github\.com\/larsartmann\/cqrs-htmx\// && $2 != "v4.9.0" {print $1 " " $2}' |
  sort -u)
EOF

expect_accept() { # <name> <moddir> [extra args...]
  local name="$1" moddir="$2"
  shift 2
  local out rc
  set +e
  out="$(bash "$VERIFY" "$moddir" v4.8.0 --dry-run "$@" 2>&1)"
  rc=$?
  set -e
  if [ "$rc" -eq 0 ]; then
    echo "  PASS: $name accepted (exit 0)"
    pass=$((pass + 1))
  else
    echo "  FAIL: $name should be ACCEPTED, got exit $rc:"
    # shellcheck disable=SC2001
    echo "$out" | sed 's/^/        /'
    fail=$((fail + 1))
  fi
}

expect_reject() { # <name> <moddir> <phrase-in-output> [extra args...]
  local name="$1" moddir="$2" phrase="$3"
  shift 3
  local out rc
  set +e
  out="$(bash "$VERIFY" "$moddir" v4.8.0 --dry-run "$@" 2>&1)"
  rc=$?
  set -e
  if [ "$rc" -eq 0 ]; then
    echo "  FAIL: $name should be REJECTED but verify-tag exited 0"
    fail=$((fail + 1))
  elif [[ $out != *"$phrase"* ]]; then
    echo "  FAIL: $name rejected (exit $rc) but for the WRONG reason — output lacks '$phrase':"
    # shellcheck disable=SC2001
    echo "$out" | sed 's/^/        /'
    fail=$((fail + 1))
  else
    echo "  PASS: $name rejected for the right reason ('$phrase')"
    pass=$((pass + 1))
  fi
}

# --- 1. Clean go.mod is accepted -------------------------------------------
expect_accept "clean go.mod" fixtures/clean-go-mod

# --- 2. Family dev-replace (setup/v4.8.1 class) is refused -----------------
expect_reject "family dev-replace" fixtures/family-dev-replace "LOCAL PATHS"

# --- 3. Sibling local replace (systemadapter class, the 2026-08-30 hole) ---
expect_reject "sibling local replace" fixtures/sibling-local-replace "LOCAL PATHS"

# --- 4. --allow-replace-exempt lets the sibling case through ---------------
expect_accept "sibling local replace + --allow-replace-exempt" \
  fixtures/sibling-local-replace --allow-replace-exempt

# --- 5. REGRESSION ANCHOR: the real setup/v4.8.1 poisoned go.mod -----------
expect_reject "REAL setup/v4.8.1 poisoned go.mod" \
  fixtures/real-setup-v4.8.1-poisoned "LOCAL PATHS"

# --- 6. larsartmann pseudo-version require is refused ----------------------
expect_reject "pseudo-version require" fixtures/pseudo-version "pseudo-version"

# --- 7. Unpublished cqrs-htmx require is refused ---------------------------
expect_reject "unpublished require" fixtures/unpublished-require "unpublished"

# --- 8. Version-override replace (target = module + version) passes --------
expect_accept "version-override replace" fixtures/version-override-replace

# --- 9. Missing go directive is refused ------------------------------------
expect_reject "missing go directive" fixtures/missing-go-directive "directive"

# --- 10. Uncommitted module tree is refused --------------------------------
echo "# dirty" >>fixtures/version-override-replace/go.mod
expect_reject "uncommitted module tree" fixtures/version-override-replace "commit"

# --- 11. Pre-existing local tag is refused ---------------------------------
git tag "fixtures/clean-go-mod/v4.8.0" HEAD
expect_reject "pre-existing local tag" fixtures/clean-go-mod "already exists locally"
git tag -d "fixtures/clean-go-mod/v4.8.0" >/dev/null

# --- 12. Usage error exits 2 ------------------------------------------------
set +e
bash "$VERIFY" >/dev/null 2>&1
rc=$?
set -e
if [ "$rc" -eq 2 ]; then
  echo "  PASS: usage error exits 2"
  pass=$((pass + 1))
else
  echo "  FAIL: usage error should exit 2, got $rc"
  fail=$((fail + 1))
fi

# --- Tag-message guard (lib/tag-message-guard.sh) ---------------------------
# shellcheck disable=SC1091
source "$SCRIPT_DIR/../lib/tag-message-guard.sh"
git tag -a guard-ok -m "github.com/larsartmann/cqrs-htmx/v4 v4.8.0" HEAD
if verify_tag_message guard-ok "github.com/larsartmann/cqrs-htmx/v4" "v4.8.0" >/dev/null 2>&1; then
  echo "  PASS: annotated tag with correct subject passes"
  pass=$((pass + 1))
else
  echo "  FAIL: annotated tag with correct subject should pass"
  fail=$((fail + 1))
fi
if verify_tag_message guard-ok "github.com/larsartmann/cqrs-htmx/v4" "v4.9.0" >/dev/null 2>&1; then
  echo "  FAIL: wrong-version subject should be rejected"
  fail=$((fail + 1))
else
  echo "  PASS: wrong-version subject rejected"
  pass=$((pass + 1))
fi
git tag guard-lightweight HEAD
if verify_tag_message guard-lightweight "x" "y" >/dev/null 2>&1; then
  echo "  FAIL: lightweight tag should be rejected"
  fail=$((fail + 1))
else
  echo "  PASS: lightweight tag rejected (not an annotated object)"
  pass=$((pass + 1))
fi

# --- Root tag subjects name the module "root" -------------------------------
# The real path needs a signing key, so the pin is textual: the root module's
# directory name "." must reach neither the tag message nor the guard's
# expectation (the `. v4.19.0` wart).
pin_ok=1
# shellcheck disable=SC2016 # the dollar signs are the literal text being pinned
grep -q 'SUBJECT_MOD="root"' "$VERIFY" || pin_ok=0
# shellcheck disable=SC2016 # the dollar signs are the literal text being pinned
grep -q -- '-m "\$SUBJECT_MOD \$VER"' "$VERIFY" || pin_ok=0
# shellcheck disable=SC2016 # the dollar signs are the literal text being pinned
grep -q 'verify_tag_message "\$TAGNAME" "\$SUBJECT_MOD" "\$VER"' "$VERIFY" || pin_ok=0
# shellcheck disable=SC2016 # the dollar signs are the literal text being pinned
if grep -q -- '-m "\$MOD \$VER"' "$VERIFY"; then pin_ok=0; fi
if [ "$pin_ok" -eq 1 ]; then
  echo "  PASS: root tag subject uses the display name, not the directory"
  pass=$((pass + 1))
else
  echo "  FAIL: verify-tag.sh must build the tag subject from SUBJECT_MOD (root, not .)"
  fail=$((fail + 1))
fi
if verify_tag_message guard-ok "github.com/larsartmann/cqrs-htmx/v4" "v4.8.0" >/dev/null 2>&1 &&
  git tag -a guard-root-subject -m "root v9.9.9" HEAD 2>/dev/null &&
  verify_tag_message guard-root-subject "root" "v9.9.9" >/dev/null 2>&1 &&
  ! verify_tag_message guard-root-subject "." "v9.9.9" >/dev/null 2>&1; then
  echo "  PASS: a 'root <ver>' subject passes the guard and a '. <ver>' one does not"
  pass=$((pass + 1))
else
  echo "  FAIL: the guard should accept 'root <ver>' and reject '. <ver>' for a root tag"
  fail=$((fail + 1))
fi

# --- Nested-module tag subjects keep the import-path suffix -------------------
# No mapping arm exists for the nested modules (usermgmt/totp, webauthn,
# oauth2) BY DECISION (2026-12-04): SUBJECT_MOD stays the module dir, so the
# tag message is the module part of the tag name. This case drives the REAL
# tag path (no --dry-run): a throwaway fake-gpg program signs off-line, and
# the child-env GIT_CONFIG_* override beats any harness-injected gpg.program
# wrapper (env git config outranks repo-local config).
mkdir -p usermgmt/totp
cat >usermgmt/totp/go.mod <<'GOMOD'
module github.com/larsartmann/cqrs-htmx/usermgmt/totp/v4

go 1.26.7
GOMOD
git add usermgmt/totp
git commit -q -m "nested totp module"
cat >"$WORK/fake-gpg" <<'FAKEGPG'
#!/usr/bin/env bash
# fixture-only signer: exit 0, armor on stdout, SIG_CREATED status on fd 2
cat >/dev/null
echo "[GNUPG:] SIG_CREATED " >&2
cat <<'ARMOR'
-----BEGIN PGP SIGNATURE-----

fakesignature
-----END PGP SIGNATURE-----
ARMOR
FAKEGPG
chmod +x "$WORK/fake-gpg"
git config gpg.format openpgp
git config gpg.program "$WORK/fake-gpg"
set +e
nested_out="$(GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=gpg.program \
  GIT_CONFIG_VALUE_0="$WORK/fake-gpg" bash "$VERIFY" usermgmt/totp v4.8.1 2>&1)"
nested_rc=$?
set -e
nested_subject="$(git tag -l --format='%(contents:subject)' usermgmt/totp/v4.8.1)"
if [ "$nested_rc" -eq 0 ] &&
  [ "$(git cat-file -t usermgmt/totp/v4.8.1)" = "tag" ] &&
  [ "$nested_subject" = "usermgmt/totp v4.8.1" ]; then
  echo "  PASS: nested usermgmt/totp tag subject is 'usermgmt/totp v4.8.1'"
  pass=$((pass + 1))
else
  echo "  FAIL: nested usermgmt/totp tag path exit $nested_rc, subject '$nested_subject' — must be exactly 'usermgmt/totp v4.8.1':"
  # shellcheck disable=SC2001
  echo "$nested_out" | sed 's/^/        /'
  fail=$((fail + 1))
fi

echo ""
echo "Results: $pass passed, $fail failed"
echo ""

if [ "$fail" -gt 0 ]; then
  echo "FAIL: $fail test(s) failed."
  exit 1
fi

echo "All $pass tests passed."
