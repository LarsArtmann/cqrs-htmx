#!/usr/bin/env bash
# check-browser-script-size.sh — the size report for every first-party
# browser script a Go file embeds, with a byte budget that fails the build.
#
# WHY: the browser scripts ship exactly as written — no bundler, no minifier,
# no build step (the decision is recorded under "Client tracking" in
# AGENTS.md) — so the file size IS the download size, and nothing stands
# between a pasted helper and every visitor's bytes. The tracker's 21.8 KB
# turned out to be 40 % comments when the owner asked (2026-11-30); that
# question should have a one-command answer, and growth should take a
# decision instead of going unnoticed.
#
# Rule: the scope is every .js file named by a //go:embed line in a
# non-test Go file (a glob or directory token is expanded), minus the
# vendored upstream bundles (*.min.js). Each is reported with its raw,
# gzip -9 and — when esbuild is on PATH — minified-then-gzipped size (what
# a build step would put on the wire). The RAW size is
# compared against the budget file (path<TAB>max bytes<TAB>note):
#   - over budget             fails
#   - no budget row           fails (a new script needs a number, not a pass)
#   - a row nothing enforces  fails (a stale ceiling hides the next addition)
# The two compressed columns are information only: they vary with the local
# zlib and esbuild builds, the raw size does not.
#
# Usage: check-browser-script-size.sh [--report]
#   --report  print the table and give no verdict (exit 0 on a clean scan)
# Env: SCRIPT_SIZE_ROOT    override the scan root (fixture self-test)
#      SCRIPT_SIZE_BUDGET  override the budget file (fixture self-test)
# Exit: 0 within budget · 1 budget violated · 2 the scan itself failed (never green)
set -uo pipefail

usage() {
  echo "usage: $(basename "$0") [--report]" >&2
}

MODE=gate
case "${1:-}" in
'') ;;
--report)
  MODE=report
  ;;
*)
  usage
  exit 2
  ;;
esac
if [ "$#" -gt 1 ]; then
  usage
  exit 2
fi

ROOT="${SCRIPT_SIZE_ROOT:-$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)}"
BUDGET="${SCRIPT_SIZE_BUDGET:-$ROOT/scripts/checks/browser-script-size.budget}"

if [ "$(git -C "$ROOT" rev-parse --is-inside-work-tree 2>/dev/null)" != "true" ]; then
  echo "✗ browser-script-size: $ROOT is not a git working tree (rc=2)" >&2
  exit 2
fi

if [ ! -f "$BUDGET" ] && [ "$MODE" = gate ]; then
  echo "✗ browser-script-size: budget file $BUDGET is missing (rc=2)" >&2
  exit 2
fi

