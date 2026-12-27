# Status: the componentjs lessons wave is landed, pushed and annotated; one CI job was reddened by a gate my battery did not name and is repaired; the hook, the daemon and my own list cost about four hours

**Session:** the owner's three questions of 2026-12-17 08:31 CET ("What did you forget? What could you have done better? What could you still improve?") and the order for a full status report, after the componentjs lessons wave of 2026-12-16 19:00 to 2026-12-17 01:05. This report covers that wave and this morning's follow-up. It does not inventory the backlog.

## Scope line

**VERIFIED, by command between 08:31 and 08:58 CET at a 1-minute load of 8 to 19, on `git rev-parse --short HEAD` = `5cbf6d3c`:**

- `git rev-list --left-right --count origin/master...master` prints `0 0`; `git status --short` prints nothing.
- CI, read with `gh run list` and `gh run view`:
  - run 49821861643 on `44e7d223` (before the wave) failed in one job, `module-architecture`, step 10 "Dependency budget check".
  - runs 49935060665 on `5246b4ae` and 49937214800 on `3bd72813` (the two pushes of the wave) failed in that job and in one more, `checks`, step 31 "Root package size ratchet": `✗ root-size: the ROOT PACKAGE grew — measured 60 production files / 11,188 LOC vs baseline 60 files / 11073 LOC`.
  - run 50005207170 on `5cbf6d3c` (the repair push) is in progress at report time.
- `bash scripts/checks/check-root-size.sh` on master before the repair: exit 1. After `--update-baseline`: `✓ root-size: 60 production files / 11,188 LOC`. Its self-test: 11 of 11.
- The 19 gate commands of the CI job `checks` (the list read from `.github/workflows/ci.yml`, self-tests excluded), each run locally on the repaired tree: 19 of 19 exit 0.
- The feature on master after the landing, at 01:05 on `3bd72813`: `go build ./...` and `go vet .` clean; `go test . -count=1 -race -run TestCQRSHTMX -ginkgo.focus=LoadReport` answers `ok` in 1.193 s. The two commits since change one baseline file and one `AGENTS.md` row, no Go file.
- The tail gate prints 25 live reports before this one; the corpus gate prints 81,345 lines against a baseline of 81,345.

**NOT verified here:**

- Whether CI is green on `5cbf6d3c`: run 50005207170 is in progress. "19 of 19 locally" is a reading of this machine, not of CI.
- The `module-architecture` failure was compared by step name and number only; its log was not read.
- `nix run .#check-modules`, the composite, was not run in this session at any time.
- The browser e2e battery was not run for the feature. It changes no wire bytes and no markup, which is a reason and not a receipt.
- The wave's own numbers (race run 24.736 s, one more allocation per load, lint 0 issues, coverage 92.6 percent) are quoted from the logs of 2026-12-16 under `/home/lars/.cache/ch-componentjs/`, not measured again.
- The docs-gates battery was last run at 00:45 on the branch tree: freshness green, audit-all 1,024 unharvested items against a pin of 263, cadence red at 25 live reports. Not run again this morning.

## What the session delivered

| What | Evidence |
| --- | --- |
| Plan of record: 12 coarse tasks, 70 fine tasks, mermaid graph, kill points, two ledgers | `docs/planning/2026-12-16_19-07_SUPERB-componentjs-lessons-pareto-plan.md`, commit `46626542` |
| Research note on componentjs, with source-checked semantics and the dispositions | `docs/research/2026-12-16_componentjs-fit-analysis.md`, 130 lines, commit `2ea0b12b` |
| Harvest: ROADMAP cites the note and gains two rows; AGENTS gains a pointer bullet; two TODO lines gain their corroboration | commit `2ea0b12b` |
| Guide vocabulary for Props fields; the recipe for landing a report | commit `2ea0b12b`, `docs/status/README.md` section "Landing a new report" |
| The feature: `Timings`, `Scope`, `View` and `Defaulted` on `LoadReport`, with ADR-0068 amendment 4, a 10-example spec, CHANGELOG, guide, skill and TODO row | commit `7ff3c94a` |
| The report of 2026-12-16 14:55 annotated: 24 items resolved inline | commit `ff17e0c9` |
| Landing: master fast-forwarded from `d61a4952` to `ff17e0c9`, the diff between master and the branch empty | 2026-12-17 00:40 |
| Memory: gotchas 87 and 88, their AGENTS index rows, a TODO row for the red cqrs-lint gate | commits `fa217d46` and `efe6ff9f` |
| Three pushes, each green through the pre-push hook | `44e7d223..5246b4ae`, `5246b4ae..3bd72813`, `3bd72813..5cbf6d3c` |
| The missed gate, found by reading CI, reproduced, repaired, named in AGENTS | commits `a039f22d` and `5cbf6d3c` |
| Cleanup: two private worktrees removed, the branch deleted, the study clone trashed | `git worktree list` |

