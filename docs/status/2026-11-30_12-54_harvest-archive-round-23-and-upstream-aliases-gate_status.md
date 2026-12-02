# Status — Harvest of the 2026-11-28 Reports, Archive Round-23, and the Upstream-Aliases Gate

**Date:** 2026-11-30 12:54 CET · **Branch:** `master` · **HEAD:** `f5f8fd48`
(`git rev-parse --short HEAD`, run at report time; tree clean; origin/master...master reads `0 14`)

**Scope line.** VERIFIED at report time, by command, at `f5f8fd48` (this run covers
2026-11-28 19:10 to 2026-11-30 12:54: the harvest of four status reports, the annotation
of the 16-39 report, archive round-23, four truth fixes, and one widened gate):
`check-skill-claims` 361 in-repo symbols (2 allowlisted) and 61 upstream symbols resolve
over the skill tree, 116 (4 allowlisted) and 30 upstream over the module READMEs;
`test-check-skill-claims.sh` 8 of 8; `check-shellcheck` 159 scripts clean;
`nix-instantiate --parse flake.nix` parses; `check-todo-hygiene` clean (151 rows);
`check-status-rows` 185 files free of PARTIAL rows; `check-status-annotations` 183 gated
reports annotated; `check-docs-links` (2,218 links) and `check-conflict-markers` green;
the `annotate` and `routing` gates of the docs battery PASS; the root package suite with
coverage ran once in the dev worktree (94.5%, 25.2 s) for the seam coverage numbers; the
docs battery ran six times during the run (logs in the session scratch directory).

NOT VERIFIED, and why: `nix run .#check-modules` as one composite, `.#coverage-gate`,
`.#check-erraudit-strict`, `.#bench-spike`, the browser battery and the race suites were
not run in this pass (not attempted; they are rowed in TODO_LIST). The 696 unharvested
items of `audit-all` were counted, not read. The archived identity-merge halves were
archived by series supersession (each named the next report of the same wave as its
successor) without a per-item verdict; `audit-all` replays them, so nothing is hidden.
The `bump-dep` `procps` line is parsed and present, not exercised under `nix run`.
CI for the three commits that carry this work was not read. And a sibling report landed
at `f5f8fd48` minutes before this one: at that HEAD `freshness` FAILS and the tail and
corpus ratchets read 26 reports and 275 lines over their baselines; that is the sibling's
unbaselined growth, named here so it is not mistaken for this session's.

Everything below is limited to this run's own work and what it noticed on the way.

---

## a) FULLY DONE

| # | Item | Receipt |
| --- | --- | --- |
| a1 | **HARVEST of the 09-00, 14-00, 19-05 and 16-39 reports into the living docs** | `37908550`: TODO_LIST six rows retired with receipts, four rewritten, five added (one parent with thirteen nested items, every premise read in the tree at `f00dc607` first); ROADMAP Open Questions 39–42, the v5 render-family retirement subsection, the `gfl` spec idea, two rejected seam ideas under Not Planned; ledger paragraph in `docs/status/README.md` |
| a2 | **The 16-39 props-seam report is annotated**: 50 next steps, 9 partial and 12 not-started rows struck or routed, three questions answered | per-cell strikes with file and commit evidence from the verified table B; `check-rows --strict` and `bare-rows` clean apart from its fully-done table; `annotate` gate CLEAN |
| a3 | **Archive round-23**: ten reports moved, tail 35 → 25 | `cc4b343d`: dry run then `--apply --update-baseline`, row gate before every move, 13 links re-based, manifest rows in `archived/README.md`, ledger paragraph |
| a4 | **Pass D of the harvest verification ran serially**: every carried item of the 09-00 and 14-00 reports checked by grep, coverage profile or tag lookup | 20 items confirmed done (runbook probes, glossary rows, gotcha 73, CI batteries), 16 confirmed open and rowed with their evidence, 5 routed to the owner |
| a5 | **Truth fix: the "event store has no MySQL dialect" claim** | false since v4.6 (2026-08-01; `dialectToUpstream` maps `mysql`); corrected in the skill gotchas, the dialect comment in `usermgmt/sql_event_store.go` and `usermgmt/migrations/README.md`; usermgmt CHANGELOG line |
| a6 | **ADR-0068 has one heading per amendment** (three `### Amendment N` headings under one `## Amendments`) plus an `Amended:` header line; every sentence kept | `37908550` |
| a7 | **`check-skill-claims` reads the upstream aliases** | `htmx` and `httperr` checked like any in-repo module; `event`, `errorfamily`, `httputil` resolved through `go list` into the module cache, advisory by default, strict under `SKILL_CLAIMS_STRICT=1`; self-test cases 6–8; `cc4b343d` |
| a8 | **`bump-dep`'s flake app lists `procps`**, so its live-sweep warning names the owning command under `nix run` | `flake.nix`, `cc4b343d` |
| a9 | **Executed rows retired in the same pass they were executed** | the `check-skill-claims` widening row and the `procps` half of the gate-micro-items remainder are gone from TODO_LIST; CHANGELOG carries both |
| a10 | **A rule-F violation of my own batch 06 is fixed** (`go test` runs in AGENTS.md:37) | `annotate` gate went FAIL → PASS on that one word |
| a11 | **The duplicate `### Housekeeping` heading under CHANGELOG `[Unreleased]` is merged** | `37908550` |

