# Current focus

> One file, one thread. Every session starts here and in [AGENTS.md](AGENTS.md).
> Rewrite this file when the focus changes; never append history to it (that is what
> [CHANGELOG.md](CHANGELOG.md) and `docs/status/` are for).

**As of:** 2026-12-06 11:42 CET (every number below was re-measured by command that day) · **Owner:** Lars · **Module count:** 31 (`go.work`)

## The active thread

**The owner lands the working tree on origin and turns master green.** The whole-backlog plan (2026-12-03 to 2026-12-06) sits uncommitted in this tree: 60 entries by `git status --short | wc -l` (2026-12-06). Nothing commits itself: the host's auto-commit service has deferred every commit of every Go repository since 2026-12-05 14:08:35 (first cqrs-htmx `build-gate` deferral in the `projects-management-automation.service` journal, read 2026-12-06; packet row C406 carries the measured cause). CI on master is red: run 47532303757 on `763f726e` fails seven jobs (`module-architecture`, `build`, `lint (dashboardui)`, `test`, `checks`, `lint (setup)`, `lint (usermgmt)`), for three causes: ten committed conflict markers in two docs (resolved in the working tree), the untagged OAuth2 role mapper (packet row C403), and three dashboardui lint findings (fixed in the working tree 2026-12-06).

Order for the owner: commit and push the working tree; repair or restart the commit service unit (C406); run the tag train (C403 with C101). Done when `git status --short` is empty on master, the CI run on the new tip is green in every job, and the service journal shows a commit instead of a deferral. Closing report of the plan: [docs/status/2026-12-06_10-40_whole-backlog-plan-executed-ten-reports-annotated-and-archived-todo-harvest-landed-ci-reds-fixed-in-the-tree-and-the-landing-waits-for-the-owner_status.md](docs/status/2026-12-06_10-40_whole-backlog-plan-executed-ten-reports-annotated-and-archived-todo-harvest-landed-ci-reds-fixed-in-the-tree-and-the-landing-waits-for-the-owner_status.md).

Behind the landing, in order, by their bold titles in TODO_LIST.md: "Make the CI `checks` job report every step even when one is red", then "Pre-push hook: a hermetic build leg for the modules a push touches", then "Annotate the seven older live reports that have no reader map, then archive them".

Then the root tag train. Unpublished work sits in the modules' `[Unreleased]` sections (bullets counted 2026-12-06: root 57, adminui 10, dashboardui 4, identity-model 5, usermgmt 8, systemadapter 0, datastar 0). `nix run .#train-preflight` is mandatory, identity-model first, then root, then the consumers, then `nix run .#push-and-watch` and `nix run .#verify-remote-tags`. Three pieces are red by construction until the tag exists: "Client tracking, setup stage: land after the next root tag", "Convert `examples/basic` to the props seam and extend the browser gate", "Props-seam adoption across adminui: DEFERRED after the spike".

## Waiting on the owner

The [owner decision packet](docs/proposals/2026-12-04_owner-decision-packet.md) is the full list. Blocking this repo today:

- Hand commit and push of the tree while the service defers (question g1 of the closing report), then repair or restart the commit service unit: C406.
- The tag train: C403 with C101.
- The scheduled Dependabot `go_modules` updaters that die on local `replace` paths: C404.
- The Z.ai usage-limit policy for heavy agents: C405.
- `audit-all` drain or re-pin: C130 (901 unharvested open items against the pin 263, receipt 2026-12-06 10:31).
- Commit policy on the daemon-shared tree: C331.

Older standing questions, each with its packet row: ADR-0038 continuation (C333); `Service.ChangeEmail` ships as changed (C334); the NixOS system templ repin (C335); the K2 multi-instance `idempotency.Store` example (C336); the per-row M2M and adminui decision packets (C337); the `cache.home.lan` substituter prune and provenance probe (C140); strict fail-loud vs one-retry tolerance under shared-worktree transients (C339); the migration-plan W3/W4 gate contradiction (C307).

## Known standing reds (measured 2026-12-06)

- **CI red** on `763f726e` (run 47532303757, jobs measured 2026-12-06): the seven jobs named above; causes are the ten committed conflict markers (resolved in the tree), the untagged role mapper (C403) and the three dashboardui lint findings (fixed in the tree 2026-12-06).
- **Commit service deferring** since 2026-12-05 14:08:35 (`build-gate: tree does not build, commit deferred`, journal read 2026-12-06).
- **docs-gates:** `audit-all` red with 901 unharvested open items against the pin 263; the other nine gates green (freshness, annotate, routing, cadence, stub, citations, stamps, vocabulary, agents; receipt 2026-12-06 10:31).
- **Live tail:** 15 reports in `docs/status/` against the budget of 3 (advisory, 2026-12-06).
- **bench-spike** has no usable receipt: blocked by the untagged role mapper (the setup leg fails to build; receipt 2026-12-06 03:25).
- **A sibling session's in-flight root edits** (`go.mod`, `go.sum`, `htmx/htmx.go`, new `htmx/parity_test.go`, 2026-12-06) share this tree and are not this plan's work.
- **Green:** chromium battery 154 passed (receipt end 2026-12-06 02:28); root suite with `-race` rc=0 (2026-12-06 07:35); dashboardui lint 0 issues (2026-12-06 06:59); erraudit TOTAL=456 (2026-12-05, advisory); `check-todo-hygiene.sh` and `check-docs-links.sh` rc=0 (2026-12-06, run for this rewrite).
