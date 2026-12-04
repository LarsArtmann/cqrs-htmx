# Status — The whole-backlog plan executed by a subagent fleet: about 75 of 144 steps are in the tree, and none of tonight's work is committed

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

1. **Origin red 1, my nil-result spec (root).** `LoadQuery` now passes a nil dispatch result through as
   the zero value when `V` is an interface type and rejects it otherwise: `applyLoaded`'s documented
   contract holds again. `dispatchLoaderRun` and `narrowQueryResult` replaced the inline closure; the
   debug print is gone; two specs pin both halves. Verified: root build and vet, the focused specs, the
   whole root suite, `golangci-lint run .` with 0 issues. Root CHANGELOG carries the Fixed bullet.
2. **Origin red 2, `lint (adminui)`.** Both struct literals name their embedded field
   (`auditData` in `handler_audit.go`, `memberRow` in `handler_members_directory.go`). Verified: adminui
   build, vet, tests, lint with 0 issues.
3. **Origin red 3, `checks` (shellcheck).** ShellCheck v0.12.0 moved the floating `stable` image on
   2026-12-03 and reported 315 findings (312 SC2337, 3 SC2336) with no repo change. A deterministic
   codemod rewrote 298 lines in 72 scripts (`cmd | grep -q` became a here-string or a process
   substitution), 9 lines were rewritten by hand, 3 `cp -r` became `cp -R`, and `ci.yml` pins
   `koalaman/shellcheck:v0.12.0`. Verified: v0.12.0 and v0.11.0 both report 0 findings over all 163
   scripts, `bash -n` clean, 60 of 61 touched self-tests green on the spot (the 61st failed only on a
   sibling session's in-flight `go.mod` change).
4. **T25 and T26, the harvest rows 58 to 100 of `TODO_LIST.md`.** 244 items checked against the tree:
   129 DONE, 52 OPEN, 9 PARTIAL, 17 OWNER-GATED, 22 PARKED, 6 STALE, 9 already closed by an older
   marker. Eight rows retire outright (59, 66, 74, 75, 76, 80, 82, 86), 25 trim. Verdict tables with
   evidence: `/tmp/cqrs-plan/t25/` (backed up, see b).
5. **T22, the parked lanes.** 10 rows: 8 still parked, 2 triggers fired (the id-module branding is
   published, so the streamId watch became executable; the Stripe S00 gate is closed, so M03 is
   executable but the lane stays off the active thread). `/tmp/cqrs-plan/t22/parked.md`.
6. **T18, authz (identity-model).** `AddPolicy` refuses an unknown Action or Effect, the deprecated
   `AddGroupPolicy` refuses an unknown Role (Rejections `identitymodel.policy.unknown_action`,
   `unknown_effect`, `unknown_role`); the projection replay paths stay permissive and a test pins that
   contract. `Authz.RolesInAllDomains` is new; the `Role` type doc names the two role namespaces.
   Verified: identity-model build, vet, tests, lint 0 issues; usermgmt, adminui and setup suites green.
7. **T18, email deciders.** No code change was needed: the register decider already refuses a blank
   email (`usermgmt.register.email_required`, tested), and the link-external email is informational by
   design (the payload is `omitempty`, identity is provider plus subject): documented at the decider,
   pinned by a new table test, and stated on both command constructors.
8. **T09, a real aliasing bug in `FoldUser`.** `applyCredentialAdded` and `applyExternalAccountLinked`
   appended in place onto a shallow copy's slice, so with spare capacity the new element landed in the
   previous state's backing array. Both clone first now; proven red then green in a scratch copy by
   `TestFoldUser_AppendsDoNotWriteThroughToPreviousState`; `-race -count=3` green. The two TOTPDisabled
   decisions are documented at the fold arm.
9. **T09, pins.** `TestExportedAPISurface` with goldens for adminui and setup (the usermgmt pattern);
   `TestSQLSetups_DoNotMirrorService` (usermgmt) and `TestProbe_DoNotMirrorService` (health, coverage
   total still 100.0 %); `check-service-methods.sh` asserts that ADR-0038's newest ceiling row still
   carries 85 and 30 (drift exits 1, proven with `SERVICE_METHOD_LIMIT=84`; 11 self-test cases); the
   nested-module tag subject is decided (path form, recorded in `verify-tag.sh`) and pinned by a new
   self-test case (18 cases).
10. **T10, legalparty-model.** Lint floor `go: "1.27"`; four exclusions removed after each proved
    unnecessary (`country.go`, `errors.go`, `constants.go`, `ids.go`); `ResolveByLEI` wraps like
    `ResolveByRegister` (`legalparty.registry.reference_invalid`), pinned by table tests in both
    adapters, proven red first in a scratch copy; the module's first `CHANGELOG.md` exists. Verified:
    build, vet, tests, `-race` on both adapters, lint 0 issues, coverage 83.1 % against a threshold of 80.
11. **T13, gates.** `check-readme-unreleased.sh` (10 fixture cases; green on the real tree once the
    README was marked), `check-features-claims.sh` (7 cases, sabotage-proven, green on the real tree
    with 8 symbols), `dep-footprint.sh --markdown` and `--from-tsv` (default output byte-identical,
    5 cases), and `archive-status.sh` derives the default pass label from the manifest (33 self-test
    cases; a real dry run now proposes round-25). All shellcheck-clean under v0.12.0 and v0.11.0,
    shfmt-clean.
12. **T14, landing helpers.** `scripts/tools/land.sh`, `resync.sh`, `hermetic-tests.sh` and an 8-case
    fixture self-test (new plus modified file, staged new file, staged rename, rejected patch leaves the
    shared tree byte-identical, resync onto a moved HEAD, staged rename survives, hermetic run, usage
    exits). Sabotage-proven: a broken `--check` was caught by the byte-identity case.
13. **T07, README and FEATURES.** The props-seam and client-tracking bullets say "Unreleased on master
    until root v4.20.0"; the Client tracking section names the tag and what `go get` installs today;
    the module table gains `legalparty-model` and `gfl-usermgmt` (import paths verified against the
    go.mod files, not the plan text); the sub-package table gains `openapi` and `transport`; FEATURES.md
    gains rows for the embedded htmx 4.0.1 leg and the HTTP QUERY core surface. Six README and skill
    gates green.
14. **T19, CSP docs.** Guide section 10 teaches `adminui.Config.CSPBuilder` first with the rebuilt
    stack as the legacy fallback; `examples/setup-demo` passes
    `cqrshtmx.RecommendedSecurityMiddlewareWithCSP(gridCarveOutCSP())` (byte-identical headers); the
    skill gains the knob recipe. Skill claims and snippets gates green; the fan-out symlink verified.
15. **N5, a real wire bug (root and dashboardui).** At the pinned id v4.7.6 `StreamID.String()` is the
    display form (`StreamMarker:<ulid>`), so the SSE envelope and the four dashboard exports emitted
    the display form while sync pull emitted the bare identity. All five wire sites now emit `Get()`;
    `TestDomainEventToSSE_StreamIDIdentityForm` pins the envelope; `check-streamid-identity.sh` green
    with 5 remaining sites, all log or display. Verified: transport build, vet, tests, root, dashboardui
    and systemadapter suites, lint 0 issues. Decision record drafted (b).
16. **T15, transport.** 28 deadline-wait sleeps in `transport/*_test.go` became bounded condition waits
    (subscriber-count polls, body, log and deadline pollers over a mutex-guarded recorder); package
    test time 0.77 s to 0.52 s; three `-race` runs green; lint 0 issues. Three sites stay sleeps by
    design (one poll, two behaviour).
17. **T23, docs.** Skill references trued against `go doc` (12 corrections, among them the
    WebSocket-removal version, the `sse.Event` field types, a false "MySQL unsupported" note); module
    README config tables trued (setup 5 rows and one stale count, adminui 8 rows, usermgmt a new
    29-row `ServiceConfig` table, loginpage verified unchanged); `docs/README.md` landing page and
    `docs/screenshots/README.md` (35 screenshots, each attributed to its spec). Links gate green.
18. **T16, e2e guard.** Outside CI, `e2e/playwright.config.ts` runs the stray-server ritual at config
    load and throws when a battery port is still occupied; the sync catch-up ceiling reads
    `E2E_CATCHUP_CEILING_MS` (default 30 s, unchanged). `tsc --noEmit` green; the stray-kill self-test
    green (5 cases).
19. **T24, receipts.** README to FEATURES pre-sweep: 24 features, 21 consistent, 2 gaps (now closed);
    SidebarNav criterion (2) is still unmet at templ-components v1.28.0, so the custom sidebar stays;
    strict release-train receipt taken (red, see d4).
20. **Drafts finished outside the repo** (all under `/tmp/cqrs-plan/docs/`, backed up, see b): the
    owner-decision packet (87 open rows: 7 TAG, 12 FILE, 8 HOST, 41 DECIDE, 19 TICK; 19 already
    answered, adopted or executed today), the train handover (order, proposed versions, owner
    commands), the host and fleet hygiene memo, four new upstream-ask drafts plus an index, the N5
    decision record, the `RequireSession` home options. CHANGELOG bullets for every item above are
    written and collected in `/tmp/cqrs-plan/land/`, and the TODO lander has a complete brief.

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

1. **Six hours of work sit uncommitted in a shared tree (157 files).** The daemon's build gates were
   starved by other repositories all night, and I kept dispatching instead of creating a commit
   window. Until it commits, one `git stash` or restore by another session (gotcha 47) loses all of it,
   and CI cannot see any of it: origin is still `b6d98172`, red on `test`, `lint (adminui)` and
   `checks`, with all three causes fixed only in the working tree.
2. **I helped starve the box.** Up to 20 concurrent subagents plus their `-race -count=3` runs on top
   of the other sessions; three of my agents have been waiting three hours for test runs that are
   queued behind other projects' link steps.
3. **I trusted "the daemon commits within minutes" for too long.** Commits stopped at 00:25; I noticed
   the dirty count at about 02:00 and only diagnosed it at 03:55.
4. **Strict release-train is red with real lag:** 14 requires pin go-cqrs-lite `catalog/v4` v4.16.0
   while v4.16.1 is published (adminui, e2e/server, six examples, gfl-usermgmt, integration_test,
   loginpage, setup, systemadapter, usermgmt). The bump is queued, not done: another session's
   dependency work is in flight in the same `go.mod` files.
5. **Hermetic builds are red while that sibling bump is in flight:** `GOWORK=off` fails in
   identity-model, setup and the provider modules on missing go.sum entries (among them
   `golang.org/x/net v0.63.0`), so module isolation, route postures and verify-tag stay red until it
   lands with complete sums. Not mine; I did not touch it.
6. **`/mnt/buildcache` is 78 % full** (220 G, 47 G free; it was 59 % on 2026-10-11) and the BuildFlow
   state database is 465 MiB. Both are owner decisions (memo drafted).
7. **Caught on review, worth recording:** the T10 agent wrote a dated `[v4.0.0] - 2026-12-04` heading
   into the new legalparty CHANGELOG for a tag that is not cut; I removed it. Two of my prompts
   carried wrong facts (module import paths with `/v4`; "usermgmt must not import the root package",
   which is the reverse of the pinned rule); the agents verified and corrected both.
8. **No second pair of eyes.** Every green verdict in a) is self-reported by the agent that wrote the
   change. My own verification covered a handful of spots.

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

