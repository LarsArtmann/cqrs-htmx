# Status — The whole-backlog plan executed by a subagent fleet: about 75 of 144 steps are in the tree, and none of tonight's work is committed

> **ANNOTATED 2026-12-06** — ~~every open item in this report is resolved~~ **ARCHIVED 2026-12-06 (round-26 (2026-12-06)).**
> The next session in the same arc is [`TODO_LIST.md`](../../../TODO_LIST.md), which carries the routed remainders of its 97 closed items (the quiet repeat of the root race run and the FEATURES metrics ride the standing gate receipts row, the three module changelogs ride the Unreleased pass row); the 2026-12-06 10-40 report is the next report of the plan.
> Nothing here is a live work item: it is kept as the session's evidence.

**Date:** 2026-12-04 05:17 CET · **Branch:** `master` · **HEAD:** `3f11ae85` (a sibling session's named
commit from 01:07; `master...origin/master [ahead 10]`; **157 dirty files: 136 modified, 21 untracked**,
none of them committed since the daemon's last auto-commit `f8f5b279` at 00:25)

**Created:** 2026-12-04 05:17 CET · the plan-execution session (Crush, glm-5.4, acting as manager over
49 subagents on zai/glm-5.3-flash: 46 finished, 3 still running at report time) · basis:
`docs/planning/2026-12-02_05-16_SUPERB-whole-backlog-pareto-plan.md` (27 tasks, 144 steps) · predecessor:
`docs/status/2026-12-03_21-32_t12-adminui-done-seam-gaps-closed-and-a-red-spec-of-mine-on-origin_status.md`

**Scope line.** This report covers 23:08 to 05:17 CET, the run after the predecessor report. The three
questions of that report were never answered; the owner's "get this all done" was read as the go-ahead,
and every open question was decided by the plan's own rule (a recorded default is executed, no default
means it goes into the owner packet). Everything listed under a) was verified by a COMMAND run by the
subagent that made the change (the command and its verdict are named per item); I spot-checked the
landing of the nil fix, the exhaustruct fix and the seam coverage myself. NOT verified anywhere: CI on
any of it (nothing is committed or pushed), `nix run` of any flake app, `check-modules` as one
composite, the full root suite with `-race`, the adminui and e2e batteries, and the three tasks still
running (section b). The subagent verdicts were not re-reviewed by a second agent: the same flash model
that wrote the code also reported it green.

**Machine at report time.** Load 357 / 315 / 243 on 32 cores. Most of it is other projects' sessions
(`go test` and `link` processes of lead-engine, library-policy, bank-sync, pim-sync and mr-sync, some
two hours old); my share was up to 20 concurrent subagents and their `-race -count=3` runs. The
auto-commit daemon (pma) runs a `go build` gate per repo before it commits, and its gates were busy on
other repositories all night, which is why 157 files are waiting.

## a) Fully done (in the working tree, each verified by its agent's commands, none committed yet)

1. ~~**Origin red 1, my nil-result spec (root).** `LoadQuery` now passes a nil dispatch result through as~~ done at `984e9607`, `988a388a`
   ~~the zero value when `V` is an interface type and rejects it otherwise: `applyLoaded`'s documented~~
   ~~contract holds again. `dispatchLoaderRun` and `narrowQueryResult` replaced the inline closure; the~~
   ~~debug print is gone; two specs pin both halves. Verified: root build and vet, the focused specs, the~~
   ~~whole root suite, `golangci-lint run .` with 0 issues. Root CHANGELOG carries the Fixed bullet.~~
2. ~~**Origin red 2, `lint (adminui)`.** Both struct literals name their embedded field~~ done at `210ae902`
   ~~(`auditData` in `handler_audit.go`, `memberRow` in `handler_members_directory.go`). Verified: adminui~~
   ~~build, vet, tests, lint with 0 issues.~~
