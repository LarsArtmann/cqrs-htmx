#!/usr/bin/env bash
# test-landing-helpers.sh — fixture self-test for scripts/tools/land.sh,
# resync.sh and hermetic-tests.sh.
#
# Builds working copies of one fixture repository under a throwaway mktemp
# dir — `shared` (a clone) and `wt` (a real `git worktree add` of the SAME
# repository) — and exercises the landing protocol end to end. Nothing
# outside the mktemp dir is touched: the real worktree stays clean and no
# safety/ directory appears in it.
#
# Cases:
#   1. land: one new untracked file plus one modified tracked file land on shared
#   2. land: a file staged as new in wt lands too
#   3. land: a staged rename (git mv a b) lands as a rename
#   4. land: a conflicting patch is REJECTED and shared stays byte-identical
#      (status --porcelain, diff, diff --cached and file hashes all unchanged)
#   5. resync: shared moved one commit ahead; wt reaches the new HEAD with its
#      uncommitted edit intact
#   6. resync: a staged rename in wt survives the resync
#   7. hermetic-tests: a tiny fixture Go module exits 0 and prints go test output
#   8. each helper without its required argument exits 2 with a usage line
#
# Usage: bash scripts/selftests/test-landing-helpers.sh
# Env: LAND_HELPERS_DIR <dir>  run another copy of the three helpers
#                              (sabotage checks); default: scripts/tools
# Exit: 0 = all cases pass, 1 = at least one case fails
set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
HELPERS="${LAND_HELPERS_DIR:-$SCRIPT_DIR/../tools}"
LAND="$HELPERS/land.sh"
RESYNC="$HELPERS/resync.sh"
HERMETIC="$HELPERS/hermetic-tests.sh"

for helper in "$LAND" "$RESYNC" "$HERMETIC"; do
  [ -f "$helper" ] || {
    echo "test-landing-helpers: missing helper: $helper" >&2
    exit 2
  }
done

# Hermetic git: no user/system config (gpg signing, default-branch surprises).
export GIT_CONFIG_GLOBAL=/dev/null
export GIT_CONFIG_SYSTEM=/dev/null

WORK="$(mktemp -d /tmp/test-landing-helpers-XXXXXX)"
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

# One fixture repository, two working copies of it: `shared` (clone, branch
# master) and `wt` (git worktree add, branch dev) — the shape the helpers
# require: two worktrees of the SAME repository.
make_fixture() {
  local root="$1"
  git init -q -b master "$root/seed"
  git -C "$root/seed" config user.name t
  git -C "$root/seed" config user.email t@t
  git -C "$root/seed" config commit.gpgsign false
  printf 'alpha\n' >"$root/seed/a.txt"
  printf 'bravo\n' >"$root/seed/b.txt"
  mkdir -p "$root/seed/dir"
  printf 'charlie\n' >"$root/seed/dir/c.txt"
  git -C "$root/seed" add -A
  git -C "$root/seed" commit -q -m seed
  git clone -q "$root/seed" "$root/shared"
  git -C "$root/shared" config user.name t
  git -C "$root/shared" config user.email t@t
  git -C "$root/shared" config commit.gpgsign false
  git -C "$root/shared" worktree add -q -b dev "$root/wt"
  git -C "$root/wt" config user.name t
  git -C "$root/wt" config user.email t@t
  git -C "$root/wt" config commit.gpgsign false
}

# Everything that must be unchanged after a REJECTED land: porcelain status,
# unstaged diff, staged diff, and the hash of every worktree file.
shared_snapshot() {
  local dir="$1"
  git -C "$dir" status --porcelain
  git -C "$dir" diff
  git -C "$dir" diff --cached
  find "$dir" -path "$dir/.git" -prune -o -type f -print0 |
    sort -z |
    xargs -0 -r sha256sum
}

echo ""
echo "=== landing helpers self-test (helpers: $HELPERS) ==="
echo ""

# --- case 1: new untracked file + modified tracked file land ----------------
W1="$WORK/case1"
make_fixture "$W1"
printf 'brand new file\n' >"$W1/wt/new.txt"
printf 'alpha\nedited in wt\n' >"$W1/wt/a.txt"
out="$(bash "$LAND" "$W1/wt" "$W1/shared" 2>&1)"
rc=$?
st="$(git -C "$W1/shared" status --short)"
if [ "$rc" -eq 0 ] &&
  grep -q 'new.txt' <<<"$st" &&
  grep -q 'a.txt' <<<"$st" &&
  grep -qs 'brand new file' "$W1/shared/new.txt" &&
  grep -qs 'edited in wt' "$W1/shared/a.txt"; then
  ok "1 land: new untracked + modified tracked land on shared"
else
  bad "1 land: new untracked + modified tracked land on shared" "rc=$rc status: $st out: $out"
fi

# --- case 2: a file staged as new in wt lands too ---------------------------
W2="$WORK/case2"
make_fixture "$W2"
printf 'staged new content\n' >"$W2/wt/staged.txt"
git -C "$W2/wt" add staged.txt
out="$(bash "$LAND" "$W2/wt" "$W2/shared" 2>&1)"
rc=$?
st="$(git -C "$W2/shared" status --short)"
if [ "$rc" -eq 0 ] &&
  grep -q 'staged.txt' <<<"$st" &&
  grep -qs 'staged new content' "$W2/shared/staged.txt"; then
  ok "2 land: staged-new file lands on shared"
else
  bad "2 land: staged-new file lands on shared" "rc=$rc status: $st out: $out"
fi