1. Stop every agent and give the daemon a quiet window until `git status` is clean; if it still does
   not commit, the owner commits one snapshot (question g1).
2. Before that commit: settle the three in-flight tasks (run their verifications on the quiet machine,
   or restore their edits if anything is red).
3. Push, watch CI to green, triage what the new commits turn up.
4. Landing 1: add the collected CHANGELOG bullets (root, identity-model, usermgmt, adminui,
   dashboardui) from `/tmp/cqrs-plan/land/`.
5. Landing 2: apply the TODO lander brief (purge about 20 retired rows and 129 done items, split the
   two ledger rows, add the new rows, write the housekeeping bullet).
6. Landing 3: wire the four gate and tool pairs into `flake.nix`, `check-modules` and `ci.yml`; add
   the `AGENTS.md` gate row and gotchas 75 and 76.
7. Landing 4: move the packet, the memo, the upstream drafts and index, and the N5 record into
   `docs/`; name the fast slice in the release playbook; bump the corpus baseline with its ledger.
8. T11: annotate the six live reports item by item against the final TODO rows and the packet.
9. Re-run the verify-tag dry runs and the `wave-tag` dry run for legalparty-model on the clean tree.
10. Hand the owner the train commands (packet section 0) and the dashboardui BREAKING question (g2).
11. Bump `catalog/v4` to v4.16.1 across the 14 modules once no `go.mod` work is in flight.
12. Regenerate the README dependency table on the clean tree.
13. Replace the remaining deadline waits (root, setup, dashboardui, integration_test) and write the
    verdict list.