3. ~~**Origin red 3, `checks` (shellcheck).** ShellCheck v0.12.0 moved the floating `stable` image on~~ done at `beb5c7d6`
   ~~2026-12-03 and reported 315 findings (312 SC2337, 3 SC2336) with no repo change. A deterministic~~
   ~~codemod rewrote 298 lines in 72 scripts (`cmd | grep -q` became a here-string or a process~~
   ~~substitution), 9 lines were rewritten by hand, 3 `cp -r` became `cp -R`, and `ci.yml` pins~~
   ~~`koalaman/shellcheck:v0.12.0`. Verified: v0.12.0 and v0.11.0 both report 0 findings over all 163~~
   ~~scripts, `bash -n` clean, 60 of 61 touched self-tests green on the spot (the 61st failed only on a~~
   ~~sibling session's in-flight `go.mod` change).~~
4. ~~**T25 and T26, the harvest rows 58 to 100 of `TODO_LIST.md`.** 244 items checked against the tree:~~ done at `0723fce4`
   ~~129 DONE, 52 OPEN, 9 PARTIAL, 17 OWNER-GATED, 22 PARKED, 6 STALE, 9 already closed by an older~~
   ~~marker. Eight rows retire outright (59, 66, 74, 75, 76, 80, 82, 86), 25 trim. Verdict tables with~~
   ~~evidence: `/tmp/cqrs-plan/t25/` (backed up, see b).~~
5. ~~**T22, the parked lanes.** 10 rows: 8 still parked, 2 triggers fired (the id-module branding is~~ done at `beb5c7d6`, `0723fce4`
   ~~published, so the streamId watch became executable; the Stripe S00 gate is closed, so M03 is~~
   ~~executable but the lane stays off the active thread). `/tmp/cqrs-plan/t22/parked.md`.~~
6. ~~**T18, authz (identity-model).** `AddPolicy` refuses an unknown Action or Effect, the deprecated~~ done at `beb5c7d6`
   ~~`AddGroupPolicy` refuses an unknown Role (Rejections `identitymodel.policy.unknown_action`,~~
   ~~`unknown_effect`, `unknown_role`); the projection replay paths stay permissive and a test pins that~~
   ~~contract. `Authz.RolesInAllDomains` is new; the `Role` type doc names the two role namespaces.~~
   ~~Verified: identity-model build, vet, tests, lint 0 issues; usermgmt, adminui and setup suites green.~~
7. ~~**T18, email deciders.** No code change was needed: the register decider already refuses a blank~~ done at `beb5c7d6`
   ~~email (`usermgmt.register.email_required`, tested), and the link-external email is informational by~~
   ~~design (the payload is `omitempty`, identity is provider plus subject): documented at the decider,~~
   ~~pinned by a new table test, and stated on both command constructors.~~
8. ~~**T09, a real aliasing bug in `FoldUser`.** `applyCredentialAdded` and `applyExternalAccountLinked`~~ done at `beb5c7d6`
   ~~appended in place onto a shallow copy's slice, so with spare capacity the new element landed in the~~
   ~~previous state's backing array. Both clone first now; proven red then green in a scratch copy by~~
   ~~`TestFoldUser_AppendsDoNotWriteThroughToPreviousState`; `-race -count=3` green. The two TOTPDisabled~~
   ~~decisions are documented at the fold arm.~~
9. ~~**T09, pins.** `TestExportedAPISurface` with goldens for adminui and setup (the usermgmt pattern);~~ done at `beb5c7d6`
   ~~`TestSQLSetups_DoNotMirrorService` (usermgmt) and `TestProbe_DoNotMirrorService` (health, coverage~~
   ~~total still 100.0 %); `check-service-methods.sh` asserts that ADR-0038's newest ceiling row still~~
   ~~carries 85 and 30 (drift exits 1, proven with `SERVICE_METHOD_LIMIT=84`; 11 self-test cases); the~~
   ~~nested-module tag subject is decided (path form, recorded in `verify-tag.sh`) and pinned by a new~~
   ~~self-test case (18 cases).~~
10. ~~**T10, legalparty-model.** Lint floor `go: "1.27"`; four exclusions removed after each proved~~ done at `beb5c7d6`
    ~~unnecessary (`country.go`, `errors.go`, `constants.go`, `ids.go`); `ResolveByLEI` wraps like~~
    ~~`ResolveByRegister` (`legalparty.registry.reference_invalid`), pinned by table tests in both~~
    ~~adapters, proven red first in a scratch copy; the module's first `CHANGELOG.md` exists. Verified:~~
    ~~build, vet, tests, `-race` on both adapters, lint 0 issues, coverage 83.1 % against a threshold of 80.~~
11. ~~**T13, gates.** `check-readme-unreleased.sh` (10 fixture cases; green on the real tree once the~~ done at `beb5c7d6`
    ~~README was marked), `check-features-claims.sh` (7 cases, sabotage-proven, green on the real tree~~
    ~~with 8 symbols), `dep-footprint.sh --markdown` and `--from-tsv` (default output byte-identical,~~
    ~~5 cases), and `archive-status.sh` derives the default pass label from the manifest (33 self-test~~
    ~~cases; a real dry run now proposes round-25). All shellcheck-clean under v0.12.0 and v0.11.0,~~
    ~~shfmt-clean.~~
12. ~~**T14, landing helpers.** `scripts/tools/land.sh`, `resync.sh`, `hermetic-tests.sh` and an 8-case~~ done at `beb5c7d6`
    ~~fixture self-test (new plus modified file, staged new file, staged rename, rejected patch leaves the~~
    ~~shared tree byte-identical, resync onto a moved HEAD, staged rename survives, hermetic run, usage~~
    ~~exits). Sabotage-proven: a broken `--check` was caught by the byte-identity case.~~
13. ~~**T07, README and FEATURES.** The props-seam and client-tracking bullets say "Unreleased on master~~ done at `beb5c7d6`
    ~~until root v4.20.0"; the Client tracking section names the tag and what `go get` installs today;~~
    ~~the module table gains `legalparty-model` and `gfl-usermgmt` (import paths verified against the~~
    ~~go.mod files, not the plan text); the sub-package table gains `openapi` and `transport`; FEATURES.md~~
    ~~gains rows for the embedded htmx 4.0.1 leg and the HTTP QUERY core surface. Six README and skill~~
    ~~gates green.~~
14. ~~**T19, CSP docs.** Guide section 10 teaches `adminui.Config.CSPBuilder` first with the rebuilt~~ done at `beb5c7d6`
    ~~stack as the legacy fallback; `examples/setup-demo` passes~~
    ~~`cqrshtmx.RecommendedSecurityMiddlewareWithCSP(gridCarveOutCSP())` (byte-identical headers); the~~
    ~~skill gains the knob recipe. Skill claims and snippets gates green; the fan-out symlink verified.~~
15. ~~**N5, a real wire bug (root and dashboardui).** At the pinned id v4.7.6 `StreamID.String()` is the~~ done at `beb5c7d6`
    ~~display form (`StreamMarker:<ulid>`), so the SSE envelope and the four dashboard exports emitted~~
    ~~the display form while sync pull emitted the bare identity. All five wire sites now emit `Get()`;~~
    ~~`TestDomainEventToSSE_StreamIDIdentityForm` pins the envelope; `check-streamid-identity.sh` green~~
    ~~with 5 remaining sites, all log or display. Verified: transport build, vet, tests, root, dashboardui~~
    ~~and systemadapter suites, lint 0 issues. Decision record drafted (b).~~
16. ~~**T15, transport.** 28 deadline-wait sleeps in `transport/*_test.go` became bounded condition waits~~ done at `beb5c7d6`
    ~~(subscriber-count polls, body, log and deadline pollers over a mutex-guarded recorder); package~~
    ~~test time 0.77 s to 0.52 s; three `-race` runs green; lint 0 issues. Three sites stay sleeps by~~
    ~~design (one poll, two behaviour).~~
17. ~~**T23, docs.** Skill references trued against `go doc` (12 corrections, among them the~~ done at `beb5c7d6`
    ~~WebSocket-removal version, the `sse.Event` field types, a false "MySQL unsupported" note); module~~
    ~~README config tables trued (setup 5 rows and one stale count, adminui 8 rows, usermgmt a new~~
    ~~29-row `ServiceConfig` table, loginpage verified unchanged); `docs/README.md` landing page and~~
    ~~`docs/screenshots/README.md` (35 screenshots, each attributed to its spec). Links gate green.~~
18. ~~**T16, e2e guard.** Outside CI, `e2e/playwright.config.ts` runs the stray-server ritual at config~~ done at `beb5c7d6`
    ~~load and throws when a battery port is still occupied; the sync catch-up ceiling reads~~
    ~~`E2E_CATCHUP_CEILING_MS` (default 30 s, unchanged). `tsc --noEmit` green; the stray-kill self-test~~
    ~~green (5 cases).~~
19. ~~**T24, receipts.** README to FEATURES pre-sweep: 24 features, 21 consistent, 2 gaps (now closed);~~ done at `beb5c7d6`
    ~~SidebarNav criterion (2) is still unmet at templ-components v1.28.0, so the custom sidebar stays;~~
    ~~strict release-train receipt taken (red, see d4).~~
20. ~~**Drafts finished outside the repo** (all under `/tmp/cqrs-plan/docs/`, backed up, see b): the~~ done at `beb5c7d6`, `0723fce4`
    ~~owner-decision packet (87 open rows: 7 TAG, 12 FILE, 8 HOST, 41 DECIDE, 19 TICK; 19 already~~
    ~~answered, adopted or executed today), the train handover (order, proposed versions, owner~~
    ~~commands), the host and fleet hygiene memo, four new upstream-ask drafts plus an index, the N5~~
    ~~decision record, the `RequireSession` home options. CHANGELOG bullets for every item above are~~
    ~~written and collected in `/tmp/cqrs-plan/land/`, and the TODO lander has a complete brief.~~

## b) Partially done

- **Everything in a) is uncommitted.** The four landing passes I had designed never ran, so the tree is
  ahead of its records: about 25 CHANGELOG bullets exist only in `/tmp/cqrs-plan/land/changelog-*.md`;
  `TODO_LIST.md` is untouched (about 20 rows could retire today, the verdicts are in
  `/tmp/cqrs-plan/t25/` and the brief in `/tmp/cqrs-plan/land/todo-lander-brief.md`); the four new gate
  or tool pairs are not wired into `flake.nix` and `ci.yml`; the packet, the memo, the upstream drafts
  and the N5 record are not in `docs/`; `AGENTS.md` has no rows for the new gates, no gotchas 75 and 76,
  and still carries the "2026-12-02" date on the script-size paragraph; `CURRENT_FOCUS.md` is stale
  (it says 18 and 31 unreleased bullets; the train handover counted 24 and 32).