## b) PARTIALLY DONE

| # | Item | What is missing |
| --- | --- | --- |
| b1 | **The audit-all figures are trued three times and were stale again at each landing** | the count moved 668 → 695 → 696 and the live/archived split 214/482 → 137/559 as reports landed and moved; the TODO row, ROADMAP question 39 and the CHANGELOG bullet hold the 137/559 split, measured after round-23 |
| b2 | **Archive round-23 reaches 25 live reports against a threshold of 15** | the 25 that stay carry 137 open items needing their own verdicts; the five identity-merge halves moved by supersession, not by item verdicts |
| b3 | **The seam per-function coverage gaps are measured and rowed, not closed** | `QuerySetHandler` 76.9%, `loadAndRespond` 81.8%, `LoadQuery` 83.3%, `respondLoaded` 85.7%, `admit` 85.7%, `render` 87.5%, `QuerySet` 93.3%, both `String()` 66.7% |
| b4 | **The harvest ledger was kept outside the repo** | the working ledger is a scratch file; the durable record is the ledger paragraphs in `docs/status/README.md` and the rows themselves |
| b5 | **The gate-micro-items remainder row** now carries only its open half (the nested-module tag subjects decision); the `ps` half is done | nothing else pending under it |

## c) NOT STARTED

| # | Item | Why it matters |
| --- | --- | --- |
| c1 | Composite `nix run .#check-modules`, `.#coverage-gate`, `.#check-erraudit-strict` on a quiet HEAD | three rows say so; no receipt since `f00dc607` |
| c2 | Truth passes: `references/realtime.md`, `references/usermgmt.md`, the module READMEs, the httputil rows of `core-api.md` against v1.9.1 | rowed on the skill-maintenance row; the gate widening cannot see semantic claims |
| c3 | Recount the e2e specs; true the "127 chromium tests" claims (CI read 153) | rowed; a hand-written number a CI log contradicts |
| c4 | FEATURES VERIFY pass and the row-symbol gate; promoting the landing helpers with a self-test | two new rows |
| c5 | The sixteen rowed tails (adminui double `AllTenants()` scan, legalparty lint config and error-wrapping rule, fixed-sleep audit, the `TOTPDisabled` fold decisions, the API-surface pin, the guard-ceiling single source, the `EventSourcedSetup` check, …) | each carries its evidence and Verify clause in TODO_LIST |
| c6 | The verification of the remaining live reports' 137 open items | needs the audit-all method decision (question 1) or one serial pass per report |

## d) TOTALLY FUCKED UP

**d1 — I ran a resolution script in the shared tree instead of my dev worktree.** The
command chain had no `cd` into the worktree, so `take_stash.py`, `git add`, `git stash
drop` and `git restore --staged .` executed in `/home/lars/projects/cqrs-htmx`. The five
files it rewrote were byte-identical there (no conflict markers to eat), and
`docs/CORPUS_BASELINE` kept its bytes. But `git restore --staged .` unstaged the
sibling's in-flight rename `tracking_js_test.go → tracking_node_test.go`. I re-staged
both paths within one command and it committed intact in `042c8156`; a stash entry of
mine was dropped (safety patches of both stashes exist on disk). Rule for the next
session: every command that touches git state names its tree with `git -C <path>` or an
explicit `cd` as its first statement; nothing else is trusted.

**d2 — I clipped a CHANGELOG bullet with a careless `edit`.** My old_string ended with
the opening of the following bullet and my new_string did not carry it, so
`usermgmt/CHANGELOG.md` lost the lead of the 2026-11-27 email bullet for one step. Caught
by reading the file back, repaired to an additive diff (2 insertions, 0 deletions). The
same class bit twice more: a `multiedit` whose old_string did not match left two wrong
sentences in TODO_LIST that I had to patch afterwards.

**d3 — My P3 blank-line script touched rows I did not own.** The helper that restored
blank lines between new P2 rows also inserted blank lines inside untouched P3 groups
(177–184, 186–189). Caught by reading the hunk list; repaired by rebuilding the P3
section from HEAD and re-applying the two intended row edits.

**d4 — The gate I widened reported every upstream symbol as missing on its first real
run.** The search path was built as `$REPO_ROOT/$dir` with an absolute module-cache dir
in `$dir`. Sixty-one false warnings, and I nearly shipped an advisory gate that warns on
everything. Found because "every symbol missing" is not a believable result; one `case`
on the leading slash fixed it.

