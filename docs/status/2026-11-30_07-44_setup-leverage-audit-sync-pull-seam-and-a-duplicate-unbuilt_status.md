# Status — the setup leverage audit: the sync-pull seam landed, a duplicate tracking seam was built and unbuilt, and `master` carries all of it unpushed

**Date:** 2026-11-30 07:44 CET · **Branch:** `master` · **HEAD:** `1de51b68`
(`git rev-parse --short HEAD`, run at report time; `master...origin/master` reads `ahead 9`)

**Scope line.** VERIFIED at report time, by command, at `1de51b68` (this run: the build and
verify work of 05:5x–06:14, re-verified 07:37–07:44; the auto-commit daemon committed the final
tree at 07:44:17 as `1de51b68`, 16 files, after an 84-minute gap — its previous commit was
`153a0396` at 06:11): `go test ./setup/ -count=1 -race` ok (11.3s);
`cd setup && GOWORK=off go test ./... -count=1` ok (10.1s); `GOWORK=off go vet ./...` rc=0;
`GOWORK=off go mod tidy -diff` rc=0 (no `go.mod` change); `golangci-lint run ./...` in `setup`
0 issues; `scripts/checks/check-cqrs-lint.sh setup` strict, zero findings;
`check-route-postures.sh` green over all five modules (setup: 6 manifest tests);
`check-coverage-threshold.sh setup` 93.0% against 80; `check-skill-claims.sh` (257 symbols),
`check-readme-splitbrain.sh` (116), `check-skill-snippets.sh` (51 fences),
`check-domain-counts.sh` (33 events / 27 commands), `check-docs-links.sh` (2,158 links),
`check-conflict-markers.sh` (2,213 tracked files) all rc=0; the COMMITTED tree built hermetically
from a `git archive HEAD setup` checkout (`GOWORK=off go build ./...` rc=0, `go vet` rc=0), and
the same probe on the earlier tip `153a0396` printed `undefined: cqrshtmx.TrackingSink`,
`TrackerScriptHandler`, `TrackHandler`, `TrackerScriptTag`; `usermgmt/es_event_catalog.go`
counted: 33 distinct event types (15 User, 7 Tenant, 5 auth, 3 Membership, 3 Bot);
`sync/sync-client.js` read for its URL discovery (`data-sse-url`, `data-sync-pull-url`,
`data-sync-push-url`, worker derived from its own script path); `git merge-tree --write-tree
--name-only HEAD feat/client-tracking-setup` = 4 conflicts (`AGENTS.md`,
`setup/config_paths.go`, `setup/mount.go`, `setup/README.md`); `gh run list` (last 10):
newest `CI` run `46231318468` success on 2026-11-29 05:57, `train-lag` `46347369479` success on
2026-11-30 03:29, five `Dependabot Updates` failures on 2026-11-29 13:11–13:12.

NOT VERIFIED, and why: CI on today's nine commits (unpushed — nothing has run on them);
`nix run .#check-modules` as a composite, `.#coverage-gate`, `check-branching-flow`,
`check-module-isolation` (including the examples leg), the 26-module `check-cqrs-lint`
(only `setup` ran), `.#e2e-fast-slice` and the chromium battery (no default route changed),
`check-erraudit-strict`, `.#bench-spike` — all deferred: the load average was 43 on 32 cores
from two concurrent CI BuildFlow jobs, and gotcha 51 is spawn starvation under exactly that;
the cause of the five Dependabot failures (run names only — the updater log needs write
access); the reason for the daemon's 84-minute gap (no process I could name, no log under
`~/.local/state/buildflow`, no git lock); every setup surface I did not open in code —
`NewAPITokenMiddleware`, `MethodOverrideMiddleware`, `OpenAPISpecHandler`, `health.NewProbe`
were read in README / SKILL / AGENTS only, so they are candidates in §c, not findings; the
`systemadapter` "27-event TypeDecoder" count (AGENTS line 72, guide line 167 — not counted);
the content of `feat/client-tracking-setup` beyond its `git log` and `--stat` (3,174 lines, not
read).

Everything below is limited to this run's own work and what it noticed on the way.

---

## a) FULLY DONE