- **The scratch artifacts exist only in `/tmp`** (a reboot can take them). I copied the landing,
  verdict, scout and docs directories to `~/.cache/cqrs-plan-2026-12-04-backup/` (916 KB) at report
  time. The three running agents keep writing under `/tmp/cqrs-plan/`, so the backup lacks their
  output.
- **Three tasks still running at report time (3 hours each, starved by the machine):**
  `t15-root-sleeps` (8 deadline waits in the root tests, `command_sync_integration_test.go` among
  them), `t15-setup-dashboardui-sleeps` (5 in setup, 9 in dashboardui), `t16-loginpage-golden` (a
  full-page render golden). Each was told to keep the tree compiling at every step, but their last
  verification runs had not returned when I wrote this: the working tree may hold their half-verified
  edits in those four packages.
- **T02, the train.** Handover written; both verify-tag dry runs refused by guard 1 because the tree is
  dirty ("tags point at commits, not the working tree"); `train-preflight` and the `wave-tag` dry run
  for legalparty-model were not run or refused for the same reason.
- **T10, BillTo retention test (row 47).** Verdict only: the deciders see only `partyID` and the link's
  own state, so refusing a closed party needs a cross-aggregate read and a new rejection code; the
  test stays gated on the first billing consumer.
- **T12 and T06.** The code was done yesterday; the row edits (166, 167, the sort clause of row 86, the
  split of the two ledger rows) are written as a brief, not applied.
