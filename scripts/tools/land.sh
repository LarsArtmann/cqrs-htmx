#!/usr/bin/env bash
# land.sh — apply a private dev worktree's uncommitted changes onto the
# shared tree as ONE patch: staged, unstaged and untracked (new files)
# alike, staged renames included.
#
# WHY: the auto-commit daemon (gotcha 73) commits anything lying loose in
# the shared tree within minutes, so multi-file work lives in a private
# worktree and returns to the shared tree as a single reviewed patch — the
# daemon only ever sees complete states. The worktree's own index is never
# touched (a throwaway index exports the diff), and the patch is applied
# only if it applies cleanly: on ANY rejection the shared tree stays
# byte-identical to before.
#
# Usage: scripts/tools/land.sh <worktree> <shared-tree>
# Env: LAND_WORKTREE <dir>  worktree path, alternative to argument 1
#      LAND_SHARED <dir>    shared tree, alternative to argument 2
#                           (default: this repository's root)
# Exit: 0 landed · 1 patch rejected, shared tree byte-identical to before ·
#       2 misuse: missing args, the two dirs are not worktrees of the same
#       repository, or the worktree has nothing to land
set -uo pipefail

usage() {
  echo "usage: land.sh <worktree> <shared-tree>" >&2
  echo "  env: LAND_WORKTREE, LAND_SHARED (shared defaults to the repo root)" >&2
  exit 2
}

nothing_to_land() {
  echo "usage: land.sh <worktree> <shared-tree>" >&2
  echo "  land: worktree has no changes (nothing to land)" >&2
  exit 2
}

die() {
  echo "land: $*" >&2
  exit 1
}

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
WT="${1:-${LAND_WORKTREE:-}}"
SHARED="${2:-${LAND_SHARED:-$REPO_ROOT}}"
[ -n "$WT" ] || usage
[ -n "$SHARED" ] || usage

is_worktree() {
  [ -d "$1" ] || return 1
  [ "$(git -C "$1" rev-parse --is-inside-work-tree 2>/dev/null)" = "true" ] || return 1
  git -C "$1" rev-parse --path-format=absolute --git-common-dir >/dev/null 2>&1
}

common_dir() {
  git -C "$1" rev-parse --path-format=absolute --git-common-dir 2>/dev/null
}

is_worktree "$WT" || usage
is_worktree "$SHARED" || usage
# Same repository: both dirs must share one git common dir (realpath'd by
# git), and landing a tree onto itself is a misuse.
[ "$(common_dir "$WT")" = "$(common_dir "$SHARED")" ] || usage
[ "$(realpath "$WT")" != "$(realpath "$SHARED")" ] || usage

changes="$(git -C "$WT" status --porcelain --untracked-files=all)"
[ -n "$changes" ] || nothing_to_land

WORK="$(mktemp -d "${TMPDIR:-/tmp}/land.XXXXXX")"
trap 'rm -rf "$WORK"' EXIT
patch="$WORK/land.patch"
idx="$WORK/index" # throwaway index — the worktree's own index is never touched

# The original's export mechanism, generalized to the whole tree: prime a
# throwaway index from the worktree's HEAD, `git add -A` the worktree into
# it, then `git diff --cached --binary` against HEAD. That captures new
# files and staged renames WITHOUT `git add -N` (intent-to-add makes later
# stashes refuse — the 2026-11-28 lesson) and without dirtying the index.
GIT_INDEX_FILE="$idx" git -C "$WT" read-tree HEAD || die "cannot read worktree HEAD"
GIT_INDEX_FILE="$idx" git -C "$WT" add -A || die "cannot stage worktree state"
GIT_INDEX_FILE="$idx" git -C "$WT" diff --cached --binary HEAD >"$patch" ||
  die "cannot export worktree diff"
[ -s "$patch" ] || nothing_to_land

echo "landing:"
GIT_INDEX_FILE="$idx" git -C "$WT" diff --cached --name-status HEAD

# Reject BEFORE touching anything, so a rejected patch leaves the shared
# tree byte-identical: no partial apply, nothing staged, no backup written.
if ! git -C "$SHARED" apply --index --check "$patch"; then
  echo "land: REJECTED — the patch does not apply onto the shared tree; nothing was changed." >&2
  exit 1
fi

# The patch is known to apply: now snapshot the shared tree's own
# uncommitted state (the original's safety/<stamp>-tracked.patch) before
# the first mutation.
stamp="$(date +%Y%m%d-%H%M%S)"
safety="$SHARED/safety"
mkdir -p "$safety" || die "cannot create $safety"
backup="$safety/${stamp}-tracked.patch"
git -C "$SHARED" diff --binary HEAD >"$backup" || die "cannot write safety backup $backup"

if ! git -C "$SHARED" apply --index "$patch"; then
  echo "land: apply failed after a passing --check (raced change?); rolling back" >&2
  if ! git -C "$SHARED" apply --index --reverse "$patch" >/dev/null 2>&1; then
    echo "land: rollback failed — restore the shared tree from $backup" >&2
  fi
  die "apply failed; safety backup: $backup"
fi

echo "landed on shared tree:"
git -C "$SHARED" status --short
