# Status: the BDD wave is closed, the seventh CI red is root-caused and fixed, and master is still red on the train gap

**Session:** the work ran on 2026-12-09 from 12:40 to about 21:55 CET; the session was resumed on 2026-12-12 at 05:09 and on 2026-12-14 at 05:47 and 07:41 for this report. Every "now" below was re-read by command on 2026-12-14 between 05:48 and 07:41. **HEAD at writing:** `bef526b6` (`git rev-parse --short HEAD`, run at 07:41), shared tree clean, local master equal to origin. **Verdict:** both requests of the thread are answered as far as a session can answer them: the BDD wave is on origin with its plan, its receipts and (in this file) the two plan tables; the CI red that the wave's push exposed was traced to its writer and fixed; request 1 (make `setup` a LOT better) is a brief with six candidates and no owner pick. Master's CI is red in every run since 2026-12-03, and none of the eight red jobs in the newest run is caused by this thread.

## Scope line: what this report verified, and what it did not

**Verified by command in this session**

- 2026-12-09, 19:36 to 19:38: release-train `--refresh-cache --strict-lag 0` (1086 internal requires, 0 unpublished, 0 train lag), version-drift `--strict` and the tidy gate (32 modules) on the tree before the push; all rc 0.
- 2026-12-09, 19:44:10 to 19:48:25: `git push origin master` from the private worktree, `79372129` to `3c5b287a`, rc 0, hook output read.
- CI run 48378286311 (tip `3c5b287a`): job list read; the failed-step logs of its seven red jobs read line by line on the parent tip (run 48334501943, same seven).
- The writer of the `lint (adminui)` red: `go fix -diff` on a scratch module reproduces the exact diff of the two flattening commits; `gofmt -s`, `gofumpt`, `golines` and `goimports` each leave the nested form alone; the BuildFlow state DB lists a full-mode `go-fix` run eleven and eight minutes before the two flatten commits; CI runs 47718977351, 47857174019, 48334501943 and 48378286311 are red on `lint (adminui)` and run 48150903280 is green.
- The fix: `go build` and `go vet` in `adminui` rc 0; `go fix -diff ./adminui/...` and `go fix -diff ./...` print nothing; golangci-lint 2.15.0 in `adminui` reports 2 issues on the flat form (rc 1) and 0 issues with the fix (rc 0, measured twice, before and after formatting); `go test ./adminui/ -run 'Audit|Directory|Members'` runs 38 tests, `ok`; `check-adminui-surface.sh` rc 0; sixteen docs and surface gates rc 0.
- Commit `2bf4287a` through the full pre-commit hook at 21:20:19 (BuildFlow 215 s, cache 0 hits and 132 misses, load near 90).
- 2026-12-09, 21:30:35 to 21:31:01: the push of `2bf4287a` refused by the pre-push hook, release-train gate rc 3, 65 train-lag requires.
- 2026-12-12 and 2026-12-14: `2bf4287a` is on origin (first origin commit that contains it: `fad9468d`, 2026-12-09 21:40, a sweep of another session); the job lists of runs 48403597869, 48475226547 and 48804814636; the failed step names of run 48804814636; the `govulncheck` and e2e log lines of that run; the `templ-components` pins on master (v1.29.0 in `adminui`, `dashboardui`, `loginpage`); `git ls-remote --tags origin` for `identity-model` (newest tag `identity-model/v4.18.1`).

**NOT verified here**

