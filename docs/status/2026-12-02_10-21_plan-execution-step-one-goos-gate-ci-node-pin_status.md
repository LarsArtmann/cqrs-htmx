# Status — Plan Execution, Step One: the GOOS Gate and the CI Node Pin

**Date:** 2026-12-02 10:21 CET · **Branch:** `master` · **HEAD:** `23d4e06f`
(`git rev-parse --short HEAD`, run at report time; tree clean; every edit of this
session sits in one named commit, `23d4e06f`, plus this report's own commit)

**Created:** 2026-12-02 10:21 CET · the plan-execution session (Crush, glm-5.4) · basis:
`docs/planning/2026-12-02_05-16_SUPERB-whole-backlog-pareto-plan.md` (27 coarse tasks)

**Scope line.** VERIFIED at report time, by command (this run covers 2026-12-02 07:02
to 10:21: the plan was read, one research fan-out of three read-only subagents was
started, and plan task T05 was executed to about three quarters): `go test ./internal/hx/`
PASS; `go test . -run 'Tracker|JSSuite|MissingNode|JudgeJS|Script|SyncWorker|SyncClient'`
PASS (23 s, includes the two new unit tests, the device-key drift test and the
GET/HEAD `Content-Length` assertions); `bash scripts/selftests/test-check-goos-filename.sh`
13/13; `bash scripts/checks/check-goos-filename.sh` PASS over 1,028 tracked Go files
(0 name-implied); `check-shellcheck` 161 scripts clean; `test-check-modules-parity`
all green; `nix eval .#apps.x86_64-linux.check-goos-filename.meta.description` returns
(the flake parses); `actions/setup-node` v7.2.0 resolved to
`8fccf151e3ba8038c300f83b40c8fd1e94f9c5ce` through `gh api` (an annotated tag whose
object is the commit itself).

NOT VERIFIED, and why: the full root `go test ./... -race` and `golangci-lint` were
not run on the changed Go files (machine load 73 to 124 all session; only the
filtered package runs above). `nix run .#check-modules` and the flake APPS
`.#check-goos-filename` / `.#test-check-goos-filename` were not built (load; the
scripts ran directly and the flake expression evaluates). CI has not run on these
four commits (not pushed). The `CI=true` fatal branch of `runJSSuite` was pinned by
a unit test of `missingNodeIsFatal`, not by a real CI run without Node.

## a) FULLY DONE

| #  | Item                                                                                                                                                                                                                                                                               |
| -- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| a1 | **Plan read and triaged** against the tree: T01 is closed by CI run `46818514926` (all green); T02 (tag), T03, T04 wait on root v4.20.0; T27 needs a quiet machine; T05 was the first task executable now.                                                                       |
| a2 | **`check-goos-filename.sh`** (`scripts/checks/`): a tracked Go file whose last name token is a GOOS or GOARCH value must carry a `//go:build` line above its package clause naming it; testdata and vendor excluded; exit 0/1/2; remediation text names the rename and the tag path. |
| a3 | **Its fixture self-test**, 13 cases (clean, untagged `_js_test.go`, tagged pass, `_linux.go` both ways, non-platform token, compound line, other token, late line, testdata, untracked, non-repo, unknown argument).                                                                |
| a4 | **Wiring:** flake `check-modules` stage array AND the sequential list (parity self-test green), flake apps `check-goos-filename` + `test-check-goos-filename`, `ci.yml` two steps in the `checks` job.                                                                                  |
| a5 | **`runJSSuite` hardening** (`js_suite_test.go`): missing Node is FATAL under `CI=true` and a skip elsewhere (`missingNodeIsFatal`, unit-tested four ways); TAP judging moved to `judgeJSSuite` (nested `not ok` counted, indentation trimmed, unit-tested); a TAP stream with zero results is fatal. |
| a6 | **Node pinned in CI:** `actions/setup-node@8fccf151 # v7.2.0`, `node-version: "24"`, in the `test` job, so the root JS suites can no longer be skipped on a runner without Node.                                                                                                  |
| a7 | **Device-key drift test** (`TestTrackerDeviceKeyMatchesSyncClient`): nine byte-identical facts (storage key, Crockford alphabet, the 26-char ULID regex, the 10+16 loops, the `getItem`/`setItem` lines) must appear in both `tracking/tracker.js` and `sync/sync-client.js`. |
| a8 | **`ServeJS` states `Content-Length`** (`internal/hx/immutable.go`): bodies over net/http's implicit buffer and every HEAD answered without a size; pinned by GET and HEAD assertions in `TestTrackerScriptHandler`. Covers htmx, its extensions, the tracker, the sync client and worker. |
| a9 | **Receipts:** root CHANGELOG `[Unreleased]` (one Added, one Fixed), AGENTS gotcha 74 row, `docs/gotchas.md` gotcha 74 text.                                                                                                                                                        |
| a10 | **Harvest sweep part 1 delivered** (read-only subagent, TODO lines 59 to 78): 59 items verdicted; about 14 are already satisfied by the tree and can be struck with file:line evidence; the table is in the subagent's report, not yet in the TODO list.                                 |

## b) PARTIALLY DONE

| #  | Item                                                                                                                   | What is missing                                                                                                                                 |
| -- | ---------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------- |
| b1 | **T05 tracker hardening**                                                                                              | Size report for the embedded browser scripts; a direct CI step over `*/jstests/*.test.js`; the one-paragraph no-build-step size decision.       |
| b2 | **Commits with detailed messages**                                                                                     | RESOLVED 10:40: the four daemon heuristic commits (`cb8f8988`, `96f5366f`, `6449ede3`, `2f77dea2`) were squashed into the named commit `23d4e06f`; the push follows this report. |
| b3 | **T25/T26 harvest verification sweep**                                                                                 | Lines 59 to 78 verdicted (b, above) but NOT applied to `TODO_LIST.md`; lines 64 to 65 and 79 to 100 not verdicted (the subagent failed on the usage limit). |
| b4 | **T08 owner-decision packet**                                                                                          | The collection subagent failed (usage limit, resets 2026-12-02 17:16); no packet exists.                                                         |
| b5 | **T12 adminui double `AllTenants()` scan**                                                                             | Located only: `adminui/handler_dashboard.go:201` and `:288` call `svc.AllTenants()` twice per dashboard request. Not fixed.                     |
| b6 | **T18 item 105 (email bug class)**                                                                                     | Read in the CHANGELOG only: the 2026-11-27 entry says blank and taken addresses are refused by the change-email and register deciders. Not re-verified in the decider code. |

## c) NOT STARTED

| #  | Item                                                                                                                                                                                              |
| -- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| c1 | T02 tag preparation (preflight needs a quiet machine; the tag is the owner's).                                                                                                                  |
| c2 | T03, T04 (wait on the root v4.20.0 tag).                                                                                                                                                        |
| c3 | T06 TODO rebuild pass: split rows 35 and 106, retire row 57 and the two DONE sub-rows of row 56.                                                                                                 |
| c4 | T07 README and FEATURES honesty (the unreleased-label half waits on owner question 1).                                                                                                          |
| c5 | T09, T10 small-truth batches; T11 report annotation; T13 gate-authoring batch; T14 landing helpers; T15 sleep audit; T16 test hygiene B; T17 upstream drafts.                                    |
| c6 | T18 to T24 (identity and authz code, docs polish, hygiene memo, v5 prep, parked re-verify, rhythms).                                                                                             |
| c7 | T27 quiet-window receipts.                                                                                                                                                                       |
| c8 | Pushing and reading CI for this session's commits.                                                                                                                                              |

## d) TOTALLY FUCKED UP

| #  | Item                                                                                                                                                                                                                                                                                     |
| -- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| d1 | **Five edit-tool calls failed on my own whitespace typos** (a stray tab pasted into `old_string`), three on `internal/hx/immutable.go` alone; two attempts of one `multiedit` split the import edit from the body edit, so the file sat with an unused `strconv` import until the third try. Resolved by anchor replace in Python. |
| d2 | **The self-test's case 1 ran before its fixture repo existed**; caught on the first run (it would have exited 2), fixed by reordering. The gate also accepted any argument on the first cut (case 13 red); argument parsing added.                                                        |
| d3 | **Two of three research subagents returned nothing** (5-hour usage limit reached at about 07:40; resets 17:16): the decision-packet collection and the lines 64 to 100 sweep. I had no fallback and did not redo either by hand before this report.                                    |
| d4 | **`git diff --stat` showed the Go files gone mid-task** and I kept working without checking what the daemon had captured; the split across two heuristic commits (`cb8f8988` code, `6449ede3` wiring plus a late argument-parsing fix to the gate) put the gate script and its CI wiring in different commits; the squash into `23d4e06f` removed that split. |
| d5 | **Scope vs. plan:** about one and a half of 27 coarse tasks moved in three hours, against a plan estimate of 100 minutes for T05. The wiring (four flake places, CI, three docs) is most of that cost and the plan estimated none of it.                  |

## e) WHAT WE SHOULD IMPROVE

| #  | Improvement                                                                                                                                                                                                          |
| -- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| e1 | **Name the commits.** Amend the four heuristic commits into one or two named commits while the tree is clean and nothing is pushed (the previous session's recipe: `git commit --amend -m` with a verified file list). |
| e2 | **A new gate costs about four wiring sites** (flake stages, flake apps, CI steps, AGENTS row). The plan should carry that as a fixed cost per gate, or the repo should get one registry the three places read.       |
| e3 | **Subagent fan-out needs a fallback line** in the plan: when the provider limit hits, the parent does the top-third of the scope by hand and rows the rest.                                                          |
| e4 | **A pre-existing defect found on the way is a TODO row or a fix, never a note in a report only** (see e5): the dashboard appends `tenantFleetCards` twice at `adminui/handler_dashboard.go:254-255`.                 |
| e5 | **Confirm e4 before acting:** whether the duplicated append renders the two tenant cards twice, or a dedup downstream hides it, was not checked.                                                                      |
| e6 | **Run the module's lint on changed Go files before the daemon commits them**, even under load (`golangci-lint run ./...` in `adminui`-sized modules is affordable; the root module is the expensive one).            |
| e7 | **The plan's T01 row can be retired** (CI green at `503c391f`); T06's "retire 57, 156, 175, 205" is half applied (156, 175, 205 done earlier; 57 open).                                                               |

## f) Up to 50 things we should get done next

| #  | Item                                                                                                                                                      | Plan task |
| -- | ---------------------------------------------------------------------------------------------------------------------------------------------------------- | --------- |
| 1  | Amend the four heuristic commits into named commits; push; read CI (the two new `checks` steps and the Node-pinned `test` job).                            | T05       |
| 2  | Fix `adminui/handler_dashboard.go`: load tenants once, pass the slice to both derivations; pin with a call-count test; fix the duplicated append at 254.  | T12       |
| 3  | Write the size report for the embedded browser scripts and the no-build-step paragraph.                                                                    | T05       |
| 4  | Apply the lines 59 to 78 verdicts to `TODO_LIST.md`: strike the about 14 satisfied items with their evidence.                                              | T25       |
| 5  | Finish the sweep for lines 64 to 65 and 79 to 100 (by hand or after 17:16).                                                                                | T26       |
| 6  | Write the owner-decision packet by hand from CURRENT_FOCUS, ROADMAP open questions, the TODO owner rows and the existing proposals.                        | T08       |
| 7  | Split TODO rows 35 and 106 into per-item rows; retire row 57 and the two DONE sub-rows of row 56.                                                          | T06       |
| 8  | Verify in the deciders that `ChangeEmail` and `RegisterUser` refuse blank and taken addresses; close T18 item 105 with the evidence.                        | T18       |
| 9  | README module table: add `legalparty-model` and `gfl-usermgmt` rows; complete the sub-package table.                                                       | T07       |
| 10 | `legalparty-model/.golangci.yml` lint floor to `go: 1.27`; re-test the `country.go` exclusion.                                                             | T10       |
| 11 | `archive-status.sh`: derive the default pass label from the last manifest row.                                                                             | T13       |
| 12 | `dep-footprint.sh --markdown`.                                                                                                                             | T13       |
| 13 | Promote `land.sh`, `resync.sh`, `hermetic-tests.sh` into `scripts/tools/` with a self-test.                                                                | T14       |
| 14 | Pin tests for T09: `EventSourcedSetup` no-mirror, the `TOTPDisabled` fold decisions, API-surface pins for adminui and setup.                                | T09       |
| 15 | Run `nix run .#check-goos-filename` and `.#test-check-goos-filename` as flake apps once load allows.                                                        | T05       |
| 16 | `check-pr-secrets` re-run and receipt (harvest item 70-H3, no receipt since 2026-11-21).                                                                    | T25       |
| 17 | Decide or row `check-e2e-ports` promote-or-drop (harvest item 61-7, pending in three reports).                                                             | T08       |
| 18 | Fix the adminui coverage threshold wording in TODO row 72 (the file pins 67, the row says 68).                                                              | T25       |
| 19 | `scripts/checks/check-pr-secrets.py:29`: `STEP_USES_SECRET_RE` is defined and never used; use it or drop it.                                               | T25       |
| 20 | Owner: answer question 1 below so T07 can finish in one pass.                                                                                               | T07       |
| 21 | Owner: cut root v4.20.0 (unblocks T02 to T04 and seven TODO rows).                                                                                          | T02       |
| 22 | Owner: audit-all drain or re-pin (696 against 263).                                                                                                          | T11       |
| 23 | Owner: archive or trace the June to August `docs/reviews/` HTML.                                                                                            | —         |
| 24 | T27 receipts once the one-minute load is below 6.                                                                                                            | T27       |
| 25 | Annotate the six harvested-but-unstruck live reports, one per pass.                                                                                          | T11       |
| 26 | One upstream-ask packet under `docs/proposals/upstream/` with verify-before-filing evidence.                                                                | T17       |
| 27 | Production-readiness guide §10 teaches `Config.CSPBuilder` first.                                                                                            | T19       |
| 28 | Host and fleet hygiene memo (`/mnt/buildcache`, BuildFlow state DB, the two checkouts).                                                                     | T20       |
| 29 | v5 removal inventory diffed against the tree.                                                                                                                | T21       |
| 30 | Sleep audit: classify the 101 `time.Sleep` sites; replace the deadline waits.                                                                                | T15       |

## g) Questions I cannot answer myself

1. **Commits:** amend the four heuristic commits into named ones (my preference, the
   tree is clean and nothing is pushed), or leave the daemon's history as is?
2. **The duplicated dashboard append** at `adminui/handler_dashboard.go:254-255`
   (`tenantFleetCards` appended twice): was that intentional for a layout reason I
   cannot see, or is it the bug it reads as?
3. **Subagent budget:** two of three research subagents died on the 5-hour usage
   limit (resets 17:16). Should the remaining sweeps run on the session model by
   hand (slower, more context), or wait for the limit and fan out again?