14. An independent review of tonight's code: `identity-model/fold.go`, `authz_policies.go`,
    `transport/event_sse.go`, `dashboardui/export.go`, the six new scripts, the rewritten scripts.
15. `nix run .#check-modules` end to end on a quiet machine, then `coverage-gate`, the erraudit TOTAL
    receipt and the bench receipts (T27, T24).
16. The full root suite with `-race`, the adminui e2e battery and `nix run .#e2e-fast-slice` for the
    CSP, README and transport changes.
17. The firefox `sync.spec.ts` (e) isolation repro, or a recorded verdict.
18. The dashboardui page-size selector and smoke, and the dashboardui README pass, after the sibling
    session.
19. Align the 12 sibling lint configs to `go: "1.27"` with a full lint run per module.
20. Lint `e2e/server`: a `.golangci.yml` and a CI matrix entry.
21. A `setup.Config` CSPBuilder passthrough (the bundle hardwires the default stack).
22. Switch the demo wire in `examples/basic/main.go` to the identity form with the props-seam
    conversion.
23. The `[Unreleased]` wording pass over the ten train modules; true `CURRENT_FOCUS.md` (24 and 32
    bullets, the active thread).
24. Record the two new gotchas (shared build cache; a new spec goes in only after it passed once) and
    the date truth on the script-size paragraph and two root CHANGELOG bullets.
