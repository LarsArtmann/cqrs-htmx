# Status 2026-12-14 07:41: 100x-engineer-skill review, lessons mapped to cqrs-htmx, nothing landed

> **Scope:** this session only. One task: read <https://github.com/DeadInternetStudios/100x-engineer-skill> and say what cqrs-htmx can learn from it. Tree at `49f969b4` (the daemon's 07:53 auto-commit of the first version of this report).
> **Headline:** the reading and the mapping are done; no library code changed; the six proposed steps are designs, not work.
> **Revised in the same session, after the owner asked whether the report was superb.** Re-measuring found two wrong numbers (section b) and two blocking docs gates turned red by the first version (section d). Both are repaired; the four docs gates named in section d were re-run green at the end of this revision.
> **Not verified in this revision:** the reading gaps in section b are still open, and the proposals in section f are still unfiled and unapproved.

## a) Fully done

| Item | Evidence |
| --- | --- |
| Repo metadata and full file tree read | 6,867 stars, 527 forks, MIT, created 2026-11-23, v0.1.8 (2026-12-09), last push 2026-12-13 |
| History, issues and releases sampled | last 8 commits, issues #89 to #98 (all closed), releases v0.1.4 to v0.1.8 |
| Read in full: `skills/100x/SKILL.md` | 147 lines, the eight-stage pipeline, stance, number phrases |
| Read in full: `docs/pipeline.md`, `docs/verification.md` | the finish refusals, the six properties, the ledger states, `verify mutate` limits |
| Read in part: `evals/PROTOCOL.md` (first 60 lines), `README.md` (headings plus grep hits) | bake-off rules, the three "what verified means" levels |
| Local gap check | no Go mutation tooling and no mutation gate in `scripts/checks`; only fixture self-tests |
| Answer delivered | six takeable ideas, three rejected ones, evidence caveats, in chat |

## b) Partially done

- **Reading coverage.** 45,127 bytes read in full across three files, in a repo whose `lib/` holds 118 files and 973,842 bytes. Not read: any `lib/*.mjs` implementation, `skills/100x/references/*.md` (29 files), `SECURITY.md` (33 KB), `docs/harnesses.md`, `docs/contributing.md`, `references/properties.md` (the actual procedure I recommended adopting). The first version of this report claimed "about 98 KB read" (the size of nine downloaded files, most only skimmed) and "32 reference files"; both numbers were wrong.
- **Bake-off verdict.** I grepped the README for "ahead" and "not shown" and found only the protocol. I did not check `evals/` outputs, the morning gallery or issues for a published result, so "no verdict published" is scoped to what I read.
- **Claim check on the outside review.** The "85 of 92 planted defects caught" figure is quoted from their `docs/verification.md`, which links plainreckoner.com. I did not open that review; the number is inferred, not measured.
- **README outline.** Only headings and keyword lines; the "Real-life products" and "What it costs" sections were not read.

## c) Not started

All six proposed steps. None has code, a design sketch, a TODO row or a ROADMAP entry:

1. Decider property ledger with a seen-failing requirement.
2. Mutation pilot on `identity-model` deciders.
3. Boundary-value lint for decider tests.
4. Measured / inferred / guess labels on claims.
5. Final summary computed from artifacts.
6. Blind with-and-without evaluation for one skill.

Also not started: recording any of this in `TODO_LIST.md`, `ROADMAP.md` or `AGENTS.md`.

## d) Totally fucked up

No library code was touched and nothing is left broken at the end of this revision. Four errors; the first two were found by measuring the first version after the owner asked whether it was superb.

- **The first version turned two blocking gates red.** At 130 lines it made the live tail 20 reports. Measured right after the daemon committed it (`49f969b4`): `nix run .#check-docs-tail-budget -- --ratchet` exited 1 (20 reports over the baseline of 19) and `nix run .#check-docs-corpus-budget -- --ratchet` exited 1 (79,830 lines over 79,700). Both gates run in `check-modules` and in CI. Repaired in this revision: the 03-35 buildflow report is archived through `scripts/tools/archive-status.sh` (tail back to 19; the archive the 12-11 report queued in its item f10, with that report as successor), and `docs/CORPUS_BASELINE` carries the measured count with a ledger line in `docs/status/README.md`. The two status gates were green throughout (`check-status-annotations.sh`, `check-status-rows.py`).
- **The status-report skill was not loaded before writing.** The first version pinned no commit, did not state what it had not verified, and asked no question although the owner asked for up to three. This revision adds all three.
- **`/tmp/100x` scratch.** I downloaded nine repo files there. The global rules say evidence goes under `~/.cache/<topic>/`, never `/tmp` (it was wiped mid-day on 2026-12-11). The copies may be gone by now; re-download if the work continues.
- **A truncated first tool result.** The tree listing was cut at 121 lines and I never opened the saved full output, so the `skills/100x/` subtree listing came from a second filtered call.

## e) What I should have done better

- **Read `references/properties.md` before recommending step 1.** It is the procedure behind the ledger, the one file the recommendation rests on.
- **Opened the outside review.** One fetch would have turned the 85/92 figure from a quote into a check.
- **Checked for a bake-off result properly** instead of one grep on one file.
- **Read the owner's prompt literally.** It said "break down, execute, verify one step at a time". I answered the question and stopped at "say the word", which also breaks the no-offered-futures rule. The right split was: answer, then execute the reversible, in-scope step (recording the proposals in `TODO_LIST.md`) or state the concrete blocker.
- **Checked a date rule I cited from memory.** "Closing 2026-12-21" and similar dates in `AGENTS.md` were not re-derived.

