#!/usr/bin/env bash
# check-dep-budgets.sh — Enforce per-module production dependency limits
# Adapted from go-cqrs-lite's CI-enforced dependency budget model.
#
# Prevents god-modules from accumulating unbounded dependencies.
#
# Counting rules (the awk below): require-block entries are TAB-indented;
# standalone comment lines inside the block (e.g. //cqrs-lint:ignore(...)
# suppressions) and `// indirect` entries do NOT count; single-line
# `require x y` statements count. The comment-line exclusion regressed once
# (fixed 2026-09-22) — scripts/selftests/test-check-dep-budgets.sh pins it with
# fixtures (run it after touching the awk).
#
# Usage: ./scripts/checks/check-dep-budgets.sh
#   DEP_BUDGETS_ROOT=<dir>  TEST HOOK: scan a fixture tree instead of the
#                           repo (self-test only; budget keys whose
#                           <dir>/<module>/go.mod is missing are skipped)
# Exit: 0 = all modules within budget, 1 = at least one module exceeds budget

set -euo pipefail

REPO_ROOT="${DEP_BUDGETS_ROOT:-$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)}"
cd "$REPO_ROOT" || exit 1

# Dependency budgets per module.
# Key = module directory, Value = max direct production deps (excluding test-only).
# These are CURRENT counts + 20% headroom. Adjust when intentionally adding deps.
declare -A DEP_BUDGET=(
  ["."]=22                # Root: 17 current (casbin, form, nosurf, branded-id, cqrs-lite x6, httputil, ulid, ginkgo, gomega, x/time + go-codec [direct since the 2026-09-20 DecodePayload re-exports in payload.go]; budget 19 → 22 same-change 2026-12-27: the module gained go-cqrs-lite/search/v4 (search page wave 2026-12-06), go-etag/server, go-htmx, go-idempotency, httputil/server_timing and the test-only ginkgo/gomega pair since the 2026-11 budget comment])
  ["identity-model"]=10   # identity-model: 8 current (casbin, branded-id, cqrs-lite event/id/codec/metadata, ulid, rapid)
  ["usermgmt"]=32         # usermgmt: 29 current (cqrs-htmx + identity-model, cqrs-lite x17 [command, commandlifecycle, decider, dedup, event, id, kv, middleware, projectionhost, projection, query, scenario, snapshot, stack, storage, storage/memory, watermill], go-error-family, go-idempotency, httputil, go-codec, mysql driver + testcontainers-mysql, sqlite, rapid, watermill, maypok86/otter/v2 [R9 opt-in FindByID view cache, 2026-11-04]; bumped 28→32 same day — the R9 wave landed otter without the budget edit)
  ["usermgmt/totp"]=3     # totp: 1 current (pquerna/otp)
  ["usermgmt/webauthn"]=3 # webauthn: 1 current (go-webauthn/webauthn)
  ["usermgmt/oauth2"]=5   # oauth2: 3 current (oauth2, oidc, go-jose)
  ["adminui"]=12          # adminui: 10 current (cqrs-htmx, usermgmt, identity-model, templ, httputil, error-family + templ-components family x4 [root/htmx/icons/utils — one logical dep split into 4 Go modules since v1.8.2])
  ["loginpage"]=7         # loginpage: 7 current (templ, usermgmt, cqrs-htmx [SafeRedirectPath open-redirect guard + ContentTypeHTML — never duplicate security logic], error-family [Rejection config errors; stdlib errors banned], httputil [CSRFTokenHTMLMeta/FormField accessors], templ-components family x2 [root: layout/forms/display/feedback — the 2026-10-03 templ-components rewrite adopted the library deliberately; utils: BaseProps is the required props-contract type for every component literal + the pinned lp-* DOM-hook IDs the page JS targets — NOT droppable by inlining Class/Ternary])
  ["dashboardui"]=25      # dashboardui: 24 current (cqrs-htmx, templ, go-humanize, go-codec, cqrs-lite x11 [command/event/eventtest/id/listing/projectionhost/query/snapshot/storage-memory + system/metaengine — the M26 systembridge sub-package (2026-10-07): the ONLY dashboardui import of system/metaengine, WireTelemetry's typed access to MetaEngine().Plan()/GetEngineStats(); the main package stays duck-typed via the System interface], error-family, go-sse, httputil, templ-components family x5 [root/errorpage/htmx/icons/utils — the 2026-09-17 adoption program, docs/planning/2026-09-17_13-22_*]; +1 slack)
  ["huma"]=7              # huma: 6 current (cqrs-htmx root, huma v2, cqrs-lite command/id/query [id is test-only but a direct require], go-error-family — the adapter's own go.mod, so huma never enters the root module's graph)
  ["datastar"]=7          # datastar: 7 current (go-datastar, go-datastar/broadcast [deprecated alias facade: type Broadcaster = broadcast.Broadcaster + constructor shims, 2026-09-17 upstream move; drops back to 6 at v5 facade removal], go-sse, cqrs-lite event/id, testify, +go-datastar/datastartest [plan B3, 2026-11-15: the adapter's hand-rolled SSE-body assertion blocks converted to structured datastartest assertions — the exact-wire-format checks use the library's own test vocabulary instead of string fragments; budget 6 → 7 same-change])
  ["setup"]=27            # setup: 27 current (cqrs-htmx family x7 [root/usermgmt/identity-model/adminui/dashboardui/loginpage/datastar], cqrs-lite event/id/projectionhost/storage-memory/watermill/eventtest/storage + command/v4 [direct since ServiceConfig.CommandMiddleware threading, 2026-09-18 — consumer seam for dispatch middleware], go-sse [direct since /sse replay], go-appkit [RunWithAppkit], error-family, httputil, modernc.org/sqlite [ADR-0050 wave]; 2026-09-14 OTel sprint added middleware/v4 [production: Config.Observability accepts *middleware.OTelBundle] + otel/v4 [test-only: tracer for wiring tests]; 2026-09-17 +go-datastar/broadcast [setup.Mount serves the datastar script/feed, concurrent session's ADR-002 extraction, temp sibling replace documented in go.mod]; 2026-10-04 +a-h/templ [Config.DashboardLayout exposes dashboardui.LayoutFunc, whose contract is defined over templ.Component — the embed seam makes templ part of setup's public surface; 2026-11-26 +query/v4 [Config.QueryStore feeds the dashboard's query audit panel: budget 24 → 25 same-change]; 2026-12-07 +ginkgo +gomega [test-only: the module's Ginkgo BDD suite, pinned at the root module's versions; the budget stays the exact count; budget 25 → 27 same-change])
  ["systemadapter"]=22    # systemadapter: 22 current (usermgmt, identity-model, cqrs-lite event/id/record, system, metaengine, projectionadapter, sqliteengine, projection, projectionhost, storage/memory, error-family, catalog/v4 [architecture_catalog.go — the R2 systemcatalog-derived catalog; pinned v4.10.0 as a MISCLASSIFIED // indirect until 2026-11-06, the v4.12.0 train-lag alignment promoted it to the direct block and surfaced the true count — budget 16 → 17 same-change], bboltengine [fleet-plan A16, 2026-11-06: the engine-breadth presets' one construction-proof engine — dependency-light pure Go; pebble/postgres/duckdb/turso stay config-only so their heavy trees never enter this module's graph; budget 17 → 18 same-change], command/query/snapshot [M03 migration probes 2026-11-08: the W1.1 compile-pins + W1.2 preset-restart legs made them direct requires — test-file imports promote go.mod requires, same rule as huma's test-only id; budget 18 → 21 same-change], deriver/v4 [T04 tenant-deletion cascade 2026-11-15: the ADR-0154 bus deriver (RemoveMember derived from TenantDeleted, async dispatch, projection catch-up wait) is built on go-cqrs-lite/deriver — the module is the deriver's own vocabulary, budget 21 → 22 same-change])
  ["health"]=6            # health: 5 current (cqrs-htmx root, go-health, go-health-dashboard, go-error-family, samber/do)
  ["auditlog"]=5          # auditlog: 4 current (go-error-family, samber-do-auditlog, samber/do, testify)
)