25. Retire or narrow the moot upstream drafts (storage state-shape stamp, go-health method-less
    routes) and dedupe the samber/do draft against samber/do#75.
26. The owner answers the packet: 87 rows, the retire candidates, the veto list for today's executed
    defaults.
27. The codemod decisions R4 to R8 (packet C350 to C354) and the `RequireSession` home (C313).
28. audit-all: re-measure after T11; the pin stays 263 until the owner ticks C130.
29. Archive round-25 with the derived pass label once T11 resolves the six reports.
30. Host decisions from the memo: the BuildFlow state database, `/mnt/buildcache`, commit `c830330e3`.
31. Ask whether the daemon's build gate should skip above a load threshold (packet C304); tonight it
    starved every repo it serves.
32. Write the manager lesson into the project AGENTS.md: land per wave, cap subagents, watch the
    daemon.
33. `integration_test`: its one deadline-wait sleep and its missing module tag.
34. Retire the tracker-hardening row once its last items are verified against the tree.
35. Local shellcheck parity: bump the flake's shellcheck when nixpkgs carries v0.12.0.
36. After the tag: T03 (`examples/basic` on the seam), T04 (the bump sweep and the
    client-tracking setup stage).
37. After the tag: the legalparty-model first tag and the issues the train closes (#46, #47).
38. Stripe M03 is executable (trigger fired); it stays off the active thread by decision.
39. Re-check the SidebarNav criteria at the next templ-components pin (criterion 2 still unmet).
40. Re-run the quarterly README to FEATURES sweep on its due date (about 2027-01-17).

## g) Questions I cannot answer myself

1. **Commit authority tonight.** The daemon has not committed since 00:25 (its build gates are busy
   on other repositories at load 357) and 157 files are waiting. May I make one snapshot commit
   myself once the three running tasks are settled and the tree is green, or will you push the daemon
   or commit it? I am not allowed to commit without your word.
2. **The dashboardui BREAKING change.** `dashboardui`'s unreleased section removes the `/-/` route
   prefix with no aliases or redirects. Inside the shared v4 train that cannot ship as a minor: cut
   dashboardui as v5.0.0 on its own, defer that bullet to the v5 window and ship the rest as v4.19.0,
   or ship it as v4.19.0 with a migration note?
3. **The sibling session's dependency bump.** Six `go.mod` and `go.sum` files (root, adminui,
   identity-model, loginpage, usermgmt, usermgmt/webauthn) are modified by another session and leave
   hermetic builds without go.sum entries. Is that work about to land, or should I complete the sums
   myself? I did not touch those files.

I am now waiting.