**d5 — An edit chain ran after its guard failed.** `multiedit` reported "no changes
made" and the following `bash` in the same message applied the script with the two
unfixed sentences. Dependent calls must not be batched behind a call that can fail.

## e) WHAT WE SHOULD IMPROVE

**What did you forget?**

1. That `cd` is part of the command, not of the intention (d1).
2. That the daemon does not commit on a schedule I can assume: batch 09 sat uncommitted
   for forty minutes while master moved twice under it, and the resync needed three
   manual stash/ff/pop rounds with five text conflicts each time. Land smaller; check
   `git log` on the shared tree before every land; never let a batch span a sibling
   commit on the same files.
3. That `land.sh` cannot move a file the shared tree holds modified: the archived 16-39
   report had to be moved by hand (`git mv` plus `cp`), and the live copy survived one
   gate run as a duplicate. The helper needs a rename case before it is promoted.
4. That the freshness gate switches to the newest report the moment it lands: a new
   report without its harvest in the same landing turns the gate red by itself.
5. That a retirement of a row must name where its open remainder went (done for row 107;
   it should be the rule, not the exception).

**What could you have done better?**

- Verify the subagent table before using it AND after landing: table B was right at every
  line I spot-checked, but its line numbers were one day old when I used them.
- Resolve conflicts by content, not by side: I took "the stash side" five times after
  reading only the first 110 characters of the upstream side.
- Run the docs battery before writing a figure into three files; I wrote 668, then 695,
  then 696, then the 137/559 split into TODO, ROADMAP and CHANGELOG. Write the figure
  once, at the end, from the last battery log.
- Stop using `edit` on 300-character lines whose neighbours matter; the line-surgery
  script with a uniqueness assertion never clipped anything.

**What could you still improve?**

- Make `resync.sh` safe against staged renames and against a moved master (it reported
  success and left HEAD where it was).
- Give the harvest ledger a repo home (a `docs/status/README.md` table) so the next
  session starts from it instead of from a scratch file.
- Turn the "newest report needs its harvest in the same landing" rule into a check in
  the status-report skill's finish checklist.

## f) Up to 50 things we should get done next

Ordered by impact per unit of effort. `[P0]` = before building further; `[P1]` = next
session; `[P2]` = soon; `[P3]` = backlog. Items already rowed in TODO_LIST name their row.

