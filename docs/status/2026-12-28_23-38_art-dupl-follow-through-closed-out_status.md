# Status Report, 2026-12-28 23:38: art-dupl follow-through closed out (sort links, OAuth2 callback, audit journal wrap, 49 inline verdicts)

**Date:** 2026-12-28 23:38 CET · **Session:** the dedup thread ("deduplicate it!" on the art-dupl report), the stretch after the interruption, 17:00 to 23:45 on 2026-12-28 · **HEAD at report time:** `21e431e3` (tree clean before this report; `master` 22 commits ahead of `origin/master`, unpushed, see §g2)

**Created:** 2026-12-28 23:38 · Crush session, in-session worker (no subagents: the Z.ai subagent limit stayed exhausted) · backlog basis: this session's own run and what it noticed on the way; nothing unrelated was researched

## Scope: what this session VERIFIED vs what it did NOT

**Verified with fresh commands in this stretch (shared tree, HEAD `21e431e3` unless noted):**

- art-dupl on the final tree, twice in this stretch (18:05 and 23:40): `-t 2` gives 129 groups and 305 clones, `-t 5` gives 2 groups and 4 clones (`adminui/accent_color.go` with `dashboardui/accent_color.go`, and the two SQL tombstone handlers in `usermgmt/sql_readmodel_extra.go`).
- Race suites: adminui ok (three runs), dashboardui and dashboardui/core ok, transport ok, usermgmt ok on the re-run after one load flake (§d5).
- Pinned golangci-lint 2.15.0: 0 issues in adminui (full run), usermgmt (full run, timeout raised to 20m), dashboardui (two full runs).
- `nix run .#check-modules`: first run 126 of 128 (two reds no wave caused, §a10), second run 128 of 128 at about 23:00. Later commits were docs and the two CHANGELOG entries only.
- `check-branching-flow`: OK against the committed baseline (+0 added, -0 removed, about 204 modified line shifts, 41 unchanged).
- `check-go-mod-tidy.sh`: 32 modules tidy-clean at `21e431e3`.
- Strict erraudit (`nix run .#check-erraudit-strict`) twice: TOTAL=462 both times; per-module blame-date sweep on the three grown modules; dashboardui re-read at 19 after the fix.
- Docs gates on the final tree before this report: corpus ratchet (82376), tail ratchet (28), annotation gate (216 gated reports), row gate (218 files), conflict markers (2332 tracked files), todo hygiene (217 rows, 0 dead): all green. docs-gates battery: annotate and routing PASS, freshness, audit-all and cadence FAIL (§b4).
- Template byte-proof for the sort-link extraction: 76 of 76 adminui captures identical before and after (harness removed before landing; copies under `/home/lars/.cache/dedup-wave2/harness`).

**NOT verified here:**

- The browser battery was NOT re-run after the sort-link and callback landings. The last chromium run is from 2026-12-20 (156 passed) and covers wave 2 only. The sort-link change is proven byte for byte, not in a browser; `firefox` was not run at all.
- CI has not seen any of this: the branch is 22 commits ahead of `origin/master` and was not pushed (pushing was not requested).
- Coverage thresholds were not read as numbers in this stretch; they passed inside the composite's coverage leg, that is all this report claims.
- The before/after HTML evidence pair was regenerated from git with one flag set (`--type-aware --sort total-tokens -t 2 --html`, without `--suggest-generics`), so its group counts are not the JSON numbers above.
- The erraudit attribution covers the three grown modules only; the other 29 were counted, not attributed.
- `scripts/docs-index-check.sh`, which the status-report skill names, does not exist in this repo; this report follows the repo's own landing ritual in `docs/status/README.md` instead.

## Self-review: what I forgot, what could have been better, what could still improve

**What I forgot:**

