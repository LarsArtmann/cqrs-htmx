#!/usr/bin/env bash
# check-goos-filename.sh — a Go file whose name ends in a GOOS or GOARCH token
# must say so in an explicit //go:build line.
#
# WHY: Go derives a build constraint from the file NAME alone. A test file
# named tracking_js_test.go is GOOS=js for the compiler, so on the host it is
# not "failing" or "passing": it is silently not compiled, and the Node suite
# it drives never ran for days behind a green `go test` (gotcha 74, found
# 2026-12-01). The same holds for any *_linux.go / *_amd64.go that was given
# its suffix as a description and not as a constraint: it compiles everywhere
# while its name promises it does not.
#
# Rule: for every git-tracked .go file (testdata and vendor excluded) whose
# last underscore-separated token — before an optional _test — is a known
# GOOS or GOARCH value, the file must carry a `//go:build` line ABOVE its
# package clause that names that token. A real platform file already does;
# a misnamed one is named by this gate instead of by a vanished suite.
#
# Usage: check-goos-filename.sh
# Env: GOOS_FILENAME_ROOT  override the scan root (fixture self-test)
# Exit: 0 no violations · 1 violations found · 2 the scan itself failed (never green)
set -uo pipefail

case "${1:-}" in
'') ;;
*)
  echo "usage: $(basename "$0")" >&2
  exit 2
  ;;
esac

ROOT="${GOOS_FILENAME_ROOT:-$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)}"

# `go tool dist list` vocabulary, first part (GOOS) and second part (GOARCH).
GOOS_VALUES="aix android darwin dragonfly freebsd hurd illumos ios js linux nacl netbsd openbsd plan9 solaris wasip1 windows zos"
GOARCH_VALUES="386 amd64 amd64p32 arm arm64 loong64 mips mipsle mips64 mips64le ppc64 ppc64le riscv64 s390x sparc64 wasm"

if [ "$(git -C "$ROOT" rev-parse --is-inside-work-tree 2>/dev/null)" != "true" ]; then
  echo "✗ goos-filename: $ROOT is not a git working tree (rc=2)" >&2
  exit 2
fi

if ! git -C "$ROOT" ls-files -- '*.go' >/dev/null 2>&1; then
  echo "✗ goos-filename: git ls-files refused (rc=$?) — the scan verified nothing" >&2
  exit 2
fi

violations=()
scanned=0
implicit=0

while IFS= read -r file; do
  case "$file" in
  */testdata/* | vendor/*) continue ;;
  esac

  scanned=$((scanned + 1))

  base="${file##*/}"
  base="${base%.go}"
  base="${base%_test}"
  last="${base##*_}"
  [ "$last" = "$base" ] && continue

  token=""
  for candidate in $GOOS_VALUES $GOARCH_VALUES; do
    if [ "$last" = "$candidate" ]; then
      token="$candidate"
      break
    fi
  done
  [ -z "$token" ] && continue

  implicit=$((implicit + 1))

  # The //go:build line is only read by Go when it precedes the package
  # clause, so the scan stops at that clause.
  build_line="$(awk '/^package /{exit} /^\/\/go:build /{print; exit}' "$ROOT/$file")"
  if ! printf '%s\n' "$build_line" | grep -Eq "(^|[ !(&|])${token}([ !)&|]|$)"; then
    violations+=("$file: the name implies $token, but no //go:build line above the package clause names it")
  fi
done < <(git -C "$ROOT" ls-files -- '*.go')

if [ "${#violations[@]}" -eq 0 ]; then
  echo "✓ goos-filename: $implicit name-implied constraint file(s) of $scanned tracked declare it in //go:build"
  exit 0
fi

echo "✗ goos-filename: ${#violations[@]} file(s) whose NAME carries a build constraint their //go:build line does not declare:" >&2
printf '    %s\n' "${violations[@]}" >&2
echo "  Either the file is platform-specific: add the matching //go:build line." >&2
echo "  Or it is not: rename it (the suffix alone removed it from every host build, gotcha 74)." >&2
exit 1
