# Status: nine open issues worked as a manager (2026-12-07 11:36)

**Scope.** One session, 2026-12-06 18:49 to 2026-12-07 11:38 CET, on the nine open
GitHub issues of this repo: #43, #45, #46, #47, #49, #50, #51, #52, #53. The brief was
"get this all done" as a manager: design here, one single-file worker prompt per item on
Z.ai (`glm-5.3-flash`, `glm-5.4` for design-heavy files), verification commands run by the
manager. 44 worker prompts were dispatched, 6 of them resumed after a provider limit.

**Verified here** (run from the repo root on HEAD `e00e4968`, read at 11:36):

- `GOEXPERIMENT=jsonv2 go test . -count=1`: ok, 23.7 s (root, full package).
- `GOEXPERIMENT=jsonv2 go test ./htmx/ -count=1`: ok.
- `GOEXPERIMENT=jsonv2 go test ./adminui/ -count=1`: ok, 10.2 s (full package, final tree, 11:38).
- `GOEXPERIMENT=jsonv2 go test ./... -count=1` in `loginpage`: ok, 2.7 s (pins `SafeRedirectPath`).
- `GOEXPERIMENT=jsonv2 go test . -run 'Layout|Redirect' -count=1` in `dashboardui`: ok (subset).
- `GOEXPERIMENT=jsonv2 go test . -run 'Tenant|Merge' -count=1` in `usermgmt` and in `identity-model`: ok.
- `GOEXPERIMENT=jsonv2 go test . -run 'RunWithAppkit|Appkit' -count=1` in `setup`: ok, 2.1 s.
- Worker-reported, same tree: `usermgmt` `-run 'OAuth2|RoleMapper'` ok (8 tests);
  `-run 'JournalCarriesExactlyOneUserMerged|TestService_MergeUsers'` ok;
  `legalparty-model` `./...` ok and `-run SurvivesBillingLinkClosure` ok, vet clean.
- `go build` of `./adminui/`, root, `./htmx/`, `./usermgmt/`, `./setup/`: ok.
- `nix run .#check-adminui-surface`: OK (rows=67, patterns=59, nav=8, templ-literals=75).
- `bash scripts/checks/check-skill-snippets.sh`: "53 code fence(s) all parse" (it was red before this session).
- `nix run .#check-codegen`: the generated `_templ.go` files show no drift (first loop); the script
  still exits 1 in its second loop on a pre-existing formatter drift in `adminui/audit.templ` (see D4).
- `bash scripts/checks/check-docs-tail-budget.sh --ratchet`: within the ratchet, before this report.

**NOT verified here:**

- Lint. golangci-lint / buildflow was not run on any changed package.
- Full suites of `usermgmt`, `setup`, `legalparty-model`, `identity-model`, `dashboardui`:
  subset runs only (the patterns above).
- Every other gate: tidy, re-export policy, module layers, readme-unreleased, skill-claims,
  readme-splitbrain, route postures, permission surface, coverage, corpus budget, the e2e battery.
- CI after the changes. The last CI run I read is 47532303757 of 2026-12-05, red at
  "Module isolation check", before this session started. Nothing was pushed by this session;
  the auto-commit daemon owns the commits and the push.
- The new tenant-detail merge form in a browser (unit tests and the surface gate only).
- The three interrupted items in (b): two are incomplete on master right now.

## Where the nine issues stand

| Issue | State on master | consumable by a consumer | Closed |
| --- | --- | --- | --- |
| #51 backslash in the redirect guard | fixed, tested, CHANGELOG | after the next root tag | no |
| #52 redirect loses the query string | fixed, tested, CHANGELOG | after the next root tag | no |
| #53 boosted navigation gets a fragment | fixed, tested, CHANGELOG, skill doc | after the next root tag | no |
| #50 adminui `Config.Layout` | code, tests, CHANGELOG done; README section missing | after the next adminui tag | no |
| #49 IdP claims decide roles | code and 8 tests were already in; three docs added | after an identity-model + usermgmt + setup train | no |
| #46 user merge | code was in; reason pass-through and journal test added | after the identity-merge train | no |
| #47 tenant merge and rename | code was in; collision message and detail-page merge action added; test missing | after the identity-merge train | no |
| #45 legal party | code was in; retention test added | `legalparty-model` has no tag yet | no |
| #43 appkit Server-Timing | done before this session, verified today | setup already pins go-appkit v0.13.1 | no |

