#!/usr/bin/env bash
# bump-dep.sh — sweep a family dependency to one version across the workspace
# (docs-health D3; runbook: docs/runbooks/dependency-train-bump.md).
#
# For every go.mod that requires a module matching <module-pattern>, set the
# require to <version>, then run hermetic tidy + `go mod verify` + build + vet
# per module. Hermetic golangci-lint runs by DEFAULT (the leg that catches
# linter-visible regressions a fresh require can drag in — a bumped dependency
# whose API now trips exhaustruct/wrapcheck in the consuming module); opt out
# with --no-lint. Digit-safe pattern matching (the `[a-z/-]+` class once silently
# skipped usermgmt/oauth2). Matches BOTH the block-require form
# (`\tgithub.com/x v1.0.0`) AND the single-line form
# (`require github.com/x v1.0.0`) — the 9b3c2e18 gap that needed a hand-fix
# during the v4.13.x train. Ends with the absence assertion the runbook mandates.
#
# Usage:
#   scripts/tools/bump-dep.sh <module-substring-or-regex> <version> \
#       [--dry-run] [--commit] [--no-verify] [--no-lint] [--message <tpl>]
# Example:
#   scripts/tools/bump-dep.sh 'larsartmann/go-cqrs-lite' v4.14.0
#   scripts/tools/bump-dep.sh 'larsartmann/httputil$' v1.3.0   # $ = exact module only
#   scripts/tools/bump-dep.sh 'larsartmann/go-foo$' v1.2.3 --commit \
#       --message 'deps: align go-foo to {version} (wave 3)'
# A trailing $ anchors the END of the module path — without it the pattern
# is a prefix and also sweeps sibling submodules with their own trains
# (httputil/server_timing and go-cqrs-lite/storage/memory both bit this way:
# each publishes tags on its own schedule, and bumping them to a sibling's
# version produces "unknown revision" download failures).
#
# Options:
#   --dry-run     list the modules that would change (touch nothing, no network)
#   --commit      after a green sweep, stage the go.mod/go.sum changes and
#                 commit in-process — sweep + verification land as ONE commit
#                 (beats the auto-commit daemon shredding them apart)
#   --no-verify   skip the per-module `go mod verify` step (default: on)
#   --no-lint     skip the per-module hermetic golangci-lint leg (lint is
#                 DEFAULT-ON since round-45 M10 — the 2026-10-12 master-red
#                 and 2026-10-27 actor-collision classes both trace to sweeps
#                 that skipped it)
#   --lint        accepted for backward compatibility (lint is now the default)
#
# Env:
#   BUMP_DEP_ROOT  scan root override (fixture self-test). When set, the git
#                  dirty-check and --commit are skipped (fixtures are not repos).
#   BUMP_DEP_LINT  overrides the lint command (offline fixture self-test)
#   BUMP_DEP_FIX_DATE=YYYY-MM-DD  the date of the fix this bump carries, when it
#                  carries one: the sweep then prints the nested-retag reminder
#                  (scripts/checks/check-nested-retag-reminder.sh) for every
#                  bumped dependency — one line per nested module that requires
#                  it directly and whose latest tag predates the fix. Advisory.
#   BUMP_DEP_RETAG_REMINDER_CMD  overrides that gate (offline fixture self-test)
#
# Exit: 0 = all touched modules green; 1 = any failure (names the module)
#
# shellcheck disable=SC2317

set -uo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"

DRY=0
COMMIT=0
VERIFY=1
LINT=1
LINT_LABEL=""
MSG_TEMPLATE=""
positional=()
while [ "$#" -gt 0 ]; do
  case "$1" in
  --dry-run) DRY=1 ;;
  --commit) COMMIT=1 ;;
  --no-verify) VERIFY=0 ;;
  --lint) LINT=1 ;;
  --no-lint) LINT=0 ;;
  --message)
    if [ "$#" -lt 2 ]; then
      echo "bump-dep: --message requires a value" >&2
      exit 2
    fi
    MSG_TEMPLATE="$2"
    shift
    ;;
  *) positional+=("$1") ;;
  esac
  shift
done

# Supported --message placeholders: {pattern} and {version}; the default keeps
# the historical one-line subject.

if [ "${#positional[@]}" -lt 2 ]; then
  echo "usage: scripts/tools/bump-dep.sh <module-substring-or-regex> <version> [--dry-run] [--commit] [--no-verify] [--no-lint] [--message <tpl>]" >&2
  echo "  --message <tpl>: commit subject; {pattern} and {version} placeholders" >&2
  exit 2
fi

PATTERN="${positional[0]}"
VERSION="${positional[1]}"

if [ -n "${BUMP_DEP_ROOT:-}" ]; then
  SCAN_ROOT="$BUMP_DEP_ROOT"
  cd "$SCAN_ROOT" || exit 1
