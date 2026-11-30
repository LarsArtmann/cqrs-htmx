#!/usr/bin/env bash
# check-skill-claims.sh — drift gate (skeleton): every module-qualified
# exported symbol the skill docs name must still exist in the code.
#
# The skill (.agents/skills/cqrs-htmx/) is a PROMISE about the API surface;
# when code moves and docs stay, every session built on the skill inherits
# the lie. This skeleton mechanically pins the cheapest class: a doc writes
# `pkg.Symbol` and the symbol no longer (or never did) exist anywhere in the
# owning module's sources. Semantic claims ("X does Y") stay human work.
#
# Usage: bash scripts/checks/check-skill-claims.sh [doc-glob ...]
#        (default: the skill tree; check-readme-splitbrain.sh reuses this
#        core over the module READMEs — same drift class, different corpus)
# Env: SKILL_CLAIMS_ROOT   override the repo root (fixture self-test).
# Exit: 0 all named symbols resolve, 1 drift or missing inputs, 2 usage.
set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="${SKILL_CLAIMS_ROOT:-$(cd "$SCRIPT_DIR/../.." && pwd)}"

if [ "$#" -gt 0 ]; then
  DOCS=("$@")
else
  SKILLS_DIR="$REPO_ROOT/.agents/skills"
  if [ ! -d "$SKILLS_DIR" ]; then
    echo "✗ skill-claims: $SKILLS_DIR not found"
    exit 1
  fi
  shopt -s globstar
  DOCS=("$SKILLS_DIR"/**/*.md)
fi

# Module alias -> source dir. The alias is how docs qualify symbols
# (cqrshtmx.Foo, usermgmt.Bar); the dir is where the symbol must appear as
# a declaration (func/type/const/var/method-literal).
declare -A MODULE_DIRS=(
  [cqrshtmx]="."
  [cqrs]=.
  [transport]=transport
  [usermgmt]=usermgmt
  [identitymodel]=identity-model
  [setup]=setup
  [adminui]=adminui
  [dashboardui]=dashboardui
  [loginpage]=loginpage
  [datastar]=datastar
  [cqrsadapter]=huma
  [systemadapter]=systemadapter
  [health]=health
  [auditlog]=auditlog
  [totp]=usermgmt/totp
  [webauthn]=usermgmt/webauthn
  [oauth2]=usermgmt/oauth2
  [htmx]=htmx
  [httperr]=httperr
)

# Upstream packages the docs also qualify by alias (event.Rejection,
# errorfamily.Wrapf, httputil.CSRFConfig). Their declarations live outside
# this repo, so the check is ADVISORY by default: a miss prints a warning and
# the gate stays green; SKILL_CLAIMS_STRICT=1 turns a miss into a failure.
# Each alias resolves to a module path through `go list`; without a Go
# toolchain, or when SKILL_CLAIMS_EXT_DIRS overrides them (fixture self-test,
# "alias=dir" pairs), only the override is used.
declare -A EXT_MODULES=(
  [event]=github.com/larsartmann/go-cqrs-lite/event/v4
  [errorfamily]=github.com/larsartmann/go-error-family
  [httputil]=github.com/larsartmann/httputil
)
declare -A EXT_DIRS=()
STRICT="${SKILL_CLAIMS_STRICT:-0}"
ext_warn=0
ext_checked=0
ext_skipped=""
for pair in ${SKILL_CLAIMS_EXT_DIRS:-}; do
  EXT_DIRS["${pair%%=*}"]="${pair#*=}"
done

resolve_ext_dir() {
  local alias="$1" dir=""
  [ -n "${EXT_DIRS[$alias]:-}" ] && return 0
  command -v go >/dev/null 2>&1 || {
    ext_skipped="$ext_skipped $alias(no go)"
    return 1
  }
  dir=$(cd "$REPO_ROOT" && GOEXPERIMENT=jsonv2 GOWORK=off go list -m -f '{{.Dir}}' "${EXT_MODULES[$alias]}" 2>/dev/null) || dir=""
  [ -n "$dir" ] && [ -d "$dir" ] || {
    ext_skipped="$ext_skipped $alias(unresolved)"
    return 1
  }
  EXT_DIRS["$alias"]="$dir"
}

# Symbols the docs may name that are NOT Go declarations in this repo
# (upstream re-exports documented for consumers, method values, fixtures).
ALLOWLIST="
cqrshtmx.TemplComponent
"

# Per-document allowlist: doc-basename TAB token. dashboardui/README.md's three
# `htmx.*` names are templ-components' OWN htmx package, not this repo's.
# auditlog/README.md's
# quickstart intentionally shadows names — `setup` is the LOCAL VARIABLE
# returned by WithAuditLog (fields .Opts/.Viewer/.Plugin), and `auditlog` is
# the UPSTREAM samber-do-auditlog package alias in its import block.
DOC_ALLOWLIST="
auditlog/README.md	setup.Opts
auditlog/README.md	setup.Plugin
auditlog/README.md	setup.Viewer
auditlog/README.md	auditlog.Config
dashboardui/README.md	htmx.CSRFToken
dashboardui/README.md	htmx.GlobalErrorHandling
dashboardui/README.md	htmx.PolledRegion
"

