#!/usr/bin/env bash
# test-check-no-self-symlinks.sh — fixture self-test for check-no-self-symlinks.sh.
#
# Each case plants a fixture tree in a throwaway git repo and asserts the
# gate's exit code AND that a violation names the link. Cases 10-11 cover the
# --staged mode against a real index.
set -uo pipefail

GATE="$(cd "$(dirname "${BASH_SOURCE[0]}")/../checks" && pwd)/check-no-self-symlinks.sh"
pass=0
fail=0

indent() {
  local line
  while IFS= read -r line; do
    printf '    %s\n' "$line"
  done
}

new_fixture() {
  local dir
  dir="$(mktemp -d)"
  git -C "$dir" init -q
  git -C "$dir" config user.email t@t
  git -C "$dir" config user.name t
  printf '%s\n' "$dir"
}

expect_rc() {
  local want="$1" desc="$2" _root="$3"
  shift 3
  local out rc
  out="$("$@" 2>&1)"
  rc=$?
  if [ "$rc" -eq "$want" ]; then
    pass=$((pass + 1))
    echo "ok $pass - $desc"
  else
    fail=$((fail + 1))
    echo "FAIL $desc: want rc=$want got rc=$rc" >&2
    echo "$out" | indent >&2
  fi
}

expect_named() {
  local link="$1" desc="$2"
  shift 2
  local out
  out="$("$@" 2>&1)"
  if grep -q -- "$link" <<< "$out"; then
    pass=$((pass + 1))
    echo "ok $pass - $desc"
  else
    fail=$((fail + 1))
    echo "FAIL $desc: output does not name $link:" >&2
    echo "$out" | indent >&2
  fi
}

# 1 — clean tree passes.
f="$(new_fixture)"
mkdir -p "$f/a"
printf 'x\n' > "$f/a/file.txt"
git -C "$f" add -A
expect_rc 0 "clean tree passes" "$f" env SELF_SYMLINKS_ROOT="$f" bash "$GATE"

# 2 — absolute-path self-cycle fails and names the link (the committed class).
f="$(new_fixture)"
mkdir -p "$f/usermgmt"
printf 'x\n' > "$f/usermgmt/f.go"
ln -s "$f/usermgmt" "$f/usermgmt/usermgmt"
expect_rc 1 "absolute self-cycle fails" "$f" env SELF_SYMLINKS_ROOT="$f" bash "$GATE"
expect_named "usermgmt/usermgmt" "absolute self-cycle names the link" env SELF_SYMLINKS_ROOT="$f" bash "$GATE"

# 3 — relative self-cycle (link -> .) fails too.
f="$(new_fixture)"
mkdir -p "$f/adminui"
printf 'x\n' > "$f/adminui/f.go"
ln -s . "$f/adminui/adminui"
expect_rc 1 "relative self-cycle fails" "$f" env SELF_SYMLINKS_ROOT="$f" bash "$GATE"

# 4 — a sibling link passes.
f="$(new_fixture)"
mkdir -p "$f/x" "$f/z"
printf 'x\n' > "$f/z/real.txt"
ln -s ../z "$f/x/y"
git -C "$f" add -A
expect_rc 0 "sibling link passes" "$f" env SELF_SYMLINKS_ROOT="$f" bash "$GATE"

# 5 — a link pointing outside the root passes (the .crush shape).
f="$(new_fixture)"
mkdir -p "$f/m"
outside="$(mktemp -d)"
ln -s "$outside" "$f/m/outside"
expect_rc 0 "outside-target link passes" "$f" env SELF_SYMLINKS_ROOT="$f" bash "$GATE"

# 6 — a dangling link passes (nothing to cycle).
f="$(new_fixture)"
mkdir -p "$f/d"
ln -s "$f/d/nowhere" "$f/d/dangle"
expect_rc 0 "dangling link passes" "$f" env SELF_SYMLINKS_ROOT="$f" bash "$GATE"

# 7 — a cycle under node_modules is excluded.
f="$(new_fixture)"
mkdir -p "$f/node_modules/pkg"
ln -s "$f/node_modules" "$f/node_modules/pkg/self"
expect_rc 0 "node_modules cycle excluded" "$f" env SELF_SYMLINKS_ROOT="$f" bash "$GATE"

# 8 — a cycle under e2e/node_modules is excluded.
f="$(new_fixture)"
mkdir -p "$f/e2e/node_modules/pkg"
ln -s "$f/e2e/node_modules" "$f/e2e/node_modules/pkg/self"
expect_rc 0 "e2e node_modules cycle excluded" "$f" env SELF_SYMLINKS_ROOT="$f" bash "$GATE"

# 9 — a nested cycle (grandparent target) fails.
f="$(new_fixture)"
mkdir -p "$f/a/b"
ln -s "$f/a" "$f/a/b/c"
expect_rc 1 "nested grandparent cycle fails" "$f" env SELF_SYMLINKS_ROOT="$f" bash "$GATE"

# 10 — --staged mode: a staged cycle fails (link still in the working tree).
f="$(new_fixture)"
mkdir -p "$f/usermgmt"
printf 'x\n' > "$f/usermgmt/f.go"
ln -s "$f/usermgmt" "$f/usermgmt/usermgmt"
git -C "$f" add -A
expect_rc 1 "staged mode catches a staged cycle" "$f" env SELF_SYMLINKS_ROOT="$f" bash "$GATE" --staged

# 11 — --staged mode: clean index passes.
f="$(new_fixture)"
mkdir -p "$f/a"
printf 'x\n' > "$f/a/file.txt"
git -C "$f" add -A
expect_rc 0 "staged mode passes on a clean index" "$f" env SELF_SYMLINKS_ROOT="$f" bash "$GATE" --staged

# 12 — a non-git root fails loudly (rc=2, never green).
nongit="$(mktemp -d)"
expect_rc 2 "non-git root is rc=2" "$nongit" env SELF_SYMLINKS_ROOT="$nongit" bash "$GATE"

# 13 — the REAL repo tree passes (regression: the 2026-12-10 removal holds).
real_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
expect_rc 0 "real repo tree passes" "$real_root" bash "$GATE"

echo "----"
echo "pass=$pass fail=$fail"
[ "$fail" -eq 0 ]
