#!/usr/bin/env bash
# check-features-claims.sh — every root-package symbol a FEATURES.md table row
# names must exist at HEAD.
#
# WHY: FEATURES.md is the feature contract a reader checks against the code.
# A table row naming `cqrshtmx.Name` that is declared nowhere in the root
# package documents a symbol nobody can import — the same drift class
# check-skill-claims.sh guards for docs, but for the marketing-facing table,
# where a stale name survives reviews precisely because the table looks tidy.
#
# Rule: scope is the table rows (lines starting with `|`). Candidates are
# every `cqrshtmx.Name` mention in those rows (de-duplicated, first-seen
# order) plus the comma-separated bare names in FEATURES_CLAIM_SYMBOLS. Each
# candidate must have a declaration in the root-level non-test *.go files at
# HEAD — the same probe check-skill-claims.sh uses (func/type/const/var,
# standalone or with a receiver, plus the `Name = ...` grouped-decl/sentinel
# form); the sub-modules are excluded (a recursive grep would "resolve"
# cqrshtmx.ErrValidation against usermgmt's sentinel once). Declared
# nowhere: one finding per symbol; exit 1.
#
# Usage: check-features-claims.sh
# Env: FEATURES_CLAIMS_ROOT     override the repository root (fixture self-test)
# Env: FEATURES_CLAIM_SYMBOLS   extra candidate names, comma-separated,
#                               plain identifiers (default empty)
# Exit: 0 all named symbols exist · 1 findings · 2 the scan itself failed (never green)
set -uo pipefail

case "${1:-}" in
'') ;;
*)
  echo "usage: $(basename "$0")" >&2
  exit 2
  ;;
esac

ROOT="${FEATURES_CLAIMS_ROOT:-$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)}"
FEATURES="$ROOT/FEATURES.md"

if [ ! -f "$FEATURES" ]; then
  echo "✗ features-claims: $FEATURES not found — the scan verified nothing (rc=2)" >&2
  exit 2
fi

if [ "$(git -C "$ROOT" rev-parse --is-inside-work-tree 2>/dev/null)" != "true" ]; then
  echo "✗ features-claims: $ROOT is not a git working tree — the scan verified nothing (rc=2)" >&2
  exit 2
fi

if ! git -C "$ROOT" rev-parse --verify --quiet "HEAD^{tree}" >/dev/null; then
  echo "✗ features-claims: HEAD is not a resolvable tree-ish — the scan verified nothing (rc=2)" >&2
  exit 2
fi

# Root-level non-test Go files at HEAD (same root-package scope as
# check-skill-claims.sh).
if ! head_tree="$(git -C "$ROOT" ls-tree --name-only HEAD)"; then
  echo "✗ features-claims: git ls-tree refused on HEAD — the scan verified nothing (rc=2)" >&2
  exit 2
fi
mapfile -t go_files < <(grep -E '\.go$' <<<"$head_tree" | grep -v '_test\.go$' || true)
if [ "${#go_files[@]}" -eq 0 ]; then
  echo "✗ features-claims: no root-level non-test Go files at HEAD in $ROOT — the scan verified nothing (rc=2)" >&2
  exit 2
fi

tree_declares() { # name → 0 declared at HEAD, 1 not
  local name="$1" rc
  local decl_re sent_re mre
  decl_re='(func|type|const|var)[[:space:]]+(\([^)]*\)[[:space:]]+)?'"${name}"'\b'
  sent_re='^[[:space:]]*'"${name}"'([[:space:]]+[A-Za-z0-9_.*]+)?[[:space:]]*=[^=]'
  mre='^func \([^)]*\)[[:space:]]+'"${name}"'\('
  git -C "$ROOT" grep -qE -e "$decl_re" -e "$sent_re" -e "$mre" HEAD -- "${go_files[@]}"
  rc=$?
  if [ "$rc" -ge 2 ]; then
    echo "✗ features-claims: git grep failed on HEAD (rc=$rc) — the scan verified nothing (rc=2)" >&2
    exit 2
  fi
  return "$rc"
}

# Candidates in first-seen order; per-candidate first FEATURES.md line number.
declare -A seen=()
declare -A first_line=()
candidates=()

add_mention() { # name line
  local name="$1" line="$2"
  if [ -z "${seen[$name]+x}" ]; then
    seen["$name"]=1
    candidates+=("$name")
    first_line["$name"]="$line"
  fi
}

mapfile -t feature_lines <"$FEATURES"

table_mentions=0
first_table_line=0
for i in "${!feature_lines[@]}"; do
  line="${feature_lines[i]}"
  [[ "$line" == "|"* ]] || continue
  if [ "$first_table_line" -eq 0 ]; then
    first_table_line=$((i + 1))
  fi
  while IFS= read -r m; do
    table_mentions=$((table_mentions + 1))
    add_mention "${m#cqrshtmx.}" "$((i + 1))"
  done < <(grep -oE 'cqrshtmx\.[A-Z][A-Za-z0-9_]*' <<<"$line" || true)
done

if [ "$table_mentions" -eq 0 ]; then
  echo "✗ features-claims: no cqrshtmx. mention in any FEATURES.md table row — the scan verified nothing (rc=2)" >&2
  exit 2
fi

# Env-listed names become candidates too (a missing mention falls back to the
# first table row's line number for the finding message).
if [ -n "${FEATURES_CLAIM_SYMBOLS:-}" ]; then
  IFS=',' read -r -a env_names <<<"${FEATURES_CLAIM_SYMBOLS:-}"
  for name in "${env_names[@]}"; do
    name="${name#"${name%%[![:space:]]*}"}"
    name="${name%"${name##*[![:space:]]}"}"
    [ -n "$name" ] || continue
    add_mention "$name" "$first_table_line"
  done
fi

findings=()
root_syms=0
for name in "${candidates[@]}"; do
  if tree_declares "$name"; then
    root_syms=$((root_syms + 1))
  else
    findings+=("FEATURES.md:${first_line[$name]}: cqrshtmx.${name} does not exist in the root package")
  fi
done

if [ "${#findings[@]}" -eq 0 ]; then
  printf '✓ features-claims: %d root symbol(s) named by FEATURES rows all exist\n' "$root_syms"
  exit 0
fi

echo "✗ features-claims: ${#findings[@]} root symbol(s) named by FEATURES rows do not exist at HEAD:" >&2
printf '    %s\n' "${findings[@]}" >&2
exit 1
