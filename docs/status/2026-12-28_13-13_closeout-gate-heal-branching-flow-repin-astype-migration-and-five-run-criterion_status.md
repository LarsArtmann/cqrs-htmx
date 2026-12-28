# Closeout gate-heal: branching-flow re-pinned at 252, errors.AsType migrated, five-run E2E criterion at 4/5 — Status Report

**Date:** 2026-12-28 13:13 CET · **Session:** one closeout session starting from the generic "read, understand, execute until done" directive over the [2026-12-27 morning report's](2026-12-27_07-15_master-ci-green-dependency-trains-aligned-pr48-pr42-merged-issue54-closed_status.md) §f immediate list, resumed the next morning on the local-composite and BuildFlow receipts
**HEAD at report time:** `dd532110` (working tree clean; branch ~14 commits ahead of `origin/master`, unpushed — see §g1)

## Scope: what this session VERIFIED vs what it did NOT

**Verified with fresh commands in-session:**
- Session start: `git fetch` (0 ahead/behind at start), `git status` clean, load probed throughout (117 → 39 → 13–29 during 2026-12-27 evening; 57–110 on 2026-12-28 morning — the <30 gate for the buildflow remediation never held while this session was free to act)
- Cheap gates at start: docs tail/corpus ratchets + conflict markers green (28 / 82,094 / 2,330 files)
- The three daemon commits atop `fe1d95a2` inspected (`b0274044` report landing, `30ef0b12` gfl-usermgmt table reformat + helper literal, `801126bf` setup README table alignment) — all benign formatting, no sibling conflict
- **Worktree/branch cleanup (§f1–2):** 5 worktrees removed (`cqrs-htmx-pr48` incl. the broken merge `10b6fd56` on `pr48-fix`, tip `22a065e7` — never push that SHA; `pr48b`, `pr42`, `i54`, `w3`), 5 branches deleted (`pr48-fix`, `pr48-final`, `pr42-update`, `issue54-appkit-endpoints`, `gfl-w3-user-deletion-cascade`), each verified contained first: `pr48-final` tree byte-identical to the squash `c63aa1c2` (`git diff d4731aa4 c63aa1c2` empty), `pr42-update` patch-contained (`git cherry`), `fa3d42b8` an ancestor of master, `gfl-w3` superseded on every feature path (deriver + generated suite live on master via `c63aa1c2`, master strictly newer)
- **TODO_LIST trued (§f3–4):** the merged-PR rows (63/64) removed, the carried-row sentences at 59/74/83 trued (counts 17→15 carried / 2→4 done, arithmetic 4+15+1+15=35 preserved), row 62 (CURRENT_FOCUS rewrite) closed by rewriting `CURRENT_FOCUS.md`; `check-todo-hygiene` green after every edit
- **§f5:** the missing `setup.Config.AppkitEndpoints` CHANGELOG entry added under `[Unreleased]` (citing `setup/run_appkit.go:153`, `:82`, `run_appkit_test.go:481`, the README row, and the #54 framed-UI non-adoption)
- **§f7:** `E2E_CATCHUP_CEILING_MS: "60000"` moved from the chromium step to a job-level `env:` on the e2e job (firefox and webkit stop inheriting the 30 s default); `e2e/README.md` documents the CI value; YAML parse-validated
- **§f9:** push-hang fail-fast recipe (`GIT_ASKPASS=/bin/false GIT_TERMINAL_PROMPT=0 git push`) written into `docs/runbooks/session-start.md` with the SSH-origin/libsecret finding (corpus baseline 82,094 → 82,100 in the same wave)
- **§f8 investigation + hardening:** read the failed-job logs of runs 52049970632 and 52078642382 (both fail the same spec, same signature: URL stuck `?v=1`-less across 34 polls over 15 s, twice per run); read `dashboardui/layout_assets.go` (document-delegated keydown re-queries per event, so focus loss cannot explain it) and `dashboardui/timetravel.templ` (the slider's `hx-get` carries no `?v=`; the version rides `name="v"` through htmx, so a query-less URL means the change-request never landed at all); `e2e/tests/dashboard-live.spec.ts` hardened so press→URL→subtitle retries as one unit (`toPass`, 20 s outer, 3 s inner, state reset per attempt so a lost race cannot wedge the loop); `playwright test --list` compiles the spec
- **Red master run triaged:** 52078642382 on `801126bf` (e2e + `lint (identity-model)`): two GitHub action-download timeouts beside the e2e reds = degraded-runner window; `gh run rerun --failed` → **GREEN**, zero sync and zero time-travel retries (the hardened spec was NOT yet pushed — the flake simply did not recur)
- **§f6 five-run criterion, mechanically verified 4/5:** real-retry-marker greps (`(retry #N)`/`(retries)` only — the first count pass false-matched the `rebuildAndRetry` test NAME and was redone): 52053019644, 52053168626, 52053167395 and the 52078642382 rerun carry zero sync retries; 52054573552 is green but carried one passed-on-retry of `sync.spec.ts:406` — a second flaky-class test beside the boot catch-up (read: same SharedWorker race, already covered by the ceiling)
- **§f12:** scoped `nix fmt` over every touched file — 0 changed
- **errauditBin standing red CLOSED:** `erraudit` master has no unpushed commits; `nix build /home/lars/projects/BuildFlow#errauditBin --no-link` rc=0
- **Dependabot finding inspected (the CURRENT_FOCUS ask):** `dependabot-auto-configure`'s one remaining finding is the generator's documented 20-entry cap against this repo's 32 Go modules (info, cannot auto-fix) — 12 modules' go.mod updates are not automated; raising the cap is a BuildFlow-side change (closeout TODO row (d))
- **Local composite receipt (§f11):** `nix run .#check-modules` ran 2026-12-27 20:20–21:24 (1 h 4 m under 13→100 load swings): **125/128**, branching-flow FAIL (+1 added, ~204 modified, =40 unchanged) — **healed same-day** (below); two further heavy legs failed unnamed (output trimmed by the capture pipe) and are load-starvation suspects, corroborated by the owner's morning BuildFlow run losing govulncheck root + [setup] to timeouts/starvation at 15-min load 74
- **Branching-flow heal:** fresh SARIF dump key-diffed (`rule|file|message`) against the baseline → exactly two candidates: `ANTI_PATTERN_large-struct|setup/config.go` "78 fields" → "79 fields" (message churn from the `AppkitEndpoints` field, same frozen finding) and ONE true add: `PHANTOM-COLLISION` on `systemadapter/user_deletion_deriver.go` (`userID := evt.StreamID().Get()` into the `actorID` slot of `FindMembershipsByActor`, `queries.go:78`); read the deriver + helper and adjudicated it under the EXISTING primitive-string branding-advice class (a user actor's raw ID IS the user's stream ID; the read model stores the raw form; the GFL cascade scenario pins the read model empties, 34/34); baseline re-pinned 251 → 252 with a dated ledger row in `docs/analysis/triage-decisions.md` (`923d7b56`/`b00c96ba`); `check-branching-flow` OK (+0 added) + fixture self-test green
- **errors.AsType migration (the morning BuildFlow run's one error-severity finding):** loaded the go-error-modernization skill; verified house precedent (`adminui/errorpage.go` already calls `errors.AsType[errorfamily.Contextual]`); `errorfamily.Coded` (`interface{ error; ErrorCode() string }`, `interfaces.go:16`, pinned v0.12.0) is the exact named twin of the test's anonymous interface; `legalparty-model/opencorporates/opencorporates_test.go:200` migrated; module tests + `go vet` green; scoped strict erraudit (`lint ./opencorporates/... --max --disable generic_return`) rc=0 — the finding is gone, zero regressions; the site's `errors.Is(err, ErrRegistryUnavailable)` sentinel match correctly KEPT (value matching, per the skill's decision tree) (`00b1170f`)
- **Corpus ratchet caught the ledger row's +1 line:** baseline 82,101 with justification (`1a106408`, the adjudication record itself); all three docs gates green after
- **Docs-gates battery re-run:** freshness / annotate / routing PASS; `audit-all` + `cadence` red (the known owner rows, C130 + the archive appetite); annotate PASS confirms the session's TODO row removals did NOT flip any old report item to DRIFT (gotcha 88 held)
- Cheap gate sweep 2026-12-28: docs freshness, docs links (2,676 resolve), module layers, root-size, service-methods, command-bijection, session-route-wrappers, conflict markers (2,331), no-self-symlinks — all green
- CURRENT_FOCUS.md rewritten (2026-12-27 evening) and receipt-trued again (2026-12-28 morning); the closeout TODO row carries the full done/remain split with run ids and commit SHAs

**NOT verified here, and why:**
- **The hardened time-travel spec has never run in a real browser** — only `playwright --list` compile-checked; CI validates it on the next push's e2e leg
- **The five-run criterion's fifth run** — needs the next green CI run with zero sync retries; blocked on the push (§g1)
- **The two unnamed `check-modules` failures** — the composite's full output was lost to a capture-pipe trim (`tail -25` applied before any file capture); narrowed by proxy (every cheap leg green, the starvation signature corroborated by the morning BuildFlow run) but never identified by name; a fresh composite run is queued behind the load gate
- **§f10 `coverage-gate`** — not run; load-gated twice over (the quiet window on 2026-12-27 ~21:00, load 13–29, was spent inside the composite run instead)
- **`buildflow --failed-only --fix` and the `buildflow format` pass** — the active thread's step 1: attempted ZERO times under an open gate; load was 39–50 when the session was free and 74–110 when the owner's own morning run fired
- **The E2E battery (local) and bench-spike** — not run; CI's chromium leg green on the rerun is the interim receipt
- **The pma/daemon race:** two of this session's own commits were swept by the daemon before landing ("nothing to commit" after 4.5 and 8.8-minute hook runs) — the CONTENT is all committed (verified per-commit), but the rationale messages live in this report rather than git history for those files
- **Unpushed state:** ~14 commits sit on local master (`git status` reads "ahead of 'origin/master' by 14"); nothing pushed this session (standing rule: no push without the owner's request)

## Self-review: what I forgot, what could have been better, what could still improve

**What did I forget?**
- **Capture, don't trim.** The composite receipt's `| tail -25` destroyed the evidence for two of its three failures; the session-start rule says full outputs live in the truncation-marker file — but piping through `tail` at capture time defeats that. The two unnamed failures had to be narrowed by proxy instead of read.
- **The corpus ratchet after EVERY docs/ edit.** I bumped the baseline for the runbook line, then wrote the triage ledger row a day later and only re-caught the +1 when re-running the ratchet late. The finish checklist's ordering exists for exactly this.
- **Seizing the quiet window.** Load dipped to 13–29 around 2026-12-27 21:00 while the composite ran, and to ~19–24 after it finished — inside the buildflow gate. I ended turns waiting on reports instead of queuing `coverage-gate` (and then the buildflow remediation) the moment the composite freed the box. The gate closed again by morning.
- **Asking for the push explicitly at the end of the evening wave.** The five-run criterion, the spec hardening, and the job-level ceiling all wait on a push I correctly did not perform — but I should have ended that wave by naming "the next unblocking action is your push" as the headline, not a tail note.
- **The daemon race, twice.** The buildflow skill's own advice is to check `git log -1 --format=%ci` immediately before committing in a watched repo; I paid the 4.5-minute and 8.8-minute hook cycles twice before concluding the daemon had swept the staged files. The content landed either way, but the rationale messages did not.
- **A browser run of the hardened spec.** `--list` proves compilation, not behavior; the loop's shape (state reset per attempt, clamp-guard safety) was reasoned from the wiring, not executed.

**What could I have done better?**
- **Batch the doc wave into one deliberate commit** before the daemon's 2–3-minute window, so the TODO truing, CHANGELOG entry, ci.yml env move, runbook line and baseline bumps share one rationale message instead of four `chore: auto-commit` rows.
- **Verify the rerun BEFORE folding it into receipts.** The rerun check (`gh run view --json status`) happened only after a load probe; the five-run count could have been finished minutes earlier.
- **Treat "3 of 128 failed" as a capture requirement, not a verdict.** The composite's failure list is the receipt; a trimmed tail is not a receipt.
- **The branching-flow adjudication row** cites the GFL pin and the query convention but does not name the alternative considered (branding the helper parameter) and why it was rejected for ONE caller — one clause would have made the row self-contained.

**What could I still improve, and the remaining brutal-review answers?**
- **Did I lie to you?** No claim above was made without a command receipt in-session; the two soft spots are the unnamed composite failures (narrowed, not identified) and the hardened spec (compiled, not executed) — both are marked as such rather than claimed.
- **Ghost systems?** None found: the `E2E_CATCHUP_CEILING_MS` job-level env is read by Playwright env plumbing in all three lanes (the chromium step-level twin was removed in the same change); `errorfamily.Coded` resolves against the pinned v0.12.0 (`interfaces.go:16`); the ledger row's finding keys were jq-extracted from real SARIF dumps, not transcribed from the gate's summary line.
- **Split brains?** Two remain, both inherited and now precisely named: `gfl-usermgmt/go.mod:131` still carries the sibling-local `replace` of `systemadapter/v4` (owner-gated train), and the e2e ceiling now lives at job level in CI while the local README documents 60000 as the manual override value — consistent, but the README's "default 30000 ms" line is the config default, not the CI value; a reader must combine both lines.
- **Scope creep?** The morning directive's §f list plus the two receipts the reports woke on (composite failures, morning BuildFlow findings). The AsType fix was reached through a real error-severity finding in the owner's own run output, not freelanced; the framed-UI, release-train and process-improvement items were deliberately left untouched.
- **Did I remove something useful?** Five branches and five worktrees: each deletion was containment-verified first, and the never-push SHAs (`10b6fd56`, tip `22a065e7`) are recorded in the closeout TODO row and this report. The deleted TODO rows carried their completion evidence into the surviving sentences.
- **Tests?** Every code change this session is either test-covered in-session (opencorporates: module suite + vet + scoped strict erraudit), gate-covered (baseline re-pin: gate + fixture self-test), or compile-checked pending CI (the spec hardening — marked unverified above).

---

## a) FULLY DONE

1. **The red master run 52078642382 triaged and healed.** Degraded-runner window (two GitHub action-download timeouts beside the e2e reds); `gh run rerun --failed` green with zero sync and zero time-travel retries. Master tip `801126bf` is healthy; the receipt stands until the next push.
2. **The branching-flow ratchet red root-caused and healed at source of the ledger, not silenced.** Key-diff (not summary-line) triage: one message-churn key (78→79 fields on the frozen `setup/config.go` finding) and one true add (the deriver's PHANTOM-COLLISION), adjudicated under the existing class with the test-pin named; baseline 251 → 252, gate OK, self-test green, ledger row dated with authorship ("authored none of the underlying code").
3. **The morning BuildFlow run's one error-severity finding fixed at source:** `errors.As` → `errors.AsType[errorfamily.Coded]` in `legalparty-model/opencorporates/opencorporates_test.go`, the house shape (adminui precedent), tests + vet + scoped strict erraudit green, the `errors.Is` sentinel correctly kept.
4. **§f1–2 complete:** the trap worktree (`cqrs-htmx-pr48`, broken merge `10b6fd56`, never push) and the four other merged/stale worktrees + five branches removed, each containment-verified first; SHAs recorded for recoverability.
5. **§f3–5 + row 62 complete:** TODO_LIST trued (merged-PR rows gone, carried-row counts and the stale e2e-flake reference fixed, arithmetic preserved), the `AppkitEndpoints` CHANGELOG entry landed, `CURRENT_FOCUS.md` rewritten twice (evening rewrite + morning receipt true-up).
6. **§f7 complete:** the E2E catch-up ceiling is a job-level env — firefox and webkit share chromium's 60 s; documented in `e2e/README.md`.
7. **§f9 complete:** the push-hang fail-fast recipe in the session-start runbook, with the SSH-origin/libsecret finding.
8. **§f12 complete:** `nix fmt` no-diff over every file this session touched.
9. **errauditBin FOD standing red closed** (owner's push verified; FOD builds).
10. **The dependabot-cap finding inspected and dispositioned** (closeout TODO row (d): 12 of 32 modules unautomated; BuildFlow-side change or accept).
11. **Corpus + tail + conflict-marker ratchets green at the new pins** (82,101 / 28 / 2,331), including the +1-line catch after the ledger row.
12. **Receipts trued everywhere:** `CURRENT_FOCUS.md` (as-of 2026-12-28 08:45, every number command-measured), the closeout TODO row (run ids, commit SHAs, done/remain split), and this report.

## b) PARTIALLY DONE

1. **§f6 five-run no-sync-retry criterion — 4 of 5.** <!-- annotate: done 2026-12-28 13:30: criterion COMPLETE — run 52293613630 (on dd532110, the push carrying the hardened spec + job-level ceiling) green with zero retry markers of any kind across chromium + firefox; the hardened time-travel spec passed its first real browser executions in both lanes --> Four runs verified zero-sync-retries by precise log grep (52053019644, 52053168626, 52053167395, the 52078642382 rerun); 52054573552 is green but carried one passed-on-retry of `sync.spec.ts:406`. Completes on the next green CI run — blocked on the push (§g1).
2. **§f11 local composite receipt — 125/128, one leg healed, two unnamed.** Branching-flow failed and is healed; the other two failures are load-starvation suspects (every cheap leg re-ran green individually; the morning BuildFlow run shows the starvation signature at load 74) but were never identified by name — the full output was lost to a capture trim.
3. **The time-travel spec hardening — written, compile-checked, never executed in a browser.** CI's next e2e leg is the validator; the two historical failures both recurred across test-retries, so the toPass loop (6–7 attempts) is the bet, unproven until a loaded CI run passes.
4. **The active thread's step 1 (`buildflow --failed-only --fix` + format pass) — prepared, never run.** The <30 gate never held while this session was free to act (39–50 evening, 74–110 morning); the owner's own morning run at load 74 lost govulncheck to the same starvation.
5. **`CURRENT_FOCUS.md` step 2 (the E2E battery under the load gate)** — CI's chromium leg green on the rerun is the interim receipt; the local battery receipt predates this session (2026-12-06).

## c) NOT STARTED (not touched this session, all pre-existing)

1. **§f10 `coverage-gate` local receipt** — queued twice, load-gated twice; the single highest-value remaining local receipt.
2. **§f13–16 release trains** — `systemadapter` (publishes `user_deletion_deriver.go`, releases `gfl-usermgmt/go.mod:131` from its sibling-local `replace`) and `setup` (publishes `AppkitEndpoints`); owner-gated (§g2).
3. **§f17–21 feature follow-ups** — deriver multi-membership + idempotency tests, the `RunWithAppkit` routing regression tests, the `/endpoints` example note, the framed-UI design note.
4. **§f22–34 process/gate improvements** — the pre-push changed-area gate, the dep-budget self-test fixture override (stops duplicating the root budget literal 22), the checks-job split so the ratchets report past a red step, the report-tool script, the `land.sh` rebase coverage, the repair marker.
5. **§f35–50 hygiene rows** — staleness sweeps, README/agents-notes version-uniform re-checks, the admin-tw.css post-train re-review, the mod-tidy watch through the next daemon batch.
6. **The tail archive round** — 28 live reports toward the budget of 3; owner appetite question (§g3). This report adds one and archives the oldest (2026-11-27), net zero.
7. **docs-gates `audit-all` drain-or-re-pin** (C130) — owner decision; the 2026-12-28 battery re-confirms the red.
8. **Bench-spike receipt, the Git Town WIP stash confirmation row, the erraudit strict re-true** (TOTAL=458 stands; this session touched error matching, not construction, so the checklist's strict-audit trigger did not fire — the scoped opencorporates sweep was run anyway and is green).

## d) TOTALLY FUCKED UP (nothing landed broken; these are the session's own defects, all caught and corrected in-session)

1. **A multiedit anchor swallowed the next row's opening sentence.** The TODO_LIST closeout-row insertion used `## P2 … + first-row-prefix` as the anchor and dropped the cqrs-lint row's first sentence into the new row's tail — splicing two rows. Caught on the immediately following hygiene read of the diff shape (+2/−1 looked wrong), repaired within the same minute, `check-todo-hygiene` green after (209 rows, 0 violations). Lesson recorded: when an anchor is `heading + following-text prefix`, the replacement must re-include the swallowed text.
2. **Two commit-hook cycles burned on the daemon race** (4.5 + 8.8 minutes): both commits died with "nothing to commit" because the daemon had swept the staged files mid-hook. No loss — but the buildflow skill's own pre-commit check (`git log -1 --format=%ci`) was skipped both times. The second miss is on me; the first was the lesson.
3. **The composite receipt's evidence destroyed by my own capture pipe** (`| tail -25` before any file capture): two of three failures are forever unnamed unless the composite re-runs. The worst self-inflicted defect of the session — it converted one verified receipt into a proxy argument.
4. **A false-positive retry count nearly landed as a receipt.** The first sync-retry grep matched `rebuildAndRetry` (a test NAME) as a retry; the counts in the closeout row are the corrected, marker-precise ones. Caught by inspecting the single matching line before writing it down.
5. **Nothing destructive, nothing reverted, nothing pushed:** the five branch deletions were containment-verified, the never-push SHAs are recorded, and no other session's work was touched (the 08:30 daemon-formatting commits were read and judged benign before any of my edits).

## e) WHAT WE SHOULD IMPROVE

1. **Commit inside the daemon window, not beside it:** stage and commit each wave immediately; check `git log -1 --format=%ci` + `git status` in the same command as the commit; warm the hook (gotcha 84) when load is high so the cycle isn't wasted on starvation.
2. **Capture full job output to files unconditionally** for any run longer than ~5 minutes; summarizing pipes (`tail`, `grep`) belong in the ANALYSIS step, reading from the captured file — never at capture time.
3. **Gate-check the corpus ratchet immediately after any `docs/**` write**, not at session close; the baseline bump belongs in the same commit as the growth it justifies.
4. **Treat a sub-30 load reading as an action trigger:** when the gate opens and the box is otherwise busy with ONE job, queue the NEXT heavy job to start when that job exits, instead of ending the turn and hoping the window survives.
5. **CI-log greps must distinguish test NAMES from verdict markers:** match `(retry #N)`/`(retries)` suffixes, never the word "retry" — spec names carry it.
6. **End verification-gated waves by naming the unblocking action** (here: the push) as the headline of the final message, so the owner sees the lever, not just the state.
7. **A hardened flake spec deserves one local browser execution** against the provisioned chromium before being called a fix; `--list` is a compile check.

## f) Up to 50 things to get done next (ranked; this session's tails first)

**Immediate (unblockers, this week)**
1. **Push the ~14 unpushed commits** (owner action, §g1): the spec hardening, the job-level ceiling, the branching-flow pin, the AsType migration, the receipts. Everything below in the E2E lane unblocks on it.
2. **Read the next master CI run** for (a) the hardened time-travel spec under load, (b) the five-run criterion's fifth data point (zero sync retries closes the removed TODO row's criterion), (c) the firefox/webkit lanes inheriting the 60 s ceiling.
3. **Run `coverage-gate` in the next quiet window** (§f10) — first heavy job when 15-min load < ~30; it closes the last standing local-gate gap.
4. **Run the buildflow remediation** (the active thread's step 1): `BUILDFLOW_NO_RESULT_CACHE=1 ~/.nix-profile/bin/buildflow --failed-only --fix`, then one `buildflow format` pass — same load gate; the Done-when line in CURRENT_FOCUS names it.
5. **Re-run `check-modules` for a clean 128/128 local receipt** and NAME the two legs that failed unnamed on 2026-12-27 (capture the full output this time).
6. **Execute the hardened time-travel spec once locally** (`playwright test --project=chromium -g "time travel"`) so the fix has a browser receipt, not just a compile receipt.
7. **File or fix the BuildFlow `dependabot-auto-configure` cap** (closeout row (d)): raise the 20-entry cap upstream (verify-before-filing first) or record the non-fix with rationale in this repo.
8. **Investigate `sync.spec.ts:406`** ("sync:reset on backendId change") as the second flaky-class test: it retried in the 04:06 green run and the 08:02 red run; either harden it like the catch-up tests or prove it needs the same ceiling treatment.

**Release (owner-gated, §g2)**
9. Cut and publish the `systemadapter` release carrying `user_deletion_deriver.go`; then remove `gfl-usermgmt/go.mod:131`'s sibling-local `replace`, bump the require, hermetic-test.
10. Cut the `setup` release carrying `AppkitEndpoints`; update consumer/example pins that move.
11. Inventory every module with `[Unreleased]` CHANGELOG entries (root, setup, systemadapter) and prepare the next train plan + notes.
12. After tagging: `check-release-train --refresh-cache --strict-lag 0` + `verify-remote-tags`; confirm the replace is gone and every consumer resolves published tags.
13. Update `gfl-usermgmt/README.md`/`VALUE-MAP.md` wording about the sibling replace when it goes away (release note).

**Feature follow-ups (§f17–21)**
14. GFL/unit coverage for the deriver's multi-membership user (one `RemoveMember` per membership) and the per-row log-and-continue failure path.
15. Deriver idempotency/replay test: repeated `UserDeleted` delivery produces no duplicate removals or drift; assert the async dispatch/catch-up ordering.
16. Regression tests for the `RunWithAppkit` `Service.Handle` routing change: health endpoints, bundle catch-all, 404, middleware ordering, nil-`AppkitEndpoints` no-listing.
17. A short `/endpoints` integration note or example in `examples/setup-demo`.
18. The framed go-appkit-preset UI ruling: a design note comparing shells/CSP/CSRF, or an explicit close in docs (owner product call, §g1-adjacent).

**Process and gates (§f22–34)**
19. The pre-push changed-area gate: dependent selftests, `check-streamid-identity.sh`, `check-todo-hygiene.sh`, targeted module tests — so dep-budget/StreamID-class reds die before CI.
20. The dependency-sweep script/runbook that stages go.mod/go.sum/README/CHANGELOG/CSS and commits ONCE with the train rationale before the daemon can heuristic-commit it.
21. `DEP_BUDGETS_FILE`/fixture-budget override for `check-dep-budgets.sh` so the self-test stops duplicating the root budget literal (the drift that reddened CI on 2026-12-27).
22. Split the `checks` CI job so the corpus/tail ratchets report even when an earlier step is red.
23. `scripts/tools/new-status-report.sh`: report file, ledger paragraph, both ratchet pins in one command (two reports landed without pins on 2026-12-08/09).
24. Teach `land.sh` the rebase + corpus re-measure, or write the recipe into the landing runbook.
25. The repair marker for the pre-push recipe and the tidy gate (two sessions repaired the same drift in parallel on 2026-12-07).
26. The merge-completion checklist row in the status-report runbook: close TODO rows, CHANGELOG, prune worktrees/branches, stale-reference grep, CI run ids.
27. The allowlist-pin rule (branch-only files: pins travel with the code) — a note on `check-streamid-identity.sh` or gotcha 25.
28. The dashboardui regression test pinning the `layout_assets.go` grid-fallback selector before the next templ-components family bump.
29. The dependency-train check that flags a sibling-local `replace` in a published module once the required tag exists.
30. The TODO-accounting rule for removed-row references (or a `check-todo-hygiene` rule greping removed titles).
31. The E2E retry-count capture in the Playwright JSON (or step summary) so the five-run criterion is mechanically checkable.
32. The daemon heuristic-commit decision for multi-module dependency sweeps (owner/process call, §f34).
33. The `E2E_CATCHUP_CEILING_MS` factor-out review: no duplicate env keys or order drift in the e2e job after PR #42's actions bump and this change (§f49 — verify together once).
34. The five adminui/setup tails of the 2026-12-07 nine-issue row ((b)–(g)): templ fmt on `adminui/audit.templ`, `adminui.wantsFragment` → `htmx.LoadScopeFor`, `setup.Config.AdminLayout`, the boosted-nav-in-Layout-shell spec, the consumer-shell example, the `ModeTenantAdmin` Layout test.

**Docs health (owner-appetite items, §g3)**
35. The archive round: 28 live reports toward the budget of 3 (annotate other sessions' reports first, then `archive-status` in batches, baseline lowered per batch in the same commit).
36. The docs-gates `audit-all` drain-or-re-pin (C130; 697 unharvested measured 2026-12-02 against pin 263).
37. The docs-health HARVEST of the 2026-12-27 morning report's §f35–50 brainstorm rows into ROADMAP (items 1–34 are already routed via the closeout row).
38. The annotate pass on `docs/status/2026-12-04_19-49_issue-49-idp-claims-decide-roles.md` (e5/e7 done).
39. The quarterly README↔FEATURES audit (due 2027-01-17 per the standing row).
40. The agents-notes/README version-uniform re-checks (§f36–37: search `v1.27.2`, `v1.28`, old pins).

**Hygiene and watch items**
41. Confirm the CI `mod-tidy` job stays green through the next daemon batch (gotcha 78 watch, §f47).
42. Review the `adminui/assets/admin-tw.css` class set after the dependency train on a fresh tree (§f46).
43. Check the generated EventCatalog flow pickup and the export count 58 wording in `gfl-usermgmt/README.md` (§f40).
44. The git credential/askpass HOST fix (the runbook workaround landed; the real fix is the missing nix-store `gh` helper in the system config — owner-side).
45. `git branch --no-merged origin/master` sweep after the next push (§f44) — record it empty in the next report.
46. The standing-gate receipts row: bench-spike + coverage-gate on a quiet HEAD (the quiet-HEAD window this session missed).
47. The Git Town WIP stash confirmation + drop (TODO row from 2026-12-08, untouched).
48. The erraudit strict re-true after the next code wave (TOTAL=458 stands; window closes 2027-01-16).
49. The fleet-floor rider on the go-appkit hold and the next family train pin trues (B18, trigger-gated).
50. Delete or re-home the stale `/home/lars/.cache/ch-*` worktrees from older sessions (six remain; not this report's §f list — noticed during the worktree sweep and left for an owner pass since they predate it).

## g) Three questions I cannot answer myself

1. **May I push the ~14 unpushed local commits to `origin/master`?** They carry the time-travel spec hardening, the job-level E2E ceiling, the branching-flow 252-pin, the AsType migration, and every receipt true-up. My standing rules forbid pushing without your request; the five-run E2E criterion, the spec's real validation, and the firefox/webkit ceiling all unblock on this one push. If you'd rather review first, the commit list is `git log origin/master..HEAD --oneline` and every commit is receipt-backed in this report.
2. **Do you authorize the next release trains now — `systemadapter` and `setup` (and which others)?** Until `systemadapter` publishes the deriver, `gfl-usermgmt/go.mod:131` carries a sibling-local `replace` that makes the bridge load-bearing on master, and `setup`'s `AppkitEndpoints` (issue #54) is unreleased. If now: I follow the release playbook (`train-preflight` → wave-tag → bump sweeps → verify-remote-tags). If later: the replace stays and the closeout row keeps saying so.
3. **What is the docs-health appetite: the archive round (28 live reports → toward budget 3), the `audit-all` drain (697 unharvested vs pin 263), or both parked until February?** Both gates re-confirmed red in this session's battery; both are standing owner rows (C130 and the archive question). I can execute either (annotate → archive batches → baseline lowering, or the harvest → verdict pass), but each is hours of bookkeeping whose ordering you set — and the cadence gate stays red until at least the archive round happens.
