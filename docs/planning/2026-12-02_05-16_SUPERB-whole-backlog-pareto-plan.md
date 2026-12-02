# SUPERB — The Whole Backlog, Ranked: What Unblocks What (Pareto Plan)

**Created:** 2026-12-02 05:16 CET · the planning session (Crush, glm-5.4) · backlog basis:
`TODO_LIST.md` at `4e035a2d` (152 rows), `ROADMAP.md` open questions 1–43, the
2026-12-02 05-12 status report §f, the 2026-11-28 19-05 and 2026-11-30 12-54 reports.
**Plan of record for:** every open row of `TODO_LIST.md` on 2026-12-02. It supersedes
no earlier plan; it sequences them.

**Machine load when this was written:** 79 (1 min average). Every heavy leg below is
marked `[quiet]` and must not run until the one-minute load is below 6.

## 0. How to read the ranking

The backlog has 152 rows and about 430 named items. They are not 430 pieces of work.
Sorted by what they are, they fall into five classes, and the classes are what the
Pareto split is built on:

| Class                           | Rows | Items (about) | What it means                                                                                                                                  |
| ------------------------------- | ---- | ------------- | ---------------------------------------------------------------------------------------------------------------------------------------------- |
| A. Waiting on one root tag      | 7    | 14            | `v4.20.0` is not tagged. Everything behind it is red by construction and turns green with zero code change (gotcha 30).                         |
| B. Session-executable code/doc  | 61   | 150           | Named, bounded, with a verify clause. This is where sessions spend their time.                                                                 |
| C. Owner decisions              | 28   | 46            | A person has to answer. No session can move them. They can be collected into one packet so the owner answers once.                             |
| D. Upstream asks (other repos)  | 17   | 26            | Drafted here, filed in go-cqrs-lite, go-datastar, samber/do, BuildFlow, erraudit. Filing is owner-gated; drafting is not.                        |
| E. Parked or standing           | 39   | 95            | Demand-gated (DataStar Tier 4, Stripe billing), trigger-gated (v5 window, appkit), or a rhythm that never closes (quarterly sweep, train receipt). |

The one-line truth: **one owner action (the tag) and one owner sitting (the decision
packet) move more rows than any week of session work.** Sessions should execute class B
in the order below and should not re-derive class C.

## 1. Step 0 verdicts: rows that are already done or misfiled (errata)

Every row below was checked against the tree by command before it was ranked.

| TODO row | Verdict                               | Evidence                                                                                              |
| -------- | ------------------------------------- | ----------------------------------------------------------------------------------------------------- |
| 156      | Shared-tree branch guard — **DONE**   | `PREFLIGHT_EXPECTED_BRANCH` in `scripts/tools/preflight-tree-check.sh:88-92`, fixture cases in `scripts/selftests/test-preflight-tree-check.sh:114,124`, runbook line `docs/runbooks/session-start.md:17`. The row never recorded it. |
| 204      | README TOC decision — **DONE**        | `df3a9399 docs(readme): add annotated table of contents`; the README carries a 16-entry contents list. The decision was YES. |
| 175      | Recount the e2e specs — **DONE**      | trued 2026-12-02: 104 tests over 26 spec files × 5 servers in AGENTS.md.                                                              |
| 57       | axe sweeps for remaining adminui pages — **DONE by its own text**, box never ticked | the row says "DONE 2026-11-24 … 8/8 green".                                                            |
| 12–14    | Three real tasks filed under **"Status Legend"** | they are P2 work (e2e merge specs, gfl merge feature, legalparty retention test) sitting between the legend and the legend keys. Misfiled, not done. |
| 35, 106  | Two rows over 5,000 characters each, 26 and 3 inline DONE markers | unreadable as tasks; each is a ledger wearing a checkbox. They need splitting (T05).                         |
| 174      | `EventSourcedSetup` field-layout check | zero `*Service` assertions in the five named files (`rg`), so the check is a pin away from done, not an investigation. |
| 167      | adminui double `AllTenants()` scan    | confirmed open: two calls in `adminui/handler_dashboard.go`.                                            |
| 168      | legalparty lint floor                 | confirmed open: `legalparty-model/.golangci.yml` says `go: 1.27.2`.                                    |
| 163      | tracker hardening                     | confirmed open: no GOOS gate, no CI Node step, no `Content-Length` assertion, `t.Skip` at `js_suite_test.go:19`. |

These retirements are applied to `TODO_LIST.md` in the same change as this plan
(rows 156, 204, 175; rows 12–14 move under P2).

## 2. The Pareto split

### 2.1 The 1 % that delivers 51 % — one tag, one push, one packet

Three acts. One is the owner's, one is a session's, one is both.

