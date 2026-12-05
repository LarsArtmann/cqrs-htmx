# Status: the wave is landed and pushed, CI on master is red on one untagged feature, three of six mapped reports are annotated, a usage limit cost twelve hours, and a stash pop left open conflict blocks

Scope: this report covers the manager session of 2026-12-04 21:55 CET to 2026-12-05 14:25 CET, started by the owner order "get this all done" and run as a manager over Z.ai subagents (zai/glm-5.3-flash and zai/glm-5.4), one item per prompt, at most four at once, with a hole from about 02:00 to 14:09 in which nothing ran. VERIFIED in this session by my own commands: the git state at 14:20 (HEAD `3a1caf0f`, master equal to `origin/master`, 22 daemon commits since 22:25 the day before, two files that carry unresolved stash-pop conflict blocks since 14:07 and one untracked report, all from another session); the CI run `47517059014` job list and the failed-step logs of its four red jobs; the gates run at 22:20 after the restore (`check-shellcheck.sh` with the 0.12.0 binary, `check-domain-counts.sh`, `check-skill-claims.sh`, `check-skill-snippets.sh`, `check-conflict-markers.sh` and `test-check-readme-unreleased.sh`, all rc 0; `check-go-mod-tidy.sh` 32 of 32 modules, rc 0); the receipts named in a10; the tail and corpus ratchets at 23:40 (green with 17 and 76548) and again at 14:22 (tail red: 18 live reports against 17); the strike counts of the six mapped reports at 14:20 and the bare-row list of the 12-54 report at 14:22 (one bare row, f8). NOT verified, and why: the annotation of the 12-54 report (its agent died on a usage limit, the daemon committed the partial state, no gate ran after it); the benchmark gate and the chromium battery (the one-minute load average was 17 to 78 the whole session, never quiet); `nix run .#check-modules` as one composite; every step of the CI `checks` job after its red route-posture step (about 45 steps were skipped, so ShellCheck, the link check, TODO hygiene, the docs ratchets and the docs-gates battery were not seen on CI for this push); the stashed side of the other session's conflict blocks and the 12 TODO rows added while I was blocked; the receipt artifacts themselves (see d3). HEAD at report time: `3a1caf0f`.

## a) Fully done