- **T15.** 28 of 50 deadline waits replaced; 22 in flight; 1 in `integration_test` not started; the
  verdict list is not in the TODO row.
- **T16.** The firefox `sync.spec.ts` (e) isolation repro was not run (load, and a sibling session's
  in-flight `go.mod` changes); the dashboardui page-size selector and browser smoke were not started
  (the sibling session works in dashboardui).
- **T23.** `dashboardui/README.md` was skipped for the same reason.
- **T07.** FEATURES metrics were not re-derived (`[quiet]`); hand test counts were left alone.
- **T13.** The e2e fast slice exists and the cached-revision warning exists (both already in the
  tree); the release playbook does not name the fast slice yet; the README dependency table was not
  regenerated, correctly: the working tree holds another session's `go.mod` changes.
- **T21.** The v5 inventory is trued; no codemod rule was added because each of R4 to R8 needs a
  recorded decision (they are rows C350 to C354 of the packet).
- **The corpus ratchet is red by growth:** `docs/` is at 75,219 lines against the pinned 74,908 before
  this report; I bump the baseline with this report so the gate is green again.

## c) Not started

- Landing passes 1 to 4 (CHANGELOGs, `TODO_LIST.md`, `flake.nix` and `ci.yml` wiring plus `AGENTS.md`
  rows and gotchas 75 and 76, the docs with the corpus baseline and manifest paragraph).
- T11, the annotation of the six live reports (it needs the final TODO rows and the packet).
- T27 and the quiet legs of T24 (`check-modules`, `coverage-gate`, erraudit TOTAL, bench-spike,
  seam benchmarks): refused, the one-minute load never came near 6.
- The `catalog/v4` bump to v4.16.1 (14 modules), the `[Unreleased]` wording pass over the ten train
  modules, an independent review of the agent-authored code.
- T03 and T04 (blocked on the root tag), every upstream filing and tag (owner acts).
- The firefox repro, the dashboardui page-size item, the dashboardui README pass.

## d) What is broken, and what I broke

