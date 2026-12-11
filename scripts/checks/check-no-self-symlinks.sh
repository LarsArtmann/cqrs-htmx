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
# Rule: a symlink whose resolved target is its own directory or anywhere
# inside it is a cycle — never a valid state. Symlinks pointing OUTSIDE the
# scan root (the `.crush` mountpoint link, nix `result` store paths) are fine,
# as are sibling links. node_modules (pnpm's internal link forest) is
# excluded from the walk because its links resolve within the forest by
# design and a scan there is a waste of the gate's budget.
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

if [ "$MODE" = index ]; then
  # Staged symlinks: git ls-files -s prints mode 120000 for symlinks.
  violations=0
  while IFS= read -r -d '' link; do
    target="$(git -C "$ROOT" cat-file blob ":$link" 2>/dev/null)" || continue
    resolved="$(readlink -m "$ROOT/$link" >/dev/null 2>&1 && readlink -f "$ROOT/$link" 2>/dev/null || true)"
    # In index mode the working-tree link may be gone; resolve the target the
    # commit would carry against the repo root instead.
    case "$target" in
      "$link" | "$link/"* | ./"$link" | ./"$link"/* | "$ROOT/$link" | "$ROOT/$link"/*)
        echo "✗ no-self-symlinks: staged cycle: $link -> $target" >&2
        violations=$((violations + 1))
        ;;
    esac
    # An absolute target that resolves back under the link's own directory is
    # the committed 2026-12-08 class; the working-tree resolve covers it.
    if [ -n "$resolved" ]; then
      link_dir="$(dirname "$ROOT/$link")"
      case "$resolved" in
        "$link_dir" | "$link_dir"/*)
          echo "✗ no-self-symlinks: staged cycle: $link -> $target" >&2
          violations=$((violations + 1))
          ;;
      esac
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

# Tree mode: walk the filesystem, judge every symlink by its resolved target.
violations=0
scanned=0
while IFS= read -r -d '' link; do
  scanned=$((scanned + 1))
  resolved="$(readlink -f "$link" 2>/dev/null)" || continue
  [ -z "$resolved" ] && continue
  link_dir="$(dirname "$link")"
  case "$resolved" in
    "$link_dir" | "$link_dir"/*)
      echo "✗ no-self-symlinks: cycle: $link -> $(readlink "$link")" >&2
      violations=$((violations + 1))
      ;;
  esac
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
