#!/usr/bin/env bash
# dep-footprint.sh — generate the README dependency-footprint table.
#
# Per Go module: direct-require count, module-graph closure size, and the
# go directive. The README table is GENERATED from this script, never
# hand-maintained (the check-root-size precedent) — re-run and paste whenever
# any go.mod changes (release-checklist step; the "The modules" README table
# carries the regeneration note).
#
# Output: TSV on stdout — header row `module<TAB>direct<TAB>closure<TAB>go`,
# one row per go.mod under the repo root, sorted by module directory.
#
# Direct + go directive come from `go mod edit -json` (offline). Closure size
# is the module graph `GOWORK=off go list -m all` line count (module cache;
# first run per module may hit the network for missing sums). Modules whose
# closure cannot be resolved print `n/a` instead of a number and are the
# operator's to investigate — no silent zeros.
#
# Usage: scripts/checks/dep-footprint.sh [repo-root] [--markdown]
#        scripts/checks/dep-footprint.sh --from-tsv <tsv-file> [--markdown]
# Exit: 0 table generated, 1 usage/unrecoverable, 2 --from-tsv file missing.
set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

FROM_TSV=''
MARKDOWN=0
POS_ARGS=()
while [[ $# -gt 0 ]]; do
  case $1 in
  --from-tsv)
    if [[ $# -lt 2 ]]; then
      echo "dep-footprint: --from-tsv requires a file argument" >&2
      exit 1
    fi
    FROM_TSV=$2
    shift 2
    ;;
  --markdown)
    MARKDOWN=1
    shift
    ;;
  *)
    POS_ARGS+=("$1")
    shift
    ;;
  esac
done
if [[ ${#POS_ARGS[@]} -gt 1 ]]; then
  echo "dep-footprint: at most one repo-root argument" >&2
  exit 1
fi
if [[ -n $FROM_TSV && ${#POS_ARGS[@]} -gt 0 ]]; then
  echo "dep-footprint: --from-tsv and [repo-root] are mutually exclusive" >&2
  exit 1
fi

render_markdown() {
  local -a header=(Module direct closure 'go floor')
  local -a widths=() cells=()
  local row i cell line f0 f1 f2 f3
  for i in 0 1 2 3; do
    widths[i]=${#header[i]}
  done
  for row in "$@"; do
    IFS=$'\t' read -r f0 f1 f2 f3 <<<"$row"
    cells=("$f0" "$f1" "$f2" "$f3")
    for i in 0 1 2 3; do
      if ((${#cells[i]} > widths[i])); then
        widths[i]=${#cells[i]}
      fi
    done
  done
  line=''
  for i in 0 1 2 3; do
    printf -v cell '%-*s' "${widths[i]}" "${header[i]}"
    line+="| ${cell} "
  done
  printf '%s\n' "${line}|"
  line=''
  for i in 0 1 2 3; do
    printf -v cell '%*s' "${widths[i]}" ''
    line+="| ${cell// /-} "
  done
  printf '%s\n' "${line}|"
  for row in "$@"; do
    IFS=$'\t' read -r f0 f1 f2 f3 <<<"$row"
    cells=("$f0" "$f1" "$f2" "$f3")
    line=''
    for i in 0 1 2 3; do
      printf -v cell '%-*s' "${widths[i]}" "${cells[i]}"
      line+="| ${cell} "
    done
    printf '%s\n' "${line}|"
  done
}

if [[ -n $FROM_TSV ]]; then
  [[ -f $FROM_TSV ]] || {
    echo "dep-footprint: --from-tsv file not found: $FROM_TSV" >&2
    exit 2
  }
  rows=()
  while IFS= read -r row || [[ -n $row ]]; do
    rows+=("$row")
  done <"$FROM_TSV"
  if ((MARKDOWN)); then
    data=("${rows[@]}")
    if [[ ${data[0]-} == $'module\tdirect\tclosure\tgo' ]]; then
      data=("${data[@]:1}")
    fi
    render_markdown "${data[@]}"
  else
    cat "$FROM_TSV"
  fi
  exit 0
fi

REPO_ROOT="$(cd "${POS_ARGS[0]:-$SCRIPT_DIR/../..}" && pwd)"

command -v go >/dev/null || {
  echo "dep-footprint: go not in PATH" >&2
  exit 1
}
command -v jq >/dev/null || {
  echo "dep-footprint: jq not in PATH" >&2
  exit 1
}
[[ -f "$REPO_ROOT/go.work" || -f "$REPO_ROOT/go.mod" ]] || {
  echo "dep-footprint: $REPO_ROOT is not a Go workspace root" >&2
  exit 1
}

rows=()
while read -r gomod; do
  dir="$(dirname "$gomod")"
  label="${dir#"$REPO_ROOT"/}"
  [[ $label == "$dir" ]] && label="."

  json="$(cd "$dir" && GOWORK=off go mod edit -json 2>/dev/null)" || {
    echo "dep-footprint: go mod edit -json failed in $label" >&2
    continue
  }
  direct="$(printf '%s' "$json" | jq '[.Require[]? | select(.Indirect != true)] | length')"
  gover="$(printf '%s' "$json" | jq -r '.Go // "n/a"')"
  closure="$(cd "$dir" && GOWORK=off go list -m all 2>/dev/null | wc -l | tr -d ' ')"
  if [[ $closure -eq 0 ]]; then
    closure="n/a"
    reason="$(cd "$dir" && GOWORK=off go list -m all 2>&1 >/dev/null | head -1)"
    echo "dep-footprint: closure unresolvable for $label: ${reason:-go list -m all failed}" >&2
  fi

  rows+=("$(printf '%s\t%s\t%s\t%s' "$label" "$direct" "$closure" "$gover")")
done < <(find "$REPO_ROOT" -name go.mod \
  -not -path '*/node_modules/*' \
  -not -path '*/testdata/*' \
  -not -path '*/.git/*' | sort)

if ((MARKDOWN)); then
  render_markdown "${rows[@]}"
else
  printf 'module\tdirect\tclosure\tgo\n'
  for row in "${rows[@]}"; do
    printf '%s\n' "$row"
  done
fi