1. ~~**Six hours of work sit uncommitted in a shared tree (157 files).** The daemon's build gates were~~ done — moot: superseded, the daemon committed the 198 files on its own at 2026-12-04 08:17 (`beb5c7d6`); origin carries them (rev-list against origin/master is 0 and 0, checked 2026-12-06) and the three origin reds are fixed (`988a388a`, `210ae902`, `beb5c7d6`)
   ~~starved by other repositories all night, and I kept dispatching instead of creating a commit~~
   ~~window. Until it commits, one `git stash` or restore by another session (gotcha 47) loses all of it,~~
   ~~and CI cannot see any of it: origin is still `b6d98172`, red on `test`, `lint (adminui)` and~~
   ~~`checks`, with all three causes fixed only in the working tree.~~
2. ~~**I helped starve the box.** Up to 20 concurrent subagents plus their `-race -count=3` runs on top~~ done — verified 2026-12-06: lesson recorded as part of gotcha 76 (docs/gotchas.md:309, "cap concurrency by the box, not by the plan", committed in `9352c72c`; AGENTS.md:176 index row)
   ~~of the other sessions; three of my agents have been waiting three hours for test runs that are~~
   ~~queued behind other projects' link steps.~~
3. ~~**I trusted "the daemon commits within minutes" for too long.** Commits stopped at 00:25; I noticed~~ done — verified 2026-12-06: lesson recorded as gotcha 76 (docs/gotchas.md:309, "land per wave and watch the daemon", committed in `9352c72c`; AGENTS.md:176)
   ~~the dirty count at about 02:00 and only diagnosed it at 03:55.~~
4. ~~**Strict release-train is red with real lag:** 14 requires pin go-cqrs-lite `catalog/v4` v4.16.0~~ done at `beb5c7d6`
   ~~while v4.16.1 is published (adminui, e2e/server, six examples, gfl-usermgmt, integration_test,~~
   ~~loginpage, setup, systemadapter, usermgmt). The bump is queued, not done: another session's~~
   ~~dependency work is in flight in the same `go.mod` files.~~
5. ~~**Hermetic builds are red while that sibling bump is in flight:** `GOWORK=off` fails in~~ done at `beb5c7d6`, `8dfbf7cf`
   ~~identity-model, setup and the provider modules on missing go.sum entries (among them~~
   ~~`golang.org/x/net v0.63.0`), so module isolation, route postures and verify-tag stay red until it~~
   ~~lands with complete sums. Not mine; I did not touch it.~~
6. **`/mnt/buildcache` is 78 % full** (220 G, 47 G free; it was 59 % on 2026-10-11) and the BuildFlow **→ routed to TODO_LIST P3 "Hardware watch: `/mnt/buildcache`" row and the owner decision packet rows C133 and C310 (section 3 HOST); readings in the host and fleet hygiene memo sections 1 and 2 (`beb5c7d6`); df on 2026-12-06: 66 % used, 72 G free**
   state database is 465 MiB. Both are owner decisions (memo drafted).
7. ~~**Caught on review, worth recording:** the T10 agent wrote a dated `[v4.0.0] - 2026-12-04` heading~~ done — verified 2026-12-06: legalparty-model/CHANGELOG.md:7 is `## [Unreleased]` and the file carries no dated heading (first committed in `beb5c7d6`)
   ~~into the new legalparty CHANGELOG for a tag that is not cut; I removed it. Two of my prompts~~
   ~~carried wrong facts (module import paths with `/v4`; "usermgmt must not import the root package",~~
   ~~which is the reverse of the pinned rule); the agents verified and corrected both.~~
8. ~~**No second pair of eyes.** Every green verdict in a) is self-reported by the agent that wrote the~~ done — moot: superseded, an independent scripts review and an independent Go production review ran in the 12-58 session (12-58 report a9 and a10, lines 17 and 18)
   ~~change. My own verification covered a handful of spots.~~

## e) What I should have done better

- Land per wave, then wait for the commit. I designed the lander funnel to serialize the hot files,
  but scheduled it for "the end", which on a daemon-shared tree is the one place it must never sit.
- Cap concurrency by the box, not by the plan: six to eight heavy agents at most here, read-only
  sweeps are cheap, `-race -count=3` runs are not.
- Check the daemon when the dirty count grows: `git log` once per wave would have shown the stall at
  00:30 instead of 04:00.
- Verify prompt facts with a ten-second grep before they become instructions (the import paths, the
  dependency direction).
- Put one reviewer agent on the code wave: the aliasing fix, the authz validation, the five wire-site
  changes and the 81 rewritten scripts deserve a second read before a tag rides on them.
- The T02 handover, the packet and the memo should have been landed as they were finished; a draft in
  `/tmp` is not a deliverable.