No issue was closed and `nextd` was not touched: both wait for the owner's answer (g).

## a) FULLY DONE

1. **#51 and #52, the redirect guard.** `sanitizeRedirectURL` in `response.go` now applies the
   rule go-htmx ships: a leading `/` that is not `//`, no backslash anywhere, no scheme, host or
   opaque part, no root escape; a safe target comes back unchanged, query string and fragment
   included. `Response.Location` goes through the same guard (it set `Hx-Location` from its
   argument directly, although the issue text claimed the guard). `SafeRedirectPath` in
   `redirect.go` delegates to the same guard. Tests: `response_redirect_test.go` (six tests, one
   pins parity with `gohtmx.SafeRedirectPath` over 23 inputs), `redirect_test.go` re-trued.
   CHANGELOG: root `[Unreleased]` / Fixed. Verified: root package full run, `loginpage` full run.
2. **A tab hole next to #51, closed.** `SafeRedirectPath("/\t/evil.example")` passed the old
   two-character check; browsers remove tabs before parsing and read `//evil.example`. Now `/`.
   Pinned by the "tab inside the path" row in `redirect_test.go`.
3. **#53, the load scope.** `htmx/scope.go` adds `LoadScopeFor`, `LoadScope`, `ScopePage`,
   `ScopeFragment` (a verbatim port of go-htmx, parity test `TestLoadScopeForMatchesGoHtmx`).
   `RenderTemplComponent`, `RenderPartialOrFull` and `RenderPartialOrFullFunc` decide by it, the
   root `LoadScopeFor` delegates to it, `RenderPartial` is unchanged. Tests: `htmx/scope_test.go`,
   three boosted specs in `partial_test.go`. CHANGELOG: root `[Unreleased]` / Added.
   Verified: root and htmx full runs.
4. **adminui list pages are boost-safe.** `wantsFragment` in `adminui/render.go`; the users,
   tenants, audit and membership-directory handlers use it. Built on `htmx.RenderPartial` and
   `htmx.IsBoosted`, both in root v4.19.1, so the hermetic build is untouched.
   `TestListPages_BoostedNavigationGetsThePage`: four subtests pass. Verified: adminui full run.
