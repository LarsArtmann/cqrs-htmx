#!/usr/bin/env bash
# hermetic-tests.sh — run ONE Go module's test suite hermetically:
# GOWORK=off (the module stands alone, never the ambient go.work),
# GOEXPERIMENT=jsonv2 (the repo-wide encoding experiment) and -count=1
# (no cached verdicts), with the repository's Go cache guard applied.
#
# WHY: a per-module suite that inherits the ambient go.work can pass on
# sibling modules it must not even see, and a cached `ok` can hide a fresh
# regression; the scratch helper that carried the 2026-11-28 session's
# per-module verdicts is promoted here so it survives the session and is
# linted by shellcheck, self-tested and reusable.
#
# Usage: scripts/tools/hermetic-tests.sh <module-dir>
# Exit: 0 tests passed · 1 tests failed or go itself failed · 2 misuse
#       (missing argument, or <module-dir> has no go.mod)
set -uo pipefail

usage() {
  echo "usage: hermetic-tests.sh <module-dir>" >&2
  exit 2
}

[ $# -ge 1 ] || usage
MOD="$1"
[ -d "$MOD" ] || usage
[ -f "$MOD/go.mod" ] || usage

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
CACHE_ENV="$REPO_ROOT/scripts/lib/go-cache-env.sh"
if [ -f "$CACHE_ENV" ]; then
  # The shared guard keeps the Go build caches writable and the disk sized
  # (AGENTS.md); it exports GOCACHE etc. and fails loudly on a dying disk.
  # shellcheck disable=SC1090
  source "$CACHE_ENV" || true
fi

start="$(date +%s)"
cd "$MOD" || exit 2
echo "hermetic-tests: GOWORK=off GOEXPERIMENT=jsonv2 go test ./... -count=1 (in $MOD)"
GOWORK=off GOEXPERIMENT=jsonv2 go test ./... -count=1
rc=$?
secs="$(($(date +%s) - start))"
if [ "$rc" -eq 0 ]; then
  echo "hermetic-tests: ok $MOD ${secs}s"
  exit 0
fi
echo "hermetic-tests: FAIL rc=$rc $MOD ${secs}s" >&2
exit 1
