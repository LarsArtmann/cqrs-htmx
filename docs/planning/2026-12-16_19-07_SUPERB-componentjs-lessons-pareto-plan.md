# SUPERB — Turn the componentjs comparison into durable value: record it, harvest it, ship one small observability gain (Pareto Plan)

**Created:** 2026-12-16 19:07 CET · the componentjs session (Crush) · backlog basis: the
status report `docs/status/2026-12-16_14-55_componentjs-comparison-answered-two-learnings-already-parked-one-retracted-nothing-harvested_status.md`
(section f, 24 items) at `d61a4952`, `TODO_LIST.md` line 224 (the Props-seam deferred tail),
and the study clone at `~/.cache/componentjs-study/componentjs` (componentjs 1.6.4, HEAD
`c2de041c`). **Plan of record for:** the owner's order of 2026-12-16 18:48 (plan first, all
TODOs of the thread, tasks of 30 to 100 minutes, then tasks of at most 12 minutes, a mermaid
execution graph, detailed commits, a push). It supersedes no earlier plan: `docs/planning/`
holds no componentjs or third-party-lessons plan (checked by `ls -t | head`).

**Machine load when this was written:** 51 (1 min average, 32 cores; 134 at 18:48).
`/mnt/buildcache` 64 percent used. One read-only z.ai sub-agent was dispatched for the
componentjs source check; everything else is executed directly.

## 0. The one-line truth

The study of componentjs exists only in one chat answer and one status report. Two of its
five learnings sit in a parked TODO row, one was retracted in the report, and none has
reached a living document. **One research note, one harvest and one additive change to
`LoadReport` (per-loader timing plus the selected view) turn it into something the next
session finds and a consumer can use. Everything else becomes a row with a reason.**

## 1. Context, verified by command on 2026-12-16

| Fact                                                                                                                                              | Evidence                                                                                                     |
| ------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------ |
| componentjs: 85 stars, 11 forks, created 2012-06-02, last push 2023-07-20, version 1.6.4                                                           | `gh api repos/rse/componentjs`; `VERSION` in the clone                                                       |
| Its mechanisms: a component tree, a six-state ladder with enter and leave pairs, counting guards, models with observers, four-phase events, services, sockets, spools, a debugger and a test-drive plugin | the API docs under `doc/` of the clone, read in the session before the report                 |
| `LoadReport` carries `Ran`, `Skipped`, `Failures` and nothing else                                                                                 | `query_set.go` lines 221 to 225                                                                               |
| The view selection runs twice: a pre-load check whose result is discarded, and the render                                                                          | `views.go` line 326 (`requireRoutable`), line 297 (`render`), wired at line 149                            |
| No log line and no header names the selected view; one header is set (the content type)                                                           | `rg -n "slog\.|log\.|Header\(\)" views.go`                                                                    |
| Consumer readiness waiters exist: `Config.HealthChecks`, appended by `bundleReadinessChecks`                                                       | `setup/config.go` lines 256 to 265; `setup/mount.go` lines 157 to 180                                        |
| `TODO_LIST.md` line 224 parks six Props-seam tails, among them (e) a `View` introspection accessor and (f) per-loader latency in `LoadReport`; "recorded, not scheduled", "each item opens with an ADR, not a patch" | `sed -n '224p' TODO_LIST.md`                                                                                  |
| ADR-0068 amendment 3 keeps the render family in root for v4 and names the v5 window as the revisit                                                 | `ROADMAP.md` line 184; `docs/adr/0068-props-seam-query-set-to-view-set.md`                                    |
| No test pins an allocation count on the seam; three benchmarks report allocations                                                                  | `rg -n "AllocsPerRun" -g '*_test.go'` (no hit); `benchmark_views_test.go`                                     |
| The root CHANGELOG has no Unreleased section; `v4.20.0` of 2026-12-15 is at the top                                                                | `sed -n '7p' CHANGELOG.md`                                                                                    |
| The live status tail is 25 reports against a budget of 3; `TAIL_BASELINE` is 25; the corpus baseline is 80792                                      | `check-docs-tail-budget.sh --ratchet`, `check-docs-corpus-budget.sh --ratchet`, both green at `d61a4952`     |
| The status report says "twenty-sixth" and "26 live reports" in two places: wrong by one                                                                           | the gate output above (25 with the report)                                                                   |
| An archive round already has a TODO row; the audit-all red has one too                                                                            | `TODO_LIST.md` lines 86 and 116                                                                              |
| No report-landing helper exists in `scripts/tools/`; `docs/status/README.md` has no landing recipe                                                | `ls scripts/tools/`; `rg -n -i "landing a report\|to add a report" docs/status/README.md` (no hit)            |
| Root package baseline under the race detector: `ok` in 24.987 s                                                                                   | `GOEXPERIMENT=jsonv2 go test . -count=1 -race` in the worktree, 19:02                                        |
| master is 2 commits ahead of origin, both daemon commits of another session (an `AGENTS.md` edit, the self-symlink guard)                          | `git rev-list --count origin/master..master` after `git fetch origin`                                        |