| # | Item | Receipt |
| --- | --- | --- |
| a1 | **The frontend-sync read half has a `setup` seam.** `Config.SyncPullPath`, `SyncPullFilter`, `SyncBackendID`, `SyncClientPath`, `SyncWorkerPath`; `attachSyncPull` (fail-fast when the shared store is not an `event.Journal`), `mountSyncPull` (session middleware + `RequireSession`; two public static scripts beside the pull), `Bundle.SyncClientScriptTag()`, `syncPullPostures()`. `New` rejects a pull without a filter and any pull in the `DisableService` shell. The write half deliberately stays on the consumer's root `App` | `setup/sync_pull.go` (100 lines); `setup/config.go`, `config_paths.go` (5 constants, the three path tables, the defaults, `validateSyncPull`), `config_validate.go`, `bundle.go`, `setup.go`, `mount.go`, `route_postures.go`; committed in `1de51b68` |
| a2 | **Six tests pin the seam:** 401 without a session; the filter hides every event that is not `UserRegistered`; `backendId` round-trips; both scripts serve; a default bundle declares no `/sync*` manifest row and an empty script tag; `SyncPullPath` without a filter and inside the shell are rejected naming the field; manifest rows are `GET /sync/pull` authenticated, the scripts public, and a `-` mount declares no row | `setup/sync_pull_test.go` (213 lines); in the `check-route-postures.sh` run above |
| a3 | **The gate battery of the scope line is green on the final tree**, including the hermetic build of the committed tree | scope line |
| a4 | **Docs written for the seam:** `setup/README.md` (four config rows and the "Frontend sync pull" section), `setup/doc.go`, `docs/guides/frontend-sync.md` (one paragraph), `FEATURES.md` (the Offline Event Pull row), `AGENTS.md` (the setup bullet), root `CHANGELOG.md` (one entry) | committed in `153a0396` and `1de51b68` |
| a5 | **Two stale event-catalog counts fixed against source:** `setup/README.md` said the catalog serves "21 identity events", `AGENTS.md` said "pre-registers all 27 events (13 User, …, 4 Tenant, 2 Bot …)", `docs/guides/event-catalog-guide.md` said "the same 27-event". The table has 33 (15 / 7 / 3 / 3 / 5) | `grep -c "eventType:" usermgmt/es_event_catalog.go` = 33; committed in `153a0396` (README) and `1de51b68` (AGENTS, guide) |
| a6 | **The duplicate tracking seam is out of the tree.** `1de51b68` deletes `setup/tracking.go` (104 lines) and `setup/client_tracking_test.go` (274 lines) and reverts their sentences in README, SKILL, FEATURES, AGENTS, CHANGELOG | `git show --stat 1de51b68`: 16 files, 68 insertions, 554 deletions |
| a7 | **This report, its corpus ledger paragraph and the two baselines** (`docs/CORPUS_BASELINE` re-trued to the measured count, `docs/status/TAIL_BASELINE` 34 → 35) | measured after this file was written; both `--ratchet` runs green |

## b) PARTIALLY DONE

| # | What works now | What remains open | Blocker | Effort |
| --- | --- | --- | --- | --- |
| b1 | The seam is committed (`1de51b68`) and green on every gate in the scope line | unpushed (`ahead 9`); no CI run has seen it; the composite gates of the NOT VERIFIED list are not run; no `setup/v4` tag | push = owner action; gates deferred under load | S for the push-watch, M for the composite battery |
| b2 | Docs of a4 | not written: `.agents/skills/cqrs-htmx/SKILL.md` (the `setup` module row, a pointer from its frontend-sync material), `docs/guides/fullstack-wiring.md`, `docs/guides/setup-vs-hand-wiring.md`, `CURRENT_FOCUS.md` (still "As of 2026-11-28"; it lists neither the seam nor the nine unpushed commits), a TODO row for the follow-ups | none | S each |
| b3 | The README example passes the fence gates | it calls an undefined `maySee(r, evt)` — a reader has to invent the mandatory permission predicate, and `setup` ships no ready-made filter | design (question 2) | S for the doc, M for a helper |
| b4 | `attachSyncPull` rejects a store that is not an `event.Journal` | that branch has no test (reachable only through an adopted service over a non-replaying store) | none | S |
| b5 | The duplicate is gone from the tip | it stays in local history across five daemon commits (`0db194fb` … `153a0396`, unpushed); pushed as-is, the add-and-remove reaches origin, and `153a0396` in the history cannot build hermetically | squash = history rewrite = owner-gated; the same commits carry sibling edits from `240ea1b9` | S if squashed |
| b6 | This report is written | HARVEST into `TODO_LIST.md` / `ROADMAP.md` not run — by instruction (wait) | the word | S |