else
  SCAN_ROOT="$REPO_ROOT"
  cd "$REPO_ROOT" || exit 1
fi
# Collision forensics (2026-10-27, the round-38 interleave): name a recent
# sweep BEFORE any dirty-tree refusal blames an unnamed "dirty tree" — two
# actors running the same gate-printed FIX RECIPE collided exactly this way.
# (M10) Runs in BOTH modes so the fixture self-test can pin it; it is a
# warning, never a refusal. Two probes: a fresh sweep LOG (mtime) and a LIVE
# bump-dep process (pgrep, own PID excluded).
recent_sweep_log="$(find /tmp -maxdepth 1 -name 'bump-dep-*.log' -mmin -15 -printf '%T@ %p\n' 2>/dev/null | sort -rn | head -1 | cut -d' ' -f2-)"
if [ -n "$recent_sweep_log" ]; then
  echo "bump-dep: NOTE — a sweep log was written within the last 15m: $recent_sweep_log" >&2
  echo "bump-dep: if another session is mid-sweep, let it finish and verify its PASS" >&2
  echo "bump-dep: table instead of interleaving go.mod writes." >&2
fi
live_sweeps="$(pgrep -f 'scripts/tools/bump-dep.sh' 2>/dev/null | grep -vx "$$" || true)"
if [ -n "$live_sweeps" ]; then
  # Name the owner of each PID (2026-11-28): a bare number tells a second
  # session nothing about WHICH sweep it is colliding with; the command line
  # does (the fixture marker, a wave-tag cascade, another terminal's bump).
  live_cmds=""
  for pid in $live_sweeps; do
    if command -v ps >/dev/null 2>&1; then
      live_cmds+=$'\n'"    pid $pid: $(ps -o args= -p "$pid" 2>/dev/null | cut -c1-160)"
    else
      live_cmds+=$'\n'"    pid $pid: (ps unavailable)"
    fi
  done
  echo "bump-dep: WARNING — another bump-dep sweep appears LIVE (pid(s): $live_sweeps; owning command(s):$live_cmds)." >&2
  echo "bump-dep: interleaved sweeps shred each other's go.mod writes — wait for it." >&2
fi
if [ -z "${BUMP_DEP_ROOT:-}" ]; then
  if ! git diff --quiet || ! git diff --cached --quiet; then
    echo "bump-dep: REFUSING to run on a dirty tree — the auto-commit daemon makes interleaved sweeps unreviewable. Commit or stash first." >&2
    exit 1
  fi
fi

# shellcheck disable=SC1091
source "$REPO_ROOT/scripts/lib/go-cache-env.sh" || true

if [ "$COMMIT" -eq 1 ] && [ -n "${BUMP_DEP_ROOT:-}" ]; then
  echo "bump-dep: --commit ignored under BUMP_DEP_ROOT (fixture is not a repo)" >&2
  COMMIT=0
fi

# Digit-safe: match the full module path up to whitespace, no [a-z/-] traps.
# A trailing $ in PATTERN means exact-module: drop the subpath class so
# prefix patterns like 'httputil' cannot also match 'httputil/server_timing'.
# The leading alternation also accepts the single-line `require <mod> <ver>`
# form (column-0 keyword), which the original `^[[:space:]]*` regex missed.
TAIL_CLASS='[A-Za-z0-9/._-]*'
case "$PATTERN" in
*'$')
  TAIL_CLASS=''
  PATTERN="${PATTERN%$}"
  ;;
esac
MATCH_RE="^([[:space:]]*|require[[:space:]]+)github\.com/${PATTERN}${TAIL_CLASS}[[:space:]]+v[0-9][^[:space:]]*"

# Extract the module path from a matched require line: the single-line form
# leads with the `require` keyword, the block form is just the path.
require_path() {
  awk '{ if ($1 == "require") print $2; else print $1 }'
}

mods=()
while IFS= read -r modfile; do
  if grep -qE "$MATCH_RE" "$modfile"; then
    mods+=("$(dirname "$modfile")")
  fi
done < <(find . -name go.mod -not -path './.git/*' -not -path '*/testdata/*' -not -path './.githooks/*' | sort)

if [ "${#mods[@]}" -eq 0 ]; then
  echo "bump-dep: no go.mod requires a module matching '$PATTERN' — nothing to do"
  exit 0
fi

echo "bump-dep: sweeping $PATTERN -> $VERSION across ${#mods[@]} module(s)"
if [ "$DRY" -eq 1 ]; then
  printf '  (dry-run) %s\n' "${mods[@]}"
  if [ -n "$MSG_TEMPLATE" ]; then
    preview="${MSG_TEMPLATE//\{pattern\}/$PATTERN}"
    echo "bump-dep: commit subject will be: ${preview//\{version\}/$VERSION}"
  fi
  exit 0