## What I forgot

1. **A gate that CI runs and my battery did not: `scripts/checks/check-root-size.sh`.** The feature grew the root package by 115 lines. The gate is a step of the CI job `checks` and a leg of `check-modules`; my plan's verification list named neither. CI was red on both pushes of the wave from 23:47 until I looked at 08:32.
2. **To watch CI after each push.** I reported "pushed, pre-push hook green" and stopped. `nix run .#push-and-watch` exists for exactly this step.
3. **That a failed step hides every later step of its job.** On those two pushes the gates after step 31 of the job never ran. This morning's local run of the job's 19 gate commands is the first complete reading.
4. **That the daemon commits whatever sits in the shared tree within about three minutes.** Six commits of this wave carry its heuristic message instead of mine: `5246b4ae`, `fa217d46`, `efe6ff9f`, `3bd72813`, `a039f22d`, `5cbf6d3c`. For the last two, the repair, the reason is now only in the `AGENTS.md` row.
5. **To pre-flight two ledger paragraphs** (00:30 and 00:50) with the docs-gates pre-flight, as I did for every TODO and ROADMAP line. The freshness gate read green afterwards, so nothing broke; the step was skipped all the same.
6. **That a list I wrote myself cannot audit me.** I verified the wave against the verification list of my own plan.

## What I could have done better

1. **The hook.** Three runs starved (36, 80 and about 20 minutes) at a load of 180 to 320 before I wrote the wait-for-load loop. The loop then passed on its first attempt, three times. It should have been the first move after the first starvation.
2. **The spec.** Its first run failed 5 of 10 on my own expectations: a bare handler without a renderer answers 204, and a struct comparison carried durations. I wrote the expectations from memory of the handler, not from its code.
3. **The first design of the selection record** was a second copy of the selection decision. The review merged it into `selectView`. One decision should have been the first shape.
4. **Receipts in the shared tree.** I knew the daemon's behaviour and staged there anyway, then ran other work while the files waited.
5. **The evening's closing message.** It said the verification battery was done except one gate. Ten gate scripts are not the battery; I did not know what I did not know, and I presented the shorter list as the whole.
6. **Time.** Six hours for a 115-line feature and a 130-line note, about three of them hook starvation and waiting.

## What I can still improve

The list is section e. The first three items there would have prevented the red CI job, the lost messages and most of the waiting.

## a) FULLY DONE

| # | What | Evidence |
| --- | --- | --- |
| a1 | Plan of record for the 24 follow-ups of the 14:55 report: coarse and fine tasks, graph, kill points, ledgers with receipts | `46626542`; ledger rows C1 to C12 filled in `ff17e0c9` and `5246b4ae` |
| a2 | Research note with five findings, six documentation discrepancies, dispositions | `2ea0b12b`; 130 lines |
| a3 | Harvest part 1 into ROADMAP, AGENTS and two TODO lines, each line pre-flighted | `2ea0b12b` |
| a4 | Guide vocabulary section; report landing recipe | `2ea0b12b` |
| a5 | Learning 4 closed: the readiness payload already names each pending check | `readiness.go` lines 20 to 28 and 84 to 96 |
| a6 | ADR-0068 amendment 4 | `7ff3c94a`, 38 lines |
| a7 | Spec for the record: 10 examples, red first, then green | `7ff3c94a`, `query_set_report_spec_test.go` |
| a8 | The record itself: four additive fields, one more allocation per load, no wire change | `7ff3c94a`; race run `ok` in 24.736 s, lint 0 issues, coverage 92.6 percent, tidy 32 of 32 |
| a9 | CHANGELOG, guide, skill and TODO row for the record | `7ff3c94a` |
| a10 | The 14:55 report annotated: 15 items struck with a hash or evidence, 1 won't, 8 routed, 1 count corrected; freshness reads 0 unharvested for it | `ff17e0c9` |
| a11 | Landing by fast-forward, diff empty, tree clean | 00:40, `d61a4952` to `ff17e0c9` |
| a12 | Gotchas 87 and 88 with their index rows; TODO row for the cqrs-lint decision | `fa217d46`, `efe6ff9f` |
| a13 | Root size ratchet reproduced, re-pinned and green; the gate named in the AGENTS gates row | `a039f22d`, `5cbf6d3c`; self-test 11 of 11 |
| a14 | All 19 gate commands of the CI job `checks` green on this machine | log `ci-checks-local.log`, 08:41 |
| a15 | Worktrees, branch and clone removed | `git worktree list`, `ls` |

