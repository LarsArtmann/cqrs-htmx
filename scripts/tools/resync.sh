#!/usr/bin/env bash
# resync.sh — fast-forward a private dev worktree onto the shared tree's
# current HEAD without losing the worktree's uncommitted work.
#
# WHY: the auto-commit daemon (gotcha 73) advances the shared tree while a
# private worktree holds in-flight edits. Paths whose worktree content
# already equals the shared HEAD (landed) are dropped locally and return
# with the fast-forward; anything else is stashed around the merge and
# restored after it — staged renames included (parsed from porcelain -z, so
# the old->new pair never becomes one bogus pathspec). Never lose work: on
# any doubt exit 1 and leave a safety/<stamp>-tracked.patch backup.
#
# Usage: scripts/tools/resync.sh <worktree> [shared-tree]
# Env: RESYNC_WORKTREE <dir>  worktree path, alternative to argument 1
#      RESYNC_SHARED <dir>    shared tree, alternative to argument 2
#                             (default: this repository's root)
# Exit: 0 resynced · 1 resync failed, work preserved (stash entry and/or
#       safety/<stamp>-tracked.patch) · 2 misuse (missing args, or the dirs
#       are not worktrees of the same repository)
set -uo pipefail

usage() {
  echo "usage: resync.sh <worktree> [shared-tree]" >&2
  echo "  env: RESYNC_WORKTREE, RESYNC_SHARED (shared defaults to the repo root)" >&2
  exit 2
}

die() {
  echo "resync: $*" >&2
  exit 1
}

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
WT="${1:-${RESYNC_WORKTREE:-}}"
SHARED="${2:-${RESYNC_SHARED:-$REPO_ROOT}}"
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
[ "$(common_dir "$WT")" = "$(common_dir "$SHARED")" ] || usage
[ "$(realpath "$WT")" != "$(realpath "$SHARED")" ] || usage

cd "$WT" || usage
target="$(git -C "$SHARED" rev-parse HEAD)"

# Safety first, exactly where the original writes it: the worktree's
# uncommitted tracked state as a binary patch, BEFORE anything moves.
stamp="$(date +%Y%m%d-%H%M%S)"
safety="$SHARED/safety"
mkdir -p "$safety" || die "cannot create $safety"
backup="$safety/${stamp}-tracked.patch"
git diff --binary HEAD >"$backup" || die "cannot write safety backup $backup"
echo "before: HEAD $(git rev-parse --short HEAD)  shared $(git -C "$SHARED" rev-parse --short HEAD)"

# Classify one dirty path. Landed paths (worktree content already equals the
# shared HEAD) are dropped locally and return with the fast-forward; a path
# that is new at HEAD must be unstaged before it is trashed (the live lesson
# from the 2026-11-28 session: trashing a staged new file lost it).
pending=()
classify() {
  local p="$1"
  if git cat-file -e "${target}:${p}" 2>/dev/null && git diff --quiet "$target" -- "$p"; then
    if git cat-file -e "HEAD:${p}" 2>/dev/null; then
      git restore --staged --worktree -- "$p"
    else
      git restore --staged -- "$p" 2>/dev/null
      rm -- "$p"
    fi
  else
    pending+=("$p")
  fi
}

# porcelain -z: NUL-separated records, and a rename/copy is TWO records (the
# new path, then the original). The original cut columns 4-, which turned
# `old -> new` into one bogus pathspec and lost staged renames.
while IFS= read -r -d '' rec; do
  xy="${rec:0:2}"
  p="${rec:3}"
  case "$xy" in
  R* | C*)
    orig=""
    IFS= read -r -d '' orig || true
    if [ -n "$orig" ]; then
      classify "$orig"
    fi
    classify "$p"
    ;;
  *)
    classify "$p"
    ;;
  esac
done < <(git status --porcelain=v1 -z --untracked-files=all)

stashed=0
if [ "${#pending[@]}" -gt 0 ]; then
  # No pathspec: after classify() restored every landed path, the remaining
  # dirty state IS the pending work. A pathspec stash cannot capture a
  # staged deletion whose path is already gone from index and worktree
  # (the old side of a staged rename) — it fails with "did not match any
  # files", which lost exactly the rename case.
  if git stash push --include-untracked -m "resync ${stamp}"; then
    stashed=1
  else
    echo "resync: could not stash the pending paths; worktree left untouched." >&2
    die "stash failed; safety backup: $backup"
  fi
fi

if ! git merge --ff-only "$target"; then
  echo "resync: cannot fast-forward to the shared HEAD; restoring the worktree as it was." >&2
  if [ "$stashed" -eq 1 ]; then
    if ! git stash pop --index; then
      echo "resync: pending work stays in the stash entry." >&2
    fi
  fi
  die "not fast-forwardable; safety backup: $backup"
fi

if [ "$stashed" -eq 1 ]; then
  if ! git stash pop --index; then
    echo "resync: fast-forwarded, but the pending work did not re-apply cleanly." >&2
    die "the stash entry was kept; safety backup: $backup"
  fi
fi

echo "after: HEAD $(git rev-parse --short HEAD)"
git status --short
