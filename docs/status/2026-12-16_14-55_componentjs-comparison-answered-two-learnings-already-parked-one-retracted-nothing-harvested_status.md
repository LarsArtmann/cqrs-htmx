# Status: the componentjs comparison is answered in chat; two of its five learnings were already parked, one is retracted, nothing is harvested

> **ANNOTATED 2026-12-16** — verified against the tree after the componentjs lessons wave, whose plan of record is [`2026-12-16_19-07_SUPERB-componentjs-lessons-pareto-plan.md`](../planning/2026-12-16_19-07_SUPERB-componentjs-lessons-pareto-plan.md).
> **Record, items 1 to 4: DONE-SHIPPED** at `2ea0b12b` and `7ff3c94a`. **Learning 1, items 5 to 10:** items 5, 6, 7, 9 and 10 are DONE-SHIPPED at `7ff3c94a` (ADR-0068 amendment 4; `Timings`, `Scope`, `View` and `Defaulted` on `LoadReport`; the spec; the docs); item 8 is WON'T, because the library sets no default a consumer might reject.
> **Learning 2, items 11 to 15: OPEN-TRACKED** in `TODO_LIST.md`, line 224 item (e), the "Props-seam deferred tail" row. **Item 16: OPEN-TRACKED** in `ROADMAP.md`, the "Named slots at the layout hook" bullet. **Item 17: DONE-SHIPPED** at `2ea0b12b`.
> **Learning 4 and the study depth, items 18 to 20: DONE**, evidence inline.
> **Hygiene, items 21 to 24:** item 21 is OPEN-TRACKED in the "Archive round for the live tail" row of `TODO_LIST.md`; item 22 is OPEN-TRACKED in `ROADMAP.md`, the "Report-landing helper" subsection; items 23 and 24 are DONE, evidence inline.
> **Count corrected:** section d item 4 and section f item 21 say 26 live reports. The tail gate counted 25 when this report landed, this report included; the correction stands inline at section d item 4.

**Session:** the owner's question "What can cqrs-htmx learn from `rse/componentjs`?", answered in chat before 14:45 CET, and this report, written on 2026-12-16 at 14:55 CET on the owner's request. **Tip at writing:** `0be161f2`. At 14:45 the tip was `b86a4a12` with another session's report of 14:44 and its ledger and baseline edits staged and uncommitted; the commit daemon landed them as `0be161f2` at 14:53, while this report was being written, so the tree held only this report at the end. **Verdict:** the study of the other library is sound; the answer I gave contains one wrong claim and two overstated ones, all corrected here; none of it has reached a living document.

## Scope line

**Verified by command in this session (the study before 14:45 CET, the corrections and the report landing from 14:45 to 15:05):**

- componentjs, by `gh api`: 85 stars, 11 forks, created 2012-06-02, last push 2023-07-20, default branch `master`. The full file tree and the README by the same route.
- componentjs, from a clone at `~/.cache/componentjs-study/componentjs` (HEAD `c2de041c`, "update copyright", 2023-07-20; `VERSION` 1.6.4 of 20230720): the API docs for API management, debugging, structuring (lines 1 to 200 of a longer file), creation, lookup, tree, states, spools, markers, properties, sockets, events, services and the Vue plugin, read whole; models (lines 9 to 200) and test-driving (lines 9 to 292), read in part.
- The componentjs demo, read whole: boot, the service component, the login controller, model, view and mask, the panel controller, view and mask, the test-drive use-cases.
- This repository, by `rg` and `view`: the layout hook types (`adminui/layoutfunc.go` line 42, `dashboardui/layoutfunc.go` line 40), `LoadReport` (`query_set.go` line 221), the `Server-Timing` sites, the `Bundle` methods, `ReadOnly` in adminui, the `AsyncStartup` sites, the selection code in `views.go`, the header parsing in `htmx/htmx.go` line 101, the test-kit packages, the headings of the Props guide.
- For the corrections: `setup/mount.go` lines 150 to 182 and `setup/config.go` lines 256 to 265; `views.go` for any log line or header on the selected view (one header, the content type); [`TODO_LIST.md`](../../TODO_LIST.md) line 224, [`ROADMAP.md`](../../ROADMAP.md), [`CURRENT_FOCUS.md`](../../CURRENT_FOCUS.md) and [`gfl-usermgmt/VALUE-MAP.md`](../../gfl-usermgmt/VALUE-MAP.md) for the five topics.