- What went right and is worth keeping: the scratch-copy red-green rule (no failing test ever sat in
  the tree), the sabotage proofs for every new gate, the verify-first sweeps (they found the stale
  TODO rows before anything was edited), and the N5 adjudication, where "document it" would have
  shipped a wire bug.

## f) Next, in order

1. ~~Stop every agent and give the daemon a quiet window until `git status` is clean; if it still does~~ done at `beb5c7d6`
   ~~not commit, the owner commits one snapshot (question g1).~~
2. ~~Before that commit: settle the three in-flight tasks (run their verifications on the quiet machine,~~ done at `beb5c7d6`, `4e186d1a`
   ~~or restore their edits if anything is red).~~
3. Push, watch CI to green, triage what the new commits turn up. **→ routed to the owner decision packet row C403 (section 1 TAG; it exists only in the uncommitted working tree, not at HEAD `763f726e`): CI stays red on the untagged OAuth2 role mapper until the train runs; the push half is done, origin/master is `763f726e` = HEAD on 2026-12-06**
4. ~~Landing 1: add the collected CHANGELOG bullets (root, identity-model, usermgmt, adminui,~~ done at `beb5c7d6`, `f07f32a3`
   ~~dashboardui) from `/tmp/cqrs-plan/land/`.~~
5. ~~Landing 2: apply the TODO lander brief (purge about 20 retired rows and 129 done items, split the~~ done at `0723fce4`, `8dfbf7cf`
   ~~two ledger rows, add the new rows, write the housekeeping bullet).~~
6. ~~Landing 3: wire the four gate and tool pairs into `flake.nix`, `check-modules` and `ci.yml`; add~~ done at `beb5c7d6`, `9352c72c`
   ~~the `AGENTS.md` gate row and gotchas 75 and 76.~~
7. ~~Landing 4: move the packet, the memo, the upstream drafts and index, and the N5 record into~~ done at `beb5c7d6`, `5a95bf70`, `d5ba4e2b`
   ~~`docs/`; name the fast slice in the release playbook; bump the corpus baseline with its ledger.~~
8. ~~T11: annotate the six live reports item by item against the final TODO rows and the packet.~~ done — in the working tree, uncommitted at HEAD 763f726e (verified 2026-12-06): the six reports sit under docs/status/archived/ (six RM status lines, 2026-11-27_23-08 to 2026-11-30_12-54) with zero open items (check-rows --strict, bare-rows and prose-items clean on all six); docs/status/TAIL_BASELINE reads 14 (19 at HEAD)
9. ~~Re-run the verify-tag dry runs and the `wave-tag` dry run for legalparty-model on the clean tree.~~ done — verified 2026-12-06 against the 12-58 report a16: the six verify-tag dry runs and the legalparty-model wave-tag dry run passed on the committed tree; its receipt directory /tmp/cqrs-plan/s12 is gone, so the passes are not re-runnable; no tag is cut (git tag -l v4.20.0 is empty) and the real runs wait on packet row C101
10. Hand the owner the train commands (packet section 0) and the dashboardui BREAKING question (g2). **→ routed to the owner decision packet section 0 "One tag moves the most: the root v4.20.0 train" and table row C349 (section 1 TAG); dashboardui/CHANGELOG.md:11 still carries the BREAKING bullet**
11. ~~Bump `catalog/v4` to v4.16.1 across the 14 modules once no `go.mod` work is in flight.~~ done at `beb5c7d6`
12. ~~Regenerate the README dependency table on the clean tree.~~ done at `685ad6a2`
13. ~~Replace the remaining deadline waits (root, setup, dashboardui, integration_test) and write the~~ done at `beb5c7d6`, `4e186d1a`
    ~~verdict list.~~
14. ~~An independent review of tonight's code: `identity-model/fold.go`, `authz_policies.go`,~~ done — verified 2026-12-06 against the 12-58 report a9 and a10 (lines 17 and 18): the independent scripts review and the independent Go production review ran and their findings are fixed; a review leaves no commit of its own
    ~~`transport/event_sse.go`, `dashboardui/export.go`, the six new scripts, the rewritten scripts.~~
15. `nix run .#check-modules` end to end on a quiet machine, then `coverage-gate`, the erraudit TOTAL **→ routed to TODO_LIST P2 "Standing gate receipts on a quiet HEAD: `nix run .#check-modules` as one composite, `.#coverage-gate` per module with the ambient Go, and `.#check-erraudit-strict`" row; the erraudit TOTAL leg is already written in the working tree, uncommitted at HEAD `763f726e` (AGENTS.md:36, TOTAL=456; HEAD reads 354); the bench legs sit in the P2 sub-rows "round-45 (10-31 §f)" and "Idle-machine benchmark re-measure for the seam"**
    receipt and the bench receipts (T27, T24).