## f) Next, ranked

**Reading gaps, cheap first**

1. Read `skills/100x/references/properties.md`, `trust.md`, `unattended.md`, `must-not-break.md`.
2. Read `lib/verify.mjs`, `lib/mutate.mjs`, `lib/finish.mjs` (the refusals I praised).
3. Open the plainreckoner review and verify 85/92.
4. Search `evals/`, issues and the gallery for a bake-off verdict.
5. Read `README.md` sections 268 to 347 (built products, cost, what it touches).
6. Read `SECURITY.md` headline rules and compare with `references/trust.md`.
7. Move scratch under `~/.cache/100x-review/`.

**Design, before any code**

8. List the decider invariants worth a ledger row (start: `FoldUser`, `FoldTenant`, merge tombstones).
9. Decide the ledger shape in Go terms: what `covers_hash`, `command`, `level`, `red` map to here.
10. Check whether `gfl-usermgmt` already is that ledger (scenarios as properties); if so, extend it instead of a new file.
11. Decide where "seen failing" is proven for a decider: planted defect, or a test that mutates the decider.
12. Survey Go mutation tools (`go-mutesting`, `gremlins`, `gost-mutest`); verify each exists on the proxy.
13. Estimate runtime on `identity-model` before committing to CI.
14. Draft the boundary-value lint rule and its fixture self-test.
15. Map the measured / inferred / guess label onto the status-report template.
16. Pick one skill for the blind evaluation and write the protocol with two controls.

**Candidate TODO rows (all proposals, none filed)**

17. Decider property ledger, design sketch.
18. Mutation pilot, `identity-model` only, survivor list, no gate.
19. Boundary-value lint for decider tests.
20. Claim labels in status reports.
21. Artifact-derived train summary.
22. Blind skill evaluation, one skill.
23. "Unproven until seen red" audit of existing gates: which self-tests never plant a failure.
24. `values:`-style check for our model-based tests, if any exist.
25. Waiver-with-reason pattern for code with nothing to state (does any gate need it?).
26. Re-read our self-test corpus for the "silent no-op counted as refusal" shape.
27. Evaluate `STATE.md`-style resume file for long waves against `CURRENT_FOCUS.md` (probably already covered; confirm and drop).

**Repo hygiene noticed in passing**

28. `docs/status/` newest report is 2026-12-11; this one closes that gap.
29. `AGENTS.md` erraudit text carries dated windows (closes 2027-01-05, 2026-12-21); confirm which are still true.
30. `AGENTS.md` says "31 modules" and "13 demos"; not re-counted this session.
31. `AGENTS.md` said "85 numbered traps" above a table of 86, and `docs/gotchas.md` had no anchor for gotcha 85; both fixed in this revision (header now 86, anchor added).
32. Tail ratchet: done in this revision. The 03-35 report is archived and the tail is 19 of a baseline of 19. The 22-44 report stays queued (the 12-11 report's item f10 names both).
33. Corpus ratchet: done in this revision. `docs/CORPUS_BASELINE` holds the measured count and the ledger line is in `docs/status/README.md`.
34. There is no "Live reports" table in this repo's status README (counts are derived, never hand-maintained); the first version's item to add a row there was wrong.
35. Formatter run on this report and the README ledger only (gotcha 53), then the corpus count re-measured.

**Not recommended, recorded so it is not re-proposed**

36. The pipeline stance (prototype first, test late).
37. The install shape (hundreds of committed red-run text files).
38. Any JS tool dependency in this Go repo.
39. A "formally verified" claim anywhere in our docs.

**Speculative, needs an owner decision**

40. A Go port of the explicit-state checker for deciders (state, transitions, pre, post, invariants, liveness) versus `ginkgo` table tests plus mutation.
41. Liveness properties: do any apply here (projection drain, SSE reconnect)?
42. A system model over several aggregates (membership plus tenant plus user) calling real deciders.
43. Judge-from-a-different-model for our review skills; the provider rule (owner choice) applies.
44. Sealed key and signed receipts for any future blind evaluation.
45. "Three failed attempts means simplify and move on" as an agent rule; compare with existing retry guidance.
46. Pre-flight message shape (goal, riskiest unknown, the one thing that must not break) before a wave; compare with `CURRENT_FOCUS.md`.
47. Decide-and-log rows for unattended runs versus our stop-and-ask rule.
48. A `100x-continue`-style resume contract for interrupted waves.
49. Question for the owner below decides 40 to 49.

## g) Three questions for the owner

1. **Where do the six proposals go?** As proposal rows in `TODO_LIST.md`, as raw ideas in `ROADMAP.md`, or dropped? I can draft them but not rank them against the existing backlog.
2. **Which provider may the second arm and the judge run on** in a blind with-and-without test of one skill? The rule says the provider is the owner's choice, and a judge from the same model shares taste with the arm it judges.
3. **Should the measured / inferred / guess label become part of the status-report skill** (a change in the crush-config repo), or stay a cqrs-htmx convention written in this repo's `AGENTS.md`?

## Claim labels for this report

- Measured: the file sizes, dates and counts in section a; the absence of mutation tooling in `scripts/checks`; the four gate results in section d.
- Inferred: "no bake-off verdict published" (scoped to what was read), the 85/92 figure (quoted from their doc, the outside review not opened).
- Guess: that steps 1 and 2 are worth their cost in this repo; that `gfl-usermgmt` overlaps with step 1.

## h) Done when

The owner picks one of: (1) file rows 17 to 22 in `TODO_LIST.md` as proposals, (2) start the reading gaps 1 to 7, (3) drop the thread. Nothing else is in flight.