**NOT verified:**

- The componentjs implementation. I read the first 80 lines of its state module and the plugin entry file of the debugger. The semantics of the guards, the awaiting and the state ladder rest on its documentation and demo, not on its code.
- `CHANGES`, the issue list, and the state of the project beyond the star and fork counts.
- This repository's own `cqrs-htmx` skill, 1,044 lines: not loaded before the study. One `rg` over it afterwards found no research procedure, so nothing prescribed was skipped, but the check came after the answer.
- No build, test or gate of this repository ran before this report, because no code changed.
- CI state, and the other session's work in this tree beyond `git status`, its staged diff and the one commit that landed it.

## What the session delivered

One chat answer with five ranked learnings, each checked against this repository's code by file and line, plus what does not transfer:

1. Make the view composition observable, after the componentjs debugger plugin (a live tree colored by state and role, plus a logbook of every event, service call and state change).
2. Ship a test-drive kit, after its test-drive plugin (named, parameterized, composable use-cases over ensure, await, poll and once).
3. Named, scoped sockets in the layout hook instead of one content slot.
4. A lifecycle ladder with paired enter and leave methods and counting guards.
5. A role vocabulary for model fields: param, data, state, command, event.

Validated by the study: diagnostics as an optional plugin (the library's opt-in principle) and [ADR-0068](../adr/0068-props-seam-query-set-to-view-set.md), which enforces by construction what componentjs only marks with role markers. Not transferable: the component tree, the four-phase event delivery, the observer-driven DOM binding, its class system, its validation grammar and its spools; Go types plus defer and context cover them.

The study is the first mention of componentjs anywhere in this repository (an `rg` over all tracked files for the project and author names printed nothing).

## What I forgot

1. **Nothing was written down in the repository.** The study, its five learnings and their evidence exist only in the chat answer and now in this report. No research note, no TODO or ROADMAP row, no line in `AGENTS.md`. The memory protocol asks for the write at the moment of discovery.
2. **I did not check the backlog before proposing.** `TODO_LIST.md` line 224 (P3, the Props-seam deferred tail, harvested 2026-11-28, "recorded, not scheduled") already holds two of the five: item (f), per-loader latency in `LoadReport` or a metrics hook, with the same observation that the report carries only `Ran`, `Skipped` and `Failures`; and item (e), a `View` introspection accessor for tests. I presented both as new.
3. **I proposed a capability that exists.** Learning 4 asked to "let consumers register readiness waiters". `Config.HealthChecks` (`setup/config.go` line 256) is that seam, and `bundleReadinessChecks` (`setup/mount.go` line 157) appends the consumer checks after the built-ins so that they report in the same body and can flip the handler to 503. I claimed the gap from a grep of `AsyncStartup` sites and never opened the function.
4. **The evidence for learning 1 was overstated.** I wrote that the overview blanking of 2026-10-18 and gotcha 83 were both "why did this render as page or fragment" hunts. Gotcha 83 is. The blanking bug was on the client: htmx resolved an inherited `hx-select` to `#main-content` and swapped an empty fragment; the server rendered a correct partial, and a header naming the selected view would not have shown the cause.
5. **A claim was too strong.** "A consumer cannot pin a `Views` selection without a browser": a consumer can send `HX-Target` from an `httptest` request by hand. What is missing is a shipped helper.
6. **I did not say that the library is dormant.** Last push 2023-07-20, Travis CI in its README, a jQuery-based test suite. The answer named the date and stopped; a reader could take it for a living project.
7. **The corrections came after the owner read the answer.** Nothing was run that could have falsified a gap claim before delivery.

## What I could have done better

1. Grep the backlog for each proposal before presenting it, and report a hit as corroboration, which is worth more than a "new" label: two independent sources for one item is a priority signal.
2. Open the definition behind a gap claim. A grep of call sites shows where a thing is used, never what it does.
3. Match each claim to its evidence: "no shipped helper" instead of "cannot"; one bug as evidence instead of two.
4. Write the durable artifact with the answer. There is a precedent for a third-party comparison, [`docs/research/2026-08-02_iroh-p2p-networking-fit-analysis.md`](../research/2026-08-02_iroh-p2p-networking-fit-analysis.md), and I did not use it.
5. Search precisely the first time. The first prior-mention search used `rse/`, which matches inside words such as `traverse/`: six noise hits and a second run. The exit status printed after that run was the pipeline's last command's, so the "exit: 0" line proved nothing; the empty output of the second run is the evidence.
6. One command was refused because `xargs` is blocked in yolo mode; it cost one extra round. Minor.

## What I can still improve

The corrected answer. The left column is what the owner read; the middle column is the verdict after the checks of this report.

| # | Learning as delivered | Verdict | What is left of it |
| - | --------------------- | ------- | ------------------ |
| 1 | Make the view composition observable | Corroborates `TODO_LIST.md` line 224 item (f); the selection record is new | Per-loader latency is a parked row. New: record the matched view, the load scope and the out-of-band views in `LoadReport`, optionally on the wire |
| 2 | Ship a test-drive kit | Corroborates line 224 item (e) | A shipped request builder with the real htmx headers and assertions on the selection; today a consumer writes both by hand |
| 3 | Named, scoped sockets | New; not urgent | A trigger for the ROADMAP: when a third extension axis arrives at the layout hook, generalize to named slots instead of adding another field |
| 4 | Lifecycle ladder with guards | Retracted in part | Consumer readiness waiters exist (`Config.HealthChecks`). Open, and low value: whether the health payload can name the stage that is pending |
| 5 | Role vocabulary for model fields | New; cheap | One paragraph in the Props guide: request input, loaded data, derived state, one-shot flag |

Of five learnings, two are corroboration, one is retracted in part, and two are new and small. The honest one-line result of the comparison: it supports two parked rows and adds one small new idea worth a line each.

## a) FULLY DONE

1. **The comparison, as a chat answer.** Five learnings with file-and-line evidence on this side, the validated and the not-transferable parts, and a recommended first step. Scope: no file of this repository changed.
2. **The prior-mention check.** No tracked file names componentjs or its author (empty `rg` output over the whole tree).
3. **The evidence clone.** `~/.cache/componentjs-study/componentjs`, outside the repository, as the session-evidence rule asks.
4. **The corrections of this report**, each by command: `setup/mount.go` lines 150 to 182, `setup/config.go` lines 256 to 265, `views.go`, `TODO_LIST.md` line 224.
5. **This report, its ledger paragraph in [`README.md`](README.md) and the two baseline bumps.** Gates run after the writing: `check-docs-tail-budget.sh --ratchet` and `check-docs-corpus-budget.sh --ratchet` green after the bumps (25 live reports; the corpus baseline raised by the 174 lines of this report and the 2 of the ledger paragraph); `check-conflict-markers.sh`, `check-status-rows.py` and `check-docs-links.sh` green before them; `nix run .#fmt` scoped to this file changed nothing, because `docs/status/**` is excluded from every formatter.

## b) PARTIALLY DONE

1. **The durable record.** This report is now the only written form of the study. The research note on the iroh precedent, the corroboration note on `TODO_LIST.md` line 224 and the ROADMAP rows are not written. Blocker: the owner's instruction to report and then wait. Effort: S.
2. **The corrected answer.** Corrected here, not where the owner read it. The chat message that delivers this report carries the three corrections. Effort: none left.

## c) NOT STARTED

1. **The harvest** of section f into `TODO_LIST.md` and `ROADMAP.md`. Waiting on the owner's instruction.
2. **Any implementation**: report fields, the request kit, the guide paragraph, the health stage. None was requested.
3. **The componentjs source** behind the guards, the awaiting and the test-drive primitives. Only worth reading if a learning is pursued.
4. **The named-slot idea for other modules.** The layout hook lives in adminui and dashboardui; whether the templ-components family or appshell has the same one-slot limit was not examined.

## d) TOTALLY FUCKED UP

1. **The delivered answer states a gap that does not exist** (consumer readiness waiters). Severity: low, nothing was built on it; a reader could have planned a duplicate. Root cause: a grep of call sites instead of reading the function. Mitigation: corrected in this report.
2. **Two parked rows were presented as new.** Severity: low. Root cause: no backlog check. The risk was a duplicate TODO row and a wrong impression of what the study found.
3. **One evidence link and one claim are overstated** (the blanking bug; "cannot"). Severity: low. Same cause: writing from impression after the checks, not from the checks.
4. **The live status tail, observed.** This report is the twenty-sixth live report against a budget of 3. `TAIL_BASELINE` was 22 yesterday evening and goes 23, 24, 25 today, each bump legal and done by hand. The ratchet stops silent growth; it does not stop a habit. An archive round is due, and this report adds to the debt. **→ corrected 2026-12-16, the tail gate counted 25 live reports when this report landed, this report included**
5. **Two sessions in one tree, observed.** At 14:45 the 14:44 report and its three edits were staged and uncommitted, and this report was about to edit the same three files. The daemon committed them as `0be161f2` at 14:53, before my edits, so the two never met in one index. The risk was real; the order was luck.

## e) WHAT WE SHOULD IMPROVE

Process, in the order of the pain:

1. **Backlog before proposal.** Any "what can we learn from X" answer greps `TODO_LIST.md`, `ROADMAP.md` and the decision packet for each proposal first and labels a hit as corroboration. Found twice in one session here; it is the cheapest of the fixes.
2. **A gap is a claim.** Open the definition before stating that something is missing.
3. **A standing home for lessons from other libraries.** The iroh note is the precedent: `docs/research/<date>_<name>-fit-analysis.md`, status "research synthesis", cited from a living doc so that it survives the corpus policy. A fixed section "already in our backlog" belongs in it.
4. **The library's health in every comparison**: last push, CI, test stack, dependencies. A dormant project is worth ideas, not plans.
5. **Landing a status report is four hand edits** (the report, the ledger paragraph, `TAIL_BASELINE`, `CORPUS_BASELINE`), done twice within twenty minutes today by two sessions. One helper that counts the lines, appends the ledger row and sets both baselines would remove a split-brain risk; `scripts/tools/` should be checked for an existing one first.

Product: section f, items 5 to 20. All of them wait on the owner.

## f) Next

Impact first. Nothing here is started; items 1 to 5 need only a go.

**Record**

1. ~~Write the research note `docs/research/2026-12-16_componentjs-fit-analysis.md` on the iroh precedent: the five learnings with their corrected verdicts, the retraction, the library's health. (High, S, Documentation)~~ done at `2ea0b12b`
2. ~~Cite the note from `ROADMAP.md` so that it is load-bearing. (Medium, S, Documentation)~~ done at `2ea0b12b`
3. ~~Add a dated corroboration clause to items (e) and (f) of `TODO_LIST.md` line 224. (Medium, S, Documentation)~~ done at `2ea0b12b`, `7ff3c94a`
4. ~~Add ROADMAP rows for the selection record, the request kit, the Props field vocabulary and the named-slot trigger, or a written won't-do for each. (Medium, S, Documentation)~~ done at `2ea0b12b`

**Learning 1, only if the owner schedules line 224 item (f)**

5. ~~An ADR-0068 amendment first, as the row demands ("each item opens with an ADR, not a patch"): the shape of the additions to `LoadReport`. (Medium, M, Quality)~~ done at `7ff3c94a`
6. ~~Per-loader duration in `LoadReport`. (Medium, M, Feature)~~ done at `7ff3c94a`
7. ~~The selection record in `LoadReport`: load scope, matched selector, whether the default was used, the out-of-band views. (Medium, M, Feature)~~ done at `7ff3c94a`
8. ~~An opt-in per-request emission of both, as `Server-Timing` metrics or one debug header; reuse the `ServerTiming` option (`app.go` line 81). (Medium, M, Feature)~~ **Won't implement — the library never enforces a default a consumer might reject (ADR-0068 amendment 4); a consumer exports the record from the OnLoad hooks.**
9. ~~A spec in the root Ginkgo suite for the new fields, and a golden update if a header changes the wire bytes. (High, S, Quality)~~ done at `7ff3c94a`
10. ~~CHANGELOG entry under Unreleased, the "What it costs" section of the Props guide, the skill and README rows under the unreleased rule of `check-readme-unreleased`. (Medium, S, Documentation)~~ done at `7ff3c94a`

**Learning 2, the kit**

11. Decide home and visibility: an exported package in the root module, or a test-only helper. (Medium, S, Quality) **→ routed to TODO_LIST P3 section, the "Props-seam deferred tail (recorded, not scheduled)" row**
12. The request builder: `HX-Request`, `HX-Target`, `HX-Trigger`, `HX-Boosted`, `HX-Current-URL`, `Last-Event-ID`. (Medium, M, Feature) **→ routed to TODO_LIST P3 section, the "Props-seam deferred tail (recorded, not scheduled)" row**
13. The assertions: selected region, page or fragment scope (gotcha 83), out-of-band targets, the `unroutable_view` rejection. (Medium, M, Feature) **→ routed to TODO_LIST P3 section, the "Props-seam deferred tail (recorded, not scheduled)" row**
14. Prove the kit on one example or guide with a test that pins a `Views` selection without a browser. (High, M, Quality) **→ routed to TODO_LIST P3 section, the "Props-seam deferred tail (recorded, not scheduled)" row**
15. If it is a new package: API surface pin, README and skill rows, coverage. (Medium, S, Documentation) **→ routed to TODO_LIST P3 section, the "Props-seam deferred tail (recorded, not scheduled)" row**

**Learnings 3 and 5**

16. The ROADMAP trigger row for named slots. (Low, S, Documentation) **→ routed to ROADMAP, the "Named slots at the layout hook" row**
17. ~~One paragraph of Props field vocabulary in [`docs/guides/query-set-to-templ.md`](../guides/query-set-to-templ.md), with one example. (Medium, S, Documentation)~~ done at `2ea0b12b`

**Learning 4, the remainder**

18. ~~Read what the health payload reports today (projection drain, hub, consumer checks) before deciding whether a stage name adds anything; the guard helper is dropped. (Low, S, Quality)~~ done — the readiness payload keys every check by name already (readiness.go lines 20 to 28 and 84 to 96); the verdict is in the note

**Study depth, only if a learning is pursued**

19. ~~Read the componentjs source for the guards, the awaiting and the state ladder, to replace documented semantics with observed ones. (Low, M, Quality)~~ done — the source-verified semantics are in the note, section 5, read at commit c2de041c
20. ~~Read `CHANGES` for why the ladder and the guards were added. (Low, S, Documentation)~~ done — same as item 19, CHANGES lines 22 to 24

**Hygiene noticed on the way**

21. An archive round for the status tail: 26 live reports against 3; `nix run .#archive-status -- <spec.tsv>` with a successor per report, and `TAIL_BASELINE` down in the same commit. (High, M, Cleanup) **→ routed to TODO_LIST P2 section, the "Archive round for the live tail (§f14)" row**
22. The report-landing helper of section e, item 5, after a check of `scripts/tools/`. (Medium, M, Cleanup) **→ routed to ROADMAP, the "Report-landing helper" row**
23. ~~Watch that the daemon commits this report's ledger and baseline edits; the 14:44 report's landed as `0be161f2` before mine, and mine are unstaged at the time of writing. (Medium, S, Cleanup)~~ done at `44e7d223`
24. ~~Keep or trash the clone under `~/.cache/componentjs-study/` once the note exists. (Low, S, Cleanup)~~ done — the clone is in the trash; the note names the studied commit c2de041c and the paths it read

Twenty-four items. More would be padding: the session was one question and one answer.

## g) Questions

1. **What should the comparison inform?** I cannot see the intent behind it. Open curiosity, a pending decision about the layout of adminui, dashboardui or the templ-components family (the named-slot idea), or material for the fleet library audit? The answer decides where the follow-ups land: this root module, the UI modules, or ROADMAP rows only. Tried: `rg` over `TODO_LIST.md`, `ROADMAP.md`, `CURRENT_FOCUS.md` and the decision packet for the project name and the five topics; the only hit is `TODO_LIST.md` line 224.
2. **Does a second source move the parked row?** Line 224 says "recorded, not scheduled", "each item opens with an ADR, not a patch", and names the v5 window as the revisit. componentjs's debugger is now a second, independent argument for per-loader latency and the selection record. Is that a reason to schedule them inside v4, or does the parking stand?
3. **Where should the selection record surface?** Headers and logs only, or a panel in dashboardui? dashboardui's scope today is event-store introspection; a views panel would widen it. That is a product boundary, not a technical choice.

## Self-review, the remaining questions

- **Did I lie?** Not on purpose. The delivered answer has the three wrong or overstated statements of section d, items 1 to 3, all corrected here.
- **Ghost systems:** none created; no code changed. One existing capability I did not know, `Config.HealthChecks`, is documented where it lives; that was my gap, not the repository's.
- **Split brains:** none created. One observed: the four-file ritual of section e, item 5.
- **Scope creep:** none. One question, one answer, no detour.
- **Removed something useful:** no.
- **Tests:** nothing to test in code. The gates that ran for this report are named in section a.
