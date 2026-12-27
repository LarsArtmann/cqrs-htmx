#!/usr/bin/env bash
# check-templ-codegen-staged.sh — pre-commit codegen-drift gate for staged
# .templ / _templ.go edits (master plan S48 / 08-05 plan D03).
#
# Closes the formatter→generate chain at commit time: buildflow's templ steps
# are deliberately excluded (its bundled templ binary regenerates with
# directory-prefixed FileName: fields — see .buildflow.yml), so nothing in the
# default hook flow guarantees that a staged .templ edit ships with its
# regenerated _templ.go. This gate regenerates (module-dir, the canonical bare
# FileName: form) and fails when the working-tree _templ.go differs from the
# staged one.
#
# Generator command: TEMPL_GENERATE_CMD overrides it (space-split array; the
# self-test stubs `templ generate` through it). The DEFAULT is
# `go run github.com/a-h/templ/cmd/templ@PIN generate` with PIN read from the
# module's own go.mod — the @version form builds from the module cache WITHOUT
# the consumer go.sum (the three codegen modules don't carry templ's CLI tool
# graph, so the bare `go run <pkg>` form fails there) and pins the same era as
# the module itself, so a wrong-era PATH templ cannot poison the gate (the
# host system templ is an unpublished v0.3.1123 and did exactly that on
# 2026-12-09, regenerating stamps the canon 1118 never wrote). Output verified
# byte-identical to `nix run .#gen` (templGen + gofmt, same shape).
#
# Fast-path: commits with no staged .templ/_templ.go file cost one git call.
# Direct hand-edits to a committed _templ.go are caught too (the regen
# overwrites the hand edit; the diff vs the staged blob goes red).
#
# Fixture self-test: scripts/selftests/test-check-templ-codegen-staged.sh
# (stubbed gofmt + TEMPL_GENERATE_CMD=stub templ; 4 cases).
set -uo pipefail

ROOT="$(git rev-parse --show-toplevel)" || exit 1
cd "$ROOT" || exit 1

staged="$(git diff --cached --name-only 2>/dev/null || true)"
[ -z "$staged" ] && {
  echo "templ-codegen-staged: nothing staged — skip"
  exit 0
}

templ_files="$(printf '%s\n' "$staged" | grep -E '\.templ$|_templ\.go$' || true)"
if [ -z "$templ_files" ]; then
  echo "templ-codegen-staged: no staged .templ/_templ.go changes — skip"
  exit 0
fi

mods="$(printf '%s\n' "$templ_files" | cut -d/ -f1 | sort -u | grep -E '^(adminui|loginpage|dashboardui)$' || true)"
if [ -z "$mods" ]; then
  # .templ files outside the three committed-codegen modules (none today, but
  # the guard keeps the gate honest if one appears).
  echo "templ-codegen-staged: staged templ files are outside adminui/loginpage/dashboardui — skip"
  exit 0
fi

templ_generate_cmd_env="${TEMPL_GENERATE_CMD:-}"
TEMPL_GENERATE_CMD=()
read -r -a TEMPL_GENERATE_CMD <<<"$templ_generate_cmd_env" || true
if [ "${#TEMPL_GENERATE_CMD[@]}" -eq 0 ] && ! command -v go >/dev/null 2>&1; then
  echo "templ-codegen-staged: FAIL — go not on PATH (the default generator is 'go run github.com/a-h/templ/cmd/templ@<go.mod pin> generate'; run inside 'nix develop', or point TEMPL_GENERATE_CMD at a templ binary)." >&2
  exit 1
fi

fail=0
for mod in $mods; do
  if ! (
    cd "$mod" || exit 1
    if [ "${#TEMPL_GENERATE_CMD[@]}" -gt 0 ]; then
      GOWORK=off "${TEMPL_GENERATE_CMD[@]}" || exit 1
    else
      templ_pin="$(grep -m1 'github.com/a-h/templ v' go.mod | awk '{print $2}')"
      [ -n "$templ_pin" ] || {
        echo "templ-codegen-staged: FAIL — no github.com/a-h/templ pin in $mod/go.mod (cannot derive the generator version)." >&2
        exit 1
      }
      GOWORK=off go run "github.com/a-h/templ/cmd/templ@${templ_pin}" generate || exit 1
    fi
    gofmt -w ./*_templ.go || exit 1
  ); then
    echo "templ-codegen-staged: FAIL — templ generate errored in $mod (see above)." >&2
    fail=1
    continue
  fi
  drift="$(git diff --name-only -- "$mod" | grep '_templ\.go$' || true)"
  if [ -n "$drift" ]; then
    echo "templ-codegen-staged: FAIL — codegen drift in $mod (staged _templ.go does not match the .templ sources):" >&2
    printf '      %s\n' "$drift" >&2
    echo "      fix: run 'nix run .#gen' (module-dir generation is canonical) and re-stage the _templ.go files." >&2
    fail=1
  else
    echo "templ-codegen-staged: $mod — no drift"
  fi
done

exit "$fail"