## c) NOT STARTED

| # | What is planned | Why not started | Still wanted? |
| --- | --- | --- | --- |
| c1 | A ready-made `SyncPullFilter` (session- or tenant-scoped) so the mandatory filter is one call | needs a design: which identity facts decide visibility (role, tenant, stream type) | yes, if question 2 keeps the filter mandatory |
| c2 | The write half: `SyncPushPath` mounting `App.SyncPushHandler()` beside the pull | needs a root `App` in the bundle — `setup` composes none (question 3) | owner decision |
| c3 | `Bundle.App` plus bundle-wide `ContextEnrichmentMiddleware` (request ID, correlation ID, device key on every bundle route, not only where a route opts in) | the largest leverage item this audit found, and the largest API change | owner decision |
| c4 | A bot API-token accessor on the bundle (`NewAPITokenMiddleware`, `RequireBot`) | noticed: the setup README's config table has no row for it; not grepped in `setup/` | verify first |
| c5 | htmx self-hosting knobs (core 2.0.11, htmx 4, the `cqrs-query` and idiomorph extensions) | `mount.go` serves only the SSE extension and the DataStar SDK | probably — S |
| c6 | `MethodOverrideMiddleware` (RFC 10008 QUERY fallback) in the bundle chain | noticed in the skill; the README's chain description has no slot for it | decision |
| c7 | An OpenAPI spec mount (`OpenAPISpecHandler`) | a spec needs an `App` — rides with c3 | with c3 |
| c8 | Detailed readiness through `health.NewProbe` (per-projection durations) as an opt-in | wire-shape change; `/health` is the non-detailed `ReadinessHandler` today | decision |
| c9 | An `auditlog` bridge seam, or a wiring recipe | different shape (`do.InjectorOpts`); the bundle has no injector | decision |
| c10 | The ADR-0051 setup stage: build the service through `systemadapter` / `system.New` and a `Recommended*Deployment` preset | the migration is in progress elsewhere; the tracking branch already takes a `metaengine.StreamLogBackend` | follow ADR-0051 |
| c11 | A dispatch-gate helper on the bundle | `Service` does not export its dispatcher; feasibility unknown | verify first |
| c12 | An example and a browser proof: `examples/setup-demo` opts into the pull, one e2e spec | not started; the tracking branch's `e2e/tests/tracker.spec.ts` is the pattern | yes |
| c13 | A "deliberately not wired" list in `docs/guides/setup-vs-hand-wiring.md` (huma, legalparty-model, authztest, systemadapter, …) | not started; it would have answered half of the original question from a recorded decision | yes — S |
| c14 | An advisory leverage gate: root's mountable handlers against `setup.Config`, printing the unwired ones | idea only | worth considering |
| c15 | A shell gate for the pull (`DisableService` plus a consumer gate) | the config docs promise "an injectable gate in a future release" | decision |
| c16 | Tracking Stage 2 (`feat/client-tracking-setup`) | parked behind root `v4.20.0` (TODO row 167); untouched here | yes — owner tag |

## d) TOTALLY FUCKED UP

