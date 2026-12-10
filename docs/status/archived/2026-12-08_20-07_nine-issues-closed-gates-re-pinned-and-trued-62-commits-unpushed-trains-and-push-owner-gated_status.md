# Status: nine issues closed, gates re-pinned and trued, landing still open (2026-12-08 20:07)

> **ANNOTATED 2026-12-10** — ~~every open item in this report is resolved~~ **ARCHIVED 2026-12-10 (round-27 (2026-12-10)).**
> The next session in the same arc is [`2026-12-09_22-44_buildflow-remediation-templ-guard-fix-family-sweep-and-train-readiness_status.md`](../2026-12-09_22-44_buildflow-remediation-templ-guard-fix-family-sweep-and-train-readiness_status.md), which same buildflow-remediation thread continued; all nine issue receipts verified closed and the gates re-trued by the 12-09 passes.
> Nothing here is a live work item: it is kept as the session's evidence.

**Scope.** The tail of the nine-issue manager pass, 2026-12-08 from about 14:30 to 20:07 CET (the
first timestamped receipt is 15:06; the pass was interrupted once and resumed, its first part is
the 11:36 report of 2026-12-07). The brief was the same order, sent again: read, break down,
execute and verify one step at a time, keep going until everything works. What was left when this
part started: triage the branching-flow gate, repair the tidy sweep, re-run the gates, post the
nine closing comments and close the issues. The tree: HEAD `39578b7d` (read at 20:06) plus 12
uncommitted files (§h).

**Verified here** (run from the repo root unless a path is given):

- `gh issue view N --json state --jq .state` for N in 43, 45, 46, 47, 49, 50, 51, 52, 53: `CLOSED`
  for all nine (15:33). Each has one new comment by LarsArtmann (15:11 to 15:33), 239 to 1475
  characters, links in §a.
- `git grep` of every test and symbol the nine comments cite, against `origin/master`
  (`5f7a096b`, fetched 15:0x): all present. The one exception, a setup end-to-end test for #49,
  is not on origin and is not cited.
- `GOEXPERIMENT=jsonv2 go test` battery on the final tree at that time
  (`/tmp/receipts-final.txt`, 15:06, seven commands, all rc 0):
  `./legalparty-model/...` ok; `./usermgmt/ -run TestService_MergeUsers` ok 0.441 s;
  `./usermgmt/ -run 'TestService_MergeTenants|TestService_RenameTenant|TestService_UniqueTenantNames'`
  ok 0.328 s; `./setup/ -run TestOAuth2RoleMapper_AdminAuthorizerSeesIdpRoles -v` PASS, ok
  0.110 s; `./usermgmt/ -run TestOAuth2RoleMapper` ok 0.427 s; `./adminui/` ok 10.483 s;
  `. ./htmx/` ok 24.007 s and 0.020 s.
- After the last code change (the adminui merge test, 19:3x): `go test ./adminui/ -count=1` ok
  10.934 s; `go test ./setup/ ./examples/async-startup-demo/ ./examples/setup-demo/ -count=1`
  ok (setup 17.396 s, setup-demo 0.361 s, the other has no test files); workspace build of the
  three rc 0.
- Hermetic lint (`GOWORK=off GOFLAGS=-mod=mod golangci-lint run ./...`, CI parity): 0 issues in
  adminui (twice), identity-model, examples/async-startup-demo, examples/setup-demo,
  integration_test; setup has 1 typecheck finding, the tag gap (`setup.go:237`, unknown field
  `OAuth2RoleMapper` at the published usermgmt tag).
- `nix run .#check-modules`, one run, 2 h 10 min, finished about 17:50: 9 of 126 checks failed
  (§b2 names them).
- `bash scripts/tools/tidy-sweep.sh --fix`: 32 modules tidy. `bash scripts/checks/check-go-mod-tidy.sh`:
  rc 0, "32 module(s) tidy-clean", run four times, the last after every hermetic lint.
- `nix run .#check-branching-flow`: OK, "+0 added, -0 removed" (twice, before and after the last
  code change).
