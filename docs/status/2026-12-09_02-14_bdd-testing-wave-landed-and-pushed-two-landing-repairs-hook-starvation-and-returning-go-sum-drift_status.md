# Status: BDD testing wave landed and pushed; the landing cost two repairs, four starved hook runs and left one docs commit uncommitted (2026-12-09 02:14)

**Scope.** One session, 2026-12-07 13:22 to 2026-12-09 02:14 CET, on two orders. Request 1, "how could
we make `setup/` a LOT better", was answered by an architecture brief and never picked up again.
Request 2, "also improve our (BDD) testing", was planned and executed and is the subject of this
report. The tree at report time: master `251301cc` in the shared working tree, clean; `origin/master`
`3de9ebe2`, pushed by this session at 2026-12-08 21:11 CET; the private worktree
`/home/lars/.cache/ch-bdd/wt` on `bdd/setup-spec-suite` at `3de9ebe2` with six files staged and not
committed (§b1). HEAD quoted from `git rev-parse --short HEAD` at 02:14: `251301cc`.

**Verified here** (each line is a command output read in this session):

- The wave is on origin: `git reflog show origin/master --date=iso` prints
  `3de9ebe2 ... @{2026-12-08 21:11:37 +0100}: update by push`; `git rev-list --left-right --count
  origin/master...master` printed `0 0` right after the push and `0 7` at report time.
- The pre-push hook passed on the pushed tree, read from its own output: release-train strict
  ("Checked 1086 internal requires: 0 unpublished, 0 replace-exempted, 0 train lag"), version-drift
  strict ("No version drift detected"), tidy ("32 module(s) tidy-clean").
- The suite on the rebased tree, 2026-12-08 11:41 and again after the dependency bump:
  `GOEXPERIMENT=jsonv2 go test ./... -count=1 -race -cover` in `setup` printed `ok ... coverage:
  94.7% of statements` twice (22.0 s and 14.2 s); `-run TestSetupSuite -v` printed "Ran 80 of 80 Specs".
- `golangci-lint run ./... --timeout 40m` in `setup`: `0 issues`, rc 0 (twice; one earlier run without
  the long timeout died at its own timeout under load and is not counted).
- Plain tests on the landed tree: 216 `Test` functions besides the suite bootstrap (217 lines matching
  `^func Test` in `setup/*_test.go` minus `TestSetupSuite`), 48 test files, five Ginkgo suites in the
  repo (root, `htmx`, `httperr`, `dashboardui`, `setup`).
- Doc gates on the rebased tree and on the staged follow-up: corpus ratchet, tail ratchet,
  `check-docs-links.sh` ("Checked 2639 links ... OK"), `check-conflict-markers.sh`,
  `check-todo-hygiene.sh` ("TOTAL rows=171 dead=0 violations=0"), `check-dep-budgets.sh` (`setup` 27
  of 27 OK; the root module 22 of 19 OVER, older than this session).
- CI on the pushed tip, read at 2026-12-09 02:28 with `gh run view 48150903280`: completed, failure,
  13 jobs green, 7 failed, 2 skipped.
  Green: `mod-tidy`, `lint (adminui)`, `security`, and the lint jobs for `.`, `dashboardui`,
  `identity-model`, `huma`, `loginpage`, `auditlog`, `datastar`, `health`, `systemadapter`, `e2e/server`.
  Red: `checks` (its failed step is "Route posture manifest gate", step 7), `test`, `build`, `e2e`,
  `module-architecture`, `lint (usermgmt)`, `lint (setup)`.
- Doc ratchets on master `251301cc`, run at report time: `check-docs-corpus-budget.sh --ratchet` red
  ("78566 lines exceed the baseline of 78287 by 279"); `check-docs-tail-budget.sh --ratchet` red
  ("15 reports exceed the ratchet baseline of 14").
- The seven unpushed commits: `git diff --stat origin/master master` is nine `go.sum` files,
  "+172 insertions", all committed at 2026-12-08 23:19 as "chore: auto-commit" commits.