5. **#50, `adminui.Config.Layout`, code.** `layoutfunc.go` (`LayoutFunc`, `PageMeta`, `NavLink`,
   `assetURLs`, `pageData.meta()`), the `Layout` field on `Config` and on `pageData`, `Handler.page`
   copies the hook, `layout.templ` dispatches to it and keeps the old document as `panelShell`,
   `layout_templ.go` regenerated with the canonical generator (v0.3.1118). `PageMeta` carries
   `Head` and `Foot` as rendered components (the panel's head payload and its end-of-body payload),
   which a consumer shell renders as is. Tests: `layoutfunc_test.go`, four tests. The exported-API
   golden carries the three new types. CHANGELOG: adminui `[Unreleased]` / Added. The skill doc
   (`.agents/skills/cqrs-htmx/SKILL.md`) gained the embedding paragraph. Verified: adminui full run.
6. **#47, a tenant-name collision names the tenant.** `tenantNameExistsMessage` in
   `adminui/errorpage.go` reads `existing_tenant_name` off the error and answers "A live tenant
   named "Acme" already uses this name ..."; `actionErrorMessage` and `writeActionError` use it.
   Test `TestActionErrorMessage_TenantNameExistsNamesTheTenant` is in the final adminui run.
7. **#47, the detail-page merge action.** `tenantDetailData.MergeCandidates`, filled in the
   `tenantDetail` handler, rendered in the danger zone of `tenants.templ` (survivor picker,
   reason, posts to `POST /tenants/{id}/merge`), `tenants_templ.go` regenerated. The adminui
   surface gate passes. Its test is NOT done (B3).
8. **#46, the merge reason reaches the tombstone.** `mergeReason(r)` in `adminui/handler_merge.go`
   replaces the fixed "merged via admin panel" in both merge handlers.
   `TestUserMergeRoute_JournalsTheSubmittedReason` passes.
9. **#46, one `UserMerged` in the journal.** `TestService_MergeUsers_JournalCarriesExactlyOneUserMerged`
   in `usermgmt/service_merge_test.go` (worker-reported pass).
10. **#45, the retention test.** `legalparty-model/retention_test.go`,
    `TestLegalParty_SurvivesBillingLinkClosure`: a closed billing link leaves the legal party
    open and intact (worker-reported pass).
11. **#49, the trust rule is written down.** The `OAuth2RoleMapper` doc comment gained the
    `email_verified` clause; `usermgmt/README.md` gained "Letting the IdP decide roles";
    `setup/README.md` gained the `OAuth2RoleMapper` row, naming the validator conflict.
12. **#43 verified.** `setup` `-run 'RunWithAppkit|Appkit'` ok; `AppkitServerTiming` is documented
    in `setup/README.md` with the issue number.
13. **A red skill-fence gate fixed.** `check-skill-snippets` failed on the search-page fence in
    SKILL.md (landed 2026-12-06, before this session). It carries `//doc:api-tour` now.

## b) PARTIALLY DONE

1. **#50, the adminui README section.** The `Layout` row is in the Configuration table and points
   at "Rendering inside your own page"; that section does not exist. The worker was interrupted
   by a Crush exit after the table row. Remaining: the section and one paragraph in
   "Duplicate reconciliation" (the text is specified in this session's prompt, 20 lines). Effort: S.
2. **#46 and #47 in the adminui CHANGELOG.** The entries are in (Added: Layout, detail-page merge
   action; Fixed: merge reason, collision message, boosted navigation) and all but one test name
   exist. Effort to finish: S, with B3.
3. **#47, the panel test for the detail-page merge action.** `adminui/tenant_detail_merge_test.go`
   does not exist: the worker died twice (provider limit, then the Crush exit). It must prove
   three facts of the issue: the detail page renders the action, `POST /tenants/{id}/merge`
   moves the roster, `/tenants` lists one surviving row. Effort: S to M.
4. **`docs/status/TAIL_BASELINE`** was raised from 13 to 14 for this report (the practice of the
   two earlier reports today). The tail is now 14 live reports against a target budget of 3.
   Remaining: archive the oldest live report and lower the baseline. Effort: S.

## c) NOT STARTED

1. **Closing the nine issues.** Deliberate: the owner's `TODO_LIST.md` row 24 says "run the
   identity-merge release train and close #46/#47", so closing them before the train would
   contradict the owner's sequence. Needs the owner's answer (g, question 1).
2. **The release trains.** Root (`LoadScopeFor`, the redirect guard), adminui (`Config.Layout`,
   the merge action), identity-model + usermgmt + setup (the merge wave and `OAuth2RoleMapper`).
   Trains push tags; this session pushed nothing. Owner's call (g, question 2).
3. **`setup.Config.AdminLayout`.** The pass-through for `Config.Layout`. It cannot be written
   before an adminui tag that exports `adminui.LayoutFunc` exists (gotcha 30: an unreleased symbol
   breaks the hermetic build of `setup`).
4. **adminui delegating `wantsFragment` to `htmx.LoadScopeFor`.** Same reason: root must tag first.
5. **FEATURES.md.** The "Partial Rendering" row still says "auto-selects partial vs full render
   based on `HX-Request`"; adminui has no `Config.Layout` row. Both stale since today.
6. **`docs/DOMAIN_LANGUAGE.md`.** No entries for the load scope or the layout hook.
7. **`dashboardui` under `hx-boost`.** It ships a boost wrapper and its own page handlers were
   not read in this session. Whether it has the #53 defect in its own handlers is unknown.
8. **An example for `Config.Layout`** and a browser spec for a boosted navigation into the panel.
   Both need the adminui tag first.
9. **HARVEST of this report's section (f) into `TODO_LIST.md` / `ROADMAP.md`.** Not run: the
   instruction was to write the report and wait.
10. **`nextd done` for the issues.** Nothing to mark while nothing is closed.

## d) TOTALLY FUCKED UP

1. **`adminui/CHANGELOG.md` cites a test that does not exist.** The "tenant detail page offers a
   merge action" entry names `TestTenantDetail_MergeActionMovesTheRoster`; the file was never
   created. A false citation sits on master. Fix: B3. Severity: honesty of the change record,
   no runtime effect.
2. **`adminui/README.md` points at a section that does not exist.** The `Layout` table row says
   "See 'Rendering inside your own page'". Fix: B1. Severity: documentation only.
3. **Ten worker runs were lost to infrastructure.** The Z.ai five-hour usage limit killed five
   workers at about 23:50 and two at about 03:00; a Crush exit interrupted three at about 08:30.
   About seven hours of the session were waiting. No work was confirmed lost: every file the dead
   workers had already written was found intact and verified; the three open items in (b) are the
   ones that had not started writing. Root cause: four parallel workers with long contexts burn
   the window; the limit message names a reset time that is not reliable (a resume at 01:06
   worked six hours before the stated reset).
4. **`nix run .#check-codegen` is red, and was before this session.** `adminui/audit.templ` has
   been in a non-canonical format since commit `240ea1b9` (2026-11-30 05:57); the gate's own
   message is "Run 'templ fmt' on adminui and commit the reformatted sources, then regenerate".
   Not fixed: the file belongs to another session's work and a format change may move rendered
   bytes (the spans around `@auditChangeNote`). This session's generated files are drift-free.
5. **CI on master is red since 2026-12-05** (run 47532303757): the `module-architecture` job fails
   at its first step, "Module isolation check (GOWORK=off build+vet)", and skips the 30 steps
   behind it (gotcha 40). Known cause per `TODO_LIST.md` row 24: the identity-merge wave is
   untagged. This session adds nothing to it: adminui uses only symbols root v4.19.1 exports.
6. **Five Dependabot runs fail** (2026-12-06 13:11: root, usermgmt, integration_test, huma, e2e).
   Not inspected beyond the run list.
7. **The literal fix in #52 would have opened two holes.** "Return `rawURL` instead of `cleaned`"
   turns `///evil.example` and " //evil.example" into accepted targets, because `path.Clean` was
   what collapsed them. The guard that landed requires the leading slash and rejects a `//` prefix
   (the go-htmx rule), and both inputs are pinned. Recorded so nobody re-applies the two-line fix.

## e) WHAT WE SHOULD IMPROVE

1. **A final full-package run after the last worker of a wave.** I verified adminui in full after
   the sixth worker and then relied on per-worker subset runs for the last six. The final run
   happened only for this report. Make it a rule: the manager runs the package once more when the
   queue is empty.
2. **Never cite a test in a CHANGELOG before the test's report is in.** The CHANGELOG worker and
   the test worker ran in parallel; the test worker died and the citation went stale in the same
   minute. Order: test first, changelog second.
3. **Put environment facts into worker prompts.** The layout test failed one round on the
   doctype casing (`<!doctype html>`, lowercase, from templ-components). One sentence in the
   prompt would have saved a round.
4. **Keep a resume list per wave.** The provider limit killed workers twice. The three-line
   recovery that worked: `agent_send` to the dead worker with "start your original task from the
   beginning", model moved to flash where reasoning was not needed.
5. **One decision per rule.** Two redirect guards with different strength was how the tab hole
   survived; two page-or-fragment rules is how #53 reached the panel. After the root tag,
   `adminui.wantsFragment` should be one line delegating to `htmx.LoadScopeFor`.
6. **A red gate for a week.** `check-codegen` failed on a formatter drift for seven days without
   a session noticing. If it is not in the blocking chain, move it there.
7. **The audits were cheap and found real gaps.** Three of the five "already implemented" issues
   had a gap the checklist names (#46 dropped reason, #47 missing message and action, #49 missing
   docs). An audit per issue before "done" is worth its five minutes.

## f) Next tasks (ranked by impact)

| # | Task | Impact | Effort | Category |
| --- | --- | --- | --- | --- |
| 1 | Create `adminui/tenant_detail_merge_test.go` with `TestTenantDetail_MergeActionMovesTheRoster` (detail page renders the action, the roster moves, one list row) | Critical | S | Quality |
| 2 | Add the section "Rendering inside your own page (`Config.Layout`)" and the duplicate-reconciliation paragraph to `adminui/README.md` | Critical | S | Documentation |
| 3 | Decide the closing policy for the nine issues (g, question 1) and close or comment each with a file:line evidence comment | Critical | S | Documentation |
| 4 | Run lint on the changed packages: `buildflow -s golangci-lint` (root, htmx, adminui, usermgmt, legalparty-model) | Critical | M | Quality |
| 5 | Run the gate composite `nix run .#check-modules`; the tidy gate last (`bash scripts/checks/check-go-mod-tidy.sh`) | Critical | M | Quality |
| 6 | Run the tag trains: root, adminui, identity-model + usermgmt + setup (TODO row 24), after `nix run .#train-preflight` | Critical | L | Feature |
| 7 | Run `templ fmt` on `adminui/audit.templ`, regenerate, check the audit goldens, turn `check-codegen` green | High | S | Cleanup |
| 8 | True `FEATURES.md`: the Partial Rendering row (load scope) and an adminui `Config.Layout` row | High | S | Documentation |
| 9 | After the root tag: make `adminui.wantsFragment` delegate to `htmx.LoadScopeFor` and drop the local rule | High | S | Cleanup |
| 10 | After the adminui tag: add `setup.Config.AdminLayout` (config, validate, setup.go, README row) | High | M | Feature |
| 11 | Read `dashboardui`'s page handlers for the #53 rule under its own `hx-boost` wrapper; fix if they decide with `RenderPartial` | High | S | Bug |
| 12 | Add a chromium spec: a boosted navigation into the admin panel inside a `Config.Layout` shell keeps the frame (after the adminui tag) | High | M | Quality |
| 13 | Add an example with a consumer shell around the panel (after the adminui tag; gotcha 30) | Medium | M | Feature |
| 14 | Add `LoadScope` and `Layout hook` to `docs/DOMAIN_LANGUAGE.md` (bump `docs/CORPUS_BASELINE` by the added lines) | Medium | S | Documentation |
| 15 | Mention `htmx.LoadScopeFor` in the root README's HTMX section with "unreleased" until the tag (`check-readme-unreleased`) | Medium | S | Documentation |
| 16 | Document the behaviour change of the redirect guard for v4 callers: a relative target is refused now, pass `/login` | Medium | S | Documentation |
| 17 | Add the seeds `/\t/evil.com`, `///evil.example` and " //evil.example" to `FuzzSanitizeRedirectURL` | Medium | S | Quality |
| 18 | Point the godoc of `htmx.RenderPartial` at `LoadScopeFor` (one comment line in the frozen package) | Medium | S | Documentation |
| 19 | HARVEST this section into `TODO_LIST.md` (rows 1 to 5) and `ROADMAP.md` (rows 12, 13) | Medium | S | Documentation |
| 20 | Archive the oldest live status report and lower `docs/status/TAIL_BASELINE` to 13 | Medium | S | Cleanup |
| 21 | Annotate `docs/status/2026-12-04_19-49_issue-49-idp-claims-decide-roles.md`: follow-ups e5 and e7 (docs) are done | Medium | S | Documentation |
| 22 | Decide whether `LegalPartyProfile` should carry typed tax identifiers (the #45 audit: `VATID` and `TaxNumber` exist, the profile holds none) | Medium | M | Feature |
| 23 | Look at the five failing Dependabot runs of 2026-12-06 (`gh run view 47653530937 --log-failed`) | Medium | S | Cleanup |
| 24 | Re-read CI once the trains landed: the `module-architecture` job has skipped 30 steps since 2026-12-05 | Medium | S | Quality |
| 25 | Add a setup-level test that `AdminAuthorizer` sees IdP-mapped roles after an OAuth2 login (the #49 audit verified it by reading only) | Medium | S | Quality |
| 26 | Add a usermgmt test that `MergeUsers` refuses an external-account conflict naming both rows (the #46 audit found the code, not the panel path) | Low | S | Quality |
| 27 | Add a `Layout` test with a tenant-admin panel (`ModeTenantAdmin`) to pin that the hook sees no tenant switcher | Low | S | Quality |
| 28 | Confirm the tenant-detail merge form under a nonce CSP in the e2e battery (it is a plain `hx-post` form, no inline script) | Low | S | Quality |
| 29 | Retire `TODO_LIST.md` row 24 once the identity-merge train ran | Low | S | Documentation |
| 30 | Record the Z.ai limit behaviour in the project notes (a resume works hours before the stated reset) | Low | S | Documentation |

## g) Questions

1. **Closing policy.** May I close #51, #52, #53 and #50 now, with a comment that the fix is on
   master and consumable after the next tag? And #46, #47, #49: `TODO_LIST.md` row 24 says "run
   the identity-merge release train and close #46/#47". Close them now with a "lands with the
   train" comment, or leave them open until the train? I did not want to override the row.
2. **The trains.** May this session run the release trains (root, adminui, identity-model, usermgmt,
   setup)? They push tags, and my instructions forbid pushing unless you say so.
3. **Provider fallback.** Your brief said Z.ai only; the owner note in AGENTS.md says to move a
   worker that died on the Z.ai limit to another provider. When the limit hits again, should I
   move the remaining workers or stop and wait?