fi

# R18 pre-flight: validate the TARGET release is consumable BEFORE touching
# anything. The templ-components v1.20.0 class — a tag whose go.mod carries
# placeholder sub-requires (vX.Y.Z-00010101000000-000000000000) — fails every
# downstream sweep with a misleading "unknown revision"; name the upstream
# fault instead. Skipped under BUMP_DEP_NO_NETWORK=1 (offline fixtures).
if [ "${BUMP_DEP_NO_NETWORK:-0}" != "1" ]; then
  bumped_paths=()
  for mod in "${mods[@]}"; do
    while IFS= read -r req; do
      p="$(echo "$req" | require_path)"
      [ -n "$p" ] || continue
      seen=0
      for b in ${bumped_paths[@]+"${bumped_paths[@]}"}; do
        [ "$b" = "$p" ] && seen=1
      done
      [ "$seen" -eq 0 ] && bumped_paths+=("$p")
    done < <(grep -E "$MATCH_RE" "$mod/go.mod")
  done
  for p in "${bumped_paths[@]}"; do
    echo "bump-dep: pre-flight $p@$VERSION"
    bash "$REPO_ROOT/scripts/checks/check-family-release-consumable.sh" "$p" "$VERSION"
    pfl_rc=$?
    if [ "$pfl_rc" -eq 1 ]; then
      echo "bump-dep: ABORT — upstream release $p@$VERSION is unconsumable (see above). Nothing was changed."
      exit 1
    fi
    if [ "$pfl_rc" -ne 0 ]; then
      echo "bump-dep: WARNING — pre-flight could not reach the module proxy (rc=$pfl_rc); continuing without a consumability verdict (per-module builds remain the backstop)"
    fi
  done
fi

fail=0
for mod in "${mods[@]}"; do
  log="/tmp/bump-dep-$(basename "$mod")-$$-$(date +%s).log"
  echo "==> $mod"
  (
    cd "$mod" || exit 1
    changed=0
    while IFS= read -r req; do
      path="$(echo "$req" | require_path)"
      GOWORK=off go mod edit "-require=${path}@${VERSION}" || exit 2
      changed=1
    done < <(grep -E "$MATCH_RE" go.mod)
    [ "$changed" = 1 ] || exit 0
    GOWORK=off go mod tidy || exit 3
    if [ "$VERIFY" = 1 ]; then
      GOWORK=off go mod verify || exit 6
    fi
    GOWORK=off go build ./... || exit 4
    GOWORK=off go vet ./... || exit 5
  ) >"$log" 2>&1
  rc=$?
  if [ "$rc" -eq 0 ]; then
    echo "  PASS"
  else
    echo "  FAIL (rc=$rc) — log: $log"
    tail -5 "$log" | sed 's/^/      /'
    fail=1
  fi
done

# S47 lint leg: hermetic golangci-lint per bumped module, AFTER the go steps —
# a fresh require can regress lint-visible contracts (exhaustruct shapes,
# wrapcheck surfaces) while build+vet stay green. BUMP_DEP_LINT overrides the
# command for the offline fixture self-test; the default is the same
# `golangci-lint run` the flake lint app uses, resolved from the devShell PATH.
if [ "$LINT" -eq 1 ]; then
  LINT_CMD="${BUMP_DEP_LINT:-golangci-lint run}"
  LINT_LABEL=" + lint green"
  for mod in "${mods[@]}"; do
    log="/tmp/bump-dep-lint-$(basename "$mod")-$$-$(date +%s).log"
    echo "==> lint $mod"
    (
      cd "$mod" || exit 1
      GOEXPERIMENT=jsonv2 GOWORK=off $LINT_CMD
    ) >"$log" 2>&1
    rc=$?
    if [ "$rc" -eq 0 ]; then
      echo "  PASS"
    elif [ "$rc" -eq 127 ]; then
      echo "  FAIL (rc=127) — golangci-lint not found on PATH; run inside 'nix develop' or install 2.15.x. Log: $log"
      fail=1
    else
      echo "  FAIL (lint rc=$rc) — log: $log"
      tail -5 "$log" | sed 's/^/      /'
      fail=1
    fi
  done
fi