## 2. Step 0 verdicts (errata)

Every item of the report's section f, re-checked against the tree at `d61a4952`.

| Item | Verdict                                                                                                                                              |
| ---- | ----------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1    | Open: the research note does not exist                                                                                                               |
| 2    | Open: nothing cites a note yet                                                                                                                       |
| 3    | Open: line 224 carries no corroboration; item (f) is closed by this wave (C7, C8), so it leaves the row instead of gaining a note                   |
| 4    | Open: no ROADMAP row for the selection record, the kit or the slot trigger                                                                           |
| 5    | Open: no amendment; this wave un-parks item (f) inside v4 by writing it (D1)                                                                        |
| 6    | Open in code: no timing in the report                                                                                                                |
| 7    | Open in code: no selection record                                                                                                                    |
| 8    | Declined: no default header or `Server-Timing` emission (D4). The hook carries the data; a consumer emits what it wants               |
| 9    | Open: no spec for the new fields                                                                                                                     |
| 10   | Open: no CHANGELOG, guide or skill text                                                                                                              |
| 11   | Open, not executed: the kit is new public API; it extends line 224 item (e) and stays a row (D6)                                                     |
| 12   | Same as 11                                                                                                                                            |
| 13   | Same as 11                                                                                                                                            |
| 14   | Same as 11                                                                                                                                            |
| 15   | Same as 11                                                                                                                                            |
| 16   | Open: one ROADMAP trigger row                                                                                                                        |
| 17   | Open: the guide has no field vocabulary (`rg` for param, derived, naming, convention: no hit)                                                       |
| 18   | Open: the health payload was not read; verdict in C6                                                                                                 |
| 19   | Open: the componentjs implementation was not read; source check in C6                                                                                |
| 20   | Open: `CHANGES` was not read; folded into the same source check                                                                                      |
| 21   | Duplicate: `TODO_LIST.md` line 86 already holds "Archive round for the live tail"; nothing to add                                                   |
| 22   | Open, decided (D7): a recipe now, the helper as a ROADMAP row                                                                                        |
| 23   | Done in code: the daemon committed the 14:44 report as `0be161f2` and this wave's report as `44e7d223`                                              |
| 24   | Open: the clone is trashed when the note stands on its own (C11)                                                                                     |

## 3. The Pareto split

| Share of the effort             | What it is                                                                                                                                                                      | Cumulative result | Why it carries that much                                                                                                                                                     |
| ------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **The 1 percent (51 percent)**  | C3 and C4: the research note with its citations, the ROADMAP rows, the corroboration on line 224, and the harvest ledger                                         | 51 percent        | Without a durable record the study is lost for every later session, and the backlog keeps saying two things are unscheduled that are now decided. About one hour of writing   |
| **The 4 percent (64 percent)**  | C1, C2 and C5: this plan, the private worktree with its baseline receipts, the Props field vocabulary, the report-landing recipe                                | 64 percent        | The plan is what the owner asked for and what makes the wave auditable. The two short docs are consumer-facing and cost minutes                                                 |
| **The 20 percent (80 percent)** | C6 to C10: the source and health verdicts folded into the note; ADR-0068 amendment 4; per-loader timing and the selection record in `LoadReport`; the spec; CHANGELOG, guide and skill rows; the verification battery | 80 percent        | The only product-visible change of the wave, and the smallest one that closes the parked item (f): additive, no wire change, no new package, about one hundred lines with its spec          |
| **The other 20 percent (100 percent)** | Rows, deliberately not executed: the request kit with the introspection accessor (line 224 item (e)), the named-slot trigger, the report-landing helper, the archive round (its own row), a default timing header, a dashboard panel | 100 percent       | Each is new API surface, another module's scope, or a multi-hour pass of its own. A row with a quoted reason is worth more than a half-built start                               |

## 4. Scope and anti-goals

In scope: the twelve coarse tasks below, on one branch, landed by fast-forward.

Anti-goals, each with its reason:

- No test kit and no new exported package: API surface with pins, docs and a coverage row, and the parked accessor it belongs to (D6).
- No change to the wire bytes: no default header, no `Server-Timing` metric, no dashboard panel (D4).
- No archive round: `TODO_LIST.md` line 86 owns it; an annotate pass over 22 reports of other sessions is its own thread and must never be hurried.
- No release, no tag, no train: the change lands under Unreleased; the train is owner-gated.
- No rewrite of the status report: inline routed arrows, `done at` markers and one count correction only.
- No edit to another session's report, plan or in-flight file.
- No provider switch if the sub-agent route fails: ask first (K7).

## 5. Design decisions