| # | What | Evidence |
| --- | --- | --- |
| a1 | Recovery of the stash sweep: seven files restored by exact overwrite from the 19:46 stash entry (six at 21:58, the setup decision guide at 22:03), the two setup README hunks re-applied by an agent at 22:33; every file byte-identical to the stashed copy | `git show <stash>:<path> \| diff - <path>` empty for each file; committed by the daemon in `8dfbf7cf` and `d2070e09` |
| a2 | Landing 5 verified and its two stale spots fixed: `check-todo-hygiene.sh` rc 0, `check-docs-links.sh` rc 0, 87 packet rows with C401 and C402 present; the `round-44` lint sub-row removed (`ebf7b8cd`); 97 packet locators shifted, C101 repointed to the train sequence at TODO_LIST.md line 24 and C202 marked retired (`c6e95f5d`) | my gate runs at 22:20 and 23:30; the agents' reports |
| a3 | Landing 6 completed by two follow-up agents: all ten scratch CHANGELOG bullets are in the root `CHANGELOG.md` (eight in `8dfbf7cf`, two in `d2070e09`) | `grep -ic 'the sync-pull seam' CHANGELOG.md` prints 2 |
| a4 | The 21-05 report corrected in place: scope line, a "Corrected at 22:50 CET" paragraph, rows a2, a4, a8, a9, b1, b2, b3, b5, b7, b8, a new first row d1 with renumbering, section e items 9 and 22, four follow-up trues; manifest paragraphs for it and for the other session's 21-55 report | `check-status-annotations.sh`, `check-status-rows.py`, `check-conflict-markers.sh`, `check-docs-links.sh` all rc 0; the rule F parity scan printed nothing; `3f75484d`, `cc798c00`, `6f4db576` |
| a5 | Tidy gate green: 32 of 32 modules at 22:20 after the other session's `bash scripts/tools/tidy-sweep.sh --fix`; the gate's failure text now names that fixer instead of a bare `go mod tidy` | `check-go-mod-tidy.sh` rc 0; `test-check-go-mod-tidy.sh` rc 0; `check-shellcheck.sh` with the 0.12.0 binary rc 0; `e9d4d2c5` |
| a6 | README dependency table regenerated: the identity-model closure reads 54 where it read `n/a`; the false CHANGELOG sentence trued; the done TODO row removed | `685ad6a2`, `3f75484d`, `cc798c00`; README table identical to the script output |
| a7 | Memory landed: gotchas 77 to 82 in `docs/gotchas.md`; `AGENTS.md` carries 82 traps, index rows 77 to 82, a "Tidy gate" row in the Quick Reference and the lint note for `e2e/server`; the file formatted with the repo formatter on that one path | `189680e9`; all 82 ids present in the index (checked by script) |
| a8 | Five stale TODO line pointers in `docs/proposals/upstream/` repointed (108 to 110, 128 to 129, 49 to the split rows 59 to 62, 55 to 67) | `check-docs-links.sh` rc 0 |
| a9 | Three status reports annotated with the docs-health writer, every hash re-derived with `git log -S` because the verdict maps often cited the first commit that touched a file: the 2026-11-28 09-00 report (92 items, none open, strict and bare-rows clean), the 2026-11-28 14-00 report (95 items, none open, strict and bare-rows clean), the 2026-11-30 07-44 report (91 of 95 items resolved; e5, e9, f41 and f42 left bare on evidence) | the annotators' gate outputs; `e9d4d2c5`, `c8fa32ee` to `8113c8d5`, `12d07b77` |
| a10 | Receipts taken: coverage gate 13 of 15 modules above threshold; adminui test suite under `-race` green in 14.8 s; strict erraudit TOTAL=456 in two runs; hermetic builds of `setup` and `usermgmt` red with the errors named in d1; one stale generated file (`dashboardui/audit_templ.go`) found by `nix run .#gen` and regenerated, dashboardui hermetic tests green after it; `bump-dep.sh --dry-run` green on a clean tree; setup workspace tests green | read by me from the output files at the time; the files are gone (d4) |
| a11 | One false claim in the skill reference fixed: the default rate-limit key extractor of httputil v1.9.1 is `KeyExtractorFromClientIP`, not `KeyExtractorFromRemoteAddr` | `check-skill-claims.sh`, `check-skill-snippets.sh`, `check-readme-splitbrain.sh`, `check-docs-links.sh` all rc 0; `3a1caf0f` |
| a12 | The one rule F finding in the other session's 21-55 report reworded (one word) | parity scan over that file: 0 findings |
| a13 | The whole local history is on origin: master equals `origin/master` at `3a1caf0f`, pushed at about 12:57 CET | `git rev-list --count origin/master..master` prints 0 |

## b) Partially done

| # | What | State |
| --- | --- | --- |
| b1 | Annotation of the six mapped reports | 3 of 6 done (a9); the 2026-11-30 12-54 report is annotated except one row (f8) but unverified, its agent died on the usage limit and the daemon committed the partial state in `3a1caf0f`; the 2026-11-28 19-05 report is untouched (its agent died before the first write); the 2026-11-27 23-08 report was never dispatched |
| b2 | The claims pass over `[Unreleased]` CHANGELOG sections | the agent for the root file (56 bullets) died after reading, no edit; the other ten files not dispatched |
| b3 | Four TODO trues, verified by the agent but not written | the fast pre-push e2e slice sub-row (the script and the playbook exist), the skill-maintenance row tail (three of four open parts are done), the `(row 166)` line reference, the `RequireSession` decision row (decided on 2026-11-28, the home is `setup`) |
| b4 | The pointer fixer | the five upstream drafts are done (a8); four stale arrows in three archived reports remain (16-39 of 2026-11-27, 06-41 of 2026-11-05, 09-38 and 10-32 of 2026-11-06) |
| b5 | Receipts on a quiet machine | benchmark gate and chromium battery not taken (load); every other receipt in a10 |
| b6 | CI on master after the push | e2e, security, `mod-tidy` and every lint job green; `build`, `test`, `module-architecture` and `checks` red on one cause (d1) |