echo ""
# Nested-retag reminder (2026-11-28): a fix that rides this bump strands every
# nested module that requires the bumped dependency DIRECTLY, until that module
# gets a tag of its own (the oauth2/v4.13.0 class — the go-jose DoS fix rode the
# root train for three weeks with no nested tag carrying it). The gate needs
# the fix's date, hence BUMP_DEP_FIX_DATE. It runs whether the sweep's own go
# steps passed or not (the tag picture is the same either way) and is advisory:
# its exit code never changes the sweep's verdict.
retag_reminder() {
  [ -n "${BUMP_DEP_FIX_DATE:-}" ] || return 0
  if [ -n "${BUMP_DEP_ROOT:-}" ] && [ -z "${BUMP_DEP_RETAG_REMINDER_CMD:-}" ]; then
    return 0
  fi
  local retag_cmd dep
  retag_cmd="${BUMP_DEP_RETAG_REMINDER_CMD:-bash "$REPO_ROOT/scripts/checks/check-nested-retag-reminder.sh"}"
  while IFS= read -r dep; do
    [ -n "$dep" ] || continue
    echo "==> nested-retag reminder $dep (fix dated $BUMP_DEP_FIX_DATE)"
    # shellcheck disable=SC2086 # the command is meant to word-split
    $retag_cmd "$dep" "$BUMP_DEP_FIX_DATE" 2>&1 | sed 's/^/  /'
    # The first field containing a slash is the module path: a require line is
    # either `\t<path> <version>` (block form) or `require <path> <version>`.
  done < <(grep -rhE "$MATCH_RE" --include=go.mod . 2>/dev/null | grep -v '/testdata/' |
    awk '{ for (i = 1; i <= NF; i++) if ($i ~ /\//) { print $i; break } }' | sort -u)
}

if [ -n "$(grep -rE "$MATCH_RE" --include=go.mod . 2>/dev/null | grep -v '/testdata/' | grep -v "$VERSION" | head -1)" ]; then
  echo "bump-dep: ABSENCE ASSERTION FAILED — stale requires remain:"
  grep -rE "$MATCH_RE" --include=go.mod . | grep -v '/testdata/' | grep -v "$VERSION" | head -10
  exit 1
fi

if [ "$fail" -ne 0 ]; then
  echo "bump-dep: FAILED for at least one module (see logs above)"
  retag_reminder
  exit 1
fi
echo "bump-dep: OK — $PATTERN at $VERSION everywhere, all modules tidy+verify+build+vet green${LINT_LABEL}"
retag_reminder
if [ -n "$MSG_TEMPLATE" ]; then
  preview="${MSG_TEMPLATE//\{pattern\}/$PATTERN}"
  echo "bump-dep: commit subject will be: ${preview//\{version\}/$VERSION}"
fi

if [ "$COMMIT" -eq 1 ]; then
  cd "$REPO_ROOT" || exit 1
  git add -u
  if [ -n "$MSG_TEMPLATE" ]; then
    COMMIT_SUBJECT="${MSG_TEMPLATE//\{pattern\}/$PATTERN}"
    COMMIT_SUBJECT="${COMMIT_SUBJECT//\{version\}/$VERSION}"
  else
    COMMIT_SUBJECT="chore(deps): bump $PATTERN to $VERSION"
  fi
  commit_log="/tmp/bump-dep-commit-$$-$(date +%s).log"
  git commit -m "$COMMIT_SUBJECT" >"$commit_log" 2>&1
  commit_rc=$?
  if [ "$commit_rc" -eq 0 ]; then
    echo "bump-dep: committed the sweep as one commit: $COMMIT_SUBJECT"
    # Auto-warm the tag cache NOW (gotcha 27): the NEXT gated commit reads the
    # 15-min /tmp tag cache, and a just-pushed tag reads UNPUBLISHED until the
    # cache refreshes. Refreshing here costs seconds and kills the
    # tag-then-commit-fails class; failure to refresh is a warning, not fatal
    # (offline trains re-run the gate explicitly).
    echo "bump-dep: refreshing tag cache (gotcha 27)..."
    if bash "$REPO_ROOT/scripts/checks/check-release-train.sh" --refresh-cache --advisory >"$commit_log" 2>&1; then
      echo "bump-dep: tag cache refreshed"
    else
      echo "bump-dep: WARNING — tag-cache refresh failed (offline?). Re-run 'nix run .#check-release-train -- --refresh-cache' before the next gated commit."
    fi
    echo "  daemon note: if 'git log -1' now shows 'chore: auto-commit ...', AMEND that commit with this subject — don't re-commit on top."
  else
    echo "bump-dep: WARNING — the sweep commit did NOT land (rc=$commit_rc); the go.mod/go.sum changes remain STAGED"
    echo "  usual causes: pre-commit hook failure. The auto-commit daemon may absorb the staged content as a heuristic commit — check git log before re-committing; if it did, AMEND that commit with: $COMMIT_SUBJECT"
    tail -5 "$commit_log" | sed 's/^/    /'
    exit 1
  fi
else
  echo "  next: check-release-train --refresh-cache --strict-lag 0, then commit"
fi
