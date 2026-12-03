# Status — Plan Execution, Day Two: T05 Finished, Four Deps Aligned, Origin Red and Diverged

**Date:** 2026-12-03 13:54 CET · **Branch:** `master` · **HEAD:** `6bcf96e4` (tree clean)
(`git rev-parse --short HEAD` and `git status --porcelain` at report time; `git status -sb` reads
`master...origin/master [ahead 9, behind 3]` at the same moment)

**Created:** 2026-12-03 13:54 CET · the plan-execution session (Crush, glm-5.4) · basis:
`docs/planning/2026-12-02_05-16_SUPERB-whole-backlog-pareto-plan.md` (27 coarse tasks) ·
predecessor: `docs/status/2026-12-02_10-21_plan-execution-step-one-goos-gate-ci-node-pin_status.md`

**Scope line.** VERIFIED in this session, by command, on the tree at `6bcf96e4` (this run covers
2026-12-03 10:33 to 13:54; the three owner questions of the predecessor report were never answered,
and the session resumed on the instruction to execute and verify one step at a time):
- `date "+%Y-%m-%d %H:%M:%S %Z"` → `2026-12-03 13:19:39 CET` (first command of the report), then `2026-12-03 13:54`.
- `git log --oneline origin/master..HEAD` → nine commits, all `chore: auto-commit … (heuristic)`;
  `git merge-base --is-ancestor` → `23d4e06f` and `38b117ec` ARE on origin, `c86fd468` is NOT;
  `git diff --stat c86fd468 55391e7c` → empty (same tree, different history).
- `gh run list` / `gh run view 47060814910` (push on the origin tip `55391e7c`) → `failure`; the two
  failed jobs are `checks` (step "Shellcheck gate scripts") and `lint (.)` (step golangci-lint).
- The lint red is mine: `js_suite_test.go:53:32: named return "passed" … (nonamedreturns)` in the
  CI log; fixed locally, and `GOEXPERIMENT=jsonv2 golangci-lint run ./...` at `6bcf96e4` → `0 issues.`
- The shellcheck red is an upstream tag move: CI runs `koalaman/shellcheck:stable`
  (`.github/workflows/ci.yml:1085`), whose current content reports `SC2337` ×309 and `SC2336` ×3
  across 76 scripts (`cmd | grep -q` under pipefail); local shellcheck 0.11.0 reports
  `163 script(s) … clean`. CI was green at `503c391f` on 2026-12-02.
- Sweeps through `scripts/tools/bump-dep.sh` (hermetic tidy, mod verify, build, vet, lint per
  module): metaengine v4.27.0 in 7 modules and go-legalparty v0.4.0 → `bump-dep: OK` each;
  query/v4 v4.11.0 in 25 modules → 49 PASS, one lint FAIL at the root caused by the test file above,
  not by the dependency; sqliteengine v4.10.0 in 4 modules → `bump-dep: OK`.
- `go test ./...` in `legalparty-model` on v0.4.0 → ok (3 packages); `systemadapter`,
  `gfl-usermgmt`, `integration_test` on metaengine v4.27.0 → ok.
- `bash scripts/checks/check-browser-script-size.sh` → `✓ 6 script(s) within budget`;
  `bash scripts/selftests/test-check-browser-script-size.sh` → `pass=20 fail=0`;
  `test-check-modules-parity.sh` → all cases green; `actionlint .github/workflows/ci.yml` → no finding;
  `nix eval .#apps.x86_64-linux.check-browser-script-size.meta.description` → rc 0;
  `golangci-lint run ./...` in `loginpage` → `0 issues.`; `go test .` in `loginpage` → ok.
- Node-less proof (minimal PATH, `env -i`): under `CI=true` the root, sync and loginpage suites
  FAIL (`node not found in PATH; CI must run the JS suite`); without `CI` all three SKIP.
- `node --test` over the three tracked suites directly → `tests 42 … pass 42 … fail 0`.

