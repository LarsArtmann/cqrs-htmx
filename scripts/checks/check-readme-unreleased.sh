#!/usr/bin/env bash
# check-readme-unreleased.sh — the README "What you get" section may only name
# root symbols the newest tag already ships, or bullets marked unreleased.
#
# WHY: `go get` installs the newest root tag, not HEAD, and the section is the
# README's promise of what a consumer gets today. A bullet naming a symbol
# that exists only at HEAD (the props seam and client tracking landed this
# way, ADR-0068) is a promise `go get` cannot deliver until the next root tag
# is cut, so such a bullet must say "unreleased" in so many words.
#
# Rule: candidates are the backticked tokens shaped like exported identifiers
# (`Name`, regex ^[A-Z][A-Za-z0-9_]*$), every `cqrshtmx.Name` mention, and the
# comma-separated names in README_UNRELEASED_SYMBOLS; duplicates collapse to
# the first mention. Each candidate is resolved with git grep against two
# tree-ishes — TAG and HEAD — restricted to the ROOT-level non-test Go files
# of that tree (the same root-package scope as check-skill-claims.sh: a
# recursive grep would leak into the sub-modules). Declared at neither: a
# cqrshtmx-prefixed mention is a lie ("no such symbol at HEAD"), a bare
# backticked word is not a root symbol and is ignored. Declared at both:
# fine. Declared at HEAD only: the bullet the mention belongs to (including
# its continuation lines) must contain the word "unreleased"
# (case-insensitive).
#
# Usage: check-readme-unreleased.sh
# Env: README_UNRELEASED_TAG      tree-ish the claims are checked against
#                                 (default: the newest root semver tag,
#                                 `git tag -l 'v[0-9]*.[0-9]*.[0-9]*' --sort=-v:refname | head -n 1`)
# Env: README_UNRELEASED_ROOT     override the repository root (fixture self-test)
# Env: README_UNRELEASED_SYMBOLS  extra candidate names, comma-separated,
#                                 plain identifiers (default empty)
# Exit: 0 no violations · 1 violations found · 2 the scan itself failed (never green)
set -uo pipefail

case "${1:-}" in
'') ;;
*)
  echo "usage: $(basename "$0")" >&2
  exit 2
  ;;
esac

ROOT="${README_UNRELEASED_ROOT:-$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)}"
README="$ROOT/README.md"

if [ "$(git -C "$ROOT" rev-parse --is-inside-work-tree 2>/dev/null)" != "true" ]; then
  echo "✗ readme-unreleased: $ROOT is not a git working tree — the scan verified nothing (rc=2)" >&2
  exit 2
fi

if [ ! -f "$README" ]; then
  echo "✗ readme-unreleased: $README not found — the scan verified nothing (rc=2)" >&2
  exit 2
fi

mapfile -t readme_lines <"$README"

# The section runs from the `## What you get` heading to the next `## ` heading.
start=-1
end=-1
for i in "${!readme_lines[@]}"; do
  line="${readme_lines[i]}"
  if [ "$start" -lt 0 ]; then
    if [ "$line" = "## What you get" ]; then
      start="$i"
    fi
  elif [ "${line:0:3}" = "## " ]; then
    end="$i"
    break
  fi
done

if [ "$start" -lt 0 ]; then
  echo "✗ readme-unreleased: $README has no '## What you get' section — the scan verified nothing (rc=2)" >&2
  exit 2
fi
if [ "$end" -lt 0 ]; then
  end="${#readme_lines[@]}"
fi

sec=("${readme_lines[@]:$((start + 1)):$((end - start - 1))}")

# TAG selection: override wins, else the newest root semver tag (root tags
# carry no slash; module tags look like usermgmt/v4.20.0).
if [ -n "${README_UNRELEASED_TAG:-}" ]; then
  TAG="$README_UNRELEASED_TAG"
else
  TAG="$(git -C "$ROOT" tag -l 'v[0-9]*.[0-9]*.[0-9]*' --sort=-v:refname | head -n 1)"
