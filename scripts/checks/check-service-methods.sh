#!/usr/bin/env bash
# check-service-methods.sh — Guard the *usermgmt.Service method count
#
# *Service is the leading v5 god-object indicator (ADR-0038 proposed
# decomposition). Once the method count crosses the threshold, decomposition
# can no longer be deferred. This check fails CI before the type grows past
# the agreed ceiling, surfacing the trend early.
#
# The count includes BOTH exported and unexported methods (unexported methods
# are part of the type's complexity too).
#
# The focused sub-services of the decomposition (every other *XService type
# in the package — BotService, TenantService, OAuth2Service, ...; discovered
# from the receivers, never listed) carry the same tripwire at a smaller
# scale, so the god-object cannot simply be renamed. This leg exists because
# the first crossing went unnoticed for four days: the 2026-11-24 waves took
# the count from 80 to 95 while earlier steps of the same CI job were red,
# and this checker's own self-test was wired into no gate.
#
# Usage: ./scripts/checks/check-service-methods.sh
# Env:   SERVICE_METHOD_LIMIT  hard ceiling (default 85, per the 2026-11-02
#        ADR-0038 amendment: raised ONCE from 80 for the ADR-0057 durable-grant
#        surface; the next crossing starts the v5 decomposition — further
#        raises must amend docs/adr/0038-service-decomposition-proposed.md)
#        SUBSERVICE_METHOD_LIMIT  ceiling per focused sub-service (default 30)
#        SERVICE_METHODS_ADR  override the ADR whose newest ceiling row must
#        carry the two limits (fixture self-test)
# Exit:  0 = every type under its limit, 1 = any type at/over its limit or the
#        ADR's newest ceiling row disagrees with the limits, 2 = the ADR is
#        missing or carries no ceiling row (the guard itself is broken; never
#        green)

set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
LIMIT="${SERVICE_METHOD_LIMIT:-85}"
SUBSERVICE_LIMIT="${SUBSERVICE_METHOD_LIMIT:-30}"

# The limits live here and in ADR-0038's Ceiling history table; this assert
# keeps either side from drifting silently.
# "Newest ceiling row" = the last table row whose first column is a date (the
# table appends one row per amendment).
ADR="${SERVICE_METHODS_ADR:-$REPO_ROOT/docs/adr/0038-service-decomposition-proposed.md}"
if [ ! -f "$ADR" ]; then
  echo "✗ service-methods: ADR not found: $ADR" >&2
  exit 2
fi
ROW="$(grep -E '^\|[[:space:]]*[0-9]{4}-[0-9]{2}-[0-9]{2}' "$ADR" | tail -n 1 || true)"
if [ -z "$ROW" ]; then
  echo "✗ service-methods: the ADR has no date-prefixed ceiling row: $ADR" >&2
  exit 2
fi
if ! grep -qE "\b${LIMIT}\b" <<<"$ROW" ||
  ! grep -qE "\b${SUBSERVICE_LIMIT}\b" <<<"$ROW"; then
  found="$(sed -E 's/[0-9]{4}-[0-9]{2}-[0-9]{2}//g' <<<"$ROW" |
    grep -oE '[0-9]+' | tr '\n' ' ')"
  found="${found% }"
  found="${found:-none}"
  echo "✗ service-methods: the ADR's ceiling row says ${found} but the guard enforces SERVICE_METHOD_LIMIT=${LIMIT} SUBSERVICE_METHOD_LIMIT=${SUBSERVICE_LIMIT}: change both in the same commit" >&2
  exit 1
fi

# Count all methods (exported + unexported) with a *Service receiver in usermgmt.
# Excludes test files and generated _templ.go files.
count=$(
  cd "$REPO_ROOT/usermgmt"
  grep -rhoP 'func \(\w+ \*Service\) \w+' \
    --include='*.go' --exclude='*_test.go' . |
    sort -u |
    wc -l
)

echo "=== *Service method count: ${count} (limit ${LIMIT}, ADR-0038 trigger at ${LIMIT}) ==="

if [ "$count" -ge "$LIMIT" ]; then
  echo "FAIL: *usermgmt.Service has ${count} methods — the ceiling (${LIMIT}) has" >&2
  echo "      been reached. Per the 2026-11-02 ADR-0038 amendment the next" >&2
  echo "      crossing starts the v5 decomposition — do not raise the limit." >&2
  exit 1
fi

remaining=$((LIMIT - count))
echo "OK: ${count} methods, ${remaining} until the decomposition trigger."

failed=0
while read -r type; do
  [ -n "$type" ] || continue
  subcount=$(
    cd "$REPO_ROOT/usermgmt"
    grep -rhoP "func \(\w+ \*${type}\) \w+" \
      --include='*.go' --exclude='*_test.go' . |
      sort -u |
      wc -l
  )
  if [ "$subcount" -ge "$SUBSERVICE_LIMIT" ]; then
    echo "FAIL: *usermgmt.${type} has ${subcount} methods — the focused sub-service" >&2
    echo "      reached its ceiling (${SUBSERVICE_LIMIT}). Split it; do not raise the limit." >&2
    failed=1
  else
    echo "    ${type}: ${subcount} methods (limit ${SUBSERVICE_LIMIT})"
  fi
done < <(
  cd "$REPO_ROOT/usermgmt"
  grep -rhoP 'func \(\w+ \*\w+Service\) \w+' --include='*.go' --exclude='*_test.go' . |
    grep -oP '(?<=\*)\w+Service(?=\))' |
    sort -u
)
exit "$failed"
