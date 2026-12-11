#!/usr/bin/env bash
# check-no-self-symlinks.sh — refuse a self-referential symlink in the repo tree.
#
# WHY: on 2026-12-08 22:17:35 an unknown tool created `<module>/<module>`
# absolute-path symlinks in five modules (adminui, identity-model, loginpage,
# usermgmt + two submodules), and the auto-commit daemon swept five of them
# into the repo (ee497fb0, the gotcha 63 class). jscpd — and any other scanner
# that follows symlinked directories — died with ELOOP on the infinite
# recursion, and the absolute paths are unportable. Nothing consumes them
# (grep over go/sh/yml/nix/md at removal time).
#
# Rule: a symlink is a CYCLE when its target contains the link — the link's
# own path resolves to inside (or onto) the directory the target names, so
# traversing it re-enters its own subtree. That single predicate catches the
# `<dir>/<dir>` class, `x -> .`, `x -> x`, and grandparent loops, while
# passing sibling links, links to files, links outside the tree, and dangling
# links that name nothing cyclic. node_modules (pnpm's internal link forest)
# is excluded from the walk by design.
#
# Scope: the filesystem under the scan root (catches UNTRACKED links too —
# the daemon commits untracked files, so the untracked state is exactly the
# state that must be caught), or with --staged the INDEX only.
#
# Usage: check-no-self-symlinks.sh [--staged]
#   --staged  scan the index (pre-commit hook: catches a link that was staged
#             and then deleted from the working tree, and does not block on a
#             link the commit would not carry)
#
# Env: SELF_SYMLINKS_ROOT  override the scan root (fixture self-test)
# Exit: 0 no cycles · 1 cycle found · 2 the scan itself failed (never green)
set -uo pipefail

MODE=tree
case "${1:-}" in
'') ;;
--staged) MODE=index ;;
*)
  echo "usage: $(basename "$0") [--staged]" >&2
  exit 2
  ;;
esac

ROOT="${SELF_SYMLINKS_ROOT:-$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)}"

if [ "$(git -C "$ROOT" rev-parse --is-inside-work-tree 2>/dev/null)" != "true" ]; then
  echo "✗ no-self-symlinks: $ROOT is not a git working tree (rc=2)" >&2
  exit 2
fi

# is_cycle <link_path> <raw_target> -> 0 (cycle) | 1 (not)
# Judges the FIRST HOP of the target the way the filesystem will: a relative
# target resolves against the link's own directory; the link's physical path
# is its parent directory plus basename (no traversal of the final
# component, so a loop cannot hide there). Cycle = target contains the link.
is_cycle() {
  local link="$1" raw="$2"
  local link_dir link_abs raw_abs
  link_dir="$(dirname "$link")"
  link_abs="$(cd "$link_dir" 2>/dev/null && pwd)/$(basename "$link")"
  case "$raw" in
    /*) raw_abs="$raw" ;;
    *) raw_abs="$link_dir/$raw" ;;
  esac
  # Normalize . and .. the way the filesystem would (realpath -m needs no
  # existence), so `x -> .` and `x -> ../x` match the containment case.
  raw_abs="$(realpath -m "$raw_abs" 2>/dev/null || echo "$raw_abs")"
  case "$link_abs" in
    "$raw_abs" | "$raw_abs"/*) return 0 ;;
    *) return 1 ;;
  esac
}

violations=0
scanned=0

if [ "$MODE" = index ]; then
  while IFS= read -r -d '' link; do
    scanned=$((scanned + 1))
    raw="$(git -C "$ROOT" cat-file blob ":$link" 2>/dev/null)" || continue
    if is_cycle "$ROOT/$link" "$raw"; then
      echo "✗ no-self-symlinks: staged cycle: $link -> $raw" >&2
      violations=$((violations + 1))
    fi
  done < <(git -C "$ROOT" ls-files -s -z | awk -v RS='\0' '$1 == 120000 {print substr($0, index($0, "\t") + 1)}' | tr '\n' '\0')
  if [ "$violations" -gt 0 ]; then
    echo "  A self-referential symlink is never valid — the 2026-12-08 daemon class (gotcha 86). Trash it." >&2
    exit 1
  fi
  staged="$(git -C "$ROOT" ls-files --cached | wc -l | tr -d ' ')"
  echo "✓ no-self-symlinks: no cycles in $staged staged file(s)"
  exit 0
fi

while IFS= read -r -d '' link; do
  scanned=$((scanned + 1))
  raw="$(readlink "$link" 2>/dev/null)" || continue
  if is_cycle "$link" "$raw"; then
    echo "✗ no-self-symlinks: cycle: $link -> $raw" >&2
    violations=$((violations + 1))
  fi
done < <(find "$ROOT" -type l \
  -not -path "$ROOT/.git/*" \
  -not -path "$ROOT/.git" \
  -not -path "$ROOT/node_modules*" \
  -not -path "$ROOT/e2e/node_modules*" \
  -not -path "$ROOT/.crush" \
  -print0 2>/dev/null)

if [ "$violations" -gt 0 ]; then
  echo "  A self-referential symlink is never valid — the 2026-12-08 daemon class (gotcha 86). Trash it." >&2
  exit 1
fi
echo "✓ no-self-symlinks: no cycles in $scanned symlink(s) under $ROOT"
exit 0