fi
if [ -z "$TAG" ]; then
  echo "✗ readme-unreleased: no root semver tag in $ROOT (git tag -l 'v[0-9]*.[0-9]*.[0-9]*' is empty) — the scan verified nothing (rc=2)" >&2
  exit 2
fi
if ! git -C "$ROOT" rev-parse --verify --quiet "${TAG}^{tree}" >/dev/null; then
  echo "✗ readme-unreleased: tag '$TAG' is not a resolvable tree-ish — the scan verified nothing (rc=2)" >&2
  exit 2
fi
if ! git -C "$ROOT" rev-parse --verify --quiet "HEAD^{tree}" >/dev/null; then
  echo "✗ readme-unreleased: HEAD is not a resolvable tree-ish — the scan verified nothing (rc=2)" >&2
  exit 2
fi

# Root-level non-test Go files of each tree-ish.
if ! tag_tree="$(git -C "$ROOT" ls-tree --name-only "$TAG")"; then
  echo "✗ readme-unreleased: git ls-tree refused on $TAG — the scan verified nothing (rc=2)" >&2
  exit 2
fi
if ! head_tree="$(git -C "$ROOT" ls-tree --name-only HEAD)"; then
  echo "✗ readme-unreleased: git ls-tree refused on HEAD — the scan verified nothing (rc=2)" >&2
  exit 2
fi
mapfile -t tag_files < <(grep -E '\.go$' <<<"$tag_tree" | grep -v '_test\.go$' || true)
mapfile -t head_files < <(grep -E '\.go$' <<<"$head_tree" | grep -v '_test\.go$' || true)

tree_declares() { # tree-ish decl_re method_re → 0 declared, 1 not
  local treeish="$1" re="$2" mre="$3" rc
  local -a files=()
  if [ "$treeish" = "HEAD" ]; then
    files=("${head_files[@]}")
  else
    files=("${tag_files[@]}")
  fi
  if [ "${#files[@]}" -eq 0 ]; then
    return 1
  fi
  git -C "$ROOT" grep -qE -e "$re" -e "$mre" "$treeish" -- "${files[@]}"
  rc=$?
  if [ "$rc" -ge 2 ]; then
    echo "✗ readme-unreleased: git grep failed on $treeish (rc=$rc) — the scan verified nothing (rc=2)" >&2
    exit 2
  fi
  return "$rc"
}

# Candidates in first-seen order; per-candidate mention lines (README line
# numbers) and whether any mention carried the cqrshtmx. prefix.
declare -A seen=()
declare -A qualified=()
declare -A mentions=()
candidates=()

ensure_candidate() { # name
  local name="$1"
  if [ -z "${seen[$name]+x}" ]; then
    seen["$name"]=1
    candidates+=("$name")
    mentions["$name"]=""
  fi
}

add_mention() { # name line qualified
  local name="$1" line="$2" q="$3"
  ensure_candidate "$name"
  if [ "$q" = "1" ]; then
    qualified["$name"]=1
  fi
  case " ${mentions[$name]} " in
  *" $line "*) ;;
  *) mentions["$name"]+="$line " ;;
  esac
}

# Bullet spans: a `- ` line starts a bullet; its continuation lines run until
# the next `- ` line, a blank line, a heading or a bold-only sub-header.
owner=()
bullet_txt=()
cur=""
for k in "${!sec[@]}"; do
  line="${sec[k]}"
  if [[ $line == "- "* ]]; then
    cur="$k"
  elif [ -z "$line" ] || [[ $line == "#"* ]] || [[ $line =~ ^\*\*[^*]+\*\*[[:space:]]*$ ]]; then
    cur=""
  fi
  owner[k]="$cur"
done
for k in "${!sec[@]}"; do
  o="${owner[k]}"
  [ -n "$o" ] || continue
  if [ -n "${bullet_txt[o]:-}" ]; then
    bullet_txt[o]+=$'\n'"${sec[k]}"
  else
    bullet_txt[o]="${sec[k]}"
  fi
done