1. The date. The adminui CHANGELOG entry went in with 2026-12-20; the landing was 2026-12-28. Caught on the next read, fixed in place.
2. The documented design two paragraphs above my edit. `labels.go` says a display table is not a place to dedupe English into constants; I deduped it into constants anyway, and the inserted `const` block also split the `//nolint:gochecknoglobals` directive from the variable it protects. Caught by reading the diff and the two-linter lint; reverted by hand (a `git checkout` attempt was hook-blocked, as it should be).
3. The tidy gate. The wave-1 report's own §f4 says run it LAST; I ran it only at 23:35, after everything had landed. It was clean, so nothing was lost, but the order was wrong.
4. The browser battery. I proved the templ change byte for byte and treated that as sufficient; it is strong evidence, but it is not the battery the report of 2026-12-19 asked for. Now a TODO row.
5. Wave 1 never copied the original HTML report although its own §f8 said to; the file was gone when this stretch looked. Regenerated from git instead, with different flags.

**What could have been better:**

1. The goconst cycle took five lint runs. One look at how the linter anchors (first occurrence in file order) would have ended it in one. Written down as gotcha 90.
2. I parsed erraudit output blindly (grep on a guessed shape) minutes after writing "read one raw line first" into gotcha 3. The empty result for all three modules was the same silent-failure class; reading the CSV header fixed it.
3. The first usermgmt race run failed in a 40 ms lockout test under a load average of 249 and I could not tell at once whether my change caused it. Twenty isolated runs plus one full re-run settled it; the test itself is still fragile.
4. The evidence for this thread lives in a cache directory that a disk cleanup can delete. The numbers are in committed docs now; the JSON and HTML artifacts are not.

**What could still improve:**

1. A committed byte-capture harness (TODO row) so the next templ extraction is proven by one command, not by a hand-built test.
2. The strict erraudit receipt should store its site list, so the next growth is a diff and not a blame-date sweep (TODO row).
3. The acceptance ledger should become the gate the dedup skill describes; that is the owner's ruling (§g1).
4. The adminui shared fixtures are documented but still spread over three test files; one `coverage_helpers_test.go` home would make the README sentence shorter and true by construction.

## a) FULLY DONE

1. **Users sort links through one option table and the label seam (`6422e7c2`).** `userSortOptions` (adminui/util.go) is the one home of the users list ordering, read by `parseUserSort` and by the new `userSortLinks` loop (users.templ); the "Sort" word and the five link labels use five new `label.sort.*` keys. Evidence: 76 of 76 page captures byte-identical, `TestUserSortOptions_AreOneVocabulary` added, pinned lint 0 issues, race ok, adminui CHANGELOG entry.
2. **OAuth2 callback test helper (`6d25d6db`).** `mustOAuth2Callback` (usermgmt/handler_helpers_test.go) replaced the four "callback request, serve, assert status" twins in `oauth2_http_test.go` and `session_audit_test.go`. Evidence: usermgmt race ok, lint 0 issues.
3. **The audit journal read error is wrapped.** `auditJournal.page` (dashboardui/handlers_audit.go, `10b2d4a8`) returns the journal's infrastructure code with the page size instead of a bare error. That bare return was the one strict erraudit finding the two waves added: dashboardui went 20 to 19. Evidence: strict count re-read, race ok, lint 0 issues.
4. **adminui test hygiene (`1fea6e0a`).** `pad` is `emailSeed` with a doc comment, `mustUserBench` carries the one-line why (the bench file stands alone), and the README's Project layout names the shared test fixtures.
5. **Gotchas and memory.** Gotcha 3 gained the positional-parse trap, gotcha 14 the `lsp_restart` clear, gotcha 90 is new (goconst anchors on the first occurrence of a string); the AGENTS.md index carries row 90 and the 2026-12-28 erraudit receipt.
6. **The session-start runbook carries the cache-disk probe** (`df -h /mnt/buildcache`, gotcha 81).
7. **The wave 1 report is closed out.** 49 of its 50 next-step items carry inline verdicts (strike, NOT-DO, or a routed arrow with a quoted row title), written with the docs-health annotate writer after a full dry-run read; a follow-through section records the code, the docs and the receipts.
8. **Harvest.** Three TODO_LIST.md rows and a ROADMAP.md seed section were added in the stretch, five more TODO rows while writing this report; every line was pre-flighted with `docs-gates freshness --pre-flight` (the first wording was UNSAFE on nine common words and was reworded).
9. **Evidence pair regenerated.** `report1.html` (318,755 bytes, tree at `16fe89c8`) and `report-after.html` (248,178 bytes) sit under `/home/lars/.cache/dedup-cqrs-htmx`.
10. **Two composite reds that no wave caused were closed.** `dashboardui/assets/dashboard-tw.css` carried one class token of the templ-components v1.30.0 era (the 2026-12-27 bump to v1.30.1 had not rebuilt it): rebuilt (`7f4aceb4`, 1102 to 1101 tokens, nothing renders differently), dashboardui CHANGELOG entry. An empty VCS cache skeleton from 2026-12-27 (116 KB, no objects, no remote) sat in the module cache: trashed, `check-vcs-cache` green for 82 entries.
11. **Baselines and ledger.** `docs/analysis/dedup-acceptance.md` lists both follow-through helpers and the `-t 5` receipt; corpus and tail baselines were re-pinned with a ledger paragraph for every growth in this stretch.

