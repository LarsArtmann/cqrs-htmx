# Status: The afternoon wave M landed and was verified, the tidy drift is fixed in 19 modules, receipts are blocked by a saturated box, two model routes hit limits, and another session works in the same tree

Scope: this report covers the manager session of 2026-12-04 15:10 to 21:05 CET, resumed after the 12-58 report, run as manager over subagents. VERIFIED in this session by my own commands: the git state at 21:03 (HEAD `f5e7afa1`, 39 commits ahead of `origin/master`, the tree read clean at 21:03, which was the symptom of the two stash sweeps in d1, not a healthy state; at 22:35 HEAD is `d2070e09`, 42 commits ahead, tree clean after the daemon's three commits) and the commit list since 12:58; the shape of every read-only sweep output under `/tmp/cqrs-plan/t11/`; `bash scripts/checks/check-domain-counts.sh` (rc 0), `check-conflict-markers.sh` (rc 0), `check-shellcheck.sh` with the CI-pinned 0.12.0 binary (rc 1 before the fix, rc 0 after); the self-tests `test-preflight-tree-check.sh`, `test-check-domain-counts.sh`, `test-check-readme-unreleased.sh`, `test-check-features-claims.sh`, `test-dep-footprint.sh` and `test-archive-status.sh` (all rc 0); `check-skill-claims.sh`, `check-skill-snippets.sh`, `check-readme-splitbrain.sh` and `check-docs-links.sh` (all rc 0); `golangci-lint config verify` and `golangci-lint run ./...` in `e2e/server` (rc 0, 0 issues, version 2.15.0), `actionlint` (rc 0) and the YAML load of `ci.yml`; hermetic `go build`, `go list -m all` and `go mod tidy -diff` in `identity-model`; the hermetic `go build` of `setup` (rc 1, cause named in d2); `check-go-mod-tidy.sh` (rc 1, 22 of 32 modules before the fix; the re-run at report time is recorded in b5); `df -h /mnt/buildcache` and `uptime` (one-minute load average 105 at 18:10, 167 at 20:15, 153 at 21:03). NOT verified, and why: `nix run .#check-modules` as one composite, the coverage gate, the strict erraudit total, the benchmark gate, the adminui `-race` suite and the chromium battery were not run, because the box ran at a load average above 100 all evening and a benchmark or a browser battery under that load proves nothing; the generated templ code was not regenerated after a formatter pass touched `dashboardui/audit.templ`; CI on origin was not exercised, because nothing was pushed; landing 5 reported at about 21:40 and is verified (b1); landing 6 applied its guide section and eight Housekeeping bullets, then died on the z.ai usage limit at about 21:50 (b2); the docs-gates battery was last run at 14:30 (only `audit-all` red); the OAuth2 role-mapper work of the other session was seen only through its side effects and never reviewed. Where an agent's command was not re-run by me, the row says so. HEAD at report time: `f5e7afa1`.

**Corrected at 22:50 CET.** The first version of this report (written 21:05, committed by the daemon as `8dfbf7cf`) described the tree as clean and the wave-M edits as present; both were symptoms of the two stash sweeps in d1, found at 21:22. Rows a2, a4, a8, a9, b1, b2, b3, b5, b7, b8, the scope line and section d were trued to the tree at 22:50.

## a) Fully done

| # | What | Evidence |
| --- | --- | --- |
| a1 | The three read-only re-checks step 1 needed: the route-arrow sweep, the design and owner items of the 07-44 report, the rowless open items of the other five maps | manager-read outputs: `/tmp/cqrs-plan/t11/arrows.tsv`, `map-routes.tsv` and `titles-retired.tsv` (41 arrow hits classified: 28 ok, 1 gone, 1 split, 2 mixed, 9 prose; 28 routed targets: 16 ok, 9 gone-done, 3 split), `0744.recheck-a.tsv` (26 items: 9 TODO rows, 3 owner rows, 4 items for the not-wired list, 7 wave-M skips, 3 owner-gated items folded into the 3 rows), `five.recheck.tsv` (22 items: 8 receipts, 5 rows, 1 routed, 5 wave-M, 2 annotation-pass, 1 already true) |
| a2 | Eight setup sync-pull truths (07-44 items f10, f24, f32, f33, f43, f13 with b3 and e7, f11 with b2, f12 with b2): a rejection test for a non-journal store, the rename to `newBundleServer`, the `Mount` doc-comment block of opt-in mounts, the README pointer line, the scripts-default rationale, a self-contained `maySee` fence, a SKILL.md subsection, two guide paragraphs | gustav's report; re-run by me: `rg -c newMachineBundle setup/` prints nothing, the new test file exists, four skill and link gates rc 0; swept out of the tree by the 19:46 stash and restored by exact overwrite from the stash entry at 21:58 (the two README hunks at 22:33), committed by the daemon as `8dfbf7cf` and `d2070e09` |
| a3 | Preflight parked-branch probe (warn-only) with self-test case F7; `check-domain-counts.sh` gates two more total-count shapes with two planted-drift cases (10 cases); the runbook line "Hermetic before trusting a workspace run" | hugo's report; re-run by me: both self-tests rc 0, the gate rc 0 on the real tree |
| a4 | `docs/guides/event-catalog-guide.md` trued to 33 events and 27 commands (15 User, 3 Membership, 7 Tenant, 3 Bot, 5 Auth) | ivan's report plus fix-forward A; the count 15 re-derived by me from `usermgmt/es_event_catalog.go`; the count fix was swept at 19:46 and restored at 21:58 (`8dfbf7cf`) |
| a5 | The five failed Dependabot updater runs of 2026-11-29 triaged as config-class (four unreachable path replaces, one npm-versus-bun ecosystem) and written as section 6 of the host and fleet hygiene memo | ivan's report (Actions logs read with `gh run view`); not re-read by me |
| a6 | `dashboardui/README.md` configuration table: 11 rows became 14 (`SSEHeartbeatInterval`, `SSEMaxReplay`, `NonceFunc`), every stated default checked against the code | julia's report; not re-checked by me |
| a7 | `e2e/server` joins the lint gate: a hermetic `e2e/server/.golangci.yml`, the CI lint matrix leg, automatic pickup by `check-lint-sweep` | kevin's report; re-run by me: config verify rc 0, 0 issues, YAML loads, actionlint rc 0 |
| a8 | Three defects found by manager verification and fixed: the guide's User count (19 became 15), the same slip in a prepared CHANGELOG bullet, and a ShellCheck SC2016 finding that a 15:10 shellcheck pass had introduced in `check-readme-unreleased.sh` | fix-forward A's report; the finding reproduced by me before the fix (`check-shellcheck.sh` rc 1 with that single finding); the guide line and the ShellCheck fix were swept at 19:46 and restored at 21:58 (`8dfbf7cf`); `check-shellcheck.sh` with the 0.12.0 binary rc 0 again at 22:20 |
| a9 | `go mod tidy` in 19 modules (go.sum only, no go.mod change, removals of module-graph lines that hermetic runs had added); build and vet rc 0 in all 14 instructed modules | fix-forward A's report; `check-go-mod-tidy.sh` was then red for exactly `setup`, `usermgmt` and `identity-model` until the other session ran `bash scripts/tools/tidy-sweep.sh --fix` at about 21:12 (22 go.sum files, +4 and -391); manager re-run at 22:20: 32 of 32 modules tidy-clean, rc 0; committed by the daemon as `8dfbf7cf` |
| a10 | In-place resume of failed subagents proven four times: gustav and hugo after the z.ai five-hour limit, landing 5 and landing 6 after the synthetic route's limit; each kept its session, landing 5 finished from where it stopped, landing 6 ran until the z.ai limit at about 21:50 (b2) | their reports; the first resume attempt on `hyper` failed for lack of credits |
| a11 | The side effects of the daemon's 16:06 commit diagnosed, and nothing of anyone's reverted: a tree-wide formatter pass over 27 files, shellcheck rewrites in four gate scripts, a ten-minute `bare = true` flip in `.git/config` (15:54:45 to 16:04:54), three waves under one message | `.git/config` read at 15:58 and 16:08, `git worktree list`, the stat and message of `aef21302`; the four touched gate self-tests re-run rc 0 |

## b) Partially done

| # | What | State |
| --- | --- | --- |
| b1 | Landing 5 (the TODO lander merged with the packet lander): about 12 new rows, retiring closed rows, two new owner rows, the squash fold into C331, about 45 stale `TODO NNN` locators, a truth pass over packet sections 1 to 5 | DONE at about 21:40 and verified: 11 new TODO rows, the row "Lint e2e/server." retired, packet rows C401 and C402 added, C331 extended with the squash question, 78 locators repaired; its edits were swept at 20:59 and re-applied by the agent; manager verification at 22:40: `check-todo-hygiene.sh` rc 0, `check-docs-links.sh` rc 0, 142 open TODO rows, 87 packet rows; committed as `8dfbf7cf`. Two stale spots it left were fixed forward: the `round-44` sub-row at TODO_LIST.md line 98 (removed, `ebf7b8cd`) and the C101 locators (repointed) |
| b2 | Landing 6 (the "deliberately not wired" list merged with the CHANGELOG lander): six items for `docs/guides/setup-vs-hand-wiring.md`, about nine Housekeeping bullets for the root `CHANGELOG.md` | DONE by two agents: the guide's sixth truth (section 6) and eight Housekeeping bullets are in the tree (`8dfbf7cf`); the first agent died on the z.ai five-hour usage limit at about 21:50 (reset 04:51:08) before landing two bullets, and a replacement landed those two at 22:30 (`d2070e09`); manager verification: `check-readme-unreleased.sh` rc 0, `check-conflict-markers.sh` rc 0 |
| b3 | Root README dependency table regenerated on 2026-12-04 (adminui 234, loginpage 234, usermgmt 232), but the identity-model closure cell reads `n/a` where it read 51 | DONE: the cause was a missing go.sum entry, repaired by the other session's hermetic tidy sweep at about 21:12; the table was regenerated at 22:50 CET and the identity-model closure reads 54 (the morning value was 51, the first generation of the day printed `n/a`); committed by the daemon as `685ad6a2` |
| b4 | T11 phase 2: all six maps are re-checked (552 items in phase 1, 48 rowless items re-verified today) and every wave-M item they point at has landed; the annotators are not dispatched | `/tmp/cqrs-plan/t11/` |
| b5 | Tidy gate: 32 of 32 modules tidy-clean at 22:20, after the other session's `bash scripts/tools/tidy-sweep.sh --fix` at about 21:12; committed by the daemon as `8dfbf7cf` | manager run of `bash scripts/checks/check-go-mod-tidy.sh` at 22:20, rc 0 (`/tmp/cqrs-plan/pm/tidy-2220.out`) |
| b6 | Memory: the lessons are collected in the manager ledger; the draft scout failed twice on a rate limit and was not resumed | `/tmp/cqrs-plan/pm/ledger-pm.md` |
| b7 | The owner packet has 87 rows; landing 5 added C401 (setup owning the App) and C402 (the sync-pull filter mandate) and extended C331 with the squash question; its train-table bullet counts are stale (the root gained ten Housekeeping bullets today, usermgmt and identity-model gain the role mapper) | committed as `8dfbf7cf`; its TODO_LIST line locators are being repointed after a second renumbering at 22:35 |
| b8 | Scratch CHANGELOG bullets for the whole wave exist in six files and are all applied now: eight by landing 6 (`8dfbf7cf`), two by a replacement agent (`d2070e09`), ten of ten | `/tmp/cqrs-plan/land2/` |

## c) Not started

| # | What |
| --- | --- |
| c1 | Receipts: the benchmark gate, the coverage gate, the strict erraudit total, adminui `-race`, the chromium battery with its ran-count gate, a `bump-dep --dry-run` exercise |
| c2 | The templ regeneration check after the formatter pass on `dashboardui/audit.templ` |
| c3 | Annotators for the six mapped reports, the stale 05-17 report, the 12-58 report and this report |
| c4 | The pointer fixer: one gone and one split archived arrow, two mixed batches, the `TODO_LIST.md` line pointers in `docs/proposals/upstream/` (lines 108, 128, 49 and 55 of the old file) |
| c5 | Archive round 25, the docs-gates battery, the audit-all figure, lowering the tail baseline |
| c6 | The `[Unreleased]` wording and claims pass |
| c7 | The memory lander: `AGENTS.md`, `docs/gotchas.md` and a `CURRENT_FOCUS.md` rewrite (it still says "As of 2026-12-02") |
| c8 | The final composite `nix run .#check-modules` on the final tree, tidy gate last |
| c9 | Annotating the 31 section-f items of the 12-58 report |
| c10 | The owner-gated ROADMAP rows |

## d) What is broken, and what is fucked up

| # | What | Evidence |
| --- | --- | --- |
| d1 | Another session's Git Town runs swept every uncommitted edit out of the shared tree twice: `git stash` entries named `On master: Git Town WIP` were created at 19:46:34 and 20:59:10, each with a `reset: moving to HEAD` in the reflog, and neither was popped. The first (`stash@{1}`, 35 files) took this session's uncommitted wave-M work (the sync-pull truths of a2, the guide count and the ShellCheck fix of a8, 19 tidy go.sum files) plus the other session's own role-mapper files; the second (`stash@{0}`, 4 files) took the edits of landing 5 and landing 6 up to 20:59. I noticed at 21:22, 96 minutes after the first sweep, because I verified per report and never looked at the stash list. Recovery: both entries and the tracked diff saved as patches under `~/.cache/cqrs-plan-2026-12-04-backup/2125-stash-sweep/`; six files restored by exact overwrite at 21:58 (byte-identical to the stashed copies), the guide at 22:03, the two setup README hunks at 22:33; everything committed by the daemon between 22:25 and 22:33. Still only in the stashes, not this session's files, not restored: the other session's `setup/oauth2_role_mapper_test.go`, its `usermgmt/README.md` role section, two usermgmt test files and a service file, three CHANGELOG edits and its 19-49 decision doc. Nobody may drop the two stash entries | `git stash list`, `git reflog`, the backup directory, `git status --short` at 21:31 and at 22:35 |
| d2 | `setup` does not build hermetically: `./config.go:52:28: undefined: usermgmt.OAuth2RoleMapper` and `./setup.go:237:3: unknown field OAuth2RoleMapper`; per gustav's report `usermgmt` also fails hermetically on `info.Claims undefined`. Cause: another session's OAuth2 role mapper references symbols that the published `usermgmt v4.21.1` and its identity-model pin do not carry (the root-tag-gap trap, gotcha 30); workspace mode hides it. Train order consequence: identity-model, then usermgmt, then setup. Not mine, not fixed | my hermetic build at 16:55; `setup/config.go` line 52 |
| d3 | The auto-commit daemon's LLM commit run edits the tree: it reformatted 27 files, rewrote four gate scripts (one new ShellCheck finding), set `core.bare` to true for ten minutes so every `git status` in the checkout failed, and committed three waves under one message (`aef21302`), including other agents' half-finished edits. Its prompt says "commit only" | a11 |
| d4 | CI's `mod-tidy` job would have been red on 22 of 32 modules this afternoon; fixed at about 21:12 by the other session's tidy sweep, green at 22:20, committed as `8dfbf7cf` | `check-go-mod-tidy.sh` rc 1 at 16:40 and at 18:03; rc 0, 32 of 32, at 22:20 |
| d5 | The cheap subagent routes are exhausted or unusable: z.ai flash hit its five-hour usage limit at 16:14 (hard reset 23:42:38; it answered a probe again at 20:20), `hyper` has no credits, `gemini` prepayment is depleted, `huggingface` has no credits, and the `synthetic` route hit its subscription rate limit at 18:12 and at 20:17 and needed about 80 minutes per resumed agent; z.ai flash hit the limit again at about 21:50 (reset 04:51:08), and both z.ai flash and z.ai glm-5.4 answered probes again at 21:58 | five probe agents and their error texts |
| d6 | The box is saturated by the fleet: one-minute load average 105, 167 and 153 on 32 cores between 18:10 and 21:03; the build cache disk was 100 percent full at 18:10 and 73 percent at 20:15 without my action; 31, 21 and 32 at 21:55; 48, 42 and 47 at 22:35 | `uptime`, `df -h /mnt/buildcache`; receipts therefore not taken |
| d7 | `origin/master` is 39 commits behind local at 21:03 and 42 at 22:35 and red on `b6d98172`; every cause is fixed locally, nothing pushed | `git rev-list --count origin/master..HEAD` |
| d8 | Local master history mixes waves under daemon messages (`aef21302` and the heuristic commits); squashing is an owner call (packet C331) | `git log` |
| d9 | The 05-17 report is stale (it still says the work is uncommitted and the session waits) and sits in the live tail; with this report and the other session's 21-55 report (both committed in `8dfbf7cf`) the tail holds 17 reports against an absolute budget of 3 | `ls docs/status/*.md` |
| d10 | Every plan artifact of this session is volatile: maps, ledgers, drafts, handover and gate outputs live under `/tmp/cqrs-plan/`; since 21:28 the backups of this session live under `~/.cache/cqrs-plan-2026-12-04-backup/` | a reboot loses the 552 phase-1 verdicts |
| d11 | Agents ended the day in a failed state and were replaced rather than resumed: the three probes, the memory scout, and from the morning domina-harvest-sweep-2, akiko-owner-decision-collect, amy-landing4-docs and massimo-lint-config-go-floor, and landing 6 died on the usage limit at about 21:50 and was replaced by two follow-up agents | agent list |

## e) What I forgot, what I could have done better, what we should improve

**What I forgot.**

1. **Resuming in place.** Four morning failures were replaced by fresh agents that re-read and re-did work; the first in-place resume happened at 16:20, and it works (a10).
2. **Asking before guessing.** I misattributed the OAuth2 role-mapper work for almost an hour (first a "foreign actor", then a guess that it was my agent gustav's item) instead of asking that agent directly at 15:25; the plain answer, "not mine", arrived at 17:57.
3. **The tidy gate was not on my verification list for wave M**, although hermetic runs were that wave's main activity. julia's `n/a` cell at 15:49 was the first signal; I measured the gate at 16:40 and fixed it at 18:08.
4. **No agent prompt said that a hermetic `go list -m all`, `go doc` or golangci run adds go.sum lines that tidy removes**, so nobody finished with the tidy gate.
5. **A fallback route probed with one one-word request.** I dispatched three agents at once onto the synthetic route; all three died on its subscription rate limit within minutes.
6. **The memory scout was never resumed** after its second failure.
7. **The generated templ code was not checked** after the formatter touched `dashboardui/audit.templ`.
8. **The plan's scratch lives in `/tmp`** (d10).
9. **Uncommitted work in a shared tree had no backup.** My agents' landed work sat uncommitted for over three hours while another session ran Git Town in the same checkout, and I noticed the first sweep 96 minutes late because no step of my loop looks at the stash list or the reflog; since 21:28 the backups live under `~/.cache`.

**What I could have done better.**

10. **Verification cadence.** Manager verification caught three real defects (a8), but two of them sat in the tree for two to three hours because I verified per wave rather than per report on a slow route.
11. **Lander shape.** The TODO lander and the packet lander were separate steps until the route slowed down; merged from the start they would have saved one wave.
12. **Parallelism against a shared quota.** Eight parallel flash agents at 14:35 helped burn the five-hour quota by 16:14.
13. **Escalation.** When the daemon's commit run flipped `core.bare` and reformatted the tree I recorded it and mentioned it in passing, without a written incident note, although the same run committed other people's half-finished edits.
14. **"Quiescent" was never defined.** I planned receipts for a quiescent tree and never set a load criterion; by the time I looked, the box had been above 100 for hours.

**What we should improve.**

15. **A provider ladder with a throughput probe** (not a one-word probe) before every wave, and at most two agents on a subscription route at once.
16. **A private worktree per session** (packet C331): the owner's parallel session shares this working tree, and every sweep of the tree mixes two sessions' edits.
17. **An edit-proof daemon commit run**: no formatter, no shellcheck rewrites, no `git config`, enforced by its harness rather than by its prompt.
18. **Two small gates**: `check-domain-counts.sh` should gate the aggregate sub-counts too, and a published `n/a` cell in the README dependency table should fail the table comparison.
19. **A receipts load check with a hard number** (for example a one-minute load under 20) and a scheduled quiet window, instead of attempting a benchmark under load.
20. **Plan artifacts under `~/.cache`**, never `/tmp`.
21. **A wave's definition of done** includes the tidy gate, the gate self-tests and a ShellCheck run with the CI-pinned binary.
22. **A sweep detector in the manager loop:** after every agent report, compare the stash list and the working-tree status with the previous snapshot, and restore from a stash entry by exact overwrite, never by a stash pop, in a tree that two sessions share.

## f) Up to 50 things we should get done next

| # | Task | Why / done-when |
| --- | --- | --- |
| f1 | `[P0]` Let landing 5 and landing 6 report, then verify them: `check-todo-hygiene.sh` rc 0, `check-docs-links.sh` rc 0, five repaired packet locators spot-checked, the Housekeeping bullets counted, the not-wired list read | both reports read, every gate rc 0, defects fixed forward |
| f2 | `[P0]` Resume the memory scout on z.ai flash and keep its drafts for the lander in f11 | drafts under `/tmp/cqrs-plan/s8/` |
| f3 | `[P0]` Tidy `setup`, `usermgmt` and `identity-model` once the other session is quiet, re-run `bash scripts/checks/check-go-mod-tidy.sh`, then regenerate the README dependency table so the identity-model closure is a number again | gate rc 0, no `n/a` cell |
| f4 | `[P0]` Make `setup` build hermetically again: tag identity-model and usermgmt and bump the setup pin, or park the role-mapper hunks out of setup until that train | `cd setup && GOWORK=off GOEXPERIMENT=jsonv2 go build ./...` rc 0 |
| f5 | `[P0]` Regenerate the templ code on the quiescent tree with `nix run .#gen` and report whether any `_templ.go` changes after the formatter pass on `dashboardui/audit.templ` | a regeneration receipt, goldens green |
| f6 | `[P0]` Take the receipts on a quiet box (one-minute load under 20): benchmark gate first, coverage gate, strict erraudit total, adminui `-race`, the chromium battery with its ran-count gate, a `bump-dep --dry-run` exercise | a receipt file with rc per item and the HEAD it ran on |
| f7 | `[P0]` T11 phase 2: one annotator per mapped report, plus the 05-17, 12-58 and 21-05 reports, re-verifying every verdict at write time | `check-rows --strict`, `bare-rows`, `check-status-rows.py` and `check-status-annotations.sh` green on each file |
| f8 | `[P0]` Pointer fixer: the gone and split archived arrows and two mixed batches, the four stale `TODO_LIST.md` line pointers in `docs/proposals/upstream/` | `check-docs-links.sh` rc 0, the arrows name current rows |
| f9 | `[P0]` Archive round 25 with `nix run .#archive-status` (dry run, then apply), lower `docs/status/TAIL_BASELINE`, run the docs-gates battery and record the audit-all figure | tail at or below 15, battery output saved |
| f10 | `[P0]` The `[Unreleased]` wording and claims pass: two read-only readers, then one writer | every bullet names symbols that exist at HEAD |
| f11 | `[P0]` Memory lander: `AGENTS.md` (Quick Reference truths, the daemon paragraph, the tidy-last rule), `docs/gotchas.md` (daemon bare flip, tidy drift, parked branch, build cache cycle, dead subagent) and a `CURRENT_FOCUS.md` rewrite | gates green, no em dash, index table consistent |
| f12 | `[P0]` `nix run .#check-modules` end to end on the final tree, tidy gate as the last code-touching step | rc 0, or every red named with its cause |
| f13 | `[P1]` Owner: decide the push (question g1) and run `nix run .#push-and-watch` | origin green on a HEAD that holds every fix |
| f14 | `[P1]` Owner: squash or not for the daemon-heuristic commits (C331) | an answer cell in the packet |
| f15 | `[P1]` Owner: the dashboardui `/-/` route-prefix decision (v5.0.0, v4.19.0 with a migration note, or deferred) | an answer cell in the packet |
| f16 | `[P1]` Owner: the two new packet rows (setup owning the App, the sync-pull filter mandate) and the rest of the open rows | answers in the packet |
| f17 | `[P1]` Tag train in the recorded order, now with identity-model before usermgmt before setup | six `verify-tag` dry runs green on a committed tree |
| f18 | `[P1]` Daemon hardening in the pma repo: an edit-proof commit run and an explanation of the 2026-11-30 84-minute gap | a proposal draft, then the owner's filing |
| f19 | `[P1]` Write the provider ladder and its failure modes into the crush-config lessons (the flash five-hour limit, the synthetic subscription limit, three providers without credits, in-place resume keeps the session) | a committed lesson in that repo |
| f20 | `[P1]` Harden `check-domain-counts.sh` with the aggregate sub-counts (15, 3, 7, 3, 5) and a planted-drift case | a "User (19)" row fails the gate |
| f21 | `[P1]` Make a published `n/a` cell fail the README dependency-table comparison | a self-test case |
| f22 | `[P1]` Move the plan's scratch (maps, ledgers, handover, drafts) out of `/tmp` into a durable cache path, or commit what matters | a path that survives a reboot |
| f23 | `[P2]` Confirm the adminui row of the README dependency table (the daemon's commit message claimed it was dropped; julia's report says 234) | the row is present |
| f24 | `[P2]` Supersede the stale 05-17 report through the archive tool | it leaves the live tail |
| f25 | `[P2]` ROADMAP rows behind the owner decisions (a Frontend Sync Future Scope bullet for the setup-App answer) | one bullet per decided row |
| f26 | `[P2]` Owner: the Dependabot config fixes from hygiene memo section 6 (reachable path replaces for the go_modules updaters, `package-ecosystem: "bun"` for e2e) | updater runs green |
| f27 | `[P2]` Cross-repo rows: two process additions in the SKILLS status-report skill, the pma daemon gap | rows that carry `(repo: SKILLS)` and `(repo: pma)` |
| f28 | `[P2]` Decide the stale counts in dated documents: `docs/agents-notes.md` line 65 and `docs/reviews/book-insights-vs-cqrs-htmx.md` line 115 still say 21 events | annotated as history, or trued |
| f29 | `[P2]` Recount the chromium battery on its next quiet run and true the "104 chromium tests" sentence in `AGENTS.md` against the TODO row's 127 | one number in both places |
| f30 | `[P2]` Re-measure the strict erraudit total after today's code and the role mapper | a reproduced total in the `AGENTS.md` row |
| f31 | `[P2]` The rows wave M left open: the `SyncPullFilter` helper (gated by the mandate decision), the htmx self-hosting knobs, the dispatch-gate helper, the setup-demo sync-pull example with a browser proof, the advisory leverage gate, the injectable shell gate | each lands with a test or a recorded decision not to build it |
| f32 | `[P2]` Flip `check-skill-claims` to strict by default once CI's checks job is proven to have go | the default flips, CI green |
| f33 | `[P3]` Reshape the `docs/status` ledger into one table row per pass | the README manifest is a table |
| f34 | `[P3]` A private worktree per session (C331) so sessions stop sweeping each other's edits | two sessions, one tree, zero mixed commits |
| f35 | `[P3]` A receipts load check in the flake apps that refuses to benchmark above a named load | the gate refuses with a message instead of a false red |

## g) Questions I cannot answer myself

| # | Question |
| --- | --- |
| g1 | Push: local master was 39 commits ahead at 21:03 and 45 at 23:10 and origin is red on `b6d98172`. Do you want it pushed as-is, squashed first (C331), or not yet? Repo policy makes push and history rewrites owner actions, so I cannot decide this. |
| g2 | The other session's OAuth2 role mapper shares this tree and leaves `setup` red hermetically. Once that session goes quiet, do I fix what it left (a usermgmt tag, a setup bump, the tidy of three modules), or do I keep hands off until you land it? I cannot tell whether that session is still active. |
| g3 | When both cheap routes are limited, is spending on a non-flash model acceptable (I stayed on flash-class models all day, under one US dollar for the afternoon, at about 80 minutes per resumed agent), and do you want the daemon incident in d3 written up as a proposal in the pma repo or only recorded as a gotcha here? |