## b) PARTIALLY DONE

| # | What works | What remains | Blocker | Effort |
| --- | --- | --- | --- | --- |
| b1 | Every gate of the CI job `checks` is green locally on `5cbf6d3c` | CI's own verdict on that commit: run 50005207170 is in progress | about 25 minutes of CI time | S |
| b2 | CI's `checks` job is repaired by the baseline; `train-lag` is green on `3bd72813` | `module-architecture` is red on every push since at least 2026-12-16 14:37, step "Dependency budget check" | not mine, not read | M |
| b3 | The cqrs-lint red is named, dated and owned by a TODO row | The decision per rule, then a green gate | owner policy, question 1 | S |
| b4 | 16 of the 24 follow-ups of the 14:55 report are done or declined | 8 are routed: the request kit (5 items), named slots, the archive round, the landing helper | scheduled, not started | M to L |
| b5 | docs-gates freshness is green for the newest report | audit-all 1,024 unharvested against a pin of 263; cadence 25 live reports, 26 with this one | the archive round | M |
| b6 | The content of every commit of the wave is verified | Six commit messages are the daemon's, not mine | closed history, not repairable without a rewrite | S |

## c) NOT STARTED

| # | What is planned | Why not | Still wanted |
| --- | --- | --- | --- |
| c1 | Harvest of this report's section f | the owner's order is to wait | yes, on a go |
| c2 | The request kit: request builder and assertions for `Views` selections | parked in `TODO_LIST.md` line 224 item (e) by decision D6 of the plan | yes, second |
| c3 | Named slots at the layout hook | a ROADMAP bullet with a trigger that has not fired | only when the trigger fires |
| c4 | The report-landing helper as a tool | a ROADMAP subsection; its recipe landed instead | yes, later |
| c5 | An archive round for the live tail | an existing TODO row, overdue since 2026-12-10 | yes, first |
| c6 | An opt-in per-request emission of the record as a header | declined for the library: a consumer builds it from the hooks | no |
| c7 | One run of `nix run .#check-modules` on master | never reached in the wave | yes |
| c8 | One run of the browser e2e battery on master | skipped for a change without markup | yes, once |

## d) TOTALLY FUCKED UP

| # | What is broken | Severity | Root cause | Mitigation |
| --- | --- | --- | --- | --- |
| d1 | CI job `checks` red on both pushes of the wave (runs 49935060665, 49937214800): the root package grew from 11,073 to 11,188 lines and `check-root-size.sh` refuses growth without a re-pin | no user impact; a red job on master for 8 h 45 min, and its later steps never ran | my battery was the plan's own list, which did not name the gate; the AGENTS gates row did not name it either | baseline re-pinned and pushed in `5cbf6d3c`; the gate named in AGENTS in `a039f22d`; 19 of 19 gates green locally; CI verdict open |
| d2 | Six commits of the wave carry "chore: auto-commit" instead of the written message | low: history reads worse than the work was | I left edits in the daemon's tree while doing other work | none without a rewrite; the reasons live in the ledger, AGENTS and this report |
| d3 | `nix run .#check-cqrs-lint` is red on all 27 candidates | low: a local gate, not in CI | the system binary `6115f03` (built 2026-12-11) refuses four dated disables in committed configs without an owner waiver | TODO row added; owner decision, question 1 |
| d4 | CI job `module-architecture` is red on every push since at least 2026-12-16 14:37 | medium: every push shows a red CI | not read | none; item 2 of section f |
| d5 | docs-gates audit-all counts 1,024 unharvested items against a pin of 263; cadence counts 25 live reports against 15 | low: local advisory gates | months of reports without an archive round; this report adds one | the archive round, item 8 of section f |
| d6 | The pre-commit hook starves above a 1-minute load of about 150: on 2026-12-16 three runs cost 36, 80 and about 20 minutes at a load of 180 to 320 | medium: about three hours of the session | fleet load plus a serial cache prewarm over 32 modules | the wait-and-retry loop, now gotcha 87 |
| d7 | The report of 2026-12-16 14:55 counted 26 live reports where the gate counted 25 | low | written from memory of the previous day | corrected inline at `ff17e0c9` |