- `bash scripts/checks/check-release-train.sh --strict-lag 0`: rc 0, "0 unpublished, 0
  replace-exempted, 0 train lag" after the endpoints alignment (rc 3 with 4 train lag before it).
- `bash scripts/checks/check-dep-budgets.sh`: rc 1. Root is the only offender: 22 deps against
  the budget 19. adminui is 12 of 12 (it was 13 of 12 this morning).
- Quick gates, all green on the final tree: shellcheck (172 scripts), conflict-markers (2306
  files), todo-hygiene (171 rows, 0 violations), root-size (60 files, 11073 LOC), root-clusters,
  corpus ratchet (baseline 78287), tail ratchet (baseline 14, before this report).
- `git rev-list --count origin/master..HEAD`: 62; `HEAD..origin/master`: 0.
- CI run 47857174019 on `5f7a096b` (`gh run view --log-failed`): nine failed jobs, three causes
  (§b3).
- The auto-commit daemon: last commit of this repo `39578b7d` at 17:55:01; its journal prints
  "batch queue full, will retry on next stale sweep" for this project every minute from 19:17 to
  20:05.

**NOT verified here:**

- No full composite after the last two fixes (the endpoints alignment, the adminui dependency
  fix). The run takes 2 h 10 m under load; single gates stand in. The expected count, 8 of 126,
  is arithmetic, not a measurement.
- No browser battery, no `-race` run, no coverage gate, no bench-spike, no cqrs-lint, no
  docs-gates battery, no `check-codegen` on the final tree. The 11:36 report already records the
  `check-codegen` second loop as red (formatter drift in `adminui/audit.templ`); untouched.
- Hermetic tests of usermgmt and setup against published tags: not run, they cannot pass until
  the tags exist. Only their lint was run.
- The 12 uncommitted files can still be changed by the daemon's own run. A durable copy of the
  diff is at `~/.local/state/cqrs-htmx-backups/2026-12-08_uncommitted-after-nine-issue-pass.patch`
  (208 lines, written 20:07).
- PR #48 and PR #42: state read from the queue and `gh pr view` only, no review.

## a) FULLY DONE