16. The full root suite with `-race`, the adminui e2e battery and `nix run .#e2e-fast-slice` for the **→ routed to TODO_LIST P2 "Standing gate receipts on a quiet HEAD: `nix run .#check-modules` as one composite, `.#coverage-gate` per module with the ambient Go, and `.#check-erraudit-strict`" row for the quiet repeat of the root suite with `-race`; the browser half is done 2026-12-06 (the chromium battery passed 154 tests) and the root suite ran green with `-race` on 2026-12-06 at 07:35 on a loaded machine**
    CSP, README and transport changes.
17. The firefox `sync.spec.ts` (e) isolation repro, or a recorded verdict. **→ routed to TODO_LIST P2 "Firefox cross-engine divergences" row (leg e remains the one open investigation)**
18. The dashboardui page-size selector and smoke, and the dashboardui README pass, after the sibling **→ routed to TODO_LIST P2 "dashboardui 09-48 self-review tails (harvested 2026-10-24)" row (page-size selector, browser smoke) and P3 "dashboardui/README.md config-table truth pass (`go doc` over `Config`)" row**
    session.
19. ~~Align the 12 sibling lint configs to `go: "1.27"` with a full lint run per module.~~ done at `beb5c7d6`, `4fa3137a`, `5957a6de`
20. ~~Lint `e2e/server`: a `.golangci.yml` and a CI matrix entry.~~ done at `5957a6de`, `aef21302`
21. A `setup.Config` CSPBuilder passthrough (the bundle hardwires the default stack). **→ routed to TODO_LIST P3 "Add a `setup.Config` CSPBuilder passthrough" row (setup/bundle.go untouched since 2026-11-30)**
22. Switch the demo wire in `examples/basic/main.go` to the identity form with the props-seam **→ routed to TODO_LIST P3 "Examples/basic demo wire: emit the identity form of the stream ID" row (examples/basic/main.go untouched since 2026-11-07)**
    conversion.
23. The `[Unreleased]` wording pass over the ten train modules; true `CURRENT_FOCUS.md` (24 and 32 **→ routed to TODO_LIST P2 "`[Unreleased]` wording and claims pass for usermgmt, identity-model and usermgmt/oauth2" row; the CURRENT_FOCUS.md half is done 2026-12-06 and eight of the eleven changelogs had their pass in the working tree**
    bullets, the active thread).
24. ~~Record the two new gotchas (shared build cache; a new spec goes in only after it passed once) and~~ done at `9352c72c`, `beb5c7d6`
    ~~the date truth on the script-size paragraph and two root CHANGELOG bullets.~~