failed=0
OVER=()

echo "=== Dependency Budget Check ==="
echo ""

for mod in "${!DEP_BUDGET[@]}"; do
  mod_path="$REPO_ROOT/$mod"
  if [[ ! -f "$mod_path/go.mod" ]]; then
    continue
  fi

  budget=${DEP_BUDGET[$mod]}
  module_name=$(grep -m1 '^module ' "$mod_path/go.mod" | awk '{print $2}')

  # Count direct require entries (exclude replace and retract blocks)
  # Also exclude indirect deps (marked with // indirect)
  # And standalone comment lines (e.g. //cqrs-lint:ignore(...) suppressions) — they are not deps
  # Handles both require ( ... ) blocks and single-line require statements
  dep_count=$(
    cd "$mod_path" || exit 1
    awk '
        /^require \(/ { in_req=1; next }
        /^\)/ { in_req=0 }
        in_req && /^\t/ && !/^[[:space:]]*\/\// && !/\/\/ indirect/ { count++ }
        /^require [^(]/ && !/^[[:space:]]*\/\// && !/\/\/ indirect/ { count++ }
        END { print count+0 }
    ' go.mod
  )

  echo -n "  $module_name: $dep_count deps (budget: $budget) ... "

  if [[ $dep_count -gt $budget ]]; then
    echo "OVER BUDGET"
    echo "    Reduce deps or justify increase in scripts/checks/check-dep-budgets.sh"
    OVER+=("$module_name: $dep_count/$budget (entry: [\"$mod\"])")
    failed=1
  else
    remaining=$((budget - dep_count))
    echo "OK ($remaining slots remaining)"
  fi
done

echo ""
if [[ ${#OVER[@]} -gt 0 ]]; then
  echo "OVER BUDGET SUMMARY (the composite buries these — every offender, one line):"
  for o in "${OVER[@]}"; do echo "  OVER: $o"; done
  echo "  Fix: raise the budget entry WITH a same-change justification comment (the datastar B3 / systemadapter deriver precedents), or reduce the module's direct requires."
fi
if [[ $failed -eq 0 ]]; then
  echo "✓ All modules within dependency budget"
else
  echo "✗ Dependency budget exceeded"
  exit 1
fi