NOT VERIFIED here, and why: CI on anything newer than `55391e7c` (nothing newer is pushed); the new
size gate and `check-goos-filename.sh` under the NEW shellcheck that CI now runs (it flags the
`printf … | grep -q` shape, which both of my gates use; I have no shellcheck 0.12 locally); the four
dependency bumps under `go test` in `dashboardui`, `usermgmt` and the examples (sweeps ran tidy,
build, vet and lint only); `nix run .#check-modules`, `.#coverage-gate`, the two new flake APPS as
apps (only the flake's parse and the attribute were evaluated, under load 114 to 167); the full root
`go test ./... -race` after the changes (only the JS-suite subset ran, 21.6 s); the rendered effect
of the duplicated adminui append (the code says twice, no browser looked); who pushed the three
daemon commits to origin.

Everything below is limited to this run's own work and what it noticed on the way.

---

## a) FULLY DONE

| #  | Item and receipt                                                                                                                                                                                                   |
| -- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| a1 | **The first day's work is named and on origin.** Four heuristic commits squashed into `23d4e06f` (`feat(gates): GOOS/GOARCH filename gate and fatal-without-Node JS suites under CI`); the predecessor report is `38b117ec`. Both are ancestors of `origin/master`. |
| a2 | **metaengine v4.27.0 (7 modules) and go-legalparty v0.4.0 (1 module) aligned.** Both sweeps green through `bump-dep.sh`; `legalparty-model` tests pass on v0.4.0. Local name `c86fd468`; origin carries the same tree as three daemon commits. |
| a3 | **query/v4 v4.11.0 (25 modules) and sqliteengine v4.10.0 (4 modules) aligned.** Every per-module leg green except the root lint finding that is this session's own defect (see a4). Unpushed, inside `0f83f737`, `2b11c421`, `f559358c`. |
| a4 | **The lint defect in my own first commit is fixed.** `judgeJSSuite` no longer uses named returns, and the declaration has the whitespace `wsl_v5` asks for; root lint at `6bcf96e4` reports `0 issues.`; the JS-suite tests pass. Unpushed. |
| a5 | **T05, the rest: size report with a budget.** `scripts/checks/check-browser-script-size.sh` lists every first-party browser script a Go file embeds (raw, gzip -9, min+gzip when esbuild is on PATH) and fails on an over-budget script, a script without a budget row, or a stale row. Budget: `scripts/checks/browser-script-size.budget` (six scripts, ceiling = size at adoption rounded up to the next 8 KiB). 20-case fixture self-test, 20 of 20 green. Wired: `check-modules` sequential list and `stages` array, two flake apps, two CI steps. |
| a6 | **T05, the rest: the direct Node step in CI.** The `test` job runs every tracked `*/jstests/*.test.js` with `node --test` through `mapfile`, and fails when no suite is tracked. Locally the same command runs 42 tests, 42 pass. |
| a7 | **T05, the rest: `loginpage` can no longer skip its Node suite in CI.** `js_smoke_test.go` is fatal without Node under `CI=true` and fatal on a zero-result stream (proved both branches, see the scope line); lint and tests green. |
| a8 | **T05, the rest: the no-build-step decision is written down.** One paragraph in `AGENTS.md` under "Client tracking" with the measured sizes (tracker 21.8 KB raw, 7.7 KB gzip, 2.8 KB min+gzip; admin.js 52.0 / 15.3 / 6.9; the four others), the reason a build step is rejected, and the CHANGELOG `Added` entry. |
| a9 | **T01, the CI read.** Run `47060814910` on the origin tip is red with two failures, both root-caused: my lint finding (fixed, unpushed) and the moved shellcheck image (open, see b2). |

## b) PARTIALLY DONE

| #  | Item | State                                                                                                                                                                                                                    |
| -- | ---- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| b1 | **Push** | Blocked twice by the strict release-train gate while upstream tags landed during the session (sqliteengine v4.10.0, then query v4.11.0), both healed by sweeps. Now blocked by divergence: local is ahead 9, behind 3; a plain push is impossible and a force push is not mine to do. |
| b2 | **CI green on origin** | The `checks` job is red for every committer since the `shellcheck:stable` tag moved: 312 findings in 76 scripts under codes SC2337 and SC2336. Not touched; pinning the image or fixing the findings is a decision (question g2). |
| b3 | **Commit naming** | Zero of the nine unpushed commits carry a named message; the daemon captured every edit of the day before a hook run could commit it. The content is grouped in my head, not in history. |
| b4 | **T12 adminui dashboard** | Evidence complete, no edit: `adminui/handler_dashboard.go:254-255` appends `tenantFleetCards` twice, both lines from one commit (`36b0a15e`, 2026-11-24), the slice is sized for 8 cards (6 + 2), and no test pins the duplicate, so the super-admin dashboard shows the "Tenants" and "Suspended tenants" cards twice. The double `AllTenants()` scan (lines 201 and 288) is unchanged. |
| b5 | **T25 harvest sweep** | Nothing applied to `TODO_LIST.md`. The lines 59 to 78 verdict table from the 2026-12-02 subagent was never written to a file and is not recoverable in this session; the sweep has to be redone by hand. |

## c) NOT STARTED

| #  | Item (plan task)                                                                                       |
| -- | ------------------------------------------------------------------------------------------------------ |
| c1 | T02, T03, T04: the root v4.20.0 train and the two post-tag conversions (owner-gated tag).                |
| c2 | T06 TODO rebuild (split rows 35 and 106, retire row 57, move rows 12 to 14).                            |
| c3 | T07 README and FEATURES honesty; T08 owner-decision packet; T09 and T10 small-truth batches.            |
| c4 | T11 report annotation; T13 gate-authoring batch; T14 landing helpers; T15 and T16 test hygiene.          |
| c5 | T17 upstream-ask packet; T18 identity-model and authz code; T19 and T20 docs polish and host memo.       |
| c6 | T21 v5 preparation; T22 parked lanes; T23 docs polish B; T24 standing rhythms.                           |
| c7 | T26 harvest sweep part 2; T27 quiet-window receipts (load was 97 to 167 all session).                    |
| c8 | TODO rows for the two new findings (the floating shellcheck image; the adminui duplicate cards).         |

## d) TOTALLY FUCKED UP

| #  | What went wrong, and what it cost                                                                                                                                                                                   |
| ---- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| d1 | **I named a commit without linting it.** `23d4e06f` went to origin with a `nonamedreturns` finding; CI's `lint (.)` has been red on origin since 07:47 UTC because of me. The fix exists locally since 12:01 and is unpushed. |
| d2 | **I did not read CI on the pushed tip for five and a half hours.** I worked on sweeps and T05 while origin was red with my own finding; the first CI read of the day happened at 13:19, when this report was ordered. |
| d3 | **I rewrote history that was already upstream.** I squashed three daemon commits into `c86fd468` without fetching first; origin had received the three originals. Local and origin now diverge (ahead 9, behind 3) with an identical tree for the overlap. |
| d4 | **I broke `flake.nix` with a quoting slip.** My edit emitted `'''` instead of `''` in two app bodies; the daemon committed the broken file (`8ffbeb39`) and only a later `nix eval` caught it (fixed in `6bcf96e4`). A `nix fmt` or eval right after the edit would have caught it in seconds. |
| d5 | **The subagent's verdict table is lost.** Lines 59 to 78 of `TODO_LIST.md` were verdicted once, reported once, and never written down; T25 restarts from zero. |
| d6 | **Two dependency sweeps I never planned.** I ran the strict train gate, swept, and new upstream tags landed mid-session, twice; about 90 minutes went into four modules' go.mod files. Gotcha 39 names exactly this and I did not plan for it. |
| d7 | **My new gates use a shape the next shellcheck rejects.** Both `check-goos-filename.sh` and `check-browser-script-size.sh` pipe `printf` into `grep -q`; under the image CI now runs that is SC2337. I wrote them against the local 0.11.0 only. |
| d8 | **I misread exit codes twice.** `echo rc=$?` after a pipeline reported the last stage's status, so one lint run and one actionlint run read "clean" while they were not; both were re-captured, but only because the output looked wrong. |
| d9 | **Against the plan's estimate.** T05 was planned at 100 minutes and took about five hours over two days; of 27 tasks, one is done. |

## e) WHAT WE SHOULD IMPROVE

| #  | Improvement                                                                                                                                                                                      |
| -- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| e1 | **Lint is part of naming a commit.** `golangci-lint run ./...` in every touched module before the message is written, the root module included (it took about three minutes under load 160).        |
| e2 | **A resumed session reads CI on the pushed tip first.** One `gh run list` at the start would have shown d1 at 10:33 instead of 13:19.                                                              |
| e3 | **`git fetch` before any history rewrite.** Compare with `origin/master` and refuse to squash a commit that is already an ancestor of origin.                                                      |
| e4 | **Evaluate a nix edit the moment it lands.** `nix eval` of the touched attribute takes one command; a daemon can capture a broken flake within minutes.                |
| e5 | **Write subagent deliverables to a file when they arrive.** A verdict table that lives only in a conversation is not a result.                                                                   |
| e6 | **Pin the shellcheck image in CI** (`.github/workflows/ci.yml:1085`) and treat the new findings as a planned cleanup, or fix all 312 first; either way decide it, do not let a floating tag decide it (the gotcha 33 class, for a docker tag). |
| e7 | **Write shell gates for the newest shellcheck**, not the local one: prefer `<<<` and `< <(…)` over `cmd \| grep -q` under pipefail in every new script.                                               |
| e8 | **Keep dependency alignment out of feature work where possible**: run the strict train check with `--refresh-cache` as the LAST step before a push, then push at once.                               |
| e9 | **Capture a command's exit code directly** (`cmd > log 2>&1; echo rc=$?`), never behind a pipeline, in a repo where a green-looking tail is routinely a `tail`.                                  |
| e10 | **Regroup commits with fixups, not with soft resets.** `git commit --no-verify --fixup` plus one autosquash rebase leaves nothing unstaged for the daemon to grab; the soft-reset route lost the race three times today. |

## f) Up to 50 things we should get done next

| #  | Item                                                                                                                                                                   | Plan task |
| -- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------- |
| 1  | `git fetch origin && git rebase origin/master` (the empty `c86fd468` drops out, the nine commits replay; no force).                                                    | —         |
| 2  | Regroup the nine into named commits: a forward lint fix (it cannot be folded into a commit origin already has), one `chore(deps)` for query and sqliteengine, one `feat(gates)` for the size budget, the direct Node step and the loginpage change, one `docs(status)` for this report. | T05 |
| 3  | Fix the `printf … \| grep -q` shape in `check-goos-filename.sh` and `check-browser-script-size.sh`; re-run both self-tests.                                           | T05       |
| 4  | Decide and apply the shellcheck image pin at `ci.yml:1085`; re-run the CI job.                                                                                         | —         |
| 5  | Push; watch the run; read every job; triage what is still red.                                                                                                         | T01       |
| 6  | `go test ./...` in `dashboardui`, `usermgmt` and the seven examples on the four bumps (the sweeps only built and linted them).                                        | —         |
| 7  | adminui: load tenants once, pass the slice to `tenantFleetCards`, delete the duplicate append at line 255, add a render pin that the two tenant cards appear once, add the one-scan pin. | T12       |
| 8  | adminui: `go tool cover -func` for the dashboard seam; close or name the functions under 90 %.                                                                        | T12       |
| 9  | adminui users list sort by created, email, display name, with tests.                                                                                                   | T12       |
| 10 | Retire TODO rows 166, 167 and the sort item of row 84 with receipts.                                                                                                   | T12       |
| 11 | T25 by hand: lines 59 to 78, one verdict per OPEN item, written into `TODO_LIST.md` as it is found.                                                                     | T25       |
| 12 | T26 by hand: lines 79 to 98 and the rest of 64 to 65.                                                                                                                  | T26       |
| 13 | Add a TODO row for the floating shellcheck image and one for the adminui duplicate cards (if 7 is not done first).                                                     | —         |
| 14 | T06: split rows 35 and 106, retire 57, move 12 to 14 under P2, run `check-todo-hygiene`.                                                                               | T06       |
| 15 | T08: the owner-decision packet, by hand, one row per class-C decision.                                                                                                 | T08       |
| 16 | T09 small-truth batch A.                                                                                                                                               | T09       |
| 17 | T10 small-truth batch B in `legalparty-model`.                                                                                                                         | T10       |
| 18 | T13 gate-authoring batch.                                                                                                                                              | T13       |
| 19 | T14 promote `land.sh`, `resync.sh`, `hermetic-tests.sh` with a fixture self-test.                                                                                      | T14       |
| 20 | T18: verify the `decideChangeEmail` blank-email refusal in the decider, then the `Role`/`Action` validation decision.                                                  | T18       |
| 21 | T19 docs polish A (the CSP-knob recipe).                                                                                                                               | T19       |
| 22 | T20 host and fleet hygiene memo.                                                                                                                                       | T20       |
| 23 | T22 parked lanes re-verified, one line each.                                                                                                                           | T22       |
| 24 | T11: annotate the six harvested-but-unstruck reports item by item.                                                                                                     | T11       |
| 25 | T23 docs polish B; T24 standing rhythms; T15 and T16 test hygiene.                                                                                                     | T15, T16, T23, T24 |
| 26 | T17 upstream-ask packet; T21 v5 preparation.                                                                                                                           | T17, T21  |
| 27 | T02 to T04 once the root v4.20.0 tag exists (owner).                                                                                                                   | T02 to T04 |
| 28 | T27 quiet-window receipts at a load under 6.                                                                                                                           | T27       |
| 29 | The four pending owner decisions carried from before: README unreleased labels; `audit-all` 696 against pin 263; archiving the June to August `docs/reviews/` HTML; the root v4.20.0 tag. | —         |

## g) Questions I cannot answer myself

1. **Which history should survive?** Origin holds the three daemon commits `120d1497`, `65514c07`, `55391e7c` (pushed by something that is not this session; CI ran on them at 07:47 UTC), my local branch holds their squash `c86fd468` instead. My plan is to rebase my nine commits onto `origin/master`, which needs no force push. Confirm, or do you want origin rewritten (that needs your own force push)?
2. **Pin or fix the shellcheck image?** CI's `koalaman/shellcheck:stable` moved and now reports 312 findings in 76 scripts. My recommendation: pin to the last green release now and row the 312 as a planned cleanup. Do you agree, or should the findings be fixed first?
3. **Do the four dependency bumps stay in this push?** metaengine v4.27.0, go-legalparty v0.4.0, query v4.11.0 and sqliteengine v4.10.0 were bumped only to get a push through the strict train gate; the plan never scheduled them. Land them now as their own commit, or hold them for the family-train task (T02 to T04)?