| # | What is broken or wrong | Severity | Root cause | Mitigation / state |
| --- | --- | --- | --- | --- |
| d1 | **I rebuilt a seam that already existed.** `setup/tracking.go` and `setup/client_tracking_test.go` duplicated Stage 2 of client tracking, which has been finished on `feat/client-tracking-setup` since 2026-11-28 — TODO row 167 says so in its first sentence | Medium: about a quarter of an hour of edits by the commit times (06:00 → 06:12), two files added and deleted again in local history, and d2 | I never read `CURRENT_FOCUS.md` or the TODO rows naming my module before designing, never listed branches or worktrees, and ran the workspace tests before any hermetic check. The hermetic `check-route-postures.sh` run exposed the root-tag gap; only then did I look | Removed in `1de51b68`; stays in unpushed history (b5) |
| d2 | **For 104 minutes the tip of local `master` could not build hermetically** (06:00 `0db194fb` → 07:44:17 `1de51b68`): `setup` referenced `cqrshtmx.TrackHandler` & co., which the pinned root `v4.19.1` does not have | High if pushed; it was not | the daemon commits intermediate states every 3–4 minutes (gotcha 73) and I edited on the shared `master` tree; the pre-commit hook has no hermetic-compile leg and the pre-push hook runs release-train and version-drift only | Healed at `1de51b68` (the archive probe: rc=0). Not pushed. |
| d3 | **I told you "all five routes in `RoutePostures()`" for the sync seam. It is three** — the pull and two scripts; "five" counted the two tracking routes I had already decided to remove. CHANGELOG and README say three | Low: a wrong number in a chat summary; no code or doc carries it | I wrote the summary from memory after the revert instead of from the manifest | Corrected here; e5 |
| d4 | **My last message said "Verified" with five gates and called the work done.** Not run then: cqrs-lint, the corpus and tail ratchets, module isolation, branching-flow. I also did not say that the daemon had already committed the duplicate | Low — nothing has failed since — but "done" was claimed on a partial battery, and the committed intermediate was left unsaid | I treated the gates I happened to run as the battery | The scope line now separates run from not-run; f9 |
| d5 | **`docs/CORPUS_BASELINE` (72,929) sits 11 lines under the committed corpus (72,940).** +2 are this session's `frontend-sync.md` paragraph, +9 are sibling commits (`docs/decisions/2026-11-24_adminui-gated-surface-ui-specs.md` +8, `docs/proposals/2026-11-14_adminui-next-wave-owner-decisions-d1-d3.md` +1) — `check-docs-corpus-budget.sh --ratchet` is red at `1de51b68` | Medium: the `checks` job would fail on a push | growth committed without the same-change ledger — mine included | Re-trued with this report's ledger paragraph (a7) |
| d6 | **The live report tail goes 34 → 35 with this file**, against a target of 3 and an archive threshold of 15 (19-05 report, f2); `TAIL_BASELINE` rises with it | Low, but the wrong direction, again | sessions write reports faster than the archive round runs | Raised 34 → 35 same-change; archive this report first once harvested (f6) |
| d7 | **The tracking branch's rebase now conflicts in four files** — `AGENTS.md`, `setup/config_paths.go`, `setup/mount.go`, `setup/README.md` (seven before the removal landed) | Medium: one more manual step in TODO 167's sequence, on the critical path to the tag train | my sync hunks sit where the branch adds its tracking hunks: the same path tables, the same mount point after `mountEventFeeds`, the same AGENTS bullet | Expected and listed for the rebase (f4); not avoided |
| d8 | **The daemon left the final tree uncommitted from 06:14:20 to 07:44:17 — 84 minutes** — while its cadence during the active turn was 3–4 minutes | unknown; a session that ends its turn with uncommitted work is exposed for that long | unknown. No process I could name, no log under `~/.local/state/buildflow`, no git lock. A hypothesis only: the attempt at about 06:17 met a BuildFlow pre-commit under heavy load and was not retried until the next session activity | Resolved by the 07:44 commit; the cause is open (f7) |
| d9 | **Five Dependabot updater runs failed on 2026-11-29 13:11–13:12** (`/huma`, `/e2e` npm, `/usermgmt`, `/`, `/integration_test`) — the "4 of the last 5 runs are not green" in my brief was this, and I inspected one of the five | unknown until the updater logs are read | not inspected beyond the run list | f30 |
| d10 | **The first cuts of my tests were sloppy and the daemon committed them** — a nonsense string comparison, two dummy package-level variables, an unused sink, and assertions that forgot the login page answers 200 on every unmounted path. All fixed before the final tree, but the first cuts are in unpushed history | Low | I wrote assertions from intent before I understood the mount semantics | Fixed in `sync_pull_test.go`; history is b5 |

## e) WHAT WE SHOULD IMPROVE