fail=0
checked=0
seen=0

shopt -s globstar
for doc in "${DOCS[@]}"; do
  [ -f "$doc" ] || continue

  # module-qualified ExportedSymbol tokens.
  while IFS= read -r sym; do
    [ -n "$sym" ] || continue

    alias="${sym%%.*}"
    name="${sym#*.}"

    dir="${MODULE_DIRS[$alias]:-}"
    external=0
    if [ -z "$dir" ]; then
      # Unknown qualifier: not ours to verify (e.g. upstream libs in examples).
      [ -n "${EXT_MODULES[$alias]:-}" ] || continue
      if ! resolve_ext_dir "$alias"; then
        continue
      fi
      dir="${EXT_DIRS[$alias]}"
      external=1
      ext_checked=$((ext_checked + 1))
    fi

    seen=$((seen + 1))

    if grep -qx "$sym" <<<"$ALLOWLIST"; then
      continue
    fi

    doc_base="${doc#"$REPO_ROOT"/}"
    if printf '%s\n' "$DOC_ALLOWLIST" | grep -q "^${doc_base}	${sym}$"; then
      continue
    fi

    checked=$((checked + 1))

    # Declaration search scope: for the ROOT alias the dir is "." and a
    # recursive grep would leak into the sub-modules (cqrshtmx.ErrValidation
    # "resolved" against usermgmt's sentinel once) — search only the root
    # package files. _test.go files never declare exported API and only add
    # false confidence, so they are excluded everywhere.
    if [ "$dir" = "." ]; then
      search=("$REPO_ROOT"/*.go)
      mapfile -t search < <(printf '%s\n' "${search[@]}" | grep -v '_test\.go$' || true)
    else
      # An upstream dir is absolute (module cache); a repo dir is relative.
      case "$dir" in /*) base_dir="$dir" ;; *) base_dir="$REPO_ROOT/$dir" ;; esac
      search_args=("$base_dir" --include='*.go' --exclude='*_test.go')
    fi

    # Declaration sites: standalone (func/type/const/var Name) or inside a
    # grouped block — the re-export and sentinel files declare
    # "Name = other.Pkg.Name" or "Name SomeType = value" on their own line.
    if [ "$dir" = "." ]; then
      if ! grep -qE "(func|type|const|var)[[:space:]]+(\([^)]*\)[[:space:]]+)?$name\b" "${search[@]}" 2>/dev/null &&
        ! grep -qE "^[[:space:]]*$name([[:space:]]+[A-Za-z0-9_.*]+)?[[:space:]]*=[^=]" "${search[@]}" 2>/dev/null; then
        echo "✗ skill-claims: $doc names $sym but no declaration '$name' exists in the root package" >&2
        fail=1
      fi
    else
      if ! grep -rqE "(func|type|const|var)[[:space:]]+(\([^)]*\)[[:space:]]+)?$name\b" \
        "${search_args[@]}" 2>/dev/null &&
        ! grep -rqE "^[[:space:]]*$name([[:space:]]+[A-Za-z0-9_.*]+)?[[:space:]]*=[^=]" \
          "${search_args[@]}" 2>/dev/null; then
        if [ "$external" -eq 1 ]; then
          if [ "$STRICT" -eq 1 ]; then
            echo "✗ skill-claims: $doc names $sym but no declaration '$name' exists in ${EXT_MODULES[$alias]}" >&2
            fail=1
          else
            echo "⚠ skill-claims (advisory): $doc names $sym but no declaration '$name' exists in ${EXT_MODULES[$alias]}" >&2
            ext_warn=$((ext_warn + 1))
          fi
          continue
        fi
        echo "✗ skill-claims: $doc names $sym but no declaration '$name' exists under $dir/" >&2
        fail=1
      fi
    fi
  done < <(grep -ohE '\b(cqrshtmx|cqrs|transport|usermgmt|identitymodel|setup|adminui|dashboardui|loginpage|datastar|cqrsadapter|systemadapter|health|auditlog|totp|webauthn|oauth2|htmx|httperr|event|errorfamily|httputil)\.[A-Z][A-Za-z0-9]*\b' "$doc" | sort -u)
done

if [ "$seen" -eq 0 ]; then
  echo "✗ skill-claims: zero symbols extracted — the gate scanned nothing (fixture or path drift)"
  exit 1
fi

if [ "$fail" -eq 0 ]; then
  echo "✓ skill-claims: $checked documented symbol(s) all resolve ($((seen - checked)) allowlisted)"
fi
if [ "$ext_checked" -gt 0 ]; then
  if [ "$ext_warn" -eq 0 ]; then
    echo "✓ skill-claims: $ext_checked upstream symbol(s) resolve in their modules (event, errorfamily, httputil)"
  else
    echo "⚠ skill-claims: $ext_warn of $ext_checked upstream symbol(s) do not resolve (advisory; SKILL_CLAIMS_STRICT=1 fails them)"
    [ "$STRICT" -eq 1 ] || exit 0
  fi
fi
[ -z "$ext_skipped" ] || echo "⚠ skill-claims: upstream aliases not checked:$ext_skipped" >&2
exit "$fail"