## e) WHAT WE SHOULD IMPROVE

| # | What is suboptimal | Impact | Suggested fix |
| --- | --- | --- | --- |
| e1 | A verification battery is assembled from memory or from a plan | the red CI job of this session | take the battery from the CI job's step list or from `nix run .#check-modules`; the AGENTS gates row says so since `a039f22d` |
| e2 | The cheap size gate is not in the pre-push hook | two red pushes | add `check-root-size.sh` to `.githooks/pre-push` beside release-train and version-drift |
| e3 | A pushed commit is not watched | a red sat unnoticed for nine hours | run `nix run .#push-and-watch` after every push and report the run id |
| e4 | A failed CI step hides the later steps of its job | one red gate can hide the next | `continue-on-error` on the gate steps and one summarizing step that fails |
| e5 | The commit-under-load loop is written by hand every time | 20 to 80 minutes per attempt when forgotten | `scripts/tools/commit-when-quiet.sh` with a self-test |
| e6 | Receipts are staged in the daemon's tree | lost commit messages | commit receipts from the worktree before the landing, or stage and commit in one command |
| e7 | `--land-parity` of docs-gates does not scan `AGENTS.md` | a false "missing verbatim" | an upstream issue with the reproduction of 2026-12-16 |
| e8 | The cache prewarm of the hook is serial over 32 modules | 36 minutes under load | make `scripts/tools/prewarm-gocache.sh` parallel, or skip it when the build cache is warm (BuildFlow repository) |
| e9 | The plan's verification section had no source | section d1 | the planning skill should say: copy the CI job's steps |
| e10 | Root size, views size and similar numbers are quoted from memory | the gate exists because of that drift | quote `bash scripts/checks/check-root-size.sh --print` and measure the views family against its trigger |

## f) Next

Impact first. Items 1 to 3 close what is red now; items 4 to 7 stop the red from coming back; the rest is the parked work of the componentjs thread. Twenty-eight items; more would be padding.