1. **Tag root `v4.20.0` and run the train** (owner). Seven rows wait on it: the props
   seam conversion of `examples/basic`, the setup stage of client tracking, the adminui
   seam adoption, the e2e merge specs, the identity-merge train (#46/#47), the
   legalparty-model first tag, the strict-lag 0 receipt. A session prepares every
   step so the owner's part is one command (T02).
2. **Push and read CI** (session, after the owner's push approval). The 2026-12-01 push
   is red on two jobs that are fixed in the tree; until a green run exists, every
   "green" claim in the docs carries an asterisk (T01).
3. **One decision packet for all 46 owner decisions** (session drafts, owner answers
   once). Today they are spread over 28 rows, four proposals and twelve ROADMAP
   questions; each session re-discovers them (T08).

### 2.2 The 4 % that delivers 64 % — what turns green the day after the tag

1. The three post-tag conversions in one pass: `examples/basic` on the seam with its
   three browser specs, the `bump-dep` sweep to v4.20.0, the rebase and landing of
   `feat/client-tracking-setup` (T03, T04).
2. The tracker's ghost-suite class made impossible: the GOOS-filename gate, Node
   pinned in CI, `runJSSuite` failing under `CI=true`, the served-byte and
   device-key pins (T05).
3. A TODO list a reader can use: the two ledger-rows split, the three misfiled rows
   moved, the four done rows retired (T06).
4. The README and FEATURES stopped from promising what `go get` cannot deliver
   (T07).

### 2.3 The 20 % that delivers 80 % — close the classes, not the rows

1. **Decide `audit-all` once.** 696 items, pin 263, owner-gated. The session half is
   the item-by-item annotation of the six live reports that are harvested but not
   struck (T11).
2. **One upstream-ask packet.** 26 asks across five repos, each with its evidence, in
   one directory; the owner files or declines with a tick (T17).
3. **The small-truth batch** the 2026-11-28 reports named with file and line: the
   `*Service` ceilings single-sourced, the `TOTPDisabled` fold decisions, the
   API-surface pin for adminui and setup, the legalparty lint floor and error rule
   (T09, T10).
4. **The gate-authoring batch**: `check-readme-unreleased`, the GOOS gate, the
   `archive-status` default label, markdown output from `dep-footprint.sh`, the e2e
   fast slice, the landing helpers with a self-test (T05, T13, T14).
5. **The quiet-window receipts**: one `check-modules`, one coverage, one erraudit,
   one bench re-pin, written down once (T18).

### 2.4 The other 80 % — everything that is left, in lanes

| Lane | Rows | Owner of the next step | Coarse task |
| --- | --- | --- | --- |
| Annotate the remaining live and archived reports | 63, 65–98 (the harvest rows' open items) | session, one report per pass | T11, T26 |
| adminui code and UX tails (double scan, seam coverage, sort, pagination, CSV export, quick actions, bench) | 56, 69, 84, 166, 167 | session | T12 |
| Test hygiene (101 fixed sleeps, loginpage golden, dashboardui page-size + smoke, firefox sync divergence) | 52, 60, 117, 130, 147, 170 | session | T15, T16 |
| Docs polish (CSP guide §10, skill recipe, skill truth passes, module READMEs, screenshots index, docs landing page) | 101, 102, 149, 146 | session | T19, T23 |
| identity-model and authz code (email/avatar bug class, role/action validation, relation projection) | 94, 95, 171 | session | T18 |
| v5 preparation (removal inventory, upgrade codemod, `ProjectionLayer`, re-export retirement, `RequireSession` home) | 28, 191, 192, 197, 202, 203, 204 | session, v5 window | T21 |
| Upstream asks (go-cqrs-lite cqrs-lint, go-datastar#31, samber/do, go-health, erraudit, BuildFlow, GCL) | 47, 49, 53, 105, 106, 108–112, 119–124, 136, 150, 193–195 | owner files | T17 |
| Owner decisions (D1–D18, M2M D1–D4, adminui D1–D3, ROADMAP OQ 39–43, architecture gate, repo protection, datastar-demo, README posture) | 24, 25, 32, 34, 37–39, 54, 61, 88, 89, 92, 96, 97, 111, 137, 148, 150, 152, 154, 178, 188, 195, 198, 200 | owner | T08 |
| Parked (DataStar Tier 4, Stripe billing, appkit, metaengine migration W3/W4, props-seam deferred tail) | 116, 127, 182, 185, 188, 190, 192 | trigger | T22 |
| Standing rhythms (quarterly sweep, train receipt, erraudit promotion watch, hardware watch, SidebarNav recheck, BranchNav criteria) | 122, 125, 146, 162, 177, 196, 236 | calendar | T24 |
| Host and fleet hygiene (BuildFlow checkouts, state DB VACUUM, `/mnt/buildcache`, fleet cache) | 54, 75, 97, 196 | owner / host | T20 |

## 3. Comprehensive plan — 27 tasks of 30 to 100 minutes

Sorted by importance, then impact, then effort. "Unblocks" names the rows that
turn green or become executable when the task lands. Row numbers are
`TODO_LIST.md` line numbers at `4e035a2d`.

| #   | Task                                                                                          | Tier | Impact | Effort (min) | Customer value | Rows it closes or moves                                                                                        | Unblocks                                                                                             |
| --- | --------------------------------------------------------------------------------------------- | ---- | ------ | ------------ | -------------- | -------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- |
| T01 | Push `master`; read CI run for the adminui lint and docs-freshness fixes; triage any red      | 1 %  | High   | 30           | trust         | — (the receipt for the 2026-12-02 session)                                                                     | every "green" claim in the living docs                                                               |
| T02 | Prepare and run the root `v4.20.0` train: `train-preflight`, verify-tag dry run, tag plan for identity-model → root → usermgmt → adminui → dashboardui → setup → systemadapter; **the tag and push are the owner's** | 1 % | Critical | 100 | every consumer | 24 (partly), 25 (partly)                                                                                       | 12, 182, 183, 184, 186, and the five hermetic gate families                                       |
| T03 | Post-tag conversion A: `examples/basic` on the props seam + the three browser specs; bump its `go.mod`; green | 4 % | High | 100 | adopters see the seam used | 183                                                                                                            | 182 (adminui adoption decision)                                                                      |
| T04 | Post-tag conversion B: `bump-dep` sweep to v4.20.0; rebase `feat/client-tracking-setup`; land the six red checks green; fast-forward | 4 % | High | 100 | setup consumers get tracking | 184, 163 (the browser spec half)                                                                               | setup's own tag                                                                                        |
| T05 | Tracker hardening: GOOS-filename gate + fixture, Node pinned in CI, `runJSSuite` fails under `CI=true`, `Content-Length` test, device-key drift test, size report, direct jstest CI step | 4 % | High | 100 | a suite that cannot vanish | 163                                                                                                            | —                                                                                                     |
| T06 | TODO_LIST rebuild pass: split rows 35 and 106 into per-item rows; move rows 12–14 under P2; retire rows 57, 156, 204, 175; re-run `check-todo-hygiene` | 4 % | Medium | 60 | the backlog is usable | 12–14 (moved), 57, 156, 175, 204 (retired); 35, 106 (split)                                                   | every later harvest                                                                                    |
| T07 | README and FEATURES honesty: unreleased labels on `Views`/`QuerySet`/`OOBTempl`/`TrackHandler`; module rows for legalparty-model and gfl-usermgmt; full sub-package table; FEATURES metrics re-derived `[quiet]`; row-symbol gate | 4 % | High | 100 | a reader is not promised what the tag lacks | 158, 146 (this quarter's sweep)                                                                                | —                                                                                                     |
| T08 | One owner-decision packet: every class-C decision on one row each (question, recommendation, wrong-answer cost, where it is recorded), replacing the scatter across four proposals and twelve ROADMAP questions | 20 % | Critical | 60 | the owner answers once | collects 28 rows' decision halves (see §2.4)                                                                   | the execution half of each of those rows                                                             |
| T09 | Small-truth batch A: single-source the `*Service` ceilings; `EventSourcedSetup` no-mirror pin; the two `TOTPDisabled` fold decisions with a test; API-surface pin for adminui and setup; nested-module tag subject decision | 20 % | Medium | 100 | later extractions stay cheap | 171, 172, 173, 174, 176                                                                                        | ADR-0038 continuation                                                                                 |
| T10 | Small-truth batch B (legalparty-model): lint floor `go: 1.27`, re-test the `country.go` exclusion, one error-wrapping rule with a table test, the BillTo → closed-party retention test; first-tag preparation | 20 % | Medium | 60 | the module can be tagged | 14, 168, 169; 186 (follow-up 1 prepared)                                                                       | legalparty-model/v4 tag                                                                              |
| T11 | Annotate the six harvested-but-unstruck live reports item by item (23-08, 09-00, 14-00, 19-05, 07-44, 12-54), `check-rows --strict` before any move; re-measure `audit-all` once at the end | 20 % | Medium | 100 | history that reads as resolved | 63 (the live half), 165's sources                                                                              | the next archive round                                                                                 |
| T12 | adminui code tails, first slice: one `AllTenants()` scan per dashboard request (pin), seam per-function coverage gaps closed or named, users list sort | 80 % | Medium | 90 | admin panel speed and clarity | 167, 166, 84 (sort)                                                                                            | —                                                                                                     |
| T13 | Gate-authoring batch: `check-readme-unreleased` leg with planted drift; `archive-status.sh` default pass label from the manifest; `dep-footprint.sh` markdown output; e2e fast pre-push slice script; cached-revision warning in `e2e-firefox` | 20 % | Medium | 100 | drift becomes red, not prose | 51, 59 (item 3), 72/82 (per-module floor)                                                                     | —                                                                                                     |
| T14 | Promote `land.sh`, `resync.sh`, `hermetic-tests.sh` into `scripts/tools/` with a fixture self-test covering staged-new-file, rename, and rejected-patch-leaves-tree-untouched | 20 % | Medium | 60 | gotcha 73 gets a tested answer | 160                                                                                                            | every multi-edit session on the shared tree                                                          |
| T15 | Test hygiene A: audit the 101 `time.Sleep` sites in 36 files; verdict per site; replace the deadline-waits | 80 % | Medium | 100 | a suite that does not slow with load | 170                                                                                                            | —                                                                                                     |
| T16 | Test hygiene B: firefox `sync.spec.ts` divergence (e) or a recorded verdict; loginpage full-page render golden; dashboardui page-size selector + browser smoke; e2e stale-port guard; sync offline-read flake posture | 80 % | Medium | 100 | the browser battery tells the truth | 52, 60, 81 (stale port), 130, 147                                                                               | firefox blocking stays honest                                                                          |
| T17 | Upstream-ask packet: one draft per ask under `docs/proposals/upstream/` with verify-before-filing evidence (cqrs-lint C033/P011/explain/dispatch-loader rule, batched membership counts, `ReadLastN`, erraudit config file, go-datastar#31, samber/do `InvokeAs`, go-health method-less routes, BuildFlow fixture pruning) | 80 % | Medium | 100 | the fleet's libraries improve | 47, 49, 53, 55, 105, 109, 110, 136, 150, 193 (draft half)                                                    | the owner's filing tick                                                                                 |
| T18 | identity-model and authz code: reject empty email in `decideChangeEmail` with a test (verify first whether the 2026-11-27 `ChangeEmail` change already covers it), `Role`/`Action` validation or drop the `Valid()` implication, `RolesInAllDomains` doc | 80 % | High | 100 | a bug class closed | 94, 95 (items 1–3)                                                                                             | —                                                                                                     |
| T19 | Docs polish A: production-readiness guide §10 teaches `Config.CSPBuilder` first with the demo adoption; the skill gains the CSP-knob recipe; fan-out sync re-verified | 80 % | Medium | 45 | consumers find the one-liner | 101, 102                                                                                                       | —                                                                                                     |
| T20 | Host and fleet hygiene record: `df -h /mnt/buildcache`, BuildFlow state DB size, the two BuildFlow checkouts' divergence; written as one memo for the owner's reconcile decision | 80 % | Low | 30 | the box stops producing false reds | 54, 75, 97, 196 (this month's reading)                                                                         | —                                                                                                     |
| T21 | v5 preparation: refresh `docs/guides/v5-removal-inventory.md` against the tree; upgrade-codemod Track A spike (one rule, dry-run, golden fixture); `RequireSession` home decision drafted | 80 % | Medium | 100 | the v5 window is cheap | 202, 203, 197 (prep), 28 (inventory half)                                                                     | —                                                                                                     |
| T22 | Parked lanes, re-verified not re-opened: DataStar Tier 4, Stripe billing, appkit, metaengine W3/W4, props-seam deferred tail; one line each on whether the trigger fired | 80 % | Low | 30 | no parked row is mistaken for work | 116, 127, 182, 185, 188, 190, 192                                                                              | —                                                                                                     |
| T23 | Docs polish B: skill truth passes for `references/realtime.md`, `references/usermgmt.md`, the module READMEs, the httputil rows of `core-api.md`; `docs/screenshots/README.md` index; `docs/README.md` landing page | 80 % | Medium | 100 | adopters read current API | 149, 82 (README-links contract stays owner)                                                                  | —                                                                                                     |
| T24 | Standing rhythms, this cycle's run: quarterly README↔FEATURES sweep (if T07 did not finish it), strict release-train receipt, erraudit TOTAL receipt and window check, SidebarNav criterion re-check at the current family pin | 80 % | Low | 60 | the calendar items do not rot | 122 (bench leg `[quiet]`), 125, 146, 162 (train receipt), 177 (`[quiet]`), 236                                     | —                                                                                                     |
| T25 | Harvest-row verification sweep, part 1: rows 59–78, every item still marked OPEN checked against the code; done ones retired with evidence, open ones kept | 80 % | Medium | 100 | about 60 items get a true verdict | 59–78                                                                                                          | shrinks class B                                                                                         |
| T26 | Harvest-row verification sweep, part 2: rows 79–98 and 64–65's remaining lines, same method; the token-repair tails row (96) gets a real verdict per item | 80 % | Medium | 100 | about 70 items get a true verdict | 64, 65, 79–98                                                                                                  | shrinks class B                                                                                         |
| T27 | Quiet-window receipts `[quiet]`: `nix run .#check-modules` end to end, `.#coverage-gate`, `.#check-erraudit-strict`, bench-spike and the seam benchmarks with `-benchtime=2s -count=5` + benchstat, guide cost table trued | 80 % | High | 100 | one receipt instead of six "not run" | 162, 177, 122 (remainder), 93 (bench-spike)                                                                   | T07's metrics table                                                                                     |

Total: 27 tasks, about 33 hours of session work, of which about 6 hours need a quiet
machine. Class C rows become executable only after T08 is answered; class D rows
end at a draft until the owner files; class E rows are re-verified, not worked.

## 4. Detailed breakdown — 144 tasks of at most 12 minutes

Sorted by coarse task (which is the importance order), then by execution order
inside the task. `[quiet]` = load below 6. `[owner]` = a person acts; the session
prepares and waits.

| #   | Task (≤ 12 min each)                                                                                   | Coarse | Impact | Effort | Value  |
| --- | ------------------------------------------------------------------------------------------------------ | ------ | ------ | ------ | ------ |
| 1   | `git status`, `git fetch`, confirm `origin/master...HEAD`; read `gh run list` for the newest run        | T01    | High   | 4      | trust  |
| 2   | `git push` through the pre-push hook (release-train strict, version drift); record the hook verdict     | T01    | High   | 8      | trust  |
| 3   | `nix run .#push-and-watch`; name the failing jobs, if any                                               | T01    | High   | 12     | trust  |
| 4   | Triage one red: read `--log-failed`, fix or row it; write the receipt into CURRENT_FOCUS                | T01    | High   | 12     | trust  |
| 5   | `nix run .#train-preflight` with every stage; record skipped stages with reasons `[quiet]`              | T02    | Critical | 12   | every consumer |
| 6   | Write the tag order list with per-module verify-tag dry runs into a scratch file                         | T02    | Critical | 8    | every consumer |
| 7   | Check each module's `[Unreleased]` section reads as a release note; fix wording only                     | T02    | Critical | 12   | every consumer |
| 8   | Dry-run `nix run .#wave-tag -- <module> <version>` for identity-model and root; file the refusal reasons, if any | T02 | Critical | 12 | every consumer |
| 9   | Hand the owner one command per tag; stop and wait `[owner]`                                              | T02    | Critical | 4    | every consumer |
| 10  | After the tags: `check-release-train --refresh-cache --strict-lag 0`; record the figure                 | T02    | Critical | 12   | every consumer |
| 11  | Close #46/#47 on GitHub with the test names and the merge routes `[owner]`                              | T02    | High   | 6    | every consumer |
| 12  | `examples/basic`: add `cqrshtmx.Views` handler (Page + `#item-list` Region.Default + OOB badge)         | T03    | High   | 12     | adopters |
| 13  | `examples/basic`: `ListItems` loader, `ItemCount` loader, `PageOnly` `DemoIntro` loader                  | T03    | High   | 12     | adopters |
| 14  | `examples/basic`: bump `go.mod` to root v4.20.0; `GOWORK=off` build, vet, test                           | T03    | High   | 10     | adopters |
| 15  | Write the three chromium specs (region shape, PageOnly scoping, history restore/boosted navigation)     | T03    | High   | 12     | adopters |
| 16  | Run the example's browser tests; `check-module-isolation.sh --examples` green                           | T03    | High   | 12     | adopters |
| 17  | Retire TODO row 183 with the receipt; CHANGELOG line in the example's section                           | T03    | Medium | 6      | adopters |
| 18  | `scripts/tools/bump-dep.sh 'larsartmann/cqrs-htmx/v4$' v4.20.0 --dry-run`; read the plan                  | T04    | High   | 8      | setup consumers |
| 19  | Run the bump-dep sweep with lint on; record every PASS/FAIL per module                                   | T04    | High   | 12     | setup consumers |
| 20  | `feat/client-tracking-setup`: `git -C` the worktree; rebase onto `master`; resolve by content, not side  | T04    | High   | 12     | setup consumers |
| 21  | Run the six named checks hermetically; expect green with zero code change                               | T04    | High   | 12     | setup consumers |
| 22  | Fast-forward `master`; retire row 184; setup CHANGELOG reads as a release note                          | T04    | High   | 8      | setup consumers |
| 23  | GOOS gate: list tracked Go files whose last token is a GOOS/GOARCH value; allow real platform files       | T05    | High   | 12     | a suite that cannot vanish |
| 24  | GOOS gate: fixture self-test with a planted `*_js_test.go`; wire into `check-modules` + CI              | T05    | High   | 12     | a suite that cannot vanish |
| 25  | `ci.yml`: pin `node-version` in the test job; read one run for the 23-subtest line                      | T05    | High   | 10     | a suite that cannot vanish |
| 26  | `runJSSuite`: fail under `CI=true`, log the count locally; unit test for both branches                   | T05    | High   | 12     | a suite that cannot vanish |
| 27  | `Content-Length` and exact-body test through `TrackerScriptHandler`                                      | T05    | Medium | 8      | a suite that cannot vanish |
| 28  | Device-key drift test: `tracker.js` and `sync-client.js` agree on key and ULID shape                    | T05    | Medium | 10     | a suite that cannot vanish |
| 29  | Size report script for the embedded browser scripts (raw, gzip, minified) with a budget                  | T05    | Medium | 12     | a suite that cannot vanish |
| 30  | CI step that runs every `*/jstests/*.test.js` directly                                                   | T05    | Medium | 10     | a suite that cannot vanish |
| 31  | Write the no-build-step size decision into the tracking guide or AGENTS (one paragraph)                  | T05    | Low    | 8      | a suite that cannot vanish |
| 32  | Split TODO row 35 (fleet-libs follow-through) into one row per open item with its evidence               | T06    | Medium | 12     | the backlog is usable |
| 33  | Split TODO row 106 (upstream asks) into one row per ask, each tagged with its repo                       | T06    | Medium | 12     | the backlog is usable |
| 34  | Move rows 12–14 under P2; delete the two DONE sub-rows inside row 56 (axe sweeps)                       | T06    | Medium | 8      | the backlog is usable |
| 35  | Retire rows 57, 156, 175, 204 with a CHANGELOG housekeeping line                                         | T06    | Medium | 8      | the backlog is usable |
| 36  | `nix run .#check-todo-hygiene`; fix any rule it names                                                    | T06    | Medium | 6      | the backlog is usable |
| 37  | README: "What you get" bullets for `Views`/`QuerySet`/`OOBTempl` carry an unreleased-on-master marker   | T07    | High   | 10     | readers |
| 38  | README: Client tracking section names the tag it ships with; no installable claim before it              | T07    | High   | 8      | readers |
| 39  | README module table: add legalparty-model and gfl-usermgmt rows; sub-package table gains the other four  | T07    | Medium | 12     | readers |
| 40  | `nix run .#coverage-gate` `[quiet]`; paste the measured percentages into the FEATURES metrics table        | T07    | High   | 12     | readers |
| 41  | FEATURES: drop hand test counts or re-count them by command; `check-docs-freshness` green                 | T07    | Medium | 12     | readers |
| 42  | Row-symbol gate: script that asserts every `cqrshtmx.` symbol a FEATURES row names exists; planted-drift self-test | T07 | Medium | 12 | readers |
| 43  | Wire the row-symbol gate into `check-modules` + CI                                                       | T07    | Medium | 8      | readers |
| 44  | Collect every owner decision: grep `owner-gated`, `OWNER DECISION`, `awaiting`, ROADMAP "opened" lines    | T08    | Critical | 12   | owner's time |
| 45  | One table row per decision: question, recommendation, wrong-answer cost, where the answer is recorded    | T08    | Critical | 12   | owner's time |
| 46  | Mark each decision GO by default (a recorded default exists) versus BLOCKED (no default)                  | T08    | Critical | 12   | owner's time |
| 47  | Write `docs/proposals/2026-12-02_owner-decision-packet.md`; point TODO rows and ROADMAP OQs at it         | T08    | Critical | 12   | owner's time |
| 48  | Hand the packet over; stop `[owner]`                                                                    | T08    | Critical | 2    | owner's time |
| 49  | Ceilings: make ADR-0038's table read from `check-service-methods.sh` (or a gate that diffs both)           | T09    | Medium | 12     | future extraction |
| 50  | `EventSourcedSetup`: add the no-mirror pin test over the five named files                               | T09    | Medium | 10     | future extraction |
| 51  | `TOTPDisabled`: decide decode-or-document at the fold arm; add the pin test                               | T09    | Medium | 10     | future extraction |
| 52  | `applyCredentialAdded`/`applyExternalAccountLinked`: clone-or-document for the in-place append             | T09    | Medium | 10     | future extraction |
| 53  | API-surface pin for adminui (`-update` golden)                                                            | T09    | Medium | 12     | future extraction |
| 54  | API-surface pin for setup                                                                                | T09    | Medium | 12     | future extraction |
| 55  | Nested-module tag subjects: decide path-by-decision or display names in `verify-tag.sh`; record it         | T09    | Low    | 8      | future extraction |
| 56  | `legalparty-model/.golangci.yml`: `go: 1.27`; drop the `country.go` exclusion if lint stays green        | T10    | Medium | 10     | a taggable module |
| 57  | One error-wrapping rule for `ResolveByLEI` and `ResolveByRegister`; table test on family and code         | T10    | Medium | 12     | a taggable module |
| 58  | BillTo → closed LegalParty retention test (billing refuses before the first invoice)                      | T10    | Medium | 12     | a taggable module |
| 59  | `nix run .#wave-tag -- legalparty-model v4.0.0` dry run; record refusals; hand to owner `[owner]`         | T10    | Medium | 8      | a taggable module |
| 60  | `docs-gates freshness . --explain-item` over the 23-08 report's open items; build the verdict map         | T11    | Medium | 12     | honest history |
| 61  | Annotate the 23-08 report with `status-items --verify` read in full; `check-rows --strict`                 | T11    | Medium | 12     | honest history |
| 62  | Annotate the 09-00 report (45 items): verdict map from `emit-keys`, then one atomic write                   | T11    | Medium | 12     | honest history |
| 63  | Annotate the 14-00 report (52 items), same method                                                         | T11    | Medium | 12     | honest history |
| 64  | Annotate the 19-05 report (51 items), same method                                                        | T11    | Medium | 12     | honest history |
| 65  | Annotate the 07-44 report (44 items), same method                                                        | T11    | Medium | 12     | honest history |
| 66  | Annotate the 12-54 report (42 items), same method                                                        | T11    | Medium | 12     | honest history |
| 67  | `check-status-rows.py`, `check-status-annotations.sh`, then `docs-gates run .`; write the audit-all figure once | T11 | Medium | 8   | honest history |
| 68  | `adminui/handler_dashboard.go`: load tenants once, pass them to both derivations                        | T12    | Medium | 10     | admin panel |
| 69  | Pin test: one `AllTenants()` call per dashboard request                                                  | T12    | Medium | 10     | admin panel |
| 70  | `go tool cover -func` for the seam; list the eight functions under 90%                                   | T12    | Medium | 6      | admin panel |
| 71  | Close or name each seam gap (nil-dispatch guards, refusal and render-error branches)                     | T12    | Medium | 12     | admin panel |
| 72  | Close or name the remaining seam gaps; re-run `cover -func`                                               | T12    | Medium | 12     | admin panel |
| 73  | adminui users list: sort by created, email, display name; tests                                          | T12    | Low    | 12     | admin panel |
| 74  | Retire rows 166, 167 and the sort item of row 84 with receipts                                            | T12    | Low    | 6      | admin panel |
| 75  | `check-readme-unreleased`: script that resolves every `cqrshtmx.` symbol in README "you get" bullets at the newest tag | T13 | Medium | 12 | drift turns red |
| 76  | Its self-test with planted drift; wire into `check-modules` + CI                                         | T13    | Medium | 12     | drift turns red |
| 77  | `archive-status.sh`: derive the default pass label from the last manifest row; self-test case             | T13    | Medium | 10     | drift turns red |
| 78  | `dep-footprint.sh --markdown`: output the README table; self-test                                         | T13    | Medium | 12     | drift turns red |
| 79  | e2e fast slice script: loginpage golden + admin behavior + console guards, about 3 minutes                 | T13    | Medium | 12     | drift turns red |
| 80  | Name the fast slice in the release playbook; `e2e-firefox` warns when the cached revision is not the driver's | T13 | Medium | 12 | drift turns red |
| 81  | README module table gains a per-module Go floor column from the script (row 82's open item)                | T13    | Low    | 8      | drift turns red |
| 82  | `land.sh` into `scripts/tools/` with a header; the rename case the 12-54 report hit                       | T14    | Medium | 12     | shared-tree safety |
| 83  | `resync.sh` into `scripts/tools/`; safe against staged renames and a moved master                         | T14    | Medium | 12     | shared-tree safety |
| 84  | `hermetic-tests.sh` into `scripts/tools/`                                                                | T14    | Medium | 8      | shared-tree safety |
| 85  | Fixture self-test: lands one new + one modified file; rejected patch leaves the tree untouched             | T14    | Medium | 12     | shared-tree safety |
| 86  | Wire the self-test into `check-modules`; retire row 160                                                   | T14    | Medium | 6      | shared-tree safety |
| 87  | List the 101 `time.Sleep` sites with file, line, and what they wait for                                  | T15    | Medium | 12     | suite speed |
| 88  | Classify: deadline-wait (replace), event-wait (condition poll), behavior-under-test (record)               | T15    | Medium | 12     | suite speed |
| 89  | Replace the deadline-waits in `transport/serve_test.go` (27 sites) with a condition wait                  | T15    | Medium | 12     | suite speed |
| 90  | Replace the waits in `dashboardui/handlers_projection_host_test.go` (7 sites)                             | T15    | Medium | 12     | suite speed |
| 91  | Replace the remaining deadline-waits across the other 34 files                                             | T15    | Medium | 12     | suite speed |
| 92  | Write the verdict list into the TODO row; retire it                                                      | T15    | Low    | 8      | suite speed |
| 93  | firefox `sync.spec.ts` (e): reproduce the backendId cache reset in isolation                              | T16    | Medium | 12     | browser truth |
| 94  | Fix in the sync assets or record why firefox differs; re-include or keep the citation                      | T16    | Medium | 12     | browser truth |
| 95  | loginpage: full-page render golden                                                                       | T16    | Low    | 12     | browser truth |
| 96  | dashboardui: page-size selector off-menu option; browser-level e2e smoke                                 | T16    | Low    | 12     | browser truth |
| 97  | e2e/server stale-port guard (config-level) and the sync offline-read catch-up ceiling decision              | T16    | Medium | 12     | browser truth |
| 98  | Retire rows 52, 60 (e), 81 (stale port), 130, 147 with receipts                                           | T16    | Low    | 8      | browser truth |
| 99  | Verify-before-filing: grep each upstream repo for an existing issue per ask                               | T17    | Medium | 12     | fleet libraries |
| 100 | Draft the cqrs-lint asks (C033 family form, one verdict one suppression, `explain` walk modes, dispatch/loader rule) | T17 | Medium | 12 | fleet libraries |
| 101 | Draft the batched membership-counts ask with the N+1 evidence (`directoryRows`, `tenantMemberCounts`)        | T17    | Medium | 10     | fleet libraries |
| 102 | Draft `ReadLastN` on the SQL event store; the erraudit config-file ask; the go-datastar#31 repro           | T17    | Medium | 12     | fleet libraries |
| 103 | Draft the samber/do `InvokeAs` and go-health method-less-route filings from the research report's annex     | T17    | Low    | 12     | fleet libraries |
| 104 | Index the drafts in `docs/proposals/upstream/README.md`; hand to the owner `[owner]`                        | T17    | Medium | 8      | fleet libraries |
| 105 | Verify whether `decideChangeEmail` already rejects empty and taken addresses (the 2026-11-27 change)         | T18    | High   | 8      | bug class |
| 106 | If not: add the rejection with a `usermgmt.change_email` code and the test                                 | T18    | High   | 12     | bug class |
| 107 | `NewRegisterUserCmd` + `NewLinkExternalAccountCmd`: the same emptiness check, or a written reason not to    | T18    | High   | 12     | bug class |
| 108 | `Role`/`Action` validation on policy and group writes, or delete the `Valid()` implication; test           | T18    | Medium | 12     | bug class |
| 109 | Document the two role namespaces; `RolesInAllDomains` if still missing                                     | T18    | Medium | 12     | bug class |
| 110 | Update TODO row 95 and 94 with the receipts                                                              | T18    | Medium | 6      | bug class |
| 111 | Production-readiness guide §10: `Config.CSPBuilder` first, the hand-built stack as legacy fallback           | T19    | Medium | 12     | consumers |
| 112 | `examples/setup-demo`: adopt the knob where `demoSecurity` still hand-builds the stack                     | T19    | Medium | 12     | consumers |
| 113 | Skill: add the CSP-knob recipe, additive only; re-verify the fan-out link                                 | T19    | Medium | 10     | consumers |
| 114 | Retire rows 101, 102                                                                                      | T19    | Low    | 4      | consumers |
| 115 | `df -h /mnt/buildcache`, BuildFlow state DB size, `git -C` both BuildFlow checkouts' divergence              | T20    | Low    | 12     | a quiet box |
| 116 | One memo `docs/proposals/2026-12-02_host-and-fleet-hygiene.md`; rows 54, 97, 196 point at it                | T20    | Low    | 12     | a quiet box |
| 117 | Diff `docs/guides/v5-removal-inventory.md` against the tree: what was removed, what was added since          | T21    | Medium | 12     | v5 window |
| 118 | Correct the inventory; add the 2026-12 entries (tracking, props seam, sync pull mount)                       | T21    | Medium | 12     | v5 window |
| 119 | Codemod Track A spike: one rule (R1), dry-run default, one golden consumer fixture                          | T21    | Medium | 12     | v5 window |
| 120 | `RequireSession` home: draft the two options with the consumer evidence for the packet                     | T21    | Low    | 8      | v5 window |
| 121 | Parked lanes: for each trigger (demand artifact, v5 cut, appkit release, owner tick) read whether it fired    | T22    | Low    | 12     | no false work |
| 122 | Write one verdict line per parked row; move nothing else                                                  | T22    | Low    | 8      | no false work |
| 123 | Skill truth pass `references/realtime.md` with hermetic `go doc`                                          | T23    | Medium | 12     | adopters |
| 124 | Skill truth pass `references/usermgmt.md`                                                                 | T23    | Medium | 12     | adopters |
| 125 | httputil rows of `references/core-api.md` against the pinned httputil version                              | T23    | Medium | 12     | adopters |
| 126 | Module READMEs: `check-readme-splitbrain` plus a hermetic `go doc` pass over the config tables              | T23    | Medium | 12     | adopters |
| 127 | `docs/screenshots/README.md`: one line per shot; `docs/README.md` landing page                             | T23    | Low    | 12     | adopters |
| 128 | Retire row 149's remainder with the receipt                                                              | T23    | Low    | 4      | adopters |
| 129 | Quarterly sweep remainder: README "What you get" against FEATURES statuses                                 | T24    | Low    | 10     | calendar |
| 130 | Strict release-train receipt (`--refresh-cache --strict-lag 0`) and erraudit TOTAL receipt                 | T24    | Low    | 12     | calendar |
| 131 | SidebarNav criterion (2) at the current family pin: is `display.Drawer` still a nonce'd `showModal`?        | T24    | Low    | 8      | calendar |
| 132 | Rows 59–68: check each OPEN item against the code with one grep; record done or open                       | T25    | Medium | 12     | true backlog |
| 133 | Rows 69–78: same                                                                                | T25    | Medium | 12     | true backlog |
| 134 | Retire the done items with their evidence in one TODO edit; `check-todo-hygiene`                   | T25    | Medium | 12     | true backlog |
| 135 | Rows 79–88: same check                                                                           | T26    | Medium | 12     | true backlog |
| 136 | Rows 89–98 and row 96 (token-repair tails): same check                                                 | T26    | Medium | 12     | true backlog |
| 137 | Retire the done items; rewrite the surviving lines as single-item rows                                   | T26    | Medium | 12     | true backlog |
| 138 | `uptime` until below 6 `[quiet]`; `nix run .#check-modules` end to end; tee the log                         | T27    | High   | 12     | receipts |
| 139 | Triage each named failure of the composite; fix or row                                                    | T27    | High   | 12     | receipts |
| 140 | `nix run .#coverage-gate` `[quiet]`; record per-module verdicts                                          | T27    | High   | 12     | receipts |
| 141 | `nix run .#check-erraudit-strict`; record TOTAL and whether the month window closed                     | T27    | Medium | 12     | receipts |
| 142 | Bench: seam benchmarks `-benchtime=2s -count=5` + benchstat `[quiet]`; true the guide's cost table           | T27    | Medium | 12     | receipts |
| 143 | Bench-spike gate `[quiet]`; re-pin the baseline only if the machine is verified quiet                     | T27    | Medium | 12     | receipts |
| 144 | Write the six receipts (command, HEAD, verdict) into one status report; retire rows 162, 177, 93's bench leg | T27 | High | 12 | receipts |

Total: 144 tasks, about 22 hours of hands-on time inside the 27 coarse tasks (the
rest of the 33 hours is reading, verification and re-runs the coarse estimates
carry). Maximum effort per task: 12 minutes.

## 5. Coverage proof — every TODO row lands somewhere

| TODO lines | Coarse task(s) | Class |
| ---------- | -------------- | ----- |
| 12, 13, 14 | T10 (14), T16 (12 after the tag), T22 (13 rides the identity-model tag) | A, B |
| 24, 25 | T02, T08 | A, C |
| 26, 27, 28 | T27 (receipts), T21 (inventory), T25/T26 (open tails) | B |
| 30, 32, 34, 37, 38, 39, 41 | T08 (decision halves), T17 (upstream halves), T25/T26 (code tails) | B, C, D |
| 35, 36 (if present), 43 | T06 (split), T25/T26 | B |
| 47, 49, 53, 55, 105, 106, 108–112, 119–124, 136, 150, 193–195 | T17 (drafts), T08 (filing ticks), T13 (CI wiring of 124) | D |
| 48, 50, 51, 52, 56, 58, 59, 60, 61 | T13 (51, 59 item 3), T16 (52, 60), T08 (61 a/b), T06 (58 stays as a gotcha candidate check) | B, C |
| 63, 64, 65–98 | T11, T25, T26 | B |
| 100, 101, 102 | T19 | B |
| 104 | T17 (rule-heuristic review rides the cqrs-lint asks) | D |
| 114–117 | T22 (116 parked), T16 (117's open items) | E, B |
| 125, 126, 127 | T24 (125), T22 (127), T20 (126 rides the BuildFlow hygiene memo) | E |
| 129 | T17 (GCL doc-only classifier draft) | D |
| 130, 134–140, 142, 144 | T16 (130), T17 (136), T08 (135, 137 policy), T13 (138 CI wiring, 144 templ chain check) | B, C |
| 146, 147, 148, 149 | T24 (146), T16 (147), T08 (148 tick), T23 (149) | B, C |
| 152, 154 | T08 | C |
| 156 | done (§1) | — |
| 158, 160, 162 | T07, T14, T27 | B |
| 163, 165–178 | T05 (163), T09 (171–174, 176), T12 (166, 167), T10 (168, 169), T15 (170), T24 (175 done, 177), T27 (162), T08 (178) | B, C |
| 182–186 | T22 (182, 185), T03 (183 unblocks it), T04 (184), T10 (186), T08 (188 promotion) | A, E |
| 190–192, 197, 198, 200, 202, 203 | T22 (190, 192), T21 (191 prep, 197, 202, 203), T08 (198, 200) | E, C |
| 196 | T20 | E |
| 199 | T24 (the quiet-window coverage re-pin) | E |
| 201 (if present), 204, 205 | done or covered by T24 | — |
| 236 | T24 | E |

No TODO line is outside this table.

## 6. Execution graph

```mermaid
flowchart LR
  subgraph one["1 % → 51 %"]
    T01[T01 push + CI green]
    T02[T02 root v4.20.0 train\nowner tags]
    T08[T08 one owner-decision packet]
  end
  subgraph four["4 % → 64 %"]
    T03[T03 examples/basic on the seam]
    T04[T04 bump sweep + tracking branch]
    T05[T05 tracker hardening]
    T06[T06 TODO rebuild]
    T07[T07 README + FEATURES honesty]
  end
  subgraph twenty["20 % → 80 %"]
    T09[T09 small truths A]
    T10[T10 small truths B legalparty]
    T11[T11 annotate six reports]
    T13[T13 gate-authoring batch]
    T14[T14 landing helpers]
    T17[T17 upstream-ask packet]
    T27[T27 quiet receipts]
  end
  subgraph rest["the other 80 %"]
    T12[T12 adminui tails]
    T15[T15 sleep audit]
    T16[T16 test hygiene B]
    T18[T18 identity + authz]
    T19[T19 docs polish A]
    T20[T20 hygiene memo]
    T21[T21 v5 prep]
    T22[T22 parked re-verify]
    T23[T23 docs polish B]
    T24[T24 rhythms]
    T25[T25 sweep 1]
    T26[T26 sweep 2]
  end
  T01 --> T02
  T02 --> T03
  T02 --> T04
  T04 --> T05
  T06 --> T07
  T07 --> T27
  T08 --> T09
  T08 --> T10
  T08 --> T17
  T11 --> T25
  T11 --> T26
  T13 --> T12
  T14 --> T15
  T05 --> T16
  T09 --> T18
  T27 --> T24
  T21 --> T22
```

Read it left to right: the tag (`T02`) is the hinge; nothing in `4 %` starts
before it except the TODO rebuild and the decision packet, which need no tag.

## 7. Guardrails

1. **Every command that touches git state names its tree** (`git -C <path>`); the
   2026-11-30 d1 incident.
2. **No heavy leg above load 6**; `uptime` first, refusal recorded.
3. **A struck TODO row never survives into a commit**; strike then purge in the
   working tree (the active-table canon).
4. **Write a measured figure once, at the end, from the last run** (the 12-54 and
   the 2026-12-02 report both got this wrong once).
5. **Owner-gated means gated**: rows 24, 25, 54, 96, 111, 137, 148, 150, 152, 178,
   188, 195, 200, and every filing in T17 stop at a draft or a command for the owner.
6. **Parked stays parked** until its named trigger fires; T22 reads, it does not
   open.