25. Retire or narrow the moot upstream drafts (storage state-shape stamp, go-health method-less **→ routed to TODO_LIST P2 sub-row "Upstream filings (owner decision which/whether)" under the row "samber/do × health SUPERB round follow-through (opened 2026-10-09)" (leg a, the samber/do dedupe against samber/do#75) and the P2 "Upstream ask drafts batch (owner-gated; harvested 2026-10-24)" row; the retire-or-narrow half landed at `a06078df` (status lines MOOT, NARROWED and DEDUPE, dated 2026-12-04, in the three drafts)**
    routes) and dedupe the samber/do draft against samber/do#75.
26. The owner answers the packet: 87 rows, the retire candidates, the veto list for today's executed **→ routed to the owner decision packet sections 1 to 5 (87 open table rows on 2026-12-06: 8 TAG, 11 FILE, 8 HOST, 42 DECIDE, 18 TICK; the working tree copy differs from HEAD `763f726e`, uncommitted); the owner acts**
    defaults.
27. The codemod decisions R4 to R8 (packet C350 to C354) and the `RequireSession` home (C313). **→ routed to the owner decision packet rows C350 to C354 (section 4 DECIDE, the codemod decisions R4 to R8); the `RequireSession` home half (C313) is decided: setup, a DECIDED bullet in packet section 6, its TODO row retired 2026-12-05**
28. audit-all: re-measure after T11; the pin stays 263 until the owner ticks C130. **→ routed to TODO_LIST P2 "`docs-gates audit-all` is RED" row; the owner ticks C130 (packet section 4 DECIDE)**
29. ~~Archive round-25 with the derived pass label once T11 resolves the six reports.~~ done — in the working tree, uncommitted at HEAD 763f726e (verified 2026-12-06): docs/status/archived/README.md carries six "round-25 (2026-12-06)" rows marked ARCHIVE and the six reports are renamed into docs/status/archived/ (six RM status lines); docs/status/TAIL_BASELINE reads 14 (19 at HEAD)
30. Host decisions from the memo: the BuildFlow state database, `/mnt/buildcache`, commit `c830330e3`. **→ routed to the owner decision packet rows C133 and C310 (section 3 HOST), the TODO_LIST P2 "Recover or drop the never-merged BuildFlow fix `c830330e3` (owner-gated; the old two-checkouts premise is stale, the lowercase tree is gone)" row and the P3 "Hardware watch: `/mnt/buildcache`" row; the memo landed at `beb5c7d6`**
31. Ask whether the daemon's build gate should skip above a load threshold (packet C304); tonight it **→ routed to TODO_LIST P2 sub-row "A per-module `go build` and `go vet` guard before a heuristic commit lands" and the owner decision packet row C304 (section 2 FILE); both name the build guard, neither a load threshold**
    starved every repo it serves.
32. ~~Write the manager lesson into the project AGENTS.md: land per wave, cap subagents, watch the~~ done at `9352c72c`
    ~~daemon.~~
33. ~~`integration_test`: its one deadline-wait sleep and its missing module tag.~~ done — the sleep half landed at `4e186d1a` (confirm with `git cat-file -t 4e186d1a`); the module-tag half closed on 2026-12-06 when the clause was retired from the TODO sub-row (no gate expects an integration_test tag: the module path carries no version suffix and no such tag exists)
34. Retire the tracker-hardening row once its last items are verified against the tree. **→ routed to TODO_LIST P2 "Tracker hardening after the ghost Node suite" row**
35. Local shellcheck parity: bump the flake's shellcheck when nixpkgs carries v0.12.0. **→ routed to TODO_LIST P3 "Local shellcheck parity" row**
36. After the tag: T03 (`examples/basic` on the seam), T04 (the bump sweep and the **→ routed to TODO_LIST P3 "Convert `examples/basic` to the props seam and extend the browser gate" row and P3 "Client tracking, setup stage: land after the next root tag (2026-11-28)" row (blocked on root v4.20.0)**
    client-tracking setup stage).
37. After the tag: the legalparty-model first tag and the issues the train closes (#46, #47). **→ routed to TODO_LIST P1 "Run the identity-merge release train and close #46/#47" row (no legalparty-model tag exists on 2026-12-06)**
38. Stripe M03 is executable (trigger fired); it stays off the active thread by decision. **→ routed to TODO_LIST P3 "Stripe billing bounded context" row**
39. Re-check the SidebarNav criteria at the next templ-components pin (criterion 2 still unmet). **→ routed to TODO_LIST P2 "SidebarNav revisit criteria (dashboardui)" row**
40. Re-run the quarterly README to FEATURES sweep on its due date (about 2027-01-17). **→ routed to TODO_LIST P2 "Quarterly README↔FEATURES claim-sweep (recurring ritual, opened 2026-10-17)" row**

## g) Questions I cannot answer myself

1. ~~**Commit authority tonight.** The daemon has not committed since 00:25 (its build gates are busy~~ done — moot: superseded, the daemon committed on its own at 2026-12-04 08:17 (`beb5c7d6`, 198 files under its own heuristic message); no hand commit was made for it
   ~~on other repositories at load 357) and 157 files are waiting. May I make one snapshot commit~~
   ~~myself once the three running tasks are settled and the tree is green, or will you push the daemon~~
   ~~or commit it? I am not allowed to commit without your word.~~
2. **The dashboardui BREAKING change.** `dashboardui`'s unreleased section removes the `/-/` route **→ routed to the owner decision packet row C349 (section 1 TAG); dashboardui/CHANGELOG.md:11 still carries the BREAKING bullet; asked again as 12-58 g3 and 21-05 f15**
   prefix with no aliases or redirects. Inside the shared v4 train that cannot ship as a minor: cut
   dashboardui as v5.0.0 on its own, defer that bullet to the v5 window and ship the rest as v4.19.0,
   or ship it as v4.19.0 with a migration note?
3. ~~**The sibling session's dependency bump.** Six `go.mod` and `go.sum` files (root, adminui,~~ done — moot: superseded, the sibling sweep landed with complete sums in `beb5c7d6` (pickaxe golang.org/x/net v0.63.0 on go.sum); the tidy residue was repaired by `8dfbf7cf` (23 go.sum files; 21-05 report b5: 32 of 32 modules tidy-clean)
   ~~identity-model, loginpage, usermgmt, usermgmt/webauthn) are modified by another session and leave~~
   ~~hermetic builds without go.sum entries. Is that work about to land, or should I complete the sums~~
   ~~myself? I did not touch those files.~~

I am now waiting.