## c) Not started

| # | What |
| --- | --- |
| c1 | Archive round 25: the 09-00 and 14-00 reports are complete and can move |
| c2 | The docs-gates battery on the final tree |
| c3 | Annotators for the 23-08, 05-17, 12-58 and 21-05 reports |
| c4 | `CURRENT_FOCUS.md` rewrite (it still says "As of 2026-12-02" and cites TODO row numbers that moved) |
| c5 | The claims pass over the other ten CHANGELOG files (adminui with 34 bullets and six small ones are mine to do; usermgmt, identity-model and oauth2 belong to the other session) |
| c6 | `.githooks/pre-push` line 67 still tells the committer to run a bare `go mod tidy` |
| c7 | Packet trues: C313 says "no default recorded" for the `RequireSession` decision that is recorded; C331 still describes a squash window that the push closed |
| c8 | The findings agents reported and I only queued: `dashboardui/CHANGELOG.md` has no section for tag `dashboardui/v4.18.1`; the parenthetical on the next line of the skill reference; the false-positive "sweep appears LIVE" warning of `bump-dep.sh`; the setup row of `SKILL.md` line 61; the Dependabot config fixes have no packet or TODO row; a fixed-sleep count that disagrees between two documents (49 and 48 of 50) |
| c9 | The `AGENTS.md` erraudit row: add the 456 receipt |
| c10 | The final composite `nix run .#check-modules`, tidy gate last |

## d) What is broken, and what is fucked up