1. Read CI run 50005207170 on `5cbf6d3c` to its end: the job `checks` must be green, or the gate list read this morning is wrong again. (High, S, Quality)
2. Read the failed step "Dependency budget check" of the CI job `module-architecture` to its end and repair or re-pin it; the job is red on every push since at least 2026-12-16 14:37. (High, M, Quality)
3. Decide the cqrs-lint owner policy (question 1), then make `nix run .#check-cqrs-lint` green on all 27 candidates and true the `AGENTS.md` row. (High, S, Quality)
4. Add `bash scripts/checks/check-root-size.sh` to the pre-push hook: one `wc -l` that would have blocked both red pushes. (Medium, S, Tooling)
5. Write `scripts/tools/commit-when-quiet.sh`: wait for a 1-minute load below 90, commit, retry up to six times, with a self-test. (Medium, S, Tooling)
6. Make the CI job `checks` report every gate: `continue-on-error` on the gate steps plus one summarizing step that fails. (Medium, S, Quality)
7. Run `nix run .#check-modules` once on master and keep the receipt; the composite was never run in the wave. (Medium, M, Quality)
8. Archive round for the live tail, 26 reports against a budget of 3: `nix run .#archive-status -- <spec.tsv>`, `TAIL_BASELINE` down in the same commit. (High, M, Cleanup)
9. Harvest this report's section f into `TODO_LIST.md` and `ROADMAP.md`, with the docs-gates pre-flight on every living-doc line. (Medium, S, Documentation)
10. Request kit, step one: decide home and visibility, an exported package in the root module or a test-only helper, and write the decision into `TODO_LIST.md` line 224 item (e). (Medium, S, Quality)
11. Request kit, step two: the request builder for the six htmx headers and the four assertions, proven on one example with a test that pins a `Views` selection without a browser. (Medium, M, Feature)
12. Run the browser e2e battery once on master and keep the run as the receipt for the feature. (Low, M, Quality)
13. File the docs-gates issue: `--land-parity` does not scan `AGENTS.md`. (Low, S, Tooling)
14. Put the canonical root size sentence from `bash scripts/checks/check-root-size.sh --print` next to the before-and-after numbers of 2026-11-02 in the `AGENTS.md` architecture paragraph. (Low, S, Documentation)
15. Measure the views family against the trigger of `TODO_LIST.md` line 224 item (a), "past about 200 LOC", and write the measured number into the row. (Low, S, Documentation)
16. A "What you get" bullet for the record in `README.md`, marked unreleased as `check-readme-unreleased` demands. (Low, S, Documentation)
17. A spec example that an unroutable request never reaches `OnLoad`, so the empty view name of the record is pinned from the outside. (Low, S, Quality)
18. A Go example test for `LoaderTiming` and the `OnLoad` loop. (Low, S, Documentation)
19. Trash the rest of `/home/lars/.cache/componentjs-study/` and decide whether `/home/lars/.cache/ch-componentjs/` stays as the evidence of the wave. (Low, S, Cleanup)
20. Teach the planning skill that a verification battery is copied from the CI job's step list (SKILLS repository). (Medium, S, Documentation)
21. Make the hook's cache prewarm parallel or conditional (BuildFlow repository). (Medium, M, Tooling)
22. Let the commit daemon honor a prepared message file for staged receipts (its own repository). (Low, M, Tooling)
23. Drain or re-pin docs-gates audit-all, 1,024 unharvested items against a pin of 263: ROADMAP open question 39. (Medium, L, Documentation)
24. Push the commit that lands this report, once the daemon has made it. (Low, S, Cleanup)
25. True the plan's ledger row C10: it reads "done" with ten gate scripts; add that the CI job's gate list was the missing battery and ran on 2026-12-17. (Low, S, Documentation)
26. Named slots at the layout hook, when a third extension axis arrives at the hook. (Low, M, Feature)
27. The report-landing helper with its two guards, as its ROADMAP subsection describes. (Low, M, Tooling)
28. A dashboardui panel that shows the timings of a consumer's own pages, built on the record. (Low, L, Feature)

## g) Questions

1. **cqrs-lint.** The binary built on 2026-12-11 (`6115f03`) refuses four dated disables in committed configs, S002 encryption, S003 signing, F032 catalog import and D013 schema version, unless you waive them. Is the premise "every journal is encrypted and signed" meant to hold in this repository, so the disables go and the code must satisfy the rules, or do you want time-boxed owner waivers? Tried: ran the gate (red on 27 of 27 candidates), read the rejection text, grepped `TODO_LIST.md`, `ROADMAP.md`, `AGENTS.md` and `docs/gotchas.md` for an earlier decision (none).
2. **Root package growth.** I re-pinned the root size ratchet from 11,073 to 11,188 lines for the record and called that deliberate, on ADR-0068 amendment 3, which keeps the family in root for v4. Is that the direction you want, or should the `view/` subpackage of `TODO_LIST.md` line 224 item (a) be opened now? Tried: read the gate's guidance (re-pin when deliberate, extract when not), the ADR and the row; the row's trigger, "past about 200 LOC", is not a measured number, so no command can answer it for you.
3. **This report.** You said wait. Shall I harvest its section f and push its commit once the daemon has landed it, or leave both until you say go?

## Self-review, the remaining questions

Forgotten: nothing of the order is open; the red CI job was found by reading CI this morning, not by a gate of mine, and that is the lesson. Late: the repair came 8 h 45 minutes after the red, and would have come with the first push had the battery been the job's own list. Still wrong: six commit messages, a red `module-architecture` job I have not read, and a composite gate I have never run in this session.

> **ADDENDUM 2026-12-17 09:05.** Read after the report was written: CI run 50005207170 on `5cbf6d3c` finished the job `checks` with success, beside `test`, `build`, `mod-tidy`, `security` and every lint job; `module-architecture` failed again at its known step, and `e2e` was still running. The first item of the scope line's "NOT verified" list and item 1 of section f are settled by this reading.
