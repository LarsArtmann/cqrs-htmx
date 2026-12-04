#!/usr/bin/env bash
# test-dep-footprint.sh — fixture self-test for dep-footprint.sh.
#
# Cases:
#   1. --markdown renders the exact header plus one row per TSV line, input order kept
#   2. an `n/a` closure cell renders as n/a
#   3. --from-tsv without --markdown passes the TSV through unchanged
#   4. --markdown on a fixture repo root (two go.mod files) yields header + two rows
#   5. --from-tsv naming a missing file exits 2
#
# Usage: bash scripts/selftests/test-dep-footprint.sh
# Env: DEP_FOOTPRINT_BIN  run this dep-footprint.sh copy instead of the repo one
set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
TOOL="${DEP_FOOTPRINT_BIN:-$SCRIPT_DIR/../checks/dep-footprint.sh}"

WORK=$(mktemp -d /tmp/test-dep-footprint-XXXXXX)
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

# Canned TSV (full script output, header included) used by cases 1-3.
TSV="$WORK/canned.tsv"
{
  printf 'module\tdirect\tclosure\tgo\n'
  printf 'alpha\t3\t42\t1.27\n'
  printf 'beta\t1\tn/a\t1.24\n'
  printf 'gamma\t0\t7\t1.21\n'
} >"$TSV"

# --- 1. --markdown renders header + one row per TSV line, in input order ----
EXPECTED="$WORK/expected-case1.md"
cat >"$EXPECTED" <<'EOF'
| Module | direct | closure | go floor |
| ------ | ------ | ------- | -------- |
| alpha  | 3      | 42      | 1.27     |
| beta   | 1      | n/a     | 1.24     |
| gamma  | 0      | 7       | 1.21     |
EOF
out="$WORK/case1.out"
rc=0
bash "$TOOL" --from-tsv "$TSV" --markdown >"$out" 2>"$WORK/case1.err" || rc=$?
if [ "$rc" -eq 0 ] && cmp -s "$out" "$EXPECTED"; then
  ok "--markdown renders header plus one row per TSV line in input order"
else
  bad "markdown-render" "rc=$rc (expected byte-identical header+3 rows)"
fi

# --- 2. an n/a closure cell renders as n/a ---------------------------------
NA_TSV="$WORK/na.tsv"
{
  printf 'module\tdirect\tclosure\tgo\n'
  printf 'broken\t2\tn/a\t1.27\n'
} >"$NA_TSV"
out="$WORK/case2.out"
rc=0
bash "$TOOL" --from-tsv "$NA_TSV" --markdown >"$out" 2>"$WORK/case2.err" || rc=$?
if [ "$rc" -eq 0 ] && grep -qx '| broken | 2      | n/a     | 1.27     |' "$out"; then
  ok "n/a closure cell renders as n/a"
else
  bad "na-cell" "rc=$rc (expected '| broken | 2      | n/a     | 1.27     |' row)"
fi

# --- 3. --from-tsv without --markdown passes the TSV through unchanged -----
out="$WORK/case3.out"
rc=0
bash "$TOOL" --from-tsv "$TSV" >"$out" 2>"$WORK/case3.err" || rc=$?
if [ "$rc" -eq 0 ] && cmp -s "$out" "$TSV"; then
  ok "--from-tsv without --markdown passes the TSV through unchanged"
else
  bad "tsv-passthrough" "rc=$rc (expected byte-identical passthrough)"
fi

# --- 4. fixture repo root: --markdown yields header + two rows -------------
ROOT="$WORK/fixture"
mkdir -p "$ROOT/sub"
printf 'module example.com/fixture\n\ngo 1.21\n' >"$ROOT/go.mod"
printf 'module example.com/fixture/sub\n\ngo 1.21\n\nrequire example.com/dep v1.0.0\n' >"$ROOT/sub/go.mod"
out="$WORK/case4.out"
rc=0
bash "$TOOL" "$ROOT" --markdown >"$out" 2>"$WORK/case4.err" || rc=$?
mapfile -t lines <"$out"
if [ "$rc" -eq 0 ] &&
  [ "${#lines[@]}" -eq 4 ] &&
  [ "${lines[0]}" = '| Module | direct | closure | go floor |' ] &&
  [ "${lines[1]}" = '| ------ | ------ | ------- | -------- |' ] &&
  [[ "${lines[2]}" == '| .      | '* ]] &&
  [[ "${lines[3]}" == '| sub    | '* ]]; then
  ok "fixture repo root: header plus two rows"
else
  bad "fixture-root" "rc=$rc lines=${#lines[@]} (expected header + '.' + 'sub' rows)"
fi

# --- 5. --from-tsv naming a missing file exits 2 ---------------------------
out="$WORK/case5.out"
rc=0
bash "$TOOL" --from-tsv "$WORK/does-not-exist.tsv" >"$out" 2>"$WORK/case5.err" || rc=$?
if [ "$rc" -eq 2 ]; then
  ok "--from-tsv naming a missing file exits 2"
else
  bad "missing-tsv" "rc=$rc (expected 2)"
fi

echo
if [ "$fail" -eq 0 ]; then
  echo "✓ dep-footprint self-test: $pass/$pass cases passed"
  exit 0
fi
echo "✗ dep-footprint self-test: $fail case(s) failed ($pass passed)" >&2
exit 1