- The hook record: five `git commit` attempts in this session's second half (plus one hook run inside a
  `reword` stop), read from their logs. Commit of
  the tidy restore: green (BuildFlow 206 s). Commit of the endpoints alignment: red (35 minutes, "6
  lost to starvation (15m load: 157.23)"), red again (8 minutes, "5 lost to starvation (15m load:
  116.23)"), green on the third run (BuildFlow 189 s, samber-linter 178 ms) after the three starved
  steps had been run once outside the hook with a 20-minute budget. Commit of the docs follow-up: red
  (32 minutes, "1 lost to starvation (15m load: 169.49)", `binary-check` and `go-generate` failed).
- Load, read from `uptime` about twenty times: between 54 and 458, mostly 110 to 300 on 32 cores.

**NOT verified here:**

- The tidy gate was not run on master `251301cc`. The claim that it is red again is an inference from
  the diff shape: nine `go.sum` files, only additions, the same per-file line counts as the 2026-12-07
  incident that made it red (§d1). Running it costs five minutes or more at this load.
- The seven red CI jobs were not triaged line by line by this session. Their causes are taken from the
  sibling report `docs/status/2026-12-08_20-07_nine-issues-closed-gates-re-pinned-and-trued-62-commits-unpushed-trains-and-push-owner-gated_status.md`
  (the tag gap) and from the one failed step name this session read. Triaged line by line on 2026-12-09:
  the correction is at §b6.
- `nix run .#check-modules`, `.#coverage-gate`, the e2e battery, `.#check-branching-flow`,
  `.#check-cqrs-lint` and `.#check-erraudit-strict` were not run in the second half of this session
  (the first half's receipts are in the plan's ledger, row C12). Under this load each costs hours.
- `nix run github:Artmann-Technologies/docs-gates -- run .` was not run on this report.
- The hermetic (`GOWORK=off`) build of `setup` was last run on 2026-12-08 13:0x: red with
  `undefined: usermgmt.OAuth2RoleMapper`. It was not re-run later.
- `stash@{0}` ("On master: Git Town WIP") was seen at session start and again at report time
  (`git stash list`); its 35 files were not inspected again.

## a) FULLY DONE

1. **Plan of record for the BDD wave.** Commit `caed4e52` on master and on origin
   (`docs/planning/2026-12-07_13-22_SUPERB-setup-bdd-spec-suite-pareto-plan.md`, 289 lines): context
   verified by command, Pareto split, 13 coarse tasks, 78 fine tasks, a mermaid execution graph, six
   kill points, nine design decisions, an execution ledger with every coarse task marked and its
   deviations listed.
2. **A Ginkgo suite for `setup`.** Commit `e97177eb` on master and on origin, 19 files, +1588/-28
   against its base: `setup/setup_suite_test.go`, `setup/helpers_test.go` (black-box helpers and
   fakes), `setup/config_contract_spec_test.go` (four tables generated from one setter table of 15
   fields, plus three completeness specs over all 78 `Config` fields), and
   `setup/consumer_journey_spec_test.go` (19 journeys). 80 specs, all passing with the race detector.
3. **A production defect found by the suite and fixed in the same commit.** `UserViewCache`,
   `ProjectionHostOptions` and `CommandMiddleware` were accepted and then silently dropped beside
   `Service`, beside `ServiceConfig`, and in the shell, because `serviceConstructionConflicts`
   (`setup/config_validate.go`) named 12 fields where the copy reads 14. They are refused now with the
   same remedy text as the other twelve. Red receipt before the fix: 9 of 80 specs red on exactly
   these three fields. The three doc lists in `setup/config.go` name all 15 fields.
4. **Lint parity.** `ginkgolinter` with `forbid-focus-container` and `forbid-spec-pollution` in
   `setup/.golangci.yml`; the `gochecknoglobals` exclusion scoped to the suite's own files. Two
   in-place sabotage proofs, each restored byte-identical: a planted `FDescribe` is refused by the
   linter; a dropped conflict entry fails three contract specs.
5. **Around the suite.** Dependency budget row 25 to 27 (`scripts/checks/check-dep-budgets.sh`); the
   README footprint table regenerated with its script (re-rendered twice on rebased trees; last
   change: `adminui` 12 to 13, from another session's `go.mod`); `setup/README.md` "Tests" section;
   `docs/guides/testing-bdd.md` (139 lines); two CHANGELOG entries; three TODO rows with Verify
   clauses; one AGENTS.md bullet.
6. **The landing on master.** Two rebases while master moved (8, then 25 commits), the shared files
   keeping both sides, the corpus baseline re-measured at each commit (77855 to 78134 to 78287);
   fast-forward at 2026-12-08 12:17 CET (`git reflog show master`: "merge bdd/setup-spec-suite:
   Fast-forward"). On the landed tree again: 80 of 80 specs, tests green under `-race`, lint 0 issues.
7. **The push of the wave, 2026-12-08 21:11 CET** (`5f7a096b` to `3de9ebe2`), with the hook's three
   gates green. It carried 71 commits: the two of the wave and 69 of other sessions
   (`git rev-list --count 5f7a096b..3de9ebe2`).
8. **The two repairs that made the push possible.** Both were verified by this session and both are
   on master and on origin, but neither through a commit of this session (§d5): (1) a tidy restore,
   646 `go.sum` graph lines in 30 modules, this session's commit `ff3fee5e` dropped on rebase because
   master already held the identical restore `d0d14ff6`; (2) `httputil/endpoints` v0.1.0 to v0.2.0 in
   four modules, this session's commit `9e6999ac` (hook green on the third attempt) dropped on rebase
   because a sibling session's byte-identical eight files had landed in three chore commits
   (`b3050a3a`, `0a808a2e`, `3de9ebe2`).
9. **CI read-back for the pushed tip**, job by job (see the scope list).

The wave against its own coarse table (the fine table is in the plan, §7):

| #   | Task (short)                                                   | Est. min | Importance | Result                                                       |
| --- | -------------------------------------------------------------- | -------- | ---------- | ------------------------------------------------------------ |
| C1  | Plan of record, corpus baseline                                | 75       | 1          | done, `caed4e52`                                             |
| C2  | Private worktree, ginkgo and gomega at the fleet pins          | 30       | 2          | done                                                         |
| C3  | Suite bootstrap and black-box helpers                          | 70       | 3          | done, 4 files                                                |
| C4  | Rejection tables, RED first                                    | 40       | 4          | done, 9 of 80 red before the fix                             |
| C5  | Production fix and doc lists                                   | 45       | 5          | done, `e97177eb`                                             |
| C6  | Completeness by reflection                                     | 60       | 6          | done, 78 fields classified, sabotage-proven                  |
| C7  | Journeys A                                                     | 60       | 7          | done, 8 specs                                                |
| C8  | Journeys B                                                     | 45       | 8          | done, 4 specs (F46 dropped)                                  |
| C9  | Journeys C                                                     | 80       | 9          | done, 7 specs (F52 re-based, F54 dropped)                    |
| C10 | Lint parity                                                    | 35       | 10         | done, sabotage-proven                                        |
| C11 | Dependencies and docs                                          | 80       | 11         | done                                                         |
| C12 | Verification battery                                           | 60       | 12         | done, see plan ledger C12                                    |
| C13 | Land, push, ledger, report                                     | 60       | 13         | landed and pushed; ledger row correction is staged, not committed |

## b) PARTIALLY DONE

1. ~~**Docs follow-up commit: written, verified, staged, NOT committed.**~~ done 2026-12-09: committed
   together with the registration of this report and its harvest, after a rebase onto master; the numbers
   below are those of 02:14. What is ready in the private
   worktree (6 files, +11/-4): the plan's C13 ledger row trued to the real landing; gotcha 84 in
   `docs/gotchas.md` and in the AGENTS.md index (83 to 84 traps); `docs/CORPUS_BASELINE` 78287 to
   78572, measured; `docs/status/TAIL_BASELINE` 14 to 15; one ledger paragraph in
   `docs/status/README.md`. Verified on the staged content: corpus ratchet green, tail ratchet green,
   every link resolves, no conflict markers. Open: one passing pre-commit hook run, a rebase onto the
   current master, a fast-forward and a push. Blocker: the hook. Its one attempt failed after 32
   minutes on starvation (`go-generate` "context deadline exceeded" and "killed after 59.2s: no output
   at all", and `binary-check` reporting "not a git repository" from inside the worktree). Effort: S
   once the machine is calm; the recipe that worked for the dependency commit is in §e1.
2. **This report's own registration.** ~~Not done, because the order was to report and then wait.~~ done
   2026-12-09: one ledger paragraph in `docs/status/README.md`, `TAIL_BASELINE` 14 to 16,
   `CORPUS_BASELINE` re-measured. ~~The
   report is not in the "Live reports" table of `docs/status/README.md`.~~ That table does not exist;
   the ledger paragraphs at the end of the file are the register. Measured on the shared tree with
   this file in it, at report time: corpus 78881 against the baseline 78287, tail 16 against 14. Both
   ratchets were red on master before this file and this file adds 315 lines and one report to it.
   Effort: S.
3. **Worktree and branch cleanup.** Not done: the staged commit of §b1 lives in
   `/home/lars/.cache/ch-bdd/wt` on `bdd/setup-spec-suite`. Removing the worktree now would delete it.
4. **Request 1, `setup` deepening.** The brief exists
   (`docs/architecture-understanding/2026-12-07_07-23_setup-deepening.html`, six candidates). No
   candidate was picked, so nothing was deepened. Blocker: a choice only the owner can make (§g3).
5. **The chat report with both tables** that the original order asked for was never delivered: the
   session was interrupted twice. This report carries the coarse table; the 78-row fine table is in
   the plan.
6. **CI on origin.** Two of the nine red jobs the sibling report predicted are green now (`mod-tidy`,
   `lint (adminui)`); ~~seven stay red until the identity-merge release train~~ verified 2026-12-09
   against the job logs of run 48150903280: six stay red until the train (`checks`, `test`, `build`,
   `module-architecture`, `lint (usermgmt)`, `lint (setup)`, all on the two unpublished symbols
   `usermgmt.OAuth2RoleMapper` and `OAuth2UserInfo.Claims`), and the seventh, `e2e`, fails on the
   `sync.spec.ts` boot catch-up flake, which the train does not fix. Effort: S to re-read
   after the trains; the trains are L and owner-gated.

## c) NOT STARTED

1. BDD suites for `usermgmt`, `adminui`, `loginpage`, `identity-model` and `systemadapter` (TODO row
   of 2026-12-07). Not started on purpose: the plan's "other 20 percent". Still wanted.
2. Converting the internal tests of `setup` to black-box specs, one subject at a time (TODO row).
   Deliberately deferred: only when a subject is touched.
3. Replacing the two `time.Sleep` calls in the root specs with `Eventually` (TODO row). Deferred.
4. The identity-merge release train and the other trains. Owner-gated; this session tagged nothing.
5. An archive pass over the status tail (16 live reports against a budget of 3). Belongs to the next
   docs-health round.
6. The harvest of this report and of the sibling report of 2026-12-08 20:07 into `TODO_LIST.md`.
7. A root-cause fix for the returning `go.sum` drift (§d1): not started, only diagnosed by shape.

## d) TOTALLY FUCKED UP

1. **The tidy drift is back on master, so master is unpushable again.** Seven commits of 2026-12-08
   23:19 added 172 lines to nine `go.sum` files (`adminui` +27, `dashboardui` +29, root +20,
   `examples/dashboard-demo` +37, `examples/admin-demo` +25, `loginpage` +28, `legalparty-model` +4,
   `usermgmt/oauth2` +1, `usermgmt/totp` +1). Same class as `ad067008` of 2026-12-07 05:31, which
   this session and a sibling session both repaired the same day: hermetic tool runs record module
   graph lines, the auto-commit daemon commits them, the pre-push tidy gate refuses every push until
   someone sweeps. Third occurrence in five days by the repo's own record (22 files on 2026-12-04, 30
   on 2026-12-07, 9 now). Severity: blocks every push through the hook; no data loss. Root cause: not
   isolated, which tool writes the lines is still unknown. Mitigation: `bash scripts/tools/tidy-sweep.sh
   --fix` and commit, again. The tidy gate was not re-run on this tip (see the scope list).
2. **Both doc ratchets are red on master.** Corpus 78566 against 78287 (+279: the sibling report of
   2026-12-08 20:07 landed without its pin); tail 15 against 14 (the same report without its bump).
   Severity: the `checks` job in CI is red anyway; these two reds sit behind an earlier red in the
   same sequential job, so nobody sees them. Fix is written and staged (§b1).
3. **The pre-commit hook is unusable under fleet load.** Four of this session's five commit attempts
   failed on starvation: 35, 8 and 32 minutes, 75 minutes lost in the three failed runs and 84 with the
   hook run inside the `reword` stop. Every failure printed
   "Canceled", "context deadline exceeded" or "hung at or right after spawn", never a finding. One
   failure, `binary-check` with "not a git repository", is not even a timeout and is unexplained.
   The hook itself pins `BUILDFLOW_MAX_CONCURRENCY=1` and gives its two slow steps two minutes, so
   gotcha 51's remedy is already built in and cannot help. Severity: every commit of every session on
   this machine costs between 4 and 35 minutes or fails. Root cause: load 110 to 450 on 32 cores from
   other sessions (two `buildflow --build-mode full` runs, several agents, a `rustc` build, nix Go
   builds). Mitigation found and proven once: run the starved steps outside the hook with a real
   budget, then commit (§e1).
4. **CI on origin is red in seven jobs**, and will stay red until the identity-merge release train:
   `usermgmt.OAuth2RoleMapper` and `info.Claims` do not exist at the published tags, so the hermetic
   builds of `setup`, `usermgmt`, the e2e server and the examples fail, and the route posture manifest
   gate with them. Severity: no consumer can use any fix since the train stopped; every session's
   "green locally" is workspace-only. Owner-gated.
5. **Two sessions repaired the same two drifts in parallel.** This session committed a tidy restore
   and an endpoints alignment through the hook; a sibling session did the same as loose files in the
   shared tree and the daemon committed them first. Both commits of this session were then dropped on
   rebase as "patch contents already upstream". Net effect: nothing lost, about three hours of this
   session spent on commits that no longer exist, and the two repairs on master carry no narrative
   (nine "chore: auto-commit N changed file(s)" commits at 20:52 and 23:19).
6. **Mistakes of this session, all caught and undone, none silent at the time of writing:**
   - A `sed '$d'` deleted this session's own ledger paragraph instead of an empty line; restored from
     the commit within a minute, verified by `cmp` against the saved paragraph.
   - `git log --format='%B' <rev>` without `-1` wrote 73,510 lines of history into a message file.
   - The templ stamp revert (`sed -i` over nine `adminui/*_templ.go`) ran once in the shared tree
     instead of the private worktree. It was a no-op there (all nine stamps read `v0.3.1118`,
     `git status` clean), but a wrong working directory in a tree other sessions edit is the class
     gotchas 47 and 53 exist for.
   - A `git rebase -i` with `reword` was started without `GIT_EDITOR`: the reword stop ran the whole
     pre-commit hook (9 minutes), re-stamped the nine templ files, and then failed on the editor.
     The message was left as it was, which is accurate, and the rebase was completed.
   - Two times in the staged ledger and the plan row were one hour wrong for a while (20:11 and 11:52,
     a GitHub UTC timestamp and a memory read as local time). The reflog gives 21:11 and 12:17; both
     files are corrected in the staged commit.
   - The first push attempt was made without checking the three pre-push gates beforehand, although
     they had been red on master since 2026-12-07 05:31 (tidy) and 11:56 (train lag). One `git push`
     refused after 36 seconds; the repairs then cost most of a day at this load.

## e) WHAT WE SHOULD IMPROVE

1. **Make the starved hook recoverable by command.** Today the remedy is knowledge in one head: run
   `buildflow -s samber-linter --default-step-timeout 20m --max-time 60m` (then `-s test-compile`,
   `-s pytest-test`) and commit again. Impact: 75 lost minutes in three failed commit runs, in one
   session. Fix: a helper next to
   the hook, `scripts/tools/warm-precommit.sh`, that runs exactly the steps the last failed run
   reported, plus one line in the hook's failure output naming it. Gotcha 84 (staged) is the text.
2. **Stop the `go.sum` drift at its source instead of sweeping it.** Three sweeps in five days, each
   by a different session. Impact: every push blocked until someone notices; CI `mod-tidy` red on
   every pushed tip that carries it. Fix: find the tool that writes graph lines into the working tree
   (candidates, not verified: `dep-footprint.sh` with its `GOWORK=off go list -m all`, the release
   train check, hermetic golangci-lint), then either make that tool write nothing or make the daemon's
   commit path run `tidy-sweep.sh` before it commits `go.sum` files.
3. **A daemon commit is not a commit message.** Nine chore commits carried a dependency alignment, a
   tidy restore and a status report on 2026-12-08. Impact: the history cannot answer "why did
   `endpoints` move to v0.2.0". Fix: sessions that are allowed to commit do so themselves with the
   narrative; the daemon stays the floor, not the route.
4. **Two sessions must not repair the same drift twice.** Fix: the pre-push hook's FIX RECIPE and the
   tidy gate's repair hint could write a marker (`/tmp/cqrs-htmx-repair-<kind>.pid`, the way
   `bump-dep.sh` already warns about a live sweep) so a second session sees the first one.
5. **The `checks` CI job hides reds behind the first red.** The route posture gate fails at step 7;
   the corpus and tail ratchets behind it never run. Fix: run the ratchets as their own step with
   `continue-on-error` and a summary step, so one red does not retire the evidence of the rest
   (gotcha 40 says this; it is still true here).
6. **A status report must pin its two ratchets when it is written.** The sibling report of
   2026-12-08 20:07 landed without them; this one lands without them too (§b2). Fix: a small script
   that creates the file, appends the "Live reports" row and bumps both baselines in one go, so the
   pins cannot be forgotten by a session that is told to stop after writing.
7. **Landing onto a moving master is a repeated manual dance.** Rebase, resolve four shared files,
   re-measure the corpus, true two ledger paragraphs and the plan rows, per commit. This session did
   it three times by hand with `rebase -i` edit stops. Fix: teach `scripts/tools/land.sh` (which this
   session did not use) the re-measure step, or write the recipe down once in the landing runbook.
8. **The hook's budget and the machine disagree.** The hook prints a 150 s soft budget; its runs took
   4 to 35 minutes. Fix: a load guard in the hook that says "load 250, the hook cannot pass now, run
   the warm step and retry" instead of dying in step 90 of 200.
9. **Read the gates before the push, not after.** A five-minute pre-run of the three pre-push gates at
   the start of a landing would have shown the two drifts on the evening of 2026-12-07.

## f) Things we should get done next

Sorted by impact. "Owner" in the task means it needs the owner's word or hand.

| #   | Task                                                                                                           | Impact   | Effort | Category      |
| --- | -------------------------------------------------------------------------------------------------------------- | -------- | ------ | ------------- |
| 1   | Commit the staged docs follow-up (6 files) in `/home/lars/.cache/ch-bdd/wt`: warm the hook's steps, commit, rebase onto master, fast-forward, push | Critical | S      | Documentation |
| 2   | Run `bash scripts/tools/tidy-sweep.sh --fix` on master `251301cc` (nine `go.sum` files), commit the result with a message, confirm the tidy gate | Critical | S      | Cleanup       |
| 3   | Push master again once 1 and 2 are committed (seven commits are unpushed)                                     | Critical | S      | Cleanup       |
| 4   | Run the identity-merge release train in the order of `TODO_LIST.md` (identity-model, `usermgmt/oauth2`, root, `usermgmt`, `adminui`, `setup`, `systemadapter`, `legalparty-model`); unblocks six CI jobs and every consumer (owner; corrected 2026-12-09: the seventh red job, `e2e`, is the `sync.spec.ts` flake) → routed to TODO_LIST P1 "Run the identity-merge release train" row (2026-12-09) | Critical | L      | Release       |
| 5   | Register this report: row in the "Live reports" table of `docs/status/README.md`, `TAIL_BASELINE` and `CORPUS_BASELINE` re-measured | High     | S      | Documentation |
| 6   | Find the tool that writes `go.sum` graph lines into the working tree: run each candidate once on a clean clone and check `git status` (done for the first writer on 2026-12-09: BuildFlow's `go-mod-update` probe, gotcha 78) → routed to TODO_LIST P2 sub-row "Make BuildFlow's `go-mod-update` listing probe stop writing go.sum, and name the second writer" (2026-12-09) | High     | M      | Bug           |
| 7   | Make the daemon's commit path run `tidy-sweep.sh` before it commits `go.sum` files, once 6 names the writer                    | High     | M      | Quality       |
| 8   | Add `scripts/tools/warm-precommit.sh` and a pointer line in the hook's failure output (gotcha 84 is the write-up) | High     | S      | Quality       |
| 9   | Add a load guard to the pre-commit hook: refuse early with the warm recipe when the 15-minute load is above about 100 | High     | S      | Quality       |
| 10  | Add a Ginkgo suite to `usermgmt` following `docs/guides/testing-bdd.md` (the largest contract surface without one) | High     | L      | Feature       |
| 11  | Split the `checks` CI job so the corpus and tail ratchets run and report even when the route posture gate is red | Medium    | M      | Quality       |
| 12  | Write `scripts/tools/new-status-report.sh`: file, ledger row and both ratchet pins in one command                  | Medium    | S      | Documentation |
| 13  | Teach `land.sh` the rebase plus corpus re-measure steps, or write the recipe into the landing runbook             | Medium    | M      | Quality       |
| 14  | Archive pass over `docs/status/`: 16 live reports against a budget of 3; lower `TAIL_BASELINE` in the same commit | Medium    | M      | Documentation |
| 15  | Harvest this report and the 2026-12-08 20:07 report into `TODO_LIST.md` → routed to TODO_LIST P2 rows "Nine issues closed on master, the 2026-12-08 pass: what outlives the closing" and "BDD testing wave, the status report of 2026-12-09: what outlives the landing" (2026-12-09)                                         | Medium    | M      | Documentation |
| 16  | Re-read CI after the trains (corrected 2026-12-09 after a line-by-line log triage: six of the seven red jobs wait on the train, the seventh, `e2e`, is the `sync.spec.ts` boot catch-up flake); then post the end-to-end proof line on issue #49 → routed to TODO_LIST P2 sub-row "Re-read CI after the trains" (2026-12-09) | Medium    | S      | Bug           |
| 17  | Add Ginkgo suites to `adminui`, `loginpage`, `identity-model` and `systemadapter` → routed to TODO_LIST P2 "BDD suites for the packages that have none" row (2026-12-09)                               | Medium    | L      | Feature       |
| 18  | Replace the two `time.Sleep` calls in `query_set_test.go` and `sse_event_test.go` with `Eventually`              | Medium    | S      | Quality       |
| 19  | Run the full battery on a calm machine once: `nix run .#check-modules`, `.#coverage-gate`, the e2e battery, `.#check-branching-flow`, `.#check-cqrs-lint` | Medium    | L      | Quality       |
| 20  | Limit concurrent heavy work on this machine (agent sessions, two full BuildFlow runs, a local model server at 160 percent CPU); the hook cannot pass at load 250 (owner) | Medium    | M      | Infrastructure |
| 21  | Add a repair marker for the pre-push FIX RECIPE and the tidy gate so two sessions do not repair the same drift | Medium    | S      | Quality       |
| 22  | Remove the private worktree and the branch `bdd/setup-spec-suite` once task 1 has landed                        | Medium    | S      | Cleanup       |
| 23  | Decide the root dependency budget (C407): raise 19 to 22 with a justification, or move the go-htmx parity import out of the root (owner) | Medium    | S      | Decision      |
| 24  | Look at `stash@{0}` ("On master: Git Town WIP", 35 files of another session, among them an unlanded `setup/oauth2_role_mapper_test.go`): land it or drop it (owner of that session) | Medium    | S      | Cleanup       |
| 25  | Land PR #42 (Dependabot actions bump) by local merge and SSH push, and review PR #48 (owner) → routed to TODO_LIST P2 sub-rows "Land PR #42" and "Review, merge or close PR #48" of the 2026-12-08 pass row (2026-12-09)| Low      | S      | Cleanup       |
| 26  | Convert the internal tests of `setup` to black-box specs, one subject at a time, as each subject is touched     | Low      | M      | Quality       |
| 27  | After the root tag: make `adminui.wantsFragment` delegate to `htmx.LoadScopeFor` (row (c) of the sibling TODO row) | Low      | S      | Cleanup       |
| 28  | Add `templ fmt` on `adminui/audit.templ` and a canonical regen so `check-codegen` is green (row (b) of the sibling TODO row) | Low      | S      | Cleanup       |
| 29  | Run the docs-gates battery on the two newest reports once the machine is calm                                   | Low      | M      | Documentation |

## g) Questions I can not answer myself

1. **May a session run the release trains?** `TODO_LIST.md` says they wait on an owner answer that
   neither this session nor the sibling session of 2026-12-08 found. I looked at the TODO row and at
   the sibling report's §g1 and did not tag anything: tags are public and permanent. Seven CI jobs and
   every consumer wait on this.
2. **How far does my push order reach?** It covered the BDD wave, which is on origin. Master has
   seven newer commits of other sessions and is unpushable again through the hook (§d1). My own plan
   said "name the drift, repair only your own" (K6); I overrode that once because the push was an
   explicit demand, and a sibling session repaired the same drift in parallel. Should a session that
   is ordered to push keep repairing whatever blocks the hook, or stop at naming it?
3. **Which `setup` deepening candidate should be built, if any?** The brief of request 1 lists six
   (`docs/architecture-understanding/2026-12-07_07-23_setup-deepening.html`). Nothing in the repo or
   the TODO list ranks them; the choice is a product decision.