# embedded_js lists the repo-relative .js/.mjs files that non-test Go files
# embed. Tokens after //go:embed are file names, globs or directories, all
# relative to the Go file; `all:` and quotes are stripped.
embedded_js() {
  local gofile dir absolute
  while IFS= read -r gofile; do
    case "$gofile" in
    *_test.go | */testdata/*) continue ;;
    esac
    dir="${gofile%/*}"
    base="$ROOT/$dir"
    [ "$dir" = "$gofile" ] && base="$ROOT"
    awk '/^\/\/go:embed /{for (i = 2; i <= NF; i++) print $i}' "$ROOT/$gofile" |
      while IFS= read -r token; do
        token="${token#all:}"
        token="${token%\"}"
        token="${token#\"}"
        case "$token" in
        *.js | *.mjs)
          find "$base" -path "$base/$token" -type f 2>/dev/null
          ;;
        *.*) ;;
        *)
          if [ -d "$base/$token" ]; then
            find "$base/$token" -type f \( -name '*.js' -o -name '*.mjs' \) 2>/dev/null
          fi
          ;;
        esac
      done
  done < <(git -C "$ROOT" ls-files -- '*.go') | sort -u | while IFS= read -r absolute; do
    printf '%s\n' "${absolute#"$ROOT/"}"
  done
}

if ! scripts="$(embedded_js)"; then
  echo "✗ browser-script-size: the //go:embed scan failed (rc=2)" >&2
  exit 2
fi

ESBUILD="$(command -v esbuild 2>/dev/null || true)"

minified_of() {
  local out rc
  if [ -z "$ESBUILD" ]; then
    printf '-'
    return
  fi
  out="$("$ESBUILD" --minify --legal-comments=none --target=es2020 --log-level=error <"$1" 2>/dev/null)"
  rc=$?
  if [ "$rc" -ne 0 ]; then
    printf '-'
  else
    printf '%s\n' "$out" | gzip -9 -c | wc -c | tr -d ' '
  fi
}

over=()
unbudgeted=()
stale=()
rows=()
inscope=""
count=0

while IFS= read -r script; do
  [ -z "$script" ] && continue
  case "$script" in
  *.min.js) continue ;;
  esac
  count=$((count + 1))
  inscope+="$script"$'\n'
  raw="$(wc -c <"$ROOT/$script" | tr -d ' ')"
  gzip9="$(gzip -9 -c "$ROOT/$script" | wc -c | tr -d ' ')"
  minified="$(minified_of "$ROOT/$script")"
  ceiling="$(awk -F'\t' -v s="$script" '$1 == s {print $2; exit}' "$BUDGET" 2>/dev/null)"
  rows+=("$(printf '%9s %9s %9s %9s  %s' "$raw" "$gzip9" "$minified" "${ceiling:--}" "$script")")
  if [ "$MODE" = report ]; then
    continue
  fi
  if [ -z "$ceiling" ]; then
    unbudgeted+=("$script")
  elif ! printf '%s' "$ceiling" | grep -Eq '^[0-9]+$'; then
    echo "✗ browser-script-size: budget row for $script has a non-numeric ceiling \"$ceiling\" (rc=2)" >&2
    exit 2
  elif [ "$raw" -gt "$ceiling" ]; then
    over+=("$script: $raw bytes over a budget of $ceiling")
  fi
done <<<"$scripts"

if [ "$MODE" = gate ]; then
  while IFS= read -r budgeted; do
    [ -z "$budgeted" ] && continue
    if ! printf '%s' "$inscope" | grep -qxF "$budgeted"; then
      stale+=("$budgeted")
    fi
  done < <(awk -F'\t' '!/^[[:space:]]*(#|$)/ {print $1}' "$BUDGET")
fi

if [ -z "$ESBUILD" ]; then
  minifier="not on PATH, column omitted"
else
  minifier="$ESBUILD"
fi
echo "browser-script-size: $count embedded first-party script(s) — raw, gzip -9, minified+gzip (esbuild $minifier)"
echo "      raw     gzip  min+gzip    budget  script"
if [ "${#rows[@]}" -gt 0 ]; then
  printf '  %s\n' "${rows[@]}"
fi

[ "$MODE" = report ] && exit 0

if [ "${#over[@]}" -eq 0 ] && [ "${#unbudgeted[@]}" -eq 0 ] && [ "${#stale[@]}" -eq 0 ]; then
  echo "✓ browser-script-size: $count script(s) within budget ($BUDGET)"
  exit 0
fi

echo "✗ browser-script-size: budget violated" >&2
[ "${#over[@]}" -gt 0 ] && printf '    over budget: %s\n' "${over[@]}" >&2
[ "${#unbudgeted[@]}" -gt 0 ] && printf '    no budget row: %s\n' "${unbudgeted[@]}" >&2
[ "${#stale[@]}" -gt 0 ] && printf '    budget row no embedded first-party script uses: %s\n' "${stale[@]}" >&2
echo "  Add a row (path<TAB>max raw bytes<TAB>note) or raise the ceiling in $BUDGET," >&2
echo "  or shrink the script. A row is a decision; keep it next to the change that needs it." >&2
exit 1