- **D1. Item (f) is un-parked inside v4, by an ADR-0068 amendment, not by a patch.** The row asks for an ADR first; amendment 4 is that ADR. The change is additive to one exported struct, needs no package move and no second generic axis, and has two independent sources (the 2026-11-28 wave and the componentjs study). Items (a) to (d) stay parked: each needs the v5 window.
- **D2. Timing is an ordered slice: `Timings []LoaderTiming`, each entry a loader name and a duration.** Rejected: a map (no order, heavier, and duplicate names are already impossible), a method over an unexported slice (the same allocation with less API), and recording only when a hook is installed (the report would then depend on the handler's options).
- **D3. The selection record is three fields: `Scope`, `View` and `Defaulted`.** `View` is the view's own diagnostic name (`page`, `region #items`), `Defaulted` is true when a target matched no region and the default region answered. `Views` hands the handler a selection function; a custom renderer leaves `View` empty. Rejected: recording it inside the renderer (the hooks run before the render) and a separate hook type (one report is the single account of a load).
- **D4. No wire change.** The library never enforces defaults a consumer might disagree with; a consumer exports timings from `OnLoad` to metrics, logs or headers as it pleases.
- **D5. Private worktree, land by fast-forward.** The shared tree holds another session's in-flight files and a commit daemon that lands a half-finished edit within minutes (gotchas 47 and 73).
- **D6. The kit stays a row.** Its two halves, a request builder with the real htmx headers and a `View` introspection accessor, are designed together under the ADR the row demands.
- **D7. Report landing: a recipe now, a helper later.** The helper would save minutes per report and cost a script, a self-test, a flake app and a CI line; the recipe in `docs/status/README.md` gives most of the value now.
- **D8. componentjs semantics are cited by source line where they were read, and marked as documented where they were not.**

## 6. Coarse plan (12 tasks of 30 to 100 minutes, sorted by importance, then execution order)

| #   | Task                                                                                                                          | Fine tasks  | Est. | Importance | Impact | Effort | Customer value                                                                                               |
| --- | ----------------------------------------------------------------------------------------------------------------------------- | ----------- | ---- | ---------- | ------ | ------ | ------------------------------------------------------------------------------------------------------------ |
| C1  | Plan of record: context, errata, Pareto split, both tables, mermaid graph, corpus baseline                                   | F01 to F08  | 80   | 1          | Medium | Low    | The plan the owner asked for, readable without this session                                                  |
| C2  | Private worktree on its own branch; baseline receipts for tests and docs gates                                                | F09 to F11  | 30   | 2          | Medium | Low    | Zero risk to the shared tree (D5)                                                                             |
| C3  | Research note on the componentjs study, cited from `ROADMAP.md` and `AGENTS.md`                                               | F12 to F18  | 60   | 3          | High   | Low    | The study survives this session; the next comparison starts from it                                         |
| C4  | Harvest, part 1: pre-flight, ROADMAP rows, corroboration on line 224 item (e), harvest ledger                                | F19 to F24  | 45   | 4          | High   | Low    | The backlog stops calling two decided things unscheduled                                                     |
| C5  | Docs for humans: Props field vocabulary in the guide, a report-landing recipe in the status README                             | F25 to F29  | 45   | 5          | Medium | Low    | A consumer names props fields by kind; every session lands a report the same way                             |
| C6  | Verdicts folded into the note: the health payload, the componentjs source semantics                                          | F30 to F33  | 40   | 6          | Medium | Low    | The note separates observed from documented; learning 4 is closed with evidence                             |
| C7  | ADR-0068 amendment 4 and the spec for timing and selection, red first                                                         | F34 to F39  | 60   | 7          | High   | Medium | The parked item opens the way its row demands                                                                 |
| C8  | Production code: timing, the selection record, green                                             | F40 to F46  | 70   | 8          | High   | Medium | `OnLoad` receives what a consumer needs to price and to debug a load                                          |
| C9  | API docs: CHANGELOG Unreleased, guide, skill, line 224 loses item (f), claim gates                                            | F47 to F51  | 45   | 9          | Medium | Low    | A consumer finds the fields where the rest of the seam is documented                                         |
| C10 | Verification battery for code and docs, every receipt recorded                                                                | F52 to F58  | 65   | 10         | High   | Medium | Nothing shipped is weaker than what it replaced                                                              |
| C11 | Verschlimmbessern review, the clone trashed, the commit series                                                                | F59 to F62  | 35   | 11         | Medium | Low    | The wave is no wider than its plan                                                                            |
| C12 | Land on master, annotate the report, the battery, ledger, detailed commits, push, final report                               | F63 to F70  | 70   | 12         | High   | Medium | The work exists for anyone but this machine                                                                  |

## 7. Fine plan (70 tasks of at most 12 minutes, sorted by importance, then execution order)

| ID   | Task                                                                                                                                                 | Coarse | Min | Verify (done when)                                                                              |
| ---- | ---------------------------------------------------------------------------------------------------------------------------------------------------- | ------ | --- | ----------------------------------------------------------------------------------------------- |
| F01  | Plan header: provenance, machine load, backlog basis                                                                                                 | C1     | 8   | The Created line carries the date, the tip and the load                                         |
| F02  | Plan section 1: the verified-facts table                                                                                                             | C1     | 12  | Every row carries a command or a file and line                                                  |
| F03  | Plan section 2: Step 0 verdicts for all 24 report items                                                                                              | C1     | 12  | 24 rows, each open, done, duplicate or declined                                                 |
| F04  | Plan sections 0, 3, 4: one-line truth, Pareto split, scope and anti-goals                                                                            | C1     | 10  | Each anti-goal names its reason                                                                 |
| F05  | Plan section 5: design decisions D1 to D8                                                                                                            | C1     | 12  | Each dismissed alternative names its reason                                                     |
| F06  | Plan section 6: the coarse table                                                                                                                     | C1     | 6   | 12 rows, 30 to 100 minutes, sorted                                                              |
| F07  | Plan section 7: the fine table                                                                                                                       | C1     | 12  | Every row at most 12 minutes, with a Verify cell                                                |
| F08  | Plan sections 8 to 10: mermaid graph, verification battery, kill points                                                                             | C1     | 10  | Node ids unique; every coarse task reachable in the graph                                       |
| F09  | Worktree `/home/lars/.cache/ch-componentjs/wt` on `study/componentjs-lessons` from master                                                            | C2     | 5   | `git worktree list` shows it; its tree is clean                                                 |
| F10  | Baseline: root package tests under the race detector                                                                                                 | C2     | 12  | `ok` line in the log                                                                            |
| F11  | Baseline docs gates in the worktree; corpus baseline and ledger line; commit 1                                                                       | C2     | 12  | Tail and corpus ratchets exit 0; `git log -1` carries the message                               |
| F12  | Read the iroh note skeleton and the research README rules                                                                                            | C3     | 6   | The sections to mirror are listed                                                               |
| F13  | Note header and TL;DR                                                                                                                                | C3     | 8   | Date, status, scope and source lines present                                                     |
| F14  | Note: what componentjs is, each mechanism in one paragraph, its health signals                                                                       | C3     | 12  | Every mechanism named in the elevator pitch of its README appears                               |
| F15  | Note: the five learnings with verdicts and evidence                                                                                                  | C3     | 12  | Each verdict cites a file and line on this side                                                 |
| F16  | Note: validated, not transferable, process lessons                                                                                                   | C3     | 10  | The two process lessons of the report are stated as rules                                       |
| F17  | `ROADMAP.md`: cite the note where the Props seam is discussed                                                                                        | C3     | 6   | The links gate stays green                                                                       |
| F18  | `AGENTS.md`: one pointer bullet under Key Patterns                                                                                                   | C3     | 6   | The link resolves; the skill-claims gate stays green                                            |
| F19  | docs-gates pre-flight on the candidate living-doc lines, before any write                                                                            | C4     | 10  | Exit 0, or every finding understood and the candidate reworded                                  |
| F20  | `ROADMAP.md`: the named-slot trigger row                                                                                                             | C4     | 6   | The row names its trigger                                                                         |
| F21  | `ROADMAP.md`: the report-landing helper as a raw idea with its guard spec                                                                            | C4     | 6   | The row names the two guards (tail grew by one; corpus growth explained)                        |
| F22  | Plan section 12: the harvest ledger, one row per report item                                                                                        | C4     | 10  | 24 rows with a disposition and a premise stamp                                                   |
| F23  | `TODO_LIST.md` line 224 item (e): corroboration and the request-builder half                                                                        | C4     | 8   | The row still parses for the hygiene gate                                                        |
| F24  | TODO hygiene gate and the two ratchets after the row edits                                                                                           | C4     | 5   | All three exit 0                                                                                 |
| F25  | Read the guide's "Loading rules" and "Deliberate non-goals" sections                                                                                | C5     | 6   | The insertion point is named                                                                      |
| F26  | Guide: the Props field vocabulary paragraph with one example                                                                                         | C5     | 12  | The snippet parses (`check-skill-snippets` class)                                               |
| F27  | Skill: one sentence pointing at the vocabulary                                                                                                       | C5     | 6   | The skill-claims gate stays green                                                                 |
| F28  | `docs/status/README.md`: section "Landing a new report", four steps with commands                                                                    | C5     | 12  | The commands in it are the ones this wave runs                                                   |
| F29  | Links gate and conflict-marker gate after the doc edits                                                                                              | C5     | 4   | Both exit 0                                                                                      |
| F30  | Health payload: read `healthHandler` and the recorder's response shape; verdict                                                                      | C6     | 10  | The verdict cites a file and line                                                                |
| F31  | Sub-agent report: read it; spot-check two cited lines in the source                                                                                  | C6     | 12  | The two lines say what the report claims                                                         |
| F32  | Note: section "Source-verified semantics" with file and line per claim; what stays documented-only is marked                                        | C6     | 10  | No claim without a citation or the word "documented"                                             |
| F33  | Note: the health-stage verdict closes learning 4                                                                                                     | C6     | 4   | The verdict appears in the learnings table                                                       |
| F34  | ADR-0068 amendment 4, in the shape of amendment 3                                                                                                    | C7     | 12  | The amendment states the fields, the rejected alternatives and the cost                            |
| F35  | Read `suite_test.go` and the existing spec file for the Describe style                                                                                | C7     | 6   | Package name and imports listed                                                                  |
| F36  | Spec: timings (declaration order, one entry per loader that ran, none for a skipped one, a slow loader)                                             | C7     | 12  | Four examples written                                                                            |
| F37  | Spec: selection (page, matched region, defaulted, empty without `Views`)                                                                             | C7     | 12  | Four examples written                                                                            |
| F38  | Spec: the App-less handler reports the same fields                                                                                                   | C7     | 6   | One example written                                                                              |
| F39  | RED receipt: the spec does not compile on the missing fields; the output is kept                                                                      | C7     | 6   | The compile error names the missing fields                                                       |
| F40  | `slotState` gains the elapsed time; `runLoaders` measures it                                                                                          | C8     | 8   | `go vet` clean                                                                                   |
| F41  | `LoaderTiming`, the `Timings` field, filled after the join                                                                                           | C8     | 10  | Order equals `Ran`                                                                               |
| F42  | `viewSet.selection` and the selection function `Views` hands to the handler config                                                                   | C8     | 10  | `go build ./...` clean                                                                           |
| F43  | `Scope`, `View`, `Defaulted` on the report; both handlers annotate it before the hooks                                                               | C8     | 12  | `go vet` clean                                                                                   |
| F44  | gofmt, vet and build of the root module                                                                                                              | C8     | 6   | All three exit 0                                                                                |
| F45  | GREEN receipt: the focused spec, then the whole root package under the race detector                                                                 | C8     | 10  | `ok` in both logs                                                                                |
| F46  | Benchmark allocations re-measured for the guide table (allocations only)                                                                             | C8     | 8   | The new count is written down with the command                                                   |
| F47  | `CHANGELOG.md`: an Unreleased section with the entry                                                                                                 | C9     | 8   | The entry names the fields and the cost                                                           |
| F48  | Guide: the cost table's allocation column and a paragraph on the report fields                                                                       | C9     | 10  | Numbers equal the F46 receipt                                                                    |
| F49  | Skill: the report fields in the QuerySet section                                                                                                     | C9     | 10  | The snippets parse; the claims resolve                                                           |
| F50  | `TODO_LIST.md` line 224: item (f) leaves the row                                                                                                     | C9     | 5   | The row names five items, not six                                                                |
| F51  | Claim gates: skill-claims, skill-snippets, features-claims, readme-unreleased                                                                        | C9     | 8   | All four exit 0                                                                                 |
| F52  | Module layers, re-export policy, command bijection                                                                                                   | C10    | 6   | All three exit 0                                                                                |
| F53  | Lint of the root module with the pinned golangci-lint 2.15.0                                                                                          | C10    | 12  | Zero issues                                                                                     |
| F54  | cqrs-lint on the root module through the flake app                                                                                                   | C10    | 12  | Zero findings                                                                                   |
| F55  | Coverage threshold of the root row                                                                                                                   | C10    | 10  | The gate exits 0 with the new spec counted                                                       |
| F56  | Docs gates: links, freshness, tail ratchet, corpus ratchet, conflict markers, status rows                                                            | C10    | 8   | All exit 0                                                                                      |
| F57  | Tidy gate, last (gotcha 78)                                                                                                                          | C10    | 8   | `check-go-mod-tidy.sh` exits 0                                                                   |
| F58  | Every receipt written into section 11                                                                                                                | C10    | 8   | One line per coarse task with its command result                                                |
| F59  | Verschlimmbessern review against section 4, one receipt per anti-goal                                                                                 | C11    | 10  | No anti-goal crossed, or the crossing is named and reverted                                      |
| F60  | `git diff --stat master...HEAD` read in full                                                                                                         | C11    | 8   | No file outside the wave's scope                                                                 |
| F61  | Trash the study clone                                                                                                                                | C11    | 4   | `ls` of its parent shows nothing                                                                  |
| F62  | Commit series: one detailed commit per group of tasks                                                                                                 | C11    | 12  | `git log` reads as the story of the wave                                                          |
| F63  | Fetch; rebase the branch onto master; conflicts resolved by keeping both sides                                                                        | C12    | 10  | `git status` clean after the rebase                                                              |
| F64  | Quick gates after the rebase; corpus baseline re-pinned                                                                                               | C12    | 8   | Ratchets exit 0 on the rebased tree                                                              |
| F65  | Fast-forward master in the shared tree; the diff between branch and master is empty                                                                  | C12    | 8   | `git diff master study/componentjs-lessons` prints nothing                                       |
| F66  | Annotate the report: routed arrows with quoted row titles, `done at` markers, the count correction                                                   | C12    | 12  | `docs-gates rows` clean on the report; rule F clean                                              |
| F67  | docs-gates battery on the shared tree                                                                                                                | C12    | 10  | The matrix is read; every red is named with its cause                                            |
| F68  | Execution ledger in the plan; ledger paragraph in the status README; baseline check                                                                  | C12    | 8   | Corpus ratchet exits 0 with the final numbers                                                    |
| F69  | Commit the receipt; `git push`                                                                                                                       | C12    | 10  | The pre-push hook green; origin equals master                                                    |
| F70  | Final report to the owner with both tables                                                                                                           | C12    | 8   | The message carries the coarse table and points at the fine table                                |

## 8. Execution graph

```mermaid
flowchart TD
    P["C1 Plan of record<br/>F01-F08"] --> W["C2 Worktree + baseline receipts<br/>F09-F11"]
    W --> N["C3 Research note + citations<br/>F12-F18"]
    N --> H1["C4 Harvest part 1: pre-flight,<br/>ROADMAP rows, row 224 (e), ledger<br/>F19-F24"]
    H1 --> D["C5 Guide vocabulary +<br/>report-landing recipe<br/>F25-F29"]
    D --> V["C6 Health payload +<br/>source semantics into the note<br/>F30-F33"]
    V --> A["C7 ADR-0068 amendment 4 +<br/>spec, red first<br/>F34-F39"]
    A -->|"does not compile"| C["C8 Production code: timing,<br/>selection record<br/>F40-F46"]
    C -->|"green"| M["C9 CHANGELOG, guide, skill,<br/>row 224 loses (f), claim gates<br/>F47-F51"]
    M --> B{"C10 Verification battery<br/>F52-F58"}
    B -->|"red"| C
    B -->|"green"| R["C11 Review, clone trashed,<br/>commit series<br/>F59-F62"]
    R --> L["C12 Land, annotate the report,<br/>battery, ledger, push, report<br/>F63-F70"]
    L --> END(["Done"])
```

## 9. Verification battery and landing protocol

Per step, inside the worktree with `source scripts/lib/go-cache-env.sh`:
`GOEXPERIMENT=jsonv2 go test . -count=1 -race -run TestCQRSHTMX -ginkgo.focus=LoadReport`
(then the whole root package without the focus), `GOEXPERIMENT=jsonv2 go vet ./... && GOEXPERIMENT=jsonv2 go build ./...`.

Before landing, in this order (hermetic runs add go.sum lines, so tidy is last, gotcha 78):

1. `GOEXPERIMENT=jsonv2 go test . -count=1 -race`
2. `GOEXPERIMENT=jsonv2 go vet ./... && GOEXPERIMENT=jsonv2 go build ./...`
3. `GOEXPERIMENT=jsonv2 golangci-lint run ./...` in the root module, pinned 2.15.0
4. `nix run .#check-cqrs-lint` (root), `bash scripts/checks/check-coverage-threshold.sh` for the root row
5. The claim gates: `check-skill-claims`, `check-skill-snippets`, `check-features-claims`, `check-readme-unreleased`
6. `bash scripts/checks/check-module-layers.sh`, `bash scripts/checks/check-reexport-policy.sh -- --strict` forms as the flake apps name them
7. `bash scripts/checks/check-docs-links.sh`, `bash scripts/checks/check-docs-tail-budget.sh --ratchet`, `bash scripts/checks/check-docs-corpus-budget.sh --ratchet`, `bash scripts/checks/check-conflict-markers.sh`
8. `bash scripts/checks/check-go-mod-tidy.sh`, last

Landing: commit in the worktree (the pre-commit hook runs there), `git fetch origin`,
`git rebase master`, fast-forward master in the shared tree, verify the diff between the
branch and master is empty, then the report annotation and the battery in the shared tree,
then `git push`. Never `--no-verify`, never force, never a stash of another session's files.

## 10. Kill points (stop and re-derive, do not patch around)

| #   | Signal                                                                                   | Response                                                                                                            |
| --- | ---------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------- |
| K1  | The docs-gates pre-flight flags DRIFT on an old item                                     | Reword the candidate line, never the old item                                                       |
| K2  | An existing root test turns red after the report change                                  | The design is wrong for a real consumer path: stop and find the consumer                           |
| K3  | The seam's allocation count moves by more than one per load                              | Find the allocation; never re-pin the guide's numbers to hide it                                   |
| K4  | The pre-commit hook starves under load                                                   | Let the daemon take the receipt files in the shared tree; never `--no-verify`                       |
| K5  | The shared tree is dirty on a file this wave touches at landing time                     | Wait and retry the fast-forward; never stash, restore or revert another session's edits             |
| K6  | The pre-push hook reds on drift this wave did not cause                                  | Name the leg and its cause in the ledger; repair only this wave's own drift                        |
| K7  | The sub-agent route fails on a provider limit                                            | Read the bounded source in the main session or mark the claims documented-only; ask before any provider switch |
| K8  | The rebase conflicts on `TODO_LIST.md`, `ROADMAP.md` or `AGENTS.md`                      | Keep both sides' rows and re-read the merged file before continuing                                 |
| K9  | The RED spec compiles before any production change                                      | The spec tests something that exists: rewrite it against the fields the ADR names                  |

## 11. Execution ledger

One line per coarse task, written as the task closes. Every number is taken by command.

| Coarse | State   | Receipt                                                                                                                                                                                                                                                                                     |
| ------ | ------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| C1 | done | Plan written at 19:07 CET on `d61a4952`, commit `46626542`. The hook's first attempt failed on `type-check`: the private worktree lacked the ignored `e2e/node_modules`; a symlink to the shared tree's copy fixed the environment and the second attempt passed with warnings in 3.1 s |
| C2 | done | Worktree `/home/lars/.cache/ch-componentjs/wt` on `study/componentjs-lessons`; baseline `GOEXPERIMENT=jsonv2 go test . -count=1 -race`: `ok` in 24.987 s at 19:02; tail ratchet (25), corpus ratchet (80792) and conflict markers green at 19:07 |
| C3 | done | Note `docs/research/2026-12-16_componentjs-fit-analysis.md`, 130 lines; `ROADMAP.md` cites it and gains two rows (9 lines); `AGENTS.md` gains one bullet; commit `2ea0b12b` |
| C4 | done | Pre-flight: the first candidate batch was UNSAFE (11 historical items would flip to DRIFT; tokens such as ledger, lesson, verdict and re-pin), reworded twice to SAFE with only the two intended binds (report items 16 and 22); both rewritten TODO lines SAFE; every line landed byte-exact and the formatter changed nothing. `--land-parity` then named the `AGENTS.md` line as missing because it does not scan that file (the line was verified by grep; stamp cleared). Item (f) stays in its row as a provenance note: a plain deletion flipped one historical item to DRIFT. Commit `2ea0b12b` on the third hook attempt: two starved at a 1-minute load of 180 to 210 (`samber-linter` deadline, a git timeout in `binary-check`, `go-generate`); the third passed at a load of 73 in 24.7 s |
| C5 | done | Guide section "Four kinds of field", 19 lines after formatting; `docs/status/README.md` "Landing a new report", 12 lines; corpus 81101 to 81264; commit `2ea0b12b` |
| C6 | done | Health payload: `readiness.go` lines 20 to 28 and 84 to 96 key every check by name, so the pending stage is already named and learning 4 is closed. Source semantics from the read-only pass; three passages re-read in the main session (`component-3-patt-9-state.js` lines 83, 181 to 188 and 494 to 506), the state table (`doc/component-api-9-states.txt` lines 41 to 46) and `CHANGES` lines 22 to 24 |
| C7 | done | ADR-0068 amendment 4, 38 lines. Spec `query_set_report_spec_test.go`, 10 examples. RED: `go vet` exit 1 with `report.Timings undefined (type cqrshtmx.LoadReport has no field or method Timings)`, taken in a second detached worktree while the first was held by a hook |
| C8 | done | First run failed 5 of 10 on the spec's own wrong expectations (a bare handler without a renderer answers 204; the parity example compared whole structs that hold durations); fixed, then `ok` in 1.137 s. Root with the race detector: `ok` in 24.736 s (baseline 24.987 s). Allocations: load 8 to 9 and 20 and 18 to 21 and 19; handler 25 and 31 to 26 and 32: one more per load (K3 met). Review change: the record now reuses `selectView` instead of a second copy of the decision |
| C9 | done | CHANGELOG `## [Unreleased]`; the guide's `OnLoad` rule, the report paragraph and the cost table; the skill's example and two bullets; `TODO_LIST.md` line 224 |
| C10 | done | golangci-lint 2.15.0: 0 issues. `gofmt`, `go vet`, `go build`: clean. Ten gate scripts exit 0 (links, conflict markers, tail ratchet, module layers, command bijection, re-export policy, skill claims, skill snippets, features claims, README unreleased). Coverage 92.6 against 90. Tidy gate: 32 modules clean. `check-cqrs-lint` is red on all 27 candidates for a locked-rule owner policy in committed configs (S002, S003, F032, D013); `.cqrs-lint.json` and `flake.nix` are untouched by this wave, so the red is not its own |
| C11 | done | Review by reading the whole diff: the selection record was changed to reuse `selectView`, so one decision exists and no second copy of it, and the exhaustive lint then named the two view kinds `selectView` never returns; lint 0 issues and the race run green again after it. The clone at `c2de041c` is in the trash (1.2 MB); the note names the commit and the paths it read. Commits `46626542`, `2ea0b12b`, `7ff3c94a`, then the annotation commit |
| C12 | done | Landed 2026-12-17 00:40 CET: master fast-forwarded from `d61a4952` to `ff17e0c9` (`46626542`, `2ea0b12b`, `7ff3c94a`, `ff17e0c9`), the diff between master and the branch empty, the shared tree clean before and after. The report is annotated (a dated blockquote, 24 items resolved inline: 15 with a hash or evidence, one won't, eight routed with arrows; one count corrected); the annotation gate, the row gate and `docs-gates freshness` are green, with 0 unharvested items in the report and 8 fewer in the historical replay than on master before the wave. The push follows the receipt commit |

**Deviations from the fine plan, with their reason.**

- F50: item (f) stays in its TODO row as a provenance note instead of leaving it. The plain deletion was pre-flighted and flipped one historical item to DRIFT; the note keeps the archived 2026-11-27 item bound and tells a reader where the sixth item went.
- F61: the clone is trashed at landing, after the note is on master, not before commit 3.
- Every commit needed more than one hook attempt: the pre-commit hook starves above a 1-minute load of about 150 and passes at 73. It was warmed and retried, never skipped.
- A second detached worktree (`/home/lars/.cache/ch-componentjs/wt2`) held the code work while the first was locked by a running hook; the changes were ported as a patch and compared file by file.


## 12. Harvest ledger

One row per item of the report's section f. Disposition is one of: new row, existing row,
merged, declined (with a reason), done in code. Every premise was re-checked on 2026-12-16
against the tree at `d61a4952`.

| Source      | Disposition                                | Destination and reason                                                                                                                                                  |
| ----------- | ------------------------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 14-55 §f1   | done in this wave                          | The research note (C3)                                                                                                                                                  |
| 14-55 §f2   | done in this wave                          | `ROADMAP.md` and `AGENTS.md` cite the note (C3)                                                                                                                         |
| 14-55 §f3   | done in this wave                          | Line 224 item (e) gains the corroboration (C4); item (f) leaves the row because it is done in code (C9)                                                                |
| 14-55 §f4   | new row                                    | `ROADMAP.md`: the named-slot trigger (C4). The selection record is done in code, the vocabulary in the guide; the kit extends line 224 item (e)                        |
| 14-55 §f5   | done in this wave                          | ADR-0068 amendment 4 (C7)                                                                                                                                               |
| 14-55 §f6   | done in code                               | `LoadReport.Timings` (C8)                                                                                                                                               |
| 14-55 §f7   | done in code                               | `LoadReport.Scope`, `View`, `Defaulted` (C8)                                                                                                                            |
| 14-55 §f8   | declined                                   | No default header or timing emission: the library never enforces a default a consumer might reject (D4); `OnLoad` carries the data                                    |
| 14-55 §f9   | done in this wave                          | The spec in the root Ginkgo suite (C7, C8)                                                                                                                             |
| 14-55 §f10  | done in this wave                          | CHANGELOG Unreleased, guide, skill rows (C9). README untouched, so no unreleased marker is needed                                                                      |
| 14-55 §f11  | merged                                     | Into line 224 item (e): the kit is designed with the accessor its row already names (D6)                                                                               |
| 14-55 §f12  | merged                                     | Same as §f11                                                                                                                                                            |
| 14-55 §f13  | merged                                     | Same as §f11                                                                                                                                                            |
| 14-55 §f14  | merged                                     | Same as §f11                                                                                                                                                            |
| 14-55 §f15  | merged                                     | Same as §f11                                                                                                                                                            |
| 14-55 §f16  | new row                                    | `ROADMAP.md`: the named-slot trigger (C4)                                                                                                                               |
| 14-55 §f17  | done in this wave                          | The Props field vocabulary in the guide (C5)                                                                                                                           |
| 14-55 §f18  | done in this wave                          | Verdict in the note after the payload is read (C6); the guard helper stays dropped                                                                                     |
| 14-55 §f19  | done in this wave                          | Source-verified semantics in the note (C6)                                                                                                                             |
| 14-55 §f20  | done in this wave                          | Same as §f19                                                                                                                                                            |
| 14-55 §f21  | existing row                               | `TODO_LIST.md` line 86, "Archive round for the live tail"; the live count in the report is corrected to 25 inline (C12)                                                 |
| 14-55 §f22  | new row                                   | `ROADMAP.md`: the report-landing helper with its two guards (C4); the recipe lands now (C5)                                                                           |
| 14-55 §f23  | done in code                               | `0be161f2` and `44e7d223`                                                                                                                                               |
| 14-55 §f24  | done in this wave                          | The clone is trashed when the note stands on its own (C11)                                                                                                             |
