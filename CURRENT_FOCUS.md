# Current focus

> One file, one thread. Every session starts here and in [AGENTS.md](AGENTS.md).
> Rewrite this file when the focus changes; never append history to it (that is what
> [CHANGELOG.md](CHANGELOG.md) and `docs/status/` are for).

**As of:** 2026-12-06 21:23 CET (every number below was re-measured by command that day) · **Owner:** Lars · **Module count:** 31 (`go.work`)

## The active thread

**The owner pushes the landed work and decides packet row C403 (the tag train) so master turns green; the commit is done.** The working tree is clean (0 entries by `git status --short | wc -l` at 2026-12-06 21:11; one transient file back at 21:23 for the daemon's next batch) and HEAD is 25 commits ahead of `origin/master` (`git rev-list --count origin/master..HEAD`, 2026-12-06 21:23: the hand commit `f89de52a` plus heuristic daemon commits, first `4ba3a908` at 14:44:39 with 63 files, latest `ccae734c` at 21:19:54). The auto-commit service commits again under heuristic messages: its first cqrs-htmx commit after the deferral is `4ba3a908` at 14:44:39 (journal of `projects-management-automation.service`, read 2026-12-06 21:02), the unit's current process started at 19:25:44 (`systemctl show`, 2026-12-06), and the cause is not repaired (packet row C406: a fresh sandbox reaches the automounted cache only until its next idle unmount), so the durable repair is still C406. CI on master is red: run 47532303757 on `763f726e` fails seven jobs (`module-architecture`, `build`, `lint (dashboardui)`, `test`, `checks`, `lint (setup)`, `lint (usermgmt)`), for three causes: ten committed conflict markers in two docs (resolved in the working tree), the untagged OAuth2 role mapper (packet row C403), and three dashboardui lint findings (fixed in the working tree 2026-12-06) (re-measured 2026-12-06 21:18).

Order for the owner: push the 25 commits; decide C403 with C101 and run the tag train; keep the commit-service repair (C406) and the hand-commit policy (C408) moving. Done when the CI run on the new tip is green in every job. Closing report of the plan (carries a dated correction of 2026-12-06 20:45 CET): [docs/status/2026-12-06_10-40_whole-backlog-plan-executed-ten-reports-annotated-and-archived-todo-harvest-landed-ci-reds-fixed-in-the-tree-and-the-landing-waits-for-the-owner_status.md](docs/status/2026-12-06_10-40_whole-backlog-plan-executed-ten-reports-annotated-and-archived-todo-harvest-landed-ci-reds-fixed-in-the-tree-and-the-landing-waits-for-the-owner_status.md).

Behind the landing, in order, by their bold titles in TODO_LIST.md: "Make the CI `checks` job report every step even when one is red", then "Pre-push hook: a hermetic build leg for the modules a push touches", then "Annotate the seven older live reports that have no reader map, then archive them".

Then the root tag train. Unpublished work sits in the modules' `[Unreleased]` sections (bullets counted 2026-12-06 21:20: root 57, adminui 10, dashboardui 4, identity-model 5, usermgmt 8, systemadapter 0, datastar 0). `nix run .#train-preflight` is mandatory, identity-model first, then root, then the consumers, then `nix run .#push-and-watch` and `nix run .#verify-remote-tags`. Three pieces are red by construction until the tag exists: "Client tracking, setup stage: land after the next root tag", "Convert `examples/basic` to the props seam and extend the browser gate", "Props-seam adoption across adminui: DEFERRED after the spike".

## Waiting on the owner

The [owner decision packet](docs/proposals/2026-12-04_owner-decision-packet.md) is the full list. Blocking this repo today:

- The push of the 25 unpushed commits (the commit is done; the daemon commits under heuristic messages meanwhile).
- The tag train: C403 with C101.
- The commit-service repair (cause not repaired, unit restarted 19:25:44): C406.
- The hand-commit policy on the daemon-shared tree: C408 (with C331).
- The root dependency budget: C407 (20 direct requires against the budget of 19 since `f89de52a`; `check-dep-budgets.sh` rc=1, 2026-12-06 21:06).
- A released CHANGELOG bullet corrected in place: C409.
- The scheduled Dependabot `go_modules` updaters: C404; the Z.ai usage-limit policy: C405.
- `audit-all` drain or re-pin: C130 (897 unharvested open items against the pin 263, receipt 2026-12-06 20:48).

Older standing questions, each with its packet row: ADR-0038 continuation (C333); `Service.ChangeEmail` ships as changed (C334); the NixOS system templ repin (C335); the K2 multi-instance `idempotency.Store` example (C336); the per-row M2M and adminui decision packets (C337); the `cache.home.lan` substituter prune and provenance probe (C140); strict fail-loud vs one-retry tolerance under shared-worktree transients (C339); the migration-plan W3/W4 gate contradiction (C307).

## Known standing reds (measured 2026-12-06)

- **CI red** on `763f726e` (run 47532303757, re-measured 2026-12-06 21:18): the seven jobs named above; causes are the ten committed conflict markers (resolved in the tree), the untagged role mapper (C403) and the three dashboardui lint findings (fixed in the tree 2026-12-06).
- **Commit service commits again under heuristic messages** since 14:44:39 (unit process restarted 19:25:44, read 2026-12-06); the C406 cause is not repaired, so deferrals can return.
- **docs-gates:** `audit-all` red with 897 unharvested open items against the pin 263; the other nine gates green (freshness, annotate, routing, cadence, stub, citations, stamps, vocabulary, agents; receipt 2026-12-06 20:48).
- **Root dependency budget (C407):** the root module carries 20 direct requires against its budget of 19, over budget (`check-dep-budgets.sh` rc=1, 2026-12-06 21:06); every other module OK.
- **Branching-flow red (local-only gate):** new findings against the `docs/analysis/branching-flow-baseline.sarif` baseline of 2026-11-28 (+49 added, -43 removed, ~171 modified; measured 2026-12-06 21:03).
- **Live tail:** 11 reports in `docs/status/`, level with the ratchet pin `docs/status/TAIL_BASELINE` (11), absolute budget 3 (advisory, 2026-12-06 21:04).
- **bench-spike** has no usable receipt: blocked by the untagged role mapper (the setup leg fails to build; receipt 2026-12-06 03:25).
- **Green:** chromium battery 154 passed (receipt end 2026-12-06 02:28); root suite with `-race` rc=0 (2026-12-06 07:35); dashboardui lint 0 issues (2026-12-06 06:59); erraudit TOTAL=456 (2026-12-05, advisory); release train and strict-lag green, 0 unpublished and 0 train lag (2026-12-06 21:02 and 21:18), the `go-health-dashboard` pins at v0.15.0 in health, `e2e/server`, `examples/samber-do-demo` and `integration_test` (measured 21:02), the health, examples and integration_test legs bumped in `a9ee9953` (18:59:44); `check-todo-hygiene.sh` and `check-docs-links.sh` rc=0 (2026-12-06 21:18 and this truing).