| # | Practice that is suboptimal | Impact | Suggested fix |
| --- | --- | --- | --- |
| e1 | **Session start.** `AGENTS.md` names `CURRENT_FOCUS.md` as the active thread and `docs/runbooks/session-start.md` prescribes three commands; I read the skill and the module and skipped both | d1, d2 | make the start mechanical: read `CURRENT_FOCUS.md` and the TODO rows that name your module, and list `git worktree list` plus `git branch --no-merged` BEFORE designing. Then mechanize it: `scripts/tools/preflight-tree-check.sh` warns when an unmerged branch's diff touches the files you are editing (warn-only, fixture self-test) |
| e2 | **Hermetic first.** A workspace `go test` was green for about a quarter of an hour on a tree that could not ship | d2 | after adding a file that imports a root symbol, run `GOWORK=off go build ./...` for that module before any workspace test |
| e3 | **Shared tree.** Non-trivial work on `master`'s working tree lets the daemon commit half-finished states | d2, d10 | private worktree, one named patch, fast-forward `master` — the 19-05 report's g1; this session is its fourth data point (question 1) |
| e4 | **"Done" on a partial battery.** The gate list lives in `AGENTS.md` "Gates"; a done-claim named five | d4 | a done-claim names every gate it ran and every gate it did not |
| e5 | **Numbers from memory.** "Five routes" | d3 | counts in a summary come from a command (`grep -c`, the manifest), pasted |
| e6 | **A gate with a blind spot.** `check-domain-counts.sh` was green while two living docs said 27 against a source of 33 | a5 | match the `pre-registers all NN events` and `same NN-event` phrasings (f27) |
| e7 | **A README example whose only callback is undefined.** The mandatory filter is shown as `maySee(r, evt)` | b3 | show a concrete predicate, or ship a helper (c1) |
| e8 | **Hook coverage.** The pre-commit hook checks conflict markers, large files and release-train (advisory); nothing compiles the staged module hermetically | d2 | a fast hermetic-compile leg for the touched module — or e3, which makes it unnecessary |
| e9 | **Report cadence.** The tail grows with every session; the archive round does not run | d6 | archive before writing: the next report replaces one |

## f) Up to 50 things we should get done next

Ordered by impact per unit of effort. `[P0]` = before building further; `[P1]` = next session;
`[P2]` = soon; `[P3]` = backlog. **Bold** items are owner-gated. Items marked "carried" come
from the 2026-11-28 19:05 report and were not re-verified here. The list has 44 entries: I
stopped where padding would have started.