1. **The nine issues are closed with evidence comments** (the order posted: 51, 52, 53, 50, 49,
   47, 46, 45, 43):
   [#51](https://github.com/LarsArtmann/cqrs-htmx/issues/51#issuecomment-7521300614),
   [#52](https://github.com/LarsArtmann/cqrs-htmx/issues/52#issuecomment-7521387296),
   [#53](https://github.com/LarsArtmann/cqrs-htmx/issues/53#issuecomment-7521466220),
   [#50](https://github.com/LarsArtmann/cqrs-htmx/issues/50#issuecomment-7521551699),
   [#49](https://github.com/LarsArtmann/cqrs-htmx/issues/49#issuecomment-7521630236),
   [#47](https://github.com/LarsArtmann/cqrs-htmx/issues/47#issuecomment-7521707838),
   [#46](https://github.com/LarsArtmann/cqrs-htmx/issues/46#issuecomment-7521773933),
   [#45](https://github.com/LarsArtmann/cqrs-htmx/issues/45#issuecomment-7521847283),
   [#43](https://github.com/LarsArtmann/cqrs-htmx/issues/43#issuecomment-7521932381).
   Every comment passed the voice checker (0 FAIL, 0 WARN, nine of nine), cites only what is on
   `origin/master`, and names the train that releases it. The four queued keys were marked done in
   the dispatch queue (`nextd done`, one key at a time: 46, 47, 43, 45).
2. **adminui has one navigation type.** `NavLink` is the type the sidebar renders from and the
   type a `LayoutFunc` receives; the private twin is gone (`adminui/layoutfunc.go:120`,
   `adminui/models.go`, `adminui/handler.go`, the exhaustruct exemption at
   `adminui/.golangci.yml:96`). Evidence: adminui suite ok, hermetic lint 0 issues.
3. **identity-model flag parameter moved last** (`identity-model/authz_policies.go:212`, one Z.ai
   worker, three call sites). Evidence: build, vet, test ok 0.084 s; hermetic lint 0 issues.
4. **Branching-flow baseline re-pinned 249 to 251**, with a ledger row
   (`docs/analysis/triage-decisions.md:73`). Two findings were fixed at source, two accepted under
   existing verdicts (the `PageMeta` view-model pair). The tool fact learned is recorded in
   `docs/analysis/README.md`, gotcha 26 and the AGENTS row: since tool 0.6.7 the differ keys a
   finding by rule, file, line and column, so a line shift reads as added (measured with a temp
   baseline: one shifted line gives "+1 added, -1 removed").
5. **Tidy**: 32 modules tidy-clean, so the CI `mod-tidy` job goes green on the next push.
6. **`httputil/endpoints` aligned v0.1.0 to v0.2.0** in its four indirect pins
   (`examples/async-startup-demo`, `examples/setup-demo`, `integration_test`, `setup`; go.mod and
   go.sum only, 8 insertions and 8 deletions). It was the whole of the strict release-train lag.
   Evidence: that gate rc 0; hermetic lint 0 issues in the three buildable modules; workspace
   tests ok.
7. **adminui back inside its dependency budget** (12 of 12). `adminui/merge_test.go:231` had made
   `go-cqrs-lite/event/v4` a direct require for one type assertion; it now reads the stream of
   the loser through `Service.Journal().Load` with the `id/v4` package adminui already required.
   Evidence: the four merge route tests PASS; full suite ok; hermetic lint 0; tidy gate rc 0.
8. **Docs trued**: the train order in `TODO_LIST.md:24` (identity-model first, then
   `usermgmt/oauth2`, root, usermgmt, the rest; #49 added), the corpus ledger paragraph for this
   pass (`docs/status/README.md:357`), the AGENTS branching-flow row, the gate script's header
   comment.
9. **Receipts in the six long comments** were refreshed from the 15:06 battery before posting
   (every `ok` line byte-identical to the battery output, tabs included).

## b) PARTIALLY DONE

1. **Landing on origin.** 62 commits are unpushed and 12 files are uncommitted (§h). What works:
   every gate the push hook runs is green on the final tree (release-train strict, version-drift
   in the composite, tidy). Open: the push itself and the commit of the 12 files. Blocker: the
   auto-commit queue is full and my rules forbid commit and push without your word. Effort: S.
2. **The composite gate.** Measured before the last two fixes: 9 of 126 red. After them the
   expected reds are 8: `module-isolation`, `module-isolation-examples`, `lint-sweep` (usermgmt
   typecheck), `train-consumers-hermetic`, `route-postures`, `route-postures-self-test` (all one
   cause, the tag gap), `dep-budgets` and `dep-budgets-self-test` (root, 22 of 19). Open: one
   measured run on the final tree. Blocker: 2 h 10 m of machine time. Effort: L.
3. **CI.** On the pushed tip nine jobs are red. Causes, read from the failed logs: the tag gap
   (`build`, `test`, `lint (usermgmt)`: `info.Claims undefined` at `service_oauth2_extracted.go`;
   `lint (setup)` and `checks`: `usermgmt.OAuth2RoleMapper` undefined; `module-architecture`:
   the isolation check), plus two that are fixed locally (`mod-tidy`, `lint (adminui)`). Open:
   after a push expect those two green and seven red until the trains. Effort: S, owner.
4. **The #49 comment** carries no end-to-end proof: the setup test exists on local master only,
   so it is not cited. Open: one comment line after the push. Effort: S.
5. **Harvest of this report** into `TODO_LIST.md`: not done, this report waits for instructions.

## c) NOT STARTED

1. The release trains (owner-gated: tags and pushes; the TODO row also names an owner answer that
   I did not find). Priority: critical, nothing is consumable without them.
2. The push of master and the commit of the 12 files (owner-gated).
3. Decision C407, the root dependency budget (owner).
4. PR #48 (`gfl-w3-user-deletion-cascade`, 12 files, open since 2026-12-03): no review.
5. PR #42, the Dependabot actions bump: needs the workflow scope, lands by local merge and SSH
   push (owner).
6. TODO rows of the pass that are not gated on a tag: (b) the `adminui/audit.templ` formatter
   drift, (g) a `Layout` test with a `ModeTenantAdmin` panel, (i) annotate the 2026-12-04 #49
   report. Planned for this turn, pre-empted by the order to report.
7. TODO rows gated on a tag: (c) `wantsFragment` delegates to `htmx.LoadScopeFor`, (d)
   `setup.Config.AdminLayout`, (e) a chromium spec for the boosted navigation inside a
   `Config.Layout` shell, (f) an example with a consumer shell.
8. Triage of the four untriaged failing Dependabot runs of 2026-12-06 (TODO row h).
9. The docs-gates `audit-all` red and an archive round for the live tail: standing, not touched.
   `CURRENT_FOCUS.md` quotes 897 unharvested items against a pin of 263; not re-measured here.

## d) TOTALLY FUCKED UP

1. **master is not consumable.** Hermetic builds of usermgmt and setup fail against the published
   tags on two symbols: `OAuth2UserInfo.Claims` (identity-model on master, the published tag is
   v4.18.1) and `usermgmt.OAuth2RoleMapper` (usermgmt on master, published v4.21.1). Seven CI
   jobs on the pushed tip are red for it. Severity: blocks every consumer and the CI. Root cause:
   features landed on master ahead of their tags, three modules deep. Mitigation: the trains, in
   the order now written in `TODO_LIST.md:24`.
2. **Verified work sits uncommitted since 17:55** (12 files: the endpoints alignment, the adminui
   dependency fix, two doc trues). The daemon's journal shows a full batch queue for this project
   every minute from 19:17 to 20:05. My first backup went to `/tmp`, and the `/tmp` logs of the
   previous part of this session were gone when it resumed; the copy is durable now (§ scope).
   Severity: risk of loss or silent revert (the daemon reverted a fix of this pass twice
   yesterday). Mitigation: the patch file; owner action on the queue.
3. **Misses of this pass, each found late.**
   - `adminui/layoutfunc.go` had shipped `NavLink` as a field-for-field twin of the private nav
     type (three analyzer findings). Found by the triage today, fixed.
   - `adminui/merge_test.go` had pushed adminui over its dependency budget. In the first triage I
     filed the red under "pre-existing, owner decision" after reading the first offender only.
     Found and fixed in the last hour.
   - The first #49 draft cited a setup end-to-end test that is not on origin. Caught before
     posting.
   - The first composite triage read the branching-flow red as "51 foreign additions"; the true
     count was 13 keys, six of them field-count bumps.
   - The receipts in the posted comments come from a run on local master, 57 commits ahead of
     origin at the time, not from origin itself. The cited tests exist on both; the timings
     describe the local tree.
4. **A concurrent `go clean -cache`** (another session, 19:15 to 19:17) failed four hermetic lint
   legs and one build with missing-file errors ("could not import context", "package text/template
   is not in std"). All green on re-run. Logs from that window show false reds.
5. **`/mnt/buildcache` stood at 98 percent with 6 GB free** before that clean (64 percent, 77 GB
   free after). Every heavy run of that window ran against a nearly full cache.
6. **Standing reds seen and not touched:** the `check-codegen` second loop, the docs-gates
   `audit-all` count, the live status tail: 14 reports against a budget of 3, 15 with this report.

## e) WHAT WE SHOULD IMPROVE

1. **Closing comments: grep every cited symbol at `origin/master` before posting.** Impact: one
   draft of nine cited something a reader could not have found. Fix: a line in the closing
   checklist of the runbook.
2. **Name the train in the same change that uses a sibling module's unreleased API.** Impact: the
   tag gap is three symbols deep and seven CI jobs wide. Fix: a CHANGELOG or TODO line per symbol
   ("needs the X tag first"), written by the change that introduces it.
3. **Read the whole summary of a budget gate.** `check-dep-budgets.sh` prints every offender under
   "OVER BUDGET SUMMARY"; one line per module. Fix: the triage habit, plus a self-test case that
   plants two offenders.
4. **Make the branching-flow gate print the truth.** The script can diff `rule|file|message` keys
   itself (about twenty lines with jq) and list the true findings next to the tool's counts.
   Impact: today's 51 "added" were 10 keys after two fixes.
5. **Label receipts with the tree they ran on** ("local master, N ahead") or produce them on
   origin. Impact: nine posted receipts describe a tree that is not public.
6. **Back up to a durable path from the first uncommitted minute** on a daemon-shared tree; `/tmp`
   is wiped on this host. Fix: one sentence in gotcha 79.
7. **Run the five-minute gates (tidy, release-train, branching-flow, corpus, tail, shellcheck)
   after every change, the two-hour composite only before a push.** Impact: the composite cost
   2 h 10 m and its verdict was stale before it printed.
8. **Coordinate `go clean -cache` across sessions.** A scheduled or announced clean would have
   spared five false reds. Fix: a note in gotcha 81, or a lock file the scripts honour.
9. **Keep the status tail near its budget.** Reports keep landing (14, now 15 against 3) while the
   archive round is deferred. Fix: run `nix run .#archive-status` after every harvest.
10. **A visible signal when the auto-commit queue is full.** Work sat uncommitted for two hours
    with no notification. Fix: owner-level, a notify hook on the journal line.

## f) Up to 50 things to get done next

| #   | Task                                                                                                    | Impact   | Effort | Category      |
| --- | ------------------------------------------------------------------------------------------------------- | -------- | ------ | ------------- |
| 1   | Commit the 12 uncommitted files (clear the auto-commit queue, or an ordered commit)                       | Critical | S      | Bug           |
| 2   | Push master (62 commits) with `git push` and `nix run .#push-and-watch`                                  | Critical | S      | Cleanup       |
| 3   | Run the trains in the order of `TODO_LIST.md:24`: identity-model, `usermgmt/oauth2`, root, usermgmt, rest | Critical | L      | Feature       |
| 4   | After the push: re-read CI; expect `mod-tidy` and `lint (adminui)` green, seven red until the trains      | High     | S      | Bug           |
| 5   | After the trains: re-run the hermetic legs (isolation, lint-sweep, route-postures, consumers)             | High     | S      | Quality       |
| 6   | Decide C407: root budget 19 to 22 with a justification, or move the go-htmx parity import                 | High     | S      | Documentation |
| 7   | One composite run on the final tree; record the measured red list (expected 8 of 126)                    | High     | L      | Quality       |
| 8   | Race run of adminui, setup and usermgmt on the final tree (`-race -count=1`)                             | High     | M      | Quality       |
| 9   | Coverage gate on adminui after today's test changes (`nix run .#coverage-gate`)                          | High     | M      | Quality       |
| 10  | Chromium battery on the final tree                                                                      | High     | M      | Quality       |
| 11  | Comment on #49 citing the setup end-to-end test once it is on origin                                     | Medium   | S      | Documentation |
| 12  | TODO (b): `adminui/audit.templ` through the canonical generator, audit golden check, `check-codegen` green | Medium   | S      | Bug           |
| 13  | TODO (g): a `Layout` test with a `ModeTenantAdmin` panel                                                 | Medium   | S      | Feature       |
| 14  | TODO (i): annotate the 2026-12-04 #49 report (its follow-ups e5 and e7 are done)                         | Low      | S      | Documentation |
| 15  | Harvest this section into `TODO_LIST.md` and `ROADMAP.md` (docs-health HARVEST)                          | Medium   | S      | Documentation |
| 16  | Rewrite `CURRENT_FOCUS.md`: it still lists the branching-flow red and a 25-commit push, both stale       | Medium   | S      | Documentation |
| 17  | Archive round for the live tail (15 reports against a budget of 3)                                       | Medium   | M      | Documentation |
| 18  | Review, merge or close PR #48 (12 files, open five days)                                                 | Medium   | M      | Feature       |
| 19  | Land PR #42 (Dependabot actions bump) by local merge and SSH push                                        | Low      | S      | Cleanup       |
| 20  | Triage the four untriaged failing Dependabot runs of 2026-12-06                                          | Medium   | S      | Bug           |
| 21  | Branching-flow gate: diff by rule, file and message in the script and print the true findings            | Medium   | S      | Quality       |
| 22  | Budget gate self-test: plant two offenders and require both in the output                                | Low      | S      | Quality       |
| 23  | Closing-comment checklist: every cited symbol grepped at `origin/master`                                 | Medium   | S      | Documentation |
| 24  | Receipt rule: name the tree a receipt ran on, or run on origin                                           | Low      | S      | Documentation |
| 25  | Gotcha 79 addendum: durable backup path, `/tmp` is wiped                                                 | Low      | S      | Documentation |
| 26  | Gotcha 81 addendum: a clean during another session's run produces false reds                             | Low      | S      | Documentation |
| 27  | docs-gates `audit-all`: drain the unharvested items or re-pin the count                                  | Medium   | L      | Documentation |
| 28  | TODO (c), after the root tag: `adminui.wantsFragment` delegates to `htmx.LoadScopeFor`                    | Medium   | S      | Cleanup       |
| 29  | TODO (d), after the adminui tag: `setup.Config.AdminLayout`                                              | Medium   | M      | Feature       |
| 30  | TODO (e), after the adminui tag: chromium spec for the boosted navigation inside a `Config.Layout` shell   | Medium   | M      | Feature       |
| 31  | TODO (f), after the adminui tag: an example with a consumer shell around the panel                        | Medium   | M      | Feature       |
| 32  | cqrs-lint gate on the final tree (`nix run .#check-cqrs-lint`)                                           | Low      | S      | Quality       |
| 33  | docs-gates battery on the final docs                                                                     | Low      | S      | Quality       |
| 34  | The old stash `stash@{0}` (Git Town WIP of 2026-12-04, 35 files): confirm it landed, then drop it        | Low      | S      | Cleanup       |
| 35  | Notify hook for a full auto-commit queue (owner level)                                                   | Medium   | M      | Cleanup       |

## g) Questions I can not answer myself

1. **May I run the release trains now**, in the order of `TODO_LIST.md:24` (tags and pushes:
   identity-model, then `usermgmt/oauth2`, root, usermgmt, then adminui, setup, systemadapter,
   legalparty-model)? The TODO row says they wait on an owner answer to Q1; I looked in that row
   and in `CURRENT_FOCUS.md` and did not find it. Tags are public and permanent, so I did not
   start.
2. **The 12 uncommitted files and the 62 unpushed commits:** do you want me to commit and push
   them myself on your word, or will you clear the auto-commit queue? My rules forbid both without
   an explicit order.
3. **C407, the root dependency budget:** raise it from 19 to 22 with a justification comment (the
   go-htmx parity pin, the search module, one more), or should the go-htmx parity import leave the
   root module?

## h) Uncommitted files and receipts

Uncommitted at 20:07 (12): `TODO_LIST.md`, `adminui/go.mod`, `adminui/merge_test.go`,
`docs/status/README.md`, `examples/async-startup-demo/go.mod` and `go.sum`,
`examples/setup-demo/go.mod` and `go.sum`, `integration_test/go.mod` and `go.sum`, `setup/go.mod`
and `go.sum`; this report and its manifest lines follow.

Logs of this part, all under `/tmp` and not durable: `check-modules-final-2026-12-08.log` (the
composite), `receipts-final.txt` (the 15:06 battery), `tidy-gate-final2.txt`, `bf-gate-final.log`,
`release-train-post.txt`, `dep-budgets.txt`, `ci-failed-5f7a096b.log`.