| # | Task | Why / done-when |
| --- | --- | --- |
| f1 | `[P0]` The sibling's report at `f5f8fd48` needs its harvest and its tail/corpus baselines: `freshness` is FAIL at that HEAD | `docs-gates run .` → `freshness` PASS; two ratchets green without a bump from this session |
| f2 | `[P0]` audit-all: decide the method and the pin (137 live, 559 archived, pin 263) — **owner-gated** (ROADMAP OQ 39) | Decision recorded |
| f3 | `[P0]` Root tag `v4.20.0` — **owner-gated**; `release/root-v4.20.0` exists as a branch; three TODO rows and two sibling worktrees wait on it | Tag pushed |
| f4 | `[P1]` Archive the next ten settled reports: 25 live against 15 | `cadence` PASS; one spec, one dry run, one landing |
| f5 | `[P1]` Read CI for `37908550`, `042c8156`, `cc4b343d` | Three green runs, or the reds named |
| f6 | `[P1]` Composite `nix run .#check-modules` at a quiet HEAD | One receipt |
| f7 | `[P1]` `.#coverage-gate` per module and `.#check-erraudit-strict` | Two receipts |
| f8 | `[P1]` Exercise `nix run .#bump-dep -- --dry-run <dep> <version>` once to see the owning command beside a live PID | One output |
| f9 | `[P1]` Truth-pass `references/realtime.md` and `references/usermgmt.md` with hermetic `go doc` | Every API claim read back from the published tree |
| f10 | `[P1]` Truth-pass the module READMEs the same way | Same |
| f11 | `[P1]` Re-verify the httputil rows of `references/core-api.md` against v1.9.1 | Rows trued or marked |
| f12 | `[P1]` Recount the e2e specs by command; true the "127 chromium tests" claims | No hand-written count a CI log contradicts |
| f13 | `[P1]` Close the seam per-function coverage gaps (TODO "Seam per-function coverage gaps") | No seam function under 90% without a reason |
| f14 | `[P1]` adminui: one `AllTenants()` scan per dashboard request | A test pins it |
| f15 | `[P1]` legalparty-model lint config: `go: 1.27.2` → the fleet floor; re-test the `country.go` exclusion | Config hygiene |
| f16 | `[P1]` legalparty-model: one error-wrapping rule for the LEI and register paths | A table test pins both families |
| f17 | `[P1]` FEATURES.md VERIFY pass, then the row-symbol gate | Every row trued; the gate in `check-modules` |
| f18 | `[P1]` Promote the landing helpers into `scripts/tools/` with a self-test that covers the staged-new-file and the rename cases | Gotcha 73 has a tested answer |
| f19 | `[P1]` identity-model: the two `TOTPDisabled` fold decisions (decode-or-document; clone-or-document) | Both written at the site, one pin |
| f20 | `[P1]` Extend the API-surface pin to `adminui` and `setup` | The pin exists wherever a public surface does |
| f21 | `[P2]` Single-source the `*Service` guard's ceilings (85 / 30) between the script and ADR-0038 | Changing one fails a gate |
| f22 | `[P2]` `EventSourcedSetup` and the SQL setups: confirm no field-layout mirror of `Service` | Checked, pinned if something does |
| f23 | `[P2]` Audit the 101 fixed sleeps in 36 test files for the heartbeat shape | A list with a verdict per site |
| f24 | `[P2]` TODO rows 104 + 105: the CSP-knob guide section and the skill recipe | Two doc rows retired |
| f25 | `[P2]` TODO rows 53, 54, 84: the fast e2e slice script, the sync flake posture, the stale-port guard | The e2e tooling tail closed |
| f26 | `[P2]` TODO rows 143 + 149: `nolint-audit` CI wiring, the templ formatter-to-generator chain | Two tooling rows retired |
| f27 | `[P2]` Decide the nested-module tag subjects (path, or display names in `verify-tag.sh`) | The remainder row closed |
| f28 | `[P2]` A run-measured receipt for `statsPartial` (the props-seam adoption row) | The row verifiable as written |
| f29 | `[P2]` Row 47 item (5): file the cqrs-lint rule for a component that dispatches and a loader that renders — **filing owner-gated** | Filed or declined with a reason |
| f30 | `[P2]` Row 111: file the batched membership-counts upstream ask — **owner-gated** | Filed |
| f31 | `[P2]` The `Props-seam deferred tail` items (e) and (f): a `View` introspection accessor, per-loader latency | Each opens with an ADR or stays recorded |
| f32 | `[P2]` The email probe's five decisions — **owner-gated** (ROADMAP OQ 41) | Five decisions recorded |
| f33 | `[P2]` `ValidateCommand` for the external-account link — **product decision first** (ROADMAP OQ 42) | Decision, then code or a won't-implement |
| f34 | `[P2]` The remaining ADR-0038 increments — **owner-gated** (ROADMAP OQ 40) | Decision recorded |
| f35 | `[P2]` Commit policy for sessions — **owner-gated** (ROADMAP OQ 20 extension) | Decision recorded |
| f36 | `[P2]` Make `check-skill-claims` strict for the upstream aliases once CI is proven to have `go` in the `checks` job | `SKILL_CLAIMS_STRICT=1` as the default |
| f37 | `[P2]` Annotate the 23-08 and 09-00 reports the way the 16-39 report is annotated (their items are harvested, not struck) | `audit-all` live count drops by what they hold |
| f38 | `[P3]` Idle-machine benchmark re-measure for the seam; true the guide's cost table | Table cites its run with the load line |
| f39 | `[P3]` Owner eyeball of the re-encoded `index.render.png` — **owner-gated** (TODO row "Fleet-libs audit follow-through") | One look |
| f40 | `[P3]` A per-module `go build` and `go vet` guard before a heuristic commit lands — **owner-gated**, the daemon's repository | Gotcha 73 cannot recur for other editors |
| f41 | `[P3]` The Dependabot runs of 2026-11-29 (five failures, `dynamic` event) are not triaged; the last push CI was green | A named cause, or a documented ignore |
| f42 | `[P3]` Give the docs/status ledger a table shape with one row per pass (date, HEAD, what moved, baselines) | The next archive round starts from it |

## g) Questions I cannot answer myself

1. **audit-all: which drain, and which pin?** 696 unharvested items: 137 in live reports,
   559 in archived-era files. I can strike the live half one evidence per row (roughly
   one pass per report), or route them in bulk into a few rows that carry their
   distinctive nouns. For the archived 559 no living-doc edit helps: re-pin to the
   measured number, or schedule drain sessions inside archived files first?
2. **May a session commit?** Fourteen commits sit unpushed on `master`, every one a
   `chore: auto-commit N changed file(s) (heuristic)` that mixes my files with a
   sibling's. May a session land named commits on a private branch and fast-forward
   `master`, or is "apply one patch for the daemon" the rule?
3. **Root `v4.20.0`.** The branch `release/root-v4.20.0` exists and three TODO rows
   plus the `feat/client-tracking-setup` worktree wait on the tag. Is it waiting on a
   review, on the unpushed commits, or on nothing I can see?

WAITING FOR INSTRUCTIONS.