| # | What | Evidence |
| --- | --- | --- |
| d1 | CI on master is red after the push, on one cause: the OAuth2 role mapper of the other session uses `OAuth2UserInfo.Claims` and `usermgmt.OAuth2RoleMapper`, which the published identity-model and usermgmt pins do not carry (gotcha 30), so `usermgmt` and `setup` cannot build hermetically. Four jobs fail: `build`, `test`, `module-architecture`, and `checks` (the setup route-posture pins). Every later step of `checks` was skipped, so about 45 gates were not run at all. The fix is the tag train (identity-model, then usermgmt, then setup and its consumers) or parking the role-mapper hunks; both are owner decisions | run `47517059014`; `./service_oauth2_extracted.go:394:40: info.Claims undefined`; `./config.go:52:28: undefined: usermgmt.OAuth2RoleMapper` (my hermetic builds at 23:15) |
| d2 | Unresolved stash-pop conflict blocks sit in the shared tree since 14:07:35, two minutes before this session resumed: another session popped its 20:59 stash entry onto a tree that had moved. `docs/guides/setup-vs-hand-wiring.md` carries one block (lines 114 to 125: the HEAD side holds the nine-line paragraph that a1 restored, the stashed side holds nothing); `docs/proposals/2026-12-04_owner-decision-packet.md` carries nine blocks (both sides of equal length: the HEAD side holds the repaired locators and rows C401 and C402, the stashed side is the 20:59 copy). `check-conflict-markers.sh` is red, and the auto-commit daemon cannot commit anything while they sit there (its last commit is 02:08). Not mine, not touched | the gate output at 14:30; `stat` on both files |
| d3 | Twelve hours lost: at about 02:00 all four running agents died on the z.ai five-hour usage limit (reset 09:52:49), the limit is plan-wide (flash and glm-5.4 died together), and nothing resumed them until the owner wrote "resume" at 14:09 | four failure reports with the same text; `agent_status` shows the last one failed 12 hours before |
| d4 | Every receipt, snapshot and helper of this session lived under `/tmp/cqrs-plan/` and was wiped in those twelve hours: the coverage, erraudit, race and hermetic-build outputs, the pre-annotation copies, the shellcheck 0.12.0 binary, the ledger of the last two hours. Only the six verdict maps, the annotation task text and the ledger as of 00:36 survived, because I had copied them to `~/.cache/cqrs-plan-2026-12-04-backup/2310/` at 23:10. The numbers in a10 cannot be re-read. Since 14:17 `/tmp/cqrs-plan` is a symlink into `~/.cache/cqrs-plan` | `ls /tmp/cqrs-plan` failed at 14:14 |
| d5 | The docs/status tail ratchet is red locally: 18 live reports against `TAIL_BASELINE` 17, because the other session's untracked 19-49 report sits in the directory; this report makes it 19 | `check-docs-tail-budget.sh --ratchet` at 14:22 |
| d6 | Files of the other session are still only in the 19:46 stash entry: `setup/oauth2_role_mapper_test.go`, the `OAuth2RoleMapper` row of the setup README, the role section of the usermgmt README; none is in the tree or on origin. That session popped its 20:59 entry but not this one | `ls`, `grep -c OAuth2RoleMapper` prints 0 for both READMEs, `git stash list` |
| d7 | 22 daemon commits with heuristic messages and mixed content (restore, annotation, memory, another session's edits) are on origin; squashing them now means a history rewrite | `git log 8dfbf7cf^..3a1caf0f` |
| d8 | The 12-54 report carries an annotation on origin that no gate has seen | `bare-rows` lists one row (f8); `check-rows` not run |
| d9 | TODO_LIST.md grew from 141 to 153 open rows while I was blocked; I have not read the 12 new rows | row count at 14:20 |

## e) What I forgot, what I could have done better, what we should improve

**What I forgot.**

1. **The scratch rule I wrote myself.** The 21-05 report says plan artifacts belong under `~/.cache`, and I still kept the maps, the receipts and the snapshots in `/tmp`; one copy at 23:10 saved the maps and nothing else (d4).
2. **No resume path for a usage-limit kill.** I ended my turn with four agents running; when the limit killed them, nothing woke me for twelve hours (d3).
3. **Receipts were read, not written.** I never copied a receipt into a durable file while it was fresh, so a10 is a memory, not an artifact.
4. **Agent findings were queued, not dispatched.** The reports of six agents carried about twelve true defects in other files; I dispatched two fixes and listed the rest (c8).
5. **The push consequence was foreseeable and I did not say it plainly.** The hermetic reds were in the 21-05 report; I never wrote "a push before the train turns four CI jobs red".

**What I could have done better.**

6. **Four heavy agents on one quota.** Two annotators, a claims pass and a TODO pass, all on glm-5.4 or flash of one plan, exhausted the five-hour window in about three hours; two at a time would have survived the night.
7. **The annotator cost.** Each report took about 90 minutes on glm-5.4, mostly because the maps cited wrong hashes; a phase-1 rule ("cite the landing commit, found with `git log -S`") would have cut that in half.
8. **Manager-made edits were not logged.** I ran the restores, three packet re-shifts, the upstream pointer fixes and the rule F reword myself and recorded only some of them in the ledger.
9. **Bookkeeping was left to the end again.** The tail and corpus baselines went green at 23:40 and red again by 14:22 without me noticing.

**What we should improve.**

10. **A wake-up on agent death.** The harness must wake the manager when every running agent has failed, or a route with reserved quota must carry the heavy agents.
11. **CI must not hide gates behind one red gate.** The `checks` job skipped about 45 steps behind the route-posture step; run every step and aggregate at the end, or split the job.
12. **Catch an untagged symbol before master.** The pre-push hook runs release-train and the tidy gate; add a hermetic build of the modules a push touches.
13. **Plan artifacts under `~/.cache` from the first minute**, with a receipt file written as each receipt lands.
14. **Verdict maps cite landing commits**, never the first commit that touched a file.
15. **Packet and TODO locators by row title**, not by line number: three TODO deletions tonight each broke about 100 packet locators.
16. **`bump-dep.sh` LIVE probe excludes its own process tree** (the caller's wrapper shell matched twice).
17. **A missing CHANGELOG section fails a gate**: tag `dashboardui/v4.18.1` has none.

## f) Up to 50 things we should get done next

| # | Task | Why / done-when |
| --- | --- | --- |
| f1 | `[P0]` Make CI on master green: run the tag train (identity-model, then usermgmt, then setup and its consumers) or park the role-mapper hunks | `build`, `test`, `module-architecture` and `checks` green on a push |
| f2 | `[P0]` After f1, read the whole `checks` job on CI: about 45 steps never ran for this push | every gate seen once on the pushed tree |
| f3 | `[P0]` Resume the four dead agents in place: finish and verify the 12-54 annotation (row f8), annotate the 19-05 report, the root CHANGELOG claims pass, the four TODO trues | four reports, every gate rc 0 |
| f4 | `[P0]` Resolve the stash-pop conflict blocks in the setup decision guide (one block) and the owner decision packet (nine blocks): keep the HEAD side of every block, then confirm nothing of the stashed side is newer | `check-conflict-markers.sh` rc 0; the daemon commits again |
| f5 | `[P0]` Bookkeeping for the two new reports (the 19-49 report of the other session and this one): tail baseline or archive, corpus baseline, manifest paragraphs | both ratchets rc 0 |
| f6 | `[P0]` Archive round 25 with `nix run .#archive-status` (dry run, then apply) for the 09-00 and 14-00 reports | tail below its baseline |
| f7 | `[P0]` True packet C313 and C331 | both rows state the recorded facts |
| f8 | `[P0]` `.githooks/pre-push`: name `tidy-sweep.sh --fix` in the failure text | shellcheck rc 0 |
| f9 | `[P0]` `AGENTS.md` erraudit row: the 456 receipt, reproduced twice | the row carries the date |
| f10 | `[P0]` `CURRENT_FOCUS.md` rewrite | no stale row numbers, current "done when" line |
| f11 | `[P0]` Annotate the 23-08, 05-17, 12-58 and 21-05 reports | every live report from this plan carries verdicts |
| f12 | `[P1]` Claims pass over `[Unreleased]`: root (56 bullets), adminui (34), legalparty-model, dashboardui, datastar, totp, systemadapter, loginpage | every bullet names symbols that exist at HEAD |
| f13 | `[P1]` Pointer fixer, remainder: four stale arrows in three archived reports | the arrows name current rows |
| f14 | `[P1]` The queued findings of c8, one item each | each fixed or rowed |
| f15 | `[P1]` Receipts on a quiet machine (one-minute load under 20): benchmark gate first, then the chromium battery with its ran-count gate | a receipt file under `~/.cache` |
| f16 | `[P1]` Final `nix run .#check-modules` end to end; tidy gate last | rc 0, or every red named |
| f17 | `[P1]` Fetch the CI-pinned shellcheck 0.12.0 binary again for local gate parity | `check-shellcheck.sh` runs with `SHELLCHECK_BIN` |
| f18 | `[P1]` CI: run every step of the `checks` job and aggregate the result at the end | one red gate hides no other |
| f19 | `[P1]` Pre-push hook: hermetic build of the modules a push touches | an untagged symbol cannot reach master |
| f20 | `[P1]` Packet locators: replace `TODO_LIST.md:NNN` by row-title anchors | a TODO deletion breaks no locator |
| f21 | `[P1]` TODO cross references by row title | no "(row NNN)" left |
| f22 | `[P1]` Owner: the open packet rows, among them C401 (setup owning the App) and C402 (the sync-pull filter mandate) | answers in the packet |
| f23 | `[P1]` Owner: accept the 22 heuristic commits on origin or rewrite before the train | a decision recorded in the packet |
| f24 | `[P1]` Owner: the dashboardui `/-/` route-prefix decision | an answer cell |
| f25 | `[P1]` `bump-dep.sh`: exclude its own process tree from the LIVE probe; row the false positive | a self-test case |
| f26 | `[P1]` `dashboardui/CHANGELOG.md`: add the section for tag `dashboardui/v4.18.1` from the commits of that tag | the tag has a section |
| f27 | `[P1]` The four open items of the 07-44 report (e5, e9, f41, f42): route or close them | zero bare rows, or archivable |
| f28 | `[P1]` The archived 2026-11-27 16-39 report: 17 bare table rows and 10 bare prose items although archived | annotated, or moved back |
| f29 | `[P1]` Provider lessons into the crush-config lessons (commit by the owner): the z.ai limit is plan-wide across flash and glm-5.4, four heavy agents exhaust it in about three hours, an in-place resume keeps the session | a committed lesson |
| f30 | `[P1]` Daemon hardening in the daemon's repo (edit-proof commit run; a 4.5-hour pause without a signal) | a proposal draft |
| f31 | `[P1]` `check-domain-counts.sh` gates the aggregate sub-counts (15, 3, 7, 3, 5) | a "User (19)" row fails |
| f32 | `[P1]` A published `n/a` cell fails the README dependency-table comparison | a self-test case |
| f33 | `[P1]` Dependabot config fixes of the hygiene memo, section 6 (reachable path replaces, the bun ecosystem for e2e) | updater runs green |
| f34 | `[P2]` Recount the chromium battery on its next quiet run; true the "104 chromium tests" sentence in `AGENTS.md` against the TODO row's 127 | one number in both places |
| f35 | `[P2]` ROADMAP rows behind the owner decisions | one bullet per decided row |
| f36 | `[P2]` Confirm the cross-repo rows of landing 5 carry their `(repo: ...)` tags | rows tagged |
| f37 | `[P2]` Annotate the seven older live reports without maps (2026-11-27 06-04, 2026-11-30 12-51, 2026-12-02 05-12 and 10-21, 2026-12-03 13-54, 18-28, 21-32) | the live tail shrinks by archiving |
| f38 | `[P2]` A receipts file written as each receipt lands, under `~/.cache` or in the repo | no receipt exists only in a context |
| f39 | `[P2]` A private worktree per session (packet C331 family) | two sessions, one repo, zero mixed commits |
| f40 | `[P3]` A sweep detector in the manager loop (stash list and status diff after every report) | a sweep is noticed within one report |
| f41 | `[P3]` A receipts load check in the flake apps that refuses to benchmark above a named load | the gate refuses with a message |
| f42 | `[P3]` Reshape the `docs/status` ledger into one table row per pass | the README manifest is a table |

## g) Questions I cannot answer myself

| # | Question |
| --- | --- |
| g1 | CI on master is red on one cause (d1). Do you want the tag train now (identity-model, then usermgmt, then setup and its consumers), or should the role-mapper hunks be parked out of `usermgmt` and `setup` until the train? Tags are yours, and I cannot tell whether the role mapper is finished: its setup test file and README row are still only in the 19:46 stash entry (d6). |
| g2 | The z.ai five-hour limit is plan-wide and killed every agent at once. When Z.ai is limited again, may I run the remaining heavy agents (annotators, the claims pass) on a route outside Z.ai, or must I stop and wait for the reset? |
| g3 | The owner decision packet and the setup decision guide carry nine and one unresolved stash-pop conflict blocks from another session (d2), and the auto-commit daemon is blocked on them. May I resolve them by keeping the HEAD side of every block (the side with the repaired locators, rows C401 and C402, and the restored guide paragraph), or is that session still merging them? I cannot tell whether that session is active. |