# --- case 3: a staged rename lands as a rename ------------------------------
W3="$WORK/case3"
make_fixture "$W3"
git -C "$W3/wt" mv a.txt renamed.txt
out="$(bash "$LAND" "$W3/wt" "$W3/shared" 2>&1)"
rc=$?
st="$(git -C "$W3/shared" status --short)"
if [ "$rc" -eq 0 ] &&
  [ -f "$W3/shared/renamed.txt" ] &&
  [ ! -e "$W3/shared/a.txt" ] &&
  grep -q '^R' <<<"$st"; then
  ok "3 land: staged rename lands as a rename"
else
  bad "3 land: staged rename lands as a rename" "rc=$rc status: $st out: $out"
fi

# --- case 4: conflicting patch rejected; shared byte-identical --------------
W4="$WORK/case4"
make_fixture "$W4"
printf 'alpha wt version\n' >"$W4/wt/a.txt"
printf 'alpha shared version\n' >"$W4/shared/a.txt"
git -C "$W4/shared" commit -q -am "daemon changed the same line differently"
before="$(shared_snapshot "$W4/shared")"
out="$(bash "$LAND" "$W4/wt" "$W4/shared" 2>&1)"
rc=$?
after="$(shared_snapshot "$W4/shared")"
if [ "$rc" -eq 1 ] &&
  grep -q 'REJECTED' <<<"$out" &&
  [ "$before" = "$after" ]; then
  ok "4 land: conflicting patch rejected, shared byte-identical"
else
  bad "4 land: conflicting patch rejected, shared byte-identical" "rc=$rc out: $out"
fi

# --- case 5: resync onto a moved shared HEAD keeps the uncommitted edit -----
W5="$WORK/case5"
make_fixture "$W5"
printf 'delta\n' >"$W5/shared/moved.txt"
git -C "$W5/shared" add moved.txt
git -C "$W5/shared" commit -q -m "daemon moved the branch"
printf 'alpha\nwt edit kept\n' >"$W5/wt/a.txt"
out="$(bash "$RESYNC" "$W5/wt" "$W5/shared" 2>&1)"
rc=$?
wt_head="$(git -C "$W5/wt" rev-parse HEAD)"
sh_head="$(git -C "$W5/shared" rev-parse HEAD)"
if [ "$rc" -eq 0 ] &&
  [ "$wt_head" = "$sh_head" ] &&
  grep -q 'wt edit kept' "$W5/wt/a.txt" &&
  grep -q 'alpha' "$W5/wt/a.txt" &&
  [ -f "$W5/wt/moved.txt" ]; then
  ok "5 resync: wt at new HEAD, uncommitted edit intact"
else
  bad "5 resync: wt at new HEAD, uncommitted edit intact" "rc=$rc out: $out"
fi

# --- case 6: a staged rename in wt survives the resync ----------------------
W6="$WORK/case6"
make_fixture "$W6"
git -C "$W6/wt" mv a.txt renamed.txt
printf 'delta\n' >"$W6/shared/moved.txt"
git -C "$W6/shared" add moved.txt
git -C "$W6/shared" commit -q -m "daemon moved the branch"
out="$(bash "$RESYNC" "$W6/wt" "$W6/shared" 2>&1)"
rc=$?
wt_head="$(git -C "$W6/wt" rev-parse HEAD)"
sh_head="$(git -C "$W6/shared" rev-parse HEAD)"
st="$(git -C "$W6/wt" status --porcelain)"
if [ "$rc" -eq 0 ] &&
  [ "$wt_head" = "$sh_head" ] &&
  [ -f "$W6/wt/renamed.txt" ] &&
  [ ! -e "$W6/wt/a.txt" ] &&
  grep -q '^R' <<<"$st"; then
  ok "6 resync: staged rename survives"
else
  bad "6 resync: staged rename survives" "rc=$rc status: $st out: $out"
fi

# --- case 7: hermetic-tests on a tiny fixture Go module ---------------------
MOD="$WORK/tiny-mod"
mkdir -p "$MOD"
printf 'module example.com/tiny\n\ngo 1.27\n' >"$MOD/go.mod"
cat >"$MOD/tiny_test.go" <<'EOF'
package tiny

import "testing"

func TestTiny(t *testing.T) {
	if 1+1 != 2 {
		t.Fatal("broken math")
	}
}
EOF
out="$(bash "$HERMETIC" "$MOD" 2>&1)"
rc=$?
if [ "$rc" -eq 0 ] && grep -q '^ok' <<<"$out"; then
  ok "7 hermetic-tests: fixture module passes, prints go test output"
else
  bad "7 hermetic-tests: fixture module passes, prints go test output" "rc=$rc out: $out"
fi

# --- case 8: each helper without its required argument exits 2 --------------
no_args_exits_2() {
  local script="$1" out8 rc8
  out8="$(bash "$script" 2>&1)"
  rc8=$?
  [ "$rc8" -eq 2 ] && grep -q 'usage' <<<"$out8"
}
if no_args_exits_2 "$LAND" &&
  no_args_exits_2 "$RESYNC" &&
  no_args_exits_2 "$HERMETIC"; then
  ok "8 missing required argument exits 2 with usage line"
else
  bad "8 missing required argument exits 2 with usage line" "one helper misbehaved"
fi

echo ""
if [ "$fail" -eq 0 ]; then
  echo "✓ landing-helpers self-test: $pass/$pass cases passed"
  exit 0
fi
echo "✗ landing-helpers self-test: $fail case(s) failed ($pass passed)" >&2
exit 1