- The error lines of the six train-gap jobs in the three runs after `3c5b287a`: only their failed step names were read, and they equal the names of the runs read line by line; the text was not re-read.
- The `templ-components` v1.29.0 sweep (another session's work; its own report is `docs/status/2026-12-09_22-44_buildflow-remediation-templ-guard-fix-family-sweep-and-train-readiness_status.md`).
- The full `adminui` test suite after the fix: only the focused run was taken locally, and CI's step "Test adminui submodule" is skipped in every run since, because "Test usermgmt submodule" fails before it.
- The second writer of the `go.sum` drift (still unknown) and the state of the upstream BuildFlow items.
- What happened on master between 2026-12-09 22:00 and 2026-12-11 08:19 beyond the commit list: not read, it is not this thread's work.
- The docs-gates battery and the full `check-modules` composite on the tree of this report: not run (see section f).

## a) FULLY DONE (verified, receipts included)

1. **The BDD testing wave, request 2 of the thread.** Plan `docs/planning/2026-12-07_13-22_SUPERB-setup-bdd-spec-suite-pareto-plan.md` (`caed4e52`) and the wave (`e97177eb`): a Ginkgo suite for `setup` (`setup_suite_test.go`, `helpers_test.go`, the config contract spec, the consumer journey spec), 80 specs; nine RED before the fix and GREEN after; a production fix for three `Config` fields that were accepted beside an adopted `Service` without effect (`UserViewCache`, `ProjectionHostOptions`, `CommandMiddleware`, now in `serviceConstructionConflicts`); `golangci-lint` in `setup` 0 issues with the `ginkgolinter` guards; coverage 94.7 percent against the threshold of 80; dependency budget 27 of 27; guide `docs/guides/testing-bdd.md`. On origin since 2026-12-08 21:11 (`5f7a096b` to `3de9ebe2`).
2. **The plan tables the request asked for in chat** (never delivered on 2026-12-09; they are below and in Appendix A).
3. **The docs follow-up of the wave, pushed.** `3c5b287a`: the wave's status report registered, two reports harvested into `TODO_LIST.md`, gotcha 84, corpus and tail pins. Pushed 2026-12-09 19:48 after three green pre-push gates.
4. **The `go.sum` drift, repaired and stopped at its first writer.** `e009f716` restores 30 `go.sum` files (646 lines removed); `dc22096e` skips BuildFlow's `go-mod-update` step in this repository with the reason in `.buildflow.yml`, the gate's expected list and its self-test. Both on origin. CI's `mod-tidy` job is green in every run read since (48378286311 and the three after it).
5. **The seventh CI red, root-caused and fixed: `lint (adminui)`.** Writer: Go 1.27's `go fix` fixer `embedlit`, run by BuildFlow's `go-fix` step on every full-mode pass, flattens a nested embedded-struct literal; `exhaustruct` wants the nested form; five commits went around the cycle in two days. Fix `2bf4287a` (on origin): the inner literal is hoisted into a variable at the two sites, a shape neither tool rewrites. `lint (adminui)` is green in all three runs that carry the fix. Gotcha 85 and one `TODO_LIST.md` row landed in the same commit.
6. **The push blocked by a foreign wave was left alone.** The 21:30 push was refused on templ-components v1.29.0 (tagged 20:23 that evening, 33 commits, six prefixes, 13 modules). Another session swept it at 21:40 and pushed at about 21:57, carrying `2bf4287a`. This thread did not repair, did not force and did not push a half-finished sweep of another session.

### The coarse plan, C1 to C13

| ID  | Task                                                                  | State | Receipt                                                                                                      |
| --- | --------------------------------------------------------------------- | ----- | ------------------------------------------------------------------------------------------------------------ |
| C1  | Plan of record: context, Pareto split, both tables, graph, corpus pin | done  | `caed4e52`, corpus 77855 to 78134 with its ledger line                                                        |
| C2  | Private worktree, ginkgo and gomega at the fleet pins, baseline       | done  | ginkgo v2.34.0 and gomega v1.44.0 as direct requires; baseline 215 tests `ok` in 15.8 s under `-race`          |
| C3  | Suite bootstrap and black-box helpers                                 | done  | `setup/setup_suite_test.go`, `setup/helpers_test.go`, `go vet` clean                                           |
| C4  | Contract spec part 1, the two rejection tables, RED first             | done  | RED receipt: 80 specs, 68 passed, 12 failed (9 the defect, 3 authoring errors corrected in place)               |
| C5  | Production fix: three conflict entries, three doc lists trued         | done  | `setup/config_validate.go`; no in-repo consumer sets the three fields beside a source                           |
| C6  | Contract spec part 2: mirror, stray, classification, acceptance       | done  | 78 fields in 13 categories, 15 acceptance entries; sabotage drops one entry and 3 of 4 specs fail               |
| C7  | Journeys A: first five minutes, `CommandMiddleware`, `LoginCSSPath`   | done  | Eight specs                                                                                                   |
| C8  | Journeys B: `SyncClientPath`, `ProjectionHostOptions`                 | done  | Four specs                                                                                                    |
| C9  | Journeys C: `OAuth2RoleMapper`, `UserViewCache`                       | done  | Seven specs                                                                                                   |
| C10 | Lint parity: `ginkgolinter` guards, sabotage-proven                   | done  | 0 issues; a planted `FDescribe` is refused                                                                     |
| C11 | Dependencies and docs: budget, README, CHANGELOG, guide, AGENTS, TODO | done  | Budget 25 to 27; `docs/guides/testing-bdd.md`; corpus 78134 to 78287                                           |
| C12 | Verification battery and review                                       | done  | Full `setup` suite green under `-race` (13.4 s); coverage 94.7 against 80                                      |
| C13 | Land, push, ledger, report                                            | done  | Pushed 2026-12-08 21:11; docs follow-up pushed 2026-12-09 19:48 (`3c5b287a`); chat tables in this file (2026-12-14) |

## b) PARTIALLY DONE

1. **CI proof of the new `setup` suite.** Works: the suite is green locally with coverage 94.7 percent. Open: CI's `test` job stops at "Test usermgmt submodule" and skips "Test setup submodule" and the setup coverage check in every run since, so the suite has never run in CI. Blocker: the train gap (section d, item 1). Effort: none of this thread's; it resolves with the train.
2. **The `go.sum` drift.** Works: this repository is protected by the skip, and CI's `mod-tidy` job is green in every run read. Open: the upstream probe (`go list -m -json all` under `GOFLAGS=-mod=mod`), the daemon's commit path, every other repository, and the second writer of the wave of 2026-12-08 23:19 (nine files, no such run in its window). Blocker: upstream change and an unknown writer. Effort: M upstream, unknown for the writer.
3. **The `go fix` against `exhaustruct` cycle.** Works: the two `adminui` sites are stable, `go fix -diff ./...` over the whole workspace printed nothing on 2026-12-09. Open: BuildFlow's step passes no fixer flag, every other repository that enables `exhaustruct`, and the move of the deprecated linter to `exhaustruct_v5` (15 configs on this repository still enable the old name). Blocker: an upstream decision and a lint-config sweep. Effort: S upstream, M for the sweep.
4. **Registration hygiene of status reports.** Works: this report lands with its ledger line and both ratchet pins. Open: the tool that does it in one command does not exist (`scripts/tools/new-status-report.sh`, a row since 2026-12-09). Effort: S.
5. **Leftovers of this session.** The private worktree `/home/lars/.cache/ch-bdd/wt` and the branch `bdd/setup-spec-suite` (fully contained in master) still exist at the time of writing; they are removed in the pass that lands this report. The scratch directory `/home/lars/.cache/ch-bdd/` keeps logs, messages and two patch files.

## c) NOT STARTED

1. **Request 1 of the thread, "How could we make `setup/` a LOT better?".** A brief with six candidates exists (`docs/architecture-understanding/2026-12-07_07-23_setup-deepening.html`): derive every mount from one route table; collapse the service-source triple into one seam; own the first admin grant; ship the login page stylesheet; choose the serve path where it is configured; make the session gate a seam. No candidate was picked, and until this report no row in `TODO_LIST.md` or `ROADMAP.md` named them (grep on 2026-12-14: no match). Blocked on an owner choice (question 1).
2. **BDD suites for the packages that have none**, the conversion of the older `setup` test files to black-box specs, and the two sleeps in root specs: rows exist (`TODO_LIST.md` lines 56 to 58), nothing written. Not blocked, not picked.
3. **The archive round for the live tail.** With this report `docs/status/` holds 20 live reports against a budget of 3. Not started because an archive round needs an annotate pass over reports of other sessions.
4. **The second writer of the `go.sum` drift** and the two upstream BuildFlow items: rows exist, nothing done upstream.

## d) TOTALLY FUCKED UP (honest accounting)

1. **CI on master is red in every run since 2026-12-03, and the newest run has eight red jobs.** Run 48804814636 (tip `bef526b6`, 2026-12-11): `build`, `test`, `module-architecture`, `checks`, `lint (setup)`, `lint (usermgmt)` fail on the train gap (failed step names equal the runs read line by line on 2026-12-09: `usermgmt.OAuth2RoleMapper` and `info.Claims` are unpublished symbols; `setup` pins `usermgmt/v4` v4.21.1 and `usermgmt` pins `identity-model/v4` v4.18.1). Severity: every hermetic build, every submodule test after usermgmt and the route posture gate are dead until the train lands; nothing is lost. Root cause: the identity-model v4.19.0 and usermgmt v4.22.0 tags do not exist (`ls-remote` at 05:48 on 2026-12-14: newest identity-model tag v4.18.1), although CHANGELOGs were cut on 2026-12-09. Mitigation: none inside this repository; the train is owner-gated.
2. **The `security` job is red since the 12-11 run.** `govulncheck` reports GO-2026-7052 (found in `net/http/internal/http2` at go1.27.4, fixed in go1.27.5) and GO-2026-7038 (lines not read further). Severity: a real advisory reachable from this code, not a gate artefact. Root cause: the CI toolchain pin is 1.27.4. Mitigation: none taken; the pin move to 1.27.5 is a fleet toolchain decision (section f, item 3).
3. **The `e2e` job is red in the newest run on the known load flake.** `tests/sync.spec.ts:406` (sync reset on a backend id change) failed in the attempt and in the retry; 155 passed. Severity: blocking job, flaky. Root cause: the 30 s `E2E_CATCHUP_CEILING_MS` under runner load, a row since 2026-12-09. Mitigation: a re-run.
4. **A tooling cycle burned five commits and three red CI windows before anyone named it.** `go fix` flattened, an agent wrapped, the daemon committed each state; four days passed between the first red (run 47718977351) and the named writer (2026-12-09). It was found only because this thread read CI after its own push. The same shape as the `go.sum` drift of the day before: a BuildFlow full-mode step rewrites the tree and a repo gate disagrees with the rewrite.
5. **Mistakes of this session, in order of cost.**
   - The first status report claimed "seven red until the train"; one of the seven was the e2e load flake. Corrected inline on 2026-12-09.
   - The chat report with the two plan tables, demanded with request 2, was not delivered on 2026-12-09; the session stopped on a blocked push. It is delivered here, five days late.
   - The fix `2bf4287a` sat unpushed from 21:20 with no receipt that it would reach origin; it did so through another session's push at about 21:57. No harm, but the thread ended without saying so.
   - The session was resumed twice (2026-12-12, 2026-12-14) after days of silence. The first resume I still assumed the date of the last active day; `date` disproved it. A report written from memory would have said "unpushed", which was false.
   - A first draft of the report file exceeded the output budget of one call and was never written; it is written in parts now.
6. **Request 1 is entombed.** The six `setup` candidates live in one HTML brief and one question of a status report; no row of `TODO_LIST.md` or `ROADMAP.md` named them until this report's harvest.

## e) WHAT WE SHOULD IMPROVE

1. **Read CI after every push, failed-step logs, not the job list.** Both root causes of this session (the e2e flake mis-attribution and the `go fix` writer) came from reading the failed-step logs of a run this thread had just caused. Fix: one line in the landing runbook: after the push, open the new run and read every failed step.
2. **Preview the writer before it writes.** `go fix -diff ./...` is read-only and takes under two minutes; an empty output means the next full BuildFlow run rewrites nothing. Fix: add it to the landing pre-flight, and decide whether it should become a gate (section f, item 8).
3. **Two BuildFlow steps rewrite trees that repo gates then flag.** `go-mod-update` (go.sum graph lines, skipped here) and `go-fix` (the `embedlit` flattening). Fix upstream: the listing probe under `-mod=readonly`, and a per-repository way to pass fixer flags or exclusions to the `go-fix` step.
4. **Never answer a lint finding by restoring the shape a tool just removed.** The rule is gotcha 85 now; the general form is: when a rewrite returns after a fix, find the writer before fixing again.
5. **A session that resumes after days must re-observe before it reports.** `date`, `git fetch`, one CI list. This time it changed a central claim.
6. **A blocked push needs a stated end.** On 2026-12-09 the thread stopped at a refused push without saying "landed locally, waiting for the next push". The K6 rule (name the drift, repair only your own) is right; the missing part was the closing sentence.
7. **Status reports need their pins at birth.** This report writes its ledger line and both baselines with it, by hand, again; the one-command tool is still a row.
8. **Decisions asked in a report need a row that survives the report.** Question 1 of the 2026-12-09 report (the `setup` candidates) had no `TODO_LIST.md` row and was invisible to every later session.

## f) THINGS TO DO NEXT (priority-ordered; 22 real items, not padded to 50)

"Row" says where an item lives after this report: "new" means the harvest in this pass added it to `TODO_LIST.md`, "carried" means a row already existed.

| #  | Task                                                                                                          | Impact   | Effort | Category      | Row             |
| -- | ------------------------------------------------------------------------------------------------------------- | -------- | ------ | ------------- | --------------- |
| 1  | Run the identity-merge release train (identity-model v4.19.0, usermgmt v4.22.0 and their carriers)            | Critical | M      | Release       | carried (P1)    |
| 2  | After the train, read the first green-path run: "Test setup submodule" and the setup coverage check must run   | Critical | S      | Quality       | new             |
| 3  | Move the CI security job's Go pin to 1.27.5 or later (GO-2026-7052) and record the fleet toolchain decision    | High     | S      | Bug           | new             |
| 4  | Decide the `setup` deepening candidate, or close request 1 (question 1)                                        | High     | M to L | Feature       | new (one row)   |
| 5  | Make the `sync.spec.ts` boot catch-up robust on a loaded runner (e2e flake, red again on 12-11)                | High     | M      | Bug           | carried         |
| 6  | Make BuildFlow's `go-fix` step stop rewriting literals that `exhaustruct` requires; move to `exhaustruct_v5`   | High     | S / M  | Quality       | carried         |
| 7  | Make BuildFlow's `go-mod-update` probe stop writing go.sum; name the second writer                            | High     | M      | Bug           | carried         |
| 8  | Add `go fix -diff ./...` to the landing pre-flight; decide whether an empty output becomes a gate              | Medium   | S      | Quality       | new             |
| 9  | BDD suites for the packages that have none                                                                    | Medium   | L      | Quality       | carried         |
| 10 | Convert the older `setup` test files to black-box specs, one subject at a time                                 | Medium   | M      | Quality       | carried         |
| 11 | Replace the two sleeps in root specs with `Eventually`                                                        | Medium   | S      | Quality       | carried         |
| 12 | `scripts/tools/new-status-report.sh`: file, ledger line and both ratchet pins in one command                   | Medium   | S      | Documentation | carried         |
| 13 | Split the `checks` CI job so the corpus and tail ratchets report when the route posture gate is red             | Medium   | S      | Quality       | carried         |
| 14 | Archive round for the live tail: 20 live reports against a budget of 3, with an annotate pass first           | Medium   | M      | Documentation | new             |
| 15 | Landing runbook: read the failed-step logs of the new CI run after every push                                  | Medium   | S      | Documentation | new             |
| 16 | Landing runbook: after a resume of days, run `date`, `git fetch` and one CI list before any claim              | Medium   | S      | Documentation | new (with 15)   |
| 17 | `scripts/tools/warm-precommit.sh` and a pointer line in the hook's failure output                              | Medium   | S      | Quality       | carried         |
| 18 | A load guard in the pre-commit hook (refuse early above a load of about 100)                                   | Medium   | S      | Quality       | carried         |
| 19 | Re-read CI after the train and post the end-to-end proof line on issue #49                                     | Medium   | S      | Documentation | carried         |
| 20 | Confirm the Git Town WIP stash landed, then drop it (still listed at 07:41 on 2026-12-14)                      | Medium   | S      | Cleanup       | carried         |
| 21 | A visible signal when the auto-commit queue is full (repo: pma)                                                | Medium   | M      | Quality       | carried         |
| 22 | Run the docs-gates battery and the full `check-modules` composite on a quiet HEAD (load near 10 on 12-14)      | Low      | M      | Quality       | carried         |

## g) QUESTIONS ONLY THE OWNER CAN ANSWER

1. **Which `setup` deepening candidate should be built, if any?** Tried: read the brief of 2026-12-07 (six candidates, each with a before and after), grepped `TODO_LIST.md` and `ROADMAP.md` for a ranking (none). The choice is a product decision: "own the first admin grant" changes who can enter a new installation, "derive every mount from one route table" changes the public `Config` surface.
2. **When a session is ordered to push and the hook is red on drift the session did not cause, should it repair or stop at naming it?** Asked on 2026-12-09, unanswered; it recurred the same night (the templ-components v1.29.0 sweep). This thread stopped at naming it, and the fix reached origin 37 minutes later through another session's push. The cost of the other rule was measured on 2026-12-08: two sessions repaired the same drift in parallel.
3. **Should BuildFlow's `go-fix` step keep applying every Go modernize fixer to fleet repositories unattended, or only fixers a repository names?** Tried: the source (`tools/providers/formatter_args.go:251` runs `go fix ./...` with no fixer flag) and the flag itself (`go fix -embedlit=false` wrote nothing in a scratch reproduction). Whether fleet repositories want unattended source rewrites between a commit and its review is a policy I cannot decide; filing upstream is owner-gated here.

## Appendix A: the fine plan, F01 to F78

Task texts were copied from the plan's section 7 on 2026-12-14; states are the plan's execution ledger and its list of deviations.

| ID | Coarse | Task | State |
| --- | --- | --- | --- |
| F01 | C1 | Plan header: the verified facts table with evidence commands | done |
| F02 | C1 | Plan sections 0, 3, 4, 5: one-line truth, Pareto split, scope and anti-goals, design decisions | done |
| F03 | C1 | Plan section 6: the coarse table | done |
| F04 | C1 | Plan section 7: the fine table | done |
| F05 | C1 | Plan sections 8 to 10: mermaid execution graph, verification battery and landing protocol, kill points | done |
| F06 | C1 | Re-read the plan against the six numbered demands of the request | done |
| F07 | C1 | Corpus baseline `--update-baseline` and one ledger line in `docs/status/README.md` | done |
| F08 | C1 | Commit 1 in the worktree: plan, baseline, ledger | done |
| F09 | C2 | Create the private worktree on a branch from HEAD | done |
| F10 | C2 | `go get` ginkgo v2.34.0 and gomega v1.44.0 into `setup` with `GOWORK=off` | done |
| F11 | C2 | Baseline receipt: `go test ./setup/ -count=1 -race` before any change | done |
| F12 | C3 | `setup/setup_suite_test.go`: `TestSetupSuite`, `RunSpecs(t, "Setup Suite")` | done |
| F13 | C3 | Helpers `newSpecBundle` and `mountSpecBundle`, both registering cleanup | done |
| F14 | C3 | Helpers `registerSpecUser` (201 plus session cookie) and `fetchSpecPath` (status plus body) | done |
| F15 | C3 | Helpers `newSpecAdoptedService` and `openSpecSQLite` (temp-file DSN) | done |
| F16 | C3 | Helper `expectSpecConflict(err, field, source)`: code, family, field named, source named | done |
| F17 | C3 | Helper `specCommandSpy`: a `command.Middleware` that records every command type | done |
| F18 | C3 | Helpers `specOAuthProvider` (state echo, claims in the user info) and `specMetricsRecorder` | done |
| F19 | C3 | Helper `exportedFieldNames`: exported field names of any struct type | done |
| F20 | C3 | `go vet ./setup/`; the suite runs with zero specs | done |
| F21 | C4 | `config_contract_spec_test.go`: `serviceConstructionSetters`, 15 name and setter pairs | done |
| F22 | C4 | Describe "a consumer adopts an existing service": `DescribeTable` over the setters | done |
| F23 | C4 | Describe "a consumer passes a ServiceConfig override": same table, plus the "inside ServiceConfig" pointer | done |
| F24 | C4 | RED receipt: run the suite, record which entries fail | done |
| F25 | C5 | `serviceConstructionConflicts`: add `UserViewCache`, `ProjectionHostOptions`, `CommandMiddleware` | done |
| F26 | C5 | True the `Service` field doc list to all 15 names | done |
| F27 | C5 | True the `ServiceConfig` doc list and the `DisableService` list | done |
| F28 | C5 | True the README "Bringing your own service" and escape-hatch paragraphs | done |
| F29 | C5 | GREEN receipt: 30 of 30; the internal resolve, conflict and shell tests still green | done |
| F30 | C5 | Grep every in-repo consumer for the three fields beside `Service` or `ServiceConfig` | done |
| F31 | C6 | Spec: `Config` fields mirroring a `ServiceConfig` field by name, plus `Observability`, equal the setter table | done |
| F32 | C6 | Spec: the classification table, 13 categories covering the other 63 fields | done |
| F33 | C6 | Spec: every exported `Config` field is classified exactly once, with a failure message that names both fixes | done |
| F34 | C6 | Spec: each construction field alone is accepted on the flattened path (15 entries) | done |
| F35 | C6 | Sabotage proof in a scratch copy: comment out one conflict entry, the suite reds naming it | done; ran in place, restored byte-identical |
| F36 | C7 | `consumer_journey_spec_test.go`: Describe with a fresh zero-config bundle and server in `BeforeEach` | done; three `It` blocks under one `Describe` |
| F37 | C7 | "The first five minutes": `/` renders the login page, `/health` is 200 right after `New` | done |
| F38 | C7 | Register, session cookie, `/auth/me` answers the email, `/dashboard` opens | done |
| F39 | C7 | `CommandMiddleware`: the spy sees `RegisterUser` exactly once per `Register` | done |
| F40 | C7 | `CommandMiddleware`: a middleware that returns an error without calling `next` blocks the write | done |
| F41 | C7 | `LoginCSSPath`: the login page links the configured path; the default is `/app.css` | done |
| F42 | C7 | `LoginCSSPath`: a `javascript:` value is rejected at `New` with the stylesheet message | done |
| F43 | C8 | `SyncClientPath`: custom client and worker paths serve both scripts publicly, the defaults are not mounted | done; one assertion dropped as already covered |
| F44 | C8 | `SyncClientPath`: `"-"` opts out (404 and an empty script tag); no `SyncPullPath` mounts nothing | done; one assertion dropped as implied by the field type |
| F45 | C8 | `ProjectionHostOptions`: a `WithMetrics` recorder sees `UserRegistered` processed (`Eventually`) | done |
| F46 | C8 | `ProjectionHostOptions`: control, without the option the recorder stays silent | DROPPED: the control would prove nothing |
| F47 | C9 | `OAuth2RoleMapper`: begin answers 302 carrying the state, callback sets the session cookie | done |
| F48 | C9 | `OAuth2RoleMapper`: the mapper receives the IdP claims | done |
| F49 | C9 | `OAuth2RoleMapper`: a mapping that grants `admin` opens `/admin` for that session | done |
| F50 | C9 | `OAuth2RoleMapper`: a later login whose mapping grants nothing replaces the roles (`/admin` answers 403) | done |
| F51 | C9 | `OAuth2RoleMapper`: control, a nil mapper keeps the first-login roles (`/admin` answers 403) | done |
| F52 | C9 | `UserViewCache`: with a SQL read model the write-through survives a restart (register, close, new bundle, duplicate email answers 409) | done; re-based on a SQLite journal and read model |
| F53 | C9 | `UserViewCache`: `Capacity: 0` with a SQL read model fails `New` loudly | done |
| F54 | C9 | `UserViewCache`: without `ReadModelDB` the knob is harmless | DROPPED as ceremony |
| F55 | C10 | `setup/.golangci.yml`: enable `ginkgolinter` with `forbid-focus-container` and `forbid-spec-pollution` | done |
| F56 | C10 | Exclusions: revive `dot-imports` on `_test.go`, `gochecknoglobals` on the spec trees | done |
| F57 | C10 | Run `golangci-lint run ./...` in `setup`; fix every finding in the new files | done |
| F58 | C10 | Sabotage proof in a scratch copy: a planted `FDescribe` reds the linter; remove | done; ran in place, restored byte-identical |
| F59 | C11 | Dependency budget: setup 25 to 27 with the reason in the row comment | done |
| F60 | C11 | Regenerate the README "Dependency footprint" table | done |
| F61 | C11 | `setup/README.md`: a "Tests" section (what the suite covers, how to run it, where helpers live, the additive rule) | done |
| F62 | C11 | Root `CHANGELOG.md` `[Unreleased]`: Added (the suite) and Fixed (the three fields) | done |
| F63 | C11 | `docs/guides/testing-bdd.md`: the repo-canonical recipe (layout, helpers, tables, `Eventually`, lint parity, anti-patterns, commands) | done |
| F64 | C11 | `AGENTS.md`: one Key Patterns bullet naming the five suites and the guide | done |
| F65 | C11 | Corpus baseline and ledger line for the guide | done |
| F66 | C11 | `TODO_LIST.md` P2 follow-up rows with Verify clauses (other modules' suites, internal-to-black-box conversion, two sleeps in root specs) | done |
| F67 | C12 | Full `go test ./setup/ -count=1 -race` receipt | done |
| F68 | C12 | `go vet` and `go build` in `setup`; `GOWORK=off` hermetic build recorded as it is | done |
| F69 | C12 | `tidy-sweep.sh --fix -- setup` as the LAST hermetic step (gotcha 78) | done |
| F70 | C12 | Coverage receipt for `setup` against the 80 threshold | done |
| F71 | C12 | `check-conflict-markers.sh`, `check-dep-budgets.sh`, the docs link check for the new guide | done |
| F72 | C12 | Verschlimmbessern review: read the whole diff once, delete ceremony, confirm no existing test changed | done |
| F73 | C13 | Fill this plan's execution ledger with the receipts | done |
| F74 | C13 | Commit 2 in the worktree (hook runs; on a hook red, retry once) | done |
| F75 | C13 | Rebase onto master, fast-forward master in the shared tree, verify the landed content | done |
| F76 | C13 | `git push` (pre-push hook respected; never `--no-verify`, never force) | done 2026-12-08 21:11, after two sanctioned repairs |
| F77 | C13 | Post-push receipt: ahead and behind counts, CI state as it is | done |
| F78 | C13 | Final report: both tables, plan path, receipts, the open question of the first request | done in this file (2026-12-14), not in chat on 2026-12-09 |

Totals: 76 of 78 fine tasks executed, 2 dropped on a recorded reason (F46 and F54); 13 of 13 coarse tasks done.