ident_re='^[A-Z][A-Za-z0-9_]*$'
bt_re='`[^`]+`' # shellcheck disable=SC2016
for k in "${!sec[@]}"; do
  line="${sec[k]}"
  ln="$((start + k + 2))"
  # Backticked tokens shaped like exported identifiers (`Name`).
  while IFS= read -r tok; do
    tok="${tok#\`}"
    tok="${tok%\`}"
    if [[ $tok =~ $ident_re ]]; then
      add_mention "$tok" "$ln" 0
    fi
  done < <(grep -oE "$bt_re" <<<"$line" || true)
  # cqrshtmx.Name mentions.
  while IFS= read -r m; do
    add_mention "${m#cqrshtmx.}" "$ln" 1
  done < <(grep -oE 'cqrshtmx\.[A-Z][A-Za-z0-9_]*' <<<"$line" || true)
done

# Env-listed names become candidates too; every section line containing the
# name (word match) counts as a mention line.
env_names=()
if [ -n "${README_UNRELEASED_SYMBOLS:-}" ]; then
  IFS=',' read -r -a env_names <<<"${README_UNRELEASED_SYMBOLS:-}"
fi
if [ "${#env_names[@]}" -gt 0 ]; then
  for name in "${env_names[@]}"; do
    name="${name#"${name%%[![:space:]]*}"}"
    name="${name%"${name##*[![:space:]]}"}"
    [ -n "$name" ] || continue
    ensure_candidate "$name"
    for k in "${!sec[@]}"; do
      if grep -qE "\\b${name}\\b" <<<"${sec[k]}"; then
        add_mention "$name" "$((start + k + 2))" 0
      fi
    done
  done
fi

first_mention_line() { # name → first README line mentioning it (or the
  #                       section's first content line for env-only names)
  local name="$1"
  local -a mlines=()
  read -r -a mlines <<<"${mentions[$name]:-}"
  if [ "${#mlines[@]}" -gt 0 ]; then
    printf '%s' "${mlines[0]}"
  else
    printf '%s' "$((start + 2))"
  fi
}

findings=()
root_syms=0
for name in "${candidates[@]}"; do
  decl_re='^(func|type|var|const) +(\([^)]*\) +)?'"${name}"'(\[[^]]*\])?([ (]|$)'
  method_re='^func \([^)]*\) +'"${name}"'\('

  in_tag=0
  in_head=0
  if tree_declares "$TAG" "$decl_re" "$method_re"; then
    in_tag=1
  fi
  if tree_declares "HEAD" "$decl_re" "$method_re"; then
    in_head=1
  fi

  if [ "$in_tag" -eq 0 ] && [ "$in_head" -eq 0 ]; then
    # Declared at neither: a bare backticked word is not a root symbol
    # (ignored); a cqrshtmx-prefixed mention is a lie.
    if [ -n "${qualified[$name]:-}" ]; then
      findings+=("README.md:$(first_mention_line "$name"): cqrshtmx.${name} — no such symbol at HEAD")
    fi
    continue
  fi
  root_syms=$((root_syms + 1))

  if [ "$in_head" -eq 1 ] && [ "$in_tag" -eq 0 ]; then
    unmarked=""
    mlines=()
    read -r -a mlines <<<"${mentions[$name]:-}"
    for ln in "${mlines[@]}"; do
      rel="$((ln - start - 2))"
      o="${owner[rel]:-}"
      if [ -n "$o" ]; then
        text="${bullet_txt[o]:-}"
      else
        text="${sec[rel]:-}"
      fi
      if ! grep -qi 'unreleased' <<<"$text"; then
        unmarked="$ln"
        break
      fi
    done
    if [ -n "$unmarked" ]; then
      findings+=("README.md:${unmarked}: ${name} is not in the newest tag ${TAG}: mark the bullet unreleased or drop the claim")
    fi
  fi
done

if [ "${#findings[@]}" -eq 0 ]; then
  printf '✓ readme-unreleased: %d root symbol(s) in "What you get" are all in %s or marked unreleased\n' "$root_syms" "$TAG"
  exit 0
fi

echo "✗ readme-unreleased: ${#findings[@]} claim(s) in \"What you get\" are not delivered by ${TAG}:" >&2
printf '    %s\n' "${findings[@]}" >&2
echo "  go get installs ${TAG}, not HEAD: mark the bullet unreleased or drop the claim." >&2
exit 1