## b) PARTIALLY DONE

1. **Acceptance as a gate, not prose.** Works: the ledger names every extracted helper and every accepted group with a reason, at both thresholds. Open: the baseline file and the `check-dupl-accepted` leg do not exist; the decision rides the "art-dupl round-3 tails" row. Blocker: owner ruling (§g1). Effort: S once ruled (about 60 lines of script plus a self-test).
2. **Strict erraudit posture.** Works: the wave's own finding is closed, the receipt is recorded twice. Open: TOTAL=462 (expect 461 next); root gained 2 on lines older than the waves and setup gained 1 on a 2026-12-27 line, none closed. Effort: S to identify, S to M to close.
3. **The wave 1 report.** Works: 49 of 50 items resolved inline. Open: §f34 (fleet weak-crypto fixtures) stays bare because the row that owns it lives in a fleet to-do list this repo cannot cite. Effort: S once that row's home is named.
4. **The docs battery.** Works: annotate and routing pass. Open: freshness (the 13:13 report's items), audit-all (the pinned 263 against a larger historical remainder) and cadence (28 unarchived reports, oldest 28 days) are red for reasons outside this thread; with this report the tail is 29. Effort: M for one archive pass.
5. **Evidence durability.** Works: the numbers are in three committed docs. Open: the JSON, the HTML pair and the harness live under a cache directory. Effort: S to move the harness into the repo (TODO row).

## c) NOT STARTED

1. **Chromium battery after the 2026-12-28 landings.** Not run (see scope). Wanted: yes, TODO row.
2. **Push and CI watch.** 22 commits unpushed; not requested, so not done.
3. **Accent-color validator, read-model handler skeleton, full read of the eight preview-accepted test groups, lockout test clock, popover layer retirement.** All TODO rows, none started in this stretch.
4. **Archive pass for the 28 unarchived reports.** Not attempted; it is its own ritual with a manifest.

## d) TOTALLY FUCKED UP (nothing landed broken; these are the stretch's own defects and the debts it met)

1. **The display-constants misstep.** Severity: low (caught before landing). Root cause: editing without re-reading the comment that forbids it. Mitigation: reverted; the rule is now also in gotcha 90.
2. **A wrong date in a changelog.** `6422e7c2` carries 2026-12-20 in the adminui entry; corrected in `79fb3c02` the same evening.
3. **The original HTML report is lost.** Wave 1's §f8 asked for a copy while the file existed; nobody made it. Root cause: a "later" item in a list that was not harvested the same day. Mitigation: regenerated from git, same flags for both sides.
4. **Blind parsing, twice in one thread.** Severity: low (no wrong action). Root cause: habit. Mitigation: gotcha 3 now names the exact incident.
5. **A pre-existing timing flake.** `TestAccountLockout_ActiveLockIsFixedExpiry` (40 ms lock, 15 ms sleep) failed once under `-race` at load 249 and passed 20 of 20 alone. Blocks nothing on an idle machine; red on a loaded one. Mitigation: TODO row (inject a clock or widen).
6. **The session was cut for length and the compaction transcript was empty** (3 bytes at the path the checkpoint named). Incident details had to be re-read from the report body. Not fixed; this report keeps its own facts.
7. **Process debts met on arrival, fixed here:** a family bump landed without its stylesheet rebuild, and an interrupted fetch left a broken cache entry that reddens a gate. Both are silent on CI (the class-set check self-skips without nix). TODO rows: rebuild on bump, repair in the cache check.
8. **The docs tail.** 28 live reports against a budget of 3; the cadence gate has been red for a while. Not this thread's to archive alone.
9. **Nothing is pushed.** CI has not run on any dedup work, on the stylesheet rebuild or on the baselines.

## e) WHAT WE SHOULD IMPROVE

1. **Family bumps should rebuild the stylesheets themselves.** Impact: a red composite leg for everyone until someone rebuilds. Fix: `bump-dep` and `wave-tag` run both CSS builds and the class-set comparison when a templ-components pin moves (TODO row).
2. **The VCS cache check should repair what is safe to repair.** Impact: a red leg with a manual recipe that needs an unknown URL. Fix: classify empty skeletons, offer `--repair` (TODO row).
3. **Templ extractions need a standing byte-proof.** Impact: two hand-built harnesses in two waves. Fix: a build-tagged, opt-in capture test in adminui and dashboardui (TODO row).
4. **The strict erraudit receipt should keep its sites.** Impact: attribution cost a blame-date sweep. Fix: store the CSV per receipt (TODO row).
5. **A short lint loop for string constants.** `golangci-lint run --default none -E goconst,nolintlint` answers in seconds; worth one line in the AGENTS.md lint row (the v2 binary has no `--disable-all`).
6. **Long sessions should keep a running notes file** outside the compaction transcript. Impact: one lost incident narrative this session. Fix: append to a notes file under the evidence directory at every phase boundary.
7. **`dashboardui/core/events.go` carries two context-loss findings** of the class closed in `handlers_audit.go` today; the same wrap with the page size closes them.

## f) Up to 50 things to get done next (ranked; this thread's tails first)

1. **Rule on the acceptance-baseline gate and the house threshold** (Critical, S, Decision): `-t 5` with 2 accepted groups, or `-t 2` with 129. **→ routed to TODO_LIST P2, the "art-dupl round-3 tails" row**
2. **Push the 22 commits and watch CI** with `.#push-and-watch` (High, S, Release): no dedup work has met CI yet. Owner action, §g2.
3. **Run the chromium battery once on the landed tree** (High, M, Verification): the sort-link template changed after the last run. **→ routed to TODO_LIST P2, the "Browser battery after the 2026-12-28 dedup follow-through" row**
4. **Read the eight preview-accepted test groups in full** (Medium, M, Quality) and give each a one-line verdict or an extraction. **→ routed to TODO_LIST P2, the "read the eight preview-accepted test groups in full" row**
5. **Close the strict erraudit growth** (Medium, S, Quality): identify root's 2 older lines and setup's 1 line, expect TOTAL 461 or lower. **→ routed to TODO_LIST P2, the "keep the site list per receipt" row**
6. **Make the stylesheet rebuild ride every templ-components bump** (Medium, M, Tooling). **→ routed to TODO_LIST P2, the "Make the stylesheet rebuild ride every templ-components bump" row**
7. **Teach the VCS cache check to repair empty skeletons** (Medium, S, Tooling). **→ routed to TODO_LIST P2, the "VCS cache health check: repair empty skeletons" row**
8. **Commit the byte-capture harness** (Medium, M, Tooling). **→ routed to TODO_LIST P2, the "A committed byte-capture harness for templ extractions" row**
9. **One accent-color validator instead of two twins** (Medium, M, Refactor; needs a family train). **→ routed to TODO_LIST P2, the "One accent-color validator, not two" row**
10. **One event-handler skeleton for the user read model** (Medium, M, Refactor). **→ routed to TODO_LIST P2, the "usermgmt in-memory read model" row**
11. **Inject a clock into the lockout fixed-expiry test** (Medium, S, Test stability). **→ routed to TODO_LIST P2, the "Lockout fixed-expiry test" row**
12. **Archive pass over the 28 unarchived reports** (Medium, M, Docs), tail 29 with this report; the cadence gate stays red until then.
13. **Harvest the 13:13 report's three unharvested items** (Medium, S, Docs): the freshness gate follows the newest report and this one now follows mine.
14. **Close the two context-loss findings in `dashboardui/core/events.go`** (Low, S, Quality), same wrap as today.
15. **Retire the vendored adminui popover layer when templ-components PR 101 merges** (Low, S, Cleanup). **→ routed to TODO_LIST P2, the "templ-components popover PR 101" row**
16. **Retire or realign `nix run .#e2e`** (Low, S, Tooling): it fails by design on its own port. **→ routed to TODO_LIST P2, the "Retire or realign the flake app" row**
17. **Name the home of the fleet weak-crypto row** so wave 1's §f34 can carry a routed arrow (Low, S, Docs).
18. **Give the adminui shared fixtures one file** (Low, S, Cleanup): move `serveAs` and `mustUser` beside `coverage_helpers_test.go`.
19. ~~**One lint line in AGENTS.md for the two-linter string-constant loop** (Low, S, Documentation).~~ done — gotcha 90 and its AGENTS.md index row carry the two-linter command (2026-12-28)
20. ~~**Keep a running notes file per long session** (Low, S, Process), outside the compaction transcript.~~ done — the session-start runbook carries the notes-file rule (2026-12-28)
21. **An art-dupl JSON output mode, upstream** (Low, M, Upstream): HTML triage needed a regex parser twice. **→ routed to ROADMAP.md, the "An art-dupl JSON output mode, upstream" row**
22. **Re-check the huma timeout-helper twin** if root exports a context-timeout helper (Low, S, Refactor). **→ routed to ROADMAP.md, the "Look again at the huma timeout-helper twin" row**
23. **Sweep the `internal/hx` micro-clones in the v5 window** (Low, M, Refactor). **→ routed to ROADMAP.md, the "micro-clones when the v5 window opens" row**
24. **Fixture-drift grep, shared nav validation, actor helper, table-driven filter tests** (Low, S to M, Quality): conditional seeds, parked. **→ routed to ROADMAP.md, the "A fixture-drift grep" row**
25. **Settle the cqrs-lint owner-policy red** (Medium, S, Decision): 27 candidates fail `policy_locked_disable` and the whole gate is red. **→ routed to TODO_LIST P2, the "cqrs-lint gate red since the system binary moved to" row**

## g) Three questions I cannot answer myself

1. **Acceptance as a gate.** Do you want `check-dupl-accepted` (a committed group count that reddens on any change) wired into `check-modules` and CI, and at which threshold: the skill's `-t 5` (2 groups today) or the audit's `-t 2` (129)? I tried to decide it twice (wave 1 §g2, §g3) and stopped both times because it is a house-bar decision, not a code fact.
2. **Push.** `master` is 22 commits ahead of `origin/master`: three dedup landings, a stylesheet rebuild, baseline re-pins and five CHANGELOG or ledger edits. I never push unasked. Push now and watch CI, or do you want to review first?
3. **The accent-color twins.** Moving the one validator into templ-components costs a family train across 15 modules. Is that train wanted this week, or do the sibling copies stay until the next train that is happening anyway?