| # | Task | Impact · Effort · Category | Why / done-when |
| --- | --- | --- | --- |
| f1 | `[P0]` **Push `master` (nine commits) and watch CI** — `nix run .#push-and-watch` | Critical · S · Delivery | `CI` green on the tip, `checks` job included; today's commits have never run |
| f2 | `[P0]` **Decide on a squash of `cfe8d713..HEAD` before the push** so the add-and-remove of the duplicate never reaches origin | Medium · S · Cleanup | a named history, or a recorded "no" — `240ea1b9` carries sibling edits, so this is not mine to do |
| f3 | `[P0]` **Root tag `v4.20.0`** (carried f4; `CURRENT_FOCUS.md`) | Critical · S · Release | tag pushed; TODO rows 165, 166, 167 unblock |
| f4 | `[P0]` After the tag: rebase `feat/client-tracking-setup` onto `master`, expecting conflicts in `AGENTS.md`, `setup/config_paths.go`, `setup/mount.go`, `setup/README.md` | High · M · Cleanup | the six hermetic checks of TODO 167 green; fast-forward |
| f5 | `[P0]` HARVEST this report and the 19-05 report into `TODO_LIST.md` / `ROADMAP.md` (carried f1, f5, f6) | High · M · Documentation | `docs-gates freshness` PASS; one landing per report |
| f6 | `[P0]` Archive this report first once harvested, and lower `TAIL_BASELINE` under 35 (carried f2: 35 live reports against a threshold of 15) | Medium · S · Documentation | `cadence` PASS; manifest row; baseline lowered in the same change |
| f7 | `[P0]` **Explain the daemon's 84-minute gap** — log, health, or trigger condition | High · S · Investigation | a written cause; a session knows whether uncommitted work survives its turn |
| f8 | `[P0]` **audit-all: drain or re-pin** (carried f3) | Medium · owner · Documentation | owner decision recorded |
| f9 | `[P1]` Run the deferred battery on the final tree: `nix run .#check-branching-flow` (the tracking branch had to refresh its SARIF baseline for its fields — five new `Config` fields may add a finding), `check-module-isolation` with the examples leg, `.#coverage-gate`, `.#e2e-fast-slice` | High · M · Quality | every one green on an idle machine; a finding is triaged in the same change |
| f10 | `[P1]` Internal test for the `attachSyncPull` rejection of a non-`Journal` store (`setup.sync_pull_requires_journal`) | Medium · S · Quality | the error branch is covered |
| f11 | `[P1]` Document the seam in `.agents/skills/cqrs-htmx/SKILL.md` — the `setup` module row and a pointer from its frontend-sync material | High · S · Documentation | `check-skill-claims` green with the new symbols |
| f12 | `[P1]` Add the sync-pull opt-in to `docs/guides/fullstack-wiring.md` and `docs/guides/setup-vs-hand-wiring.md` | Medium · S · Documentation | both guides name `SyncPullPath` |
| f13 | `[P1]` Replace the undefined `maySee(r, evt)` in the `setup/README.md` example with a concrete predicate, or say in the sentence that it is consumer code | Medium · S · Documentation | a reader can paste the example |
| f14 | `[P1]` Re-true `CURRENT_FOCUS.md`: "As of" date, the sync-pull seam among the unreleased work, the nine unpushed commits | Medium · S · Documentation | the file matches `git log origin/master..HEAD` |
| f15 | `[P1]` `examples/setup-demo`: opt into `SyncPullPath` with a real filter; one browser assertion in the e2e battery (pattern: the branch's `e2e/tests/tracker.spec.ts`) | Medium · M · Feature | the example suite and the spec are green |
| f16 | `[P1]` A ready-made filter helper in `setup` (session- or tenant-scoped) — after question 2 | High · M · Feature | the README example calls it |
| f17 | `[P1]` Tag `setup/v4` with the next train (after root `v4.20.0`, in the `CURRENT_FOCUS.md` order) | High · S · Release | consumers can `go get` the seam |
| f18 | `[P1]` `Bundle.App` + bundle-wide enrichment + `SyncPushPath` — after question 3 | High · L · Feature | an ADR first; `App.SyncPushHandler()` mounted beside the pull |
| f19 | `[P2]` Verify c4–c11 in code (bot token middleware, `MethodOverrideMiddleware`, `OpenAPISpecHandler`, `health.NewProbe`, `auditlog`, dispatch gate): grep `setup/` for each, then decide | Medium · S · Investigation | each is a one-line verdict: wire, recipe, or not |
| f20 | `[P2]` htmx self-hosting knobs in the bundle (core, htmx 4, `cqrs-query` + idiomorph bundle) | Medium · S · Feature | a bundle can self-host htmx without CDN tags |
| f21 | `[P2]` Record the "deliberately not wired" list in `docs/guides/setup-vs-hand-wiring.md` | Medium · S · Documentation | the next leverage audit starts from a decision, not a re-derivation |
| f22 | `[P2]` An advisory leverage gate: root's mountable handlers against `setup.Config` | Low · M · Tooling | one command prints what `setup` does not wire |
| f23 | `[P2]` A shell gate for the pull (`DisableService` + consumer gate) | Low · S · Feature | the "injectable gate" the config docs promise exists for one surface |
| f24 | `[P2]` Rename the cross-file test helper `newMachineBundle` to `newBundleServer` — it now serves the sync tests too | Low · S · Cleanup | name tells the truth |
| f25 | `[P2]` Add the parked-branch probe to `scripts/tools/preflight-tree-check.sh` (warn-only) with a fixture self-test | High · S · Tooling | a fixture with an unmerged branch touching the edited file warns; a clean fixture stays silent |
| f26 | `[P2]` Gotcha 74 in `docs/gotchas.md` + the AGENTS index: "a seam you are about to build may be parked on a branch behind a tag — read `CURRENT_FOCUS.md` and the TODO first" | Medium · S · Documentation | the next session finds it in the index |
| f27 | `[P2]` Extend `check-domain-counts.sh` to the `pre-registers all NN events` and `same NN-event` phrasings, with a fixture case | Medium · S · Tooling | a planted 27 in AGENTS fails the gate |
| f28 | `[P2]` Count the `systemadapter` decoder: AGENTS line 72 and guide line 167 say "27-event"; the catalog table has 33 | Low · S · Documentation | both numbers match source |
| f29 | `[P2]` A fast hermetic-compile leg in the pre-commit hook for the touched module | High · M · Tooling | a staged `setup` file that imports an unreleased root symbol fails the commit |
| f30 | `[P2]` Dependabot: read the five updater logs (write access on the Dependabot page) and fix the cause | Medium · S · Dependencies | `Dependabot Updates` runs green |
| f31 | `[P2]` `lsp_restart` after this report: gopls still reports the deleted `setup/tracking.go` (gotcha 14) | Low · S · Tooling | diagnostics match the tree |
| f32 | `[P3]` `Mount`'s doc comment: mention the opt-in mounts (machine endpoints, sync pull, scripts) next to the default route layout | Low · S · Documentation | the comment lists every mount |
| f33 | `[P3]` `setup/README.md` "What you get": one line pointing from the default-route table to the opt-in rows | Low · S · Documentation | a reader finds `SyncPullPath` from the top |
| f34 | `[P3]` The docs-gates battery after the harvest (it read 8 PASS, 2 FAIL — `audit-all`, `cadence` — on 2026-11-28; not run here) | Medium · M · Documentation | 10 PASS, or a recorded pin |
| f35 | `[P3]` `e2e/server` and the examples: root pin bumps after `v4.20.0` (part of TODO 167's `bump-dep` sweep) | Medium · S · Dependencies | `check-module-isolation.sh --examples` green |
| f36 | `[P3]` Finish the 19-05 report's open verification passes (carried f6) | Medium · M · Quality | four tables on disk |
| f37 | `[P3]` Annotate the 2026-11-27 16:39 report with the writer (carried f5) | Low · M · Documentation | `check-rows` clean on the file |
| f38 | `[P3]` Sibling edits in the shared tree (`docs/decisions/`, `docs/proposals/`, `adminui/`, `dashboardui/`, `MM AGENTS.md` at session start) — one writer per worktree (gotcha 47) | Medium · owner · Process | the §g.1 decision of the 14:00 report |
| f39 | `[P3]` A squashed-commit discipline for the daemon's own output ("auto-commit N changed file(s)" said 14; the commit carried 16) | Low · S · Tooling | the subject counts what the stat shows |
| f40 | `[P3]` `docs/guides/event-catalog-guide.md` line 167: "21-command + 27-event inventory" — count `DomainConfig()` commands too | Low · S · Documentation | matches source |
| f41 | `[P3]` An e2e assertion that a cookie-less `GET /sync/pull` is 401 behind the bundle's security layer (the Go test covers the bare mount) | Low · S · Quality | one spec |
| f42 | `[P3]` `check-readme-quickstart`-style gate for `setup/README.md` snippets that call undefined helpers (the `maySee` class) | Low · M · Tooling | a fence with a free identifier fails or carries a marker |
| f43 | `[P3]` Write down in `setup/README.md` why the sync scripts default ON beside the pull (the client derives the worker from its own path) — it is in `config.go` only | Low · S · Documentation | the README states the pairing |
| f44 | `[P3]` After f1: `nix run .#verify-remote-tags` once the train's tags follow | Low · S · Release | peeled-ref audit green |

## g) Questions I cannot answer myself

1. **Commit policy — the fourth time, with a fresh incident.** This session edited on the shared
   `master` tree and let the daemon commit; the result was d2 (a tip that could not build
   hermetically for 104 minutes) and d8 (the final tree uncommitted for 84 minutes after my turn
   ended). The harness forbids me to commit without your word, and the question has stood
   through three reports. May a session land named commits on a private branch in its own
   worktree and fast-forward `master` — or is "land one patch for the daemon" the rule? If the
   latter, the daemon's trigger condition needs to be written down, because I could not find it.
2. **Is the filter mandate right?** `New` rejects `SyncPullPath` without `SyncPullFilter`. The
   library principle says never to enforce a default a consumer might disagree with; I overrode
   it because the identity journal carries email addresses in event payloads. I looked for a
   precedent and found two that point opposite ways: the audit stores are rejected fail-fast when
   they cannot list their trail, while a mounted admin panel nobody can reach is only a boot
   warning. Which applies here? Warn-only is a ten-minute change (`validateSyncPull` → a
   `slog.Warn` in `newBundle`) plus one test.
3. **Should `setup` own the CQRS `App`?** The audit found that the bundle composes no root `App`
   and applies no bundle-wide request enrichment; the sync push half, an OpenAPI spec mount and a
   dispatch-gate helper all need one. I cannot settle it by reading: the README ("shared stores +
   the usermgmt service + three panels") argues for staying an identity composition root, the
   skill table ("one-call composition root") and your original question argue for growing, and
   the roadmap decision — if one exists — was outside what you told me to read. A yes is an ADR
   plus `Config.Commands` / `Config.Queries` / `Bundle.App`; a no becomes the recorded list of
   c13 so the question stops returning.

---

_Report written 2026-11-30 07:44–07:5x CET at `1de51b68`; this file, its ledger paragraph and
the two baselines land in the next daemon commit._
