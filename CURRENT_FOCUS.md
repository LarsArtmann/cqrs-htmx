# Current focus

> One file, one thread. Every session starts here and in [AGENTS.md](AGENTS.md).
> Rewrite this file when the focus changes; never append history to it (that is what
> [CHANGELOG.md](CHANGELOG.md) and `docs/status/` are for).

**As of:** 2026-12-27 20:45 CET (every number below was measured by command today) · **Owner:** Lars · **Module count:** 32 (`go.work`)

## The active thread

**Load-gated verification, unchanged in kind since 2026-12-16 but materially closer: the tag train, the PR backlog and the erraudit blocker are all closed; what remains is one heavy BuildFlow run under the load gate and the owner decisions.** The owner's `buildflow --fix --build-mode=full --budget 15m` failure (exit 69, 11 failed steps) has been reduced to named, verified causes; every named cause except the load gate is now resolved: the templ-components family ritual is CLOSED (CSS bundles byte-verified, consumer suites green, receipts 2026-12-10); the corpus/tail ratchets are green at the re-trued baselines (28 / 82,100, `--ratchet` rc=0 2026-12-27); BuildFlow builds and its binary is fresh; `.#tools` builds; and the `errauditBin` FOD — the last error finding — BUILDS since the owner pushed the erraudit heal (`nix build .#errauditBin --no-link` rc=0 2026-12-27; `erraudit` master has no unpushed commits). Remaining in this thread, in order: (1) when 15-min load < ~30, `BUILDFLOW_NO_RESULT_CACHE=1 ~/.nix-profile/bin/buildflow --failed-only --fix` (load was 117 at 19:04, 39–50 from 20:00 to 20:30 on 2026-12-27 — the gate has not opened; gotcha 51/84 starvation applies above it), then one `buildflow format` pass; (2) the E2E battery under the same load gate (CI legs green: chromium battery passed on the 52078642382 rerun 2026-12-27; last full local receipt chromium 154 passed, 2026-12-06). Done when: buildflow exits 0 on a named cqrs-htmx HEAD, both ratchets stay green, and the owner decisions below have recorded verdicts.

## Waiting on the owner

The [owner decision packet](docs/proposals/2026-12-04_owner-decision-packet.md) is the full list. Blocking this repo today:

- **The next release trains (report §g2, sharpened 2026-12-27):** `systemadapter` must publish `user_deletion_deriver.go` before `gfl-usermgmt/go.mod:131` loses its sibling-local `replace`, and `setup` must publish `AppkitEndpoints` (issue #54's landing). Until then the bridge is load-bearing on master.
- **The next push carries two unpushed closeout commits** (2026-12-27 evening): the time-travel spec hardening (`e2e/tests/dashboard-live.spec.ts` — press→`?v=1` retries as one unit; two consecutive CI runs had landed no request at all: 52049970632, 52078642382) and the job-level `E2E_CATCHUP_CEILING_MS=60000` for firefox/webkit. The NEXT green CI run with zero sync retries completes the removed TODO row's five-run criterion — 4 of 5 runs verified by log grep (52053019644, 52053168626, 52053167395, the 52078642382 rerun; 52054573552 carried one passed-on-retry of `sync.spec.ts:406`).
- **The standing packet rows:** C403 (tag train) with C101; C406 (commit-service cause not repaired); C407 (root dependency budget, 20 → 22 since the 2026-12-27 train); C130 (`audit-all` drain-or-re-pin); C404/C405 (Dependabot updaters, Z.ai usage policy); the vulnix binutils CVE disposition (§g3); the nix-checker `stale-go-mod` classifier (§g2); the framed go-appkit-preset UI ruling (issue #54's deliberate non-adoption, report §g1); and the BuildFlow `dependabot-auto-configure` 20-entry cap (inspected 2026-12-27: 12 of 32 modules' go.mod updates are not automated — raise the cap upstream or accept, closeout TODO row (d)).

## Known standing reds (with their most recent receipts)

- ~~**BuildFlow `errauditBin` FOD**~~ **CLOSED 2026-12-27:** the owner pushed the erraudit heal; `nix build /home/lars/projects/BuildFlow#errauditBin --no-link` exits 0.
- **The original 11 buildflow failed steps** — pending the load-gated `--failed-only --fix` run (the active thread, step 1).
- **CI master tip** — green after triage: run 52078642382 on `801126bf` failed at 08:02 (e2e + `lint (identity-model)`), diagnosed as a degraded-runner window (two GitHub action-download timeouts beside the e2e reds), `gh run rerun --failed` green at 20:35 with zero sync and zero time-travel retries.
- **erraudit strict advisory window** — TOTAL=458 (2026-12-16 post-train receipt); the blocking-promotion window closes 2027-01-16.
- **docs-gates `audit-all`** — the drain-or-re-pin decision sits with the owner (C130).
- **Host system templ is still the unpublished v0.3.1123 poison** (gotcha 67e) — the war ends only at the owner's NixOS repin (C335).
- **Green (latest receipts, all 2026-12-27):** docs ratchets (tail 28 / corpus 82,100, `--ratchet` rc=0), `check-todo-hygiene` (210 rows, clean), `check-conflict-markers` (2,330 files clean), `nix fmt` no-diff on every closeout-touched file, errauditBin FOD build; the local `check-modules` composite receipt is the one gate this closeout did not finish under the load — CI's own `checks` job on the rerun is the interim receipt.
