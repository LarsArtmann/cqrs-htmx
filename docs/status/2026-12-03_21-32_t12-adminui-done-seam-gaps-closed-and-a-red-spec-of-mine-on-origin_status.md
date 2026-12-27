# Status — T12 adminui done, seam gaps closed, and a red spec of mine is on origin

**Date:** 2026-12-03 21:32 CET · **Branch:** `master` · **HEAD:** `b6d98172` (tree clean,
`master...origin/master` in sync, nothing unpushed)

**Created:** 2026-12-03 21:32 CET · the plan-execution session (Crush, glm-5.4) · basis:
`docs/planning/2026-12-02_05-16_SUPERB-whole-backlog-pareto-plan.md` (27 tasks, 144 steps) ·
predecessor: `docs/status/2026-12-03_13-54_plan-execution-day-two-t05-done-deps-aligned-origin-red-and-diverged_status.md`

**Scope line.** This report covers only this session's run after the predecessor report (about
15:00 to 21:32 CET): T12, the T12 part of the seam coverage row, and what I noticed on the way.
Everything marked VERIFIED was run by command in this session. A sibling session landed
`gfl-w3` work and a status report of its own in the same hours (report
`2026-12-03_18-28_w3-pr48-user-deletion-cascade-finish_status.md`); I did not touch it.

## a) Fully done

- **T12 steps 68 and 74, the dashboard half (VERIFIED).** `adminui/handler_dashboard.go`:
  `superAdminStats` loads the tenants once; `tenantFleetCards` takes the count instead of calling
  `AllTenants()` again; the duplicated append is gone. It had rendered "Tenants" and "Suspended
  tenants" twice since 2026-11-24. Receipt in `adminui/CHANGELOG.md` `[Unreleased]` Fixed.
- **T12 step 69, the one-read pin (VERIFIED).** `Handler.allTenants` is a read seam on the
  `memberCount` pattern (`adminui/handler.go`); `TestSuperAdminStats_TenantFleetValues` wraps it
  and fails unless the platform stats read the fleet exactly once.
- **T12 render pin (VERIFIED).** `TestRender_DashboardTenantFleetCardsOnce` counts the `<dt>`
  labels: one card each for Tenants, Suspended tenants, Platform operators. It failed with 2
  before the fix and passes with 1 after.
- **T12 step 73, the users list sort: already in the tree.** `parseUserSort` accepts `email`,
  `display`, `created` and `recent`; `adminui/users_sort_test.go` pins the three orders with an
  ID tiebreak, the unknown-value fallback and the partial round trip. Nothing to write.
- **Seam coverage, row 166 (VERIFIED by `go tool cover -func`).** Before and after, root
  package: `LoadQuery` 83.3 → 100, `loadAndRespond` 81.8 → 100, `QuerySetHandler` 76.9 → 100,
  `respondLoaded` 85.7 → 100, `render` 87.5 → 100. Seven new specs in `query_set_test.go`:
  nil built query, dispatch failure, unexpected result type, unroutable fragment target through
  the bare handler (400, no loader ran), render failure through the bare handler, render failure
  through the App error handler, a failing page component, a failing out-of-band component.
- **TODO row 167 (VERIFIED, `check-todo-hygiene` clean).** Carries a dated PARTIAL note naming
  what landed and what is open. The note was written before the read seam existed and still says
  the call-count pin is open: it is done now, the row is one edit behind.
- **Commits.** All of it is on origin inside daemon heuristic commits (`871c5117`, `9bfb994c`,
  `2c7e31e3`, `b6d98172`), unnamed.

## b) Partially done

- **T12.** Steps 68, 69, 73 are done; 74 is half done (row 167 updated, row 166's adminui part
  not, the sort item of the row now numbered 86 still says OPEN although the code is there).
- **Seam coverage row 166.** The reachable branches are covered. Four functions stay under 90%
  and need a written reason or a change: `viewKind.String` 66.7 and `View.String` 66.7 (their
  `default` arms cannot be reached, the enum is closed), `admit` 85.7 (same), `QuerySet.load`
  93.3 and `applyLoaded` 55.6 (the apply-failure and wrong-type branches). See d) for the one
  that turned out to be a real finding.
- **Named commits.** None. Everything is in heuristic commits, as at the last report.

## c) Not started (this session)

- T25 (rows 59 to 78 verdicts), T26, T06, T08, T09, T10, T11, T13, T14, T18 to T24, T27.
- The three open owner decisions from the last report (shellcheck image, README "unreleased"
  labels, `audit-all` pin).

## d) What is broken, and one of them is mine

1. **Origin CI is red because of a spec I wrote (run `47183229450` on `b6d98172`, job `test`).**
   `QuerySetHandler → applies a nil interface-typed result as the zero value` fails: I expected
   200 and got 400 `unexpected_result_type`. The daemon captured the failing spec and a debug
   `GinkgoWriter.Printf("BODY: …")` line before I could decide, and the push put them on origin.
   Two defects in one: a red test on master, and a debug print in committed test code.
2. **The finding behind it (real, unresolved).** `applyLoaded` documents that a nil result is
   applied as the zero value. That branch cannot be reached through `LoadQuery`: the type
   assertion `result.(V)` fails on a nil interface first and answers 400. Either the comment
   promises something the seam does not do, or `LoadQuery` should pass a nil result through.
   I have not decided which; it is a behaviour question, so I did not change it on my own.
3. **`lint (adminui)` is red on origin:** 2 `exhaustruct` findings,
   `adminui/handler_audit.go:140` and `adminui/handler_members_directory.go:140`. Both files
   were last changed in `5014ccb9` (16:28, a 25-file daemon commit). I did not edit them; the
   daemon committed that sibling work in the same commit as my dashboard fix. CI was green on
   this job at `871c5117` and red from `9bfb994c` on. Unowned.
4. **`checks` is red on origin: "Shellcheck gate scripts", SC2337 under the floating
   `koalaman/shellcheck:stable` image.** Unchanged since the last report. My two new gate
   scripts (`check-goos-filename.sh`, `check-browser-script-size.sh`) still carry the
   `printf … | grep -q` shape. Owner question 2 of the last report was never answered.
5. **Shared Go build cache race (twice this session).** A `go test` died with
   `m.Lock undefined (type *mutex has no field or method Lock)` and `package crypto/sha256 is
   not in std`; a `go clean -cache` of mine then produced `open …/go-build/…-d: no such file`
   in a parallel run. Both cleared on retry. I ran `go clean -cache` in a shared worktree while
   other sessions were building: that was my mistake and may have cost the sibling session a
   full rebuild.
6. **Two wasted edits.** A python replace with the wrong spacing silently did nothing (the
   `<dt>` pin was not applied on the first try) and a probe test file needed a second cleanup
   command. No residue in the tree (`git status` clean).

## e) What I should have done better

- I ran a new spec once, saw it red, and the daemon took it before I had a verdict. The rule I
  wrote down this morning (keep every edit sequence green at each step, gotcha 73) applies to
  test files too: a new spec goes in only after it passed once.
- I asserted from the AGENTS summary that `RequestGuard` was the before-load hook and wrote a
  spec on that; the real hook is `requireRoutable`. One `rg` first would have saved a run.
- I trusted the TODO row's function names (`dashboardStats`, `dashboardWindowIntelligence`)
  for longer than the code supported; the code says `superAdminStats`. I flagged the wrong
  wording and then left it in place.
- I did not re-check `git status` between the seam work and the report, so I learned the red
  spec was on origin only from `gh run list` at report time.
- Coverage tooling: two broken one-off scripts before one worked. A `go tool cover -html`
  pass or the existing helper would have been faster.
- Not verified anywhere: `nix run` of any flake app, `check-modules` as a whole, the full root
  suite with `-race`, the adminui e2e battery, and the four dependency bumps under `go test`
  in dashboardui, usermgmt and the examples.

## f) Next, in order

1. Turn the nil-result spec green: decide pass-through versus comment fix, remove the debug
   print, one commit, push, confirm job `test` green.
2. Fix or suppress the two `exhaustruct` findings in `handler_audit.go:140` and
   `handler_members_directory.go:140` (fill the named fields or a reasoned directive).
3. Shellcheck: owner answer, then either pin the image or rewrite the `cmd | grep -q` shapes
   in the scripts the new image flags, mine first.
4. Regroup the heuristic commits into named ones (no force push): dashboard fix, seam specs,
   TODO row.
5. Trued the date on the AGENTS "Script size decision" paragraph and the root CHANGELOG bullet
   (say 2026-12-02, written 12-03).
6. Re-run `go test ./...` in dashboardui, usermgmt, systemadapter and the four bumped examples.
7. Row 166: write the reason for the three closed-enum `default` arms, decide the
   `applyLoaded` branches.
8. TODO row 167: replace the PARTIAL note with done and the test names; fix its function names.
9. TODO row 86: mark "users list sort" done with the test file as evidence.
10. T25: verdicts for TODO rows 59 to 78, by hand.
11. T26: rows 79 to 100.
12. T06: split rows 35 and 106, retire rows 56 and 57.
13. T08: the owner-decision packet document.
14. T09, T10.
15. T13, T14.
16. T18 to T24 (check each step's text in the plan before starting).
17. T11.
18. T27 on a quiet machine only.
19. Rebase question from the last report: closed by events, the branch is in sync.
20. Root v4.20.0 tag: still not cut, still blocks T02 to T04 (owner).
21. Run `nix run .#check-modules` end to end once at the end of the next working block.
22. Add `allTenants` to the adminui README if it documents the `memberCount` seam (check first).
23. Consider a counting seam for the other `AllTenants()` callers listed in `handler.go:178`,
    `handler_users.go:95`, `handler_members_directory.go:138` only if a row asks for it.
24. Record the build-cache race as a gotcha candidate (shared cache, `go clean -cache` is not
    a private act).
25. Record "a new spec goes in only after it passed once" next to gotcha 73.
26. The `GinkgoWriter.Printf` sweep: grep the tree for leftover debug prints in tests.
27. README "unreleased" labels (owner decision).
28. `audit-all` 696 versus pin 263 (owner decision).
29. Archive June to August `docs/reviews/` HTML (owner decision).
30. Re-pin the docs-gates battery numbers after the two new status reports of today.
31. Confirm the status manifest row and the tail baseline after this report (13 files).
32. Lint the root test file alone once (`golangci-lint run ./...` is about 3 minutes here).
33. Watch one full CI run to green after items 1 to 3.
34. Update `CURRENT_FOCUS.md` to name T25 as the active thread if the owner confirms the order.

## g) Questions I cannot answer myself

1. **Nil loader result:** should `LoadQuery` pass a nil result through so the apply function
   gets the zero value (what `applyLoaded`'s comment promises), or is a nil result a wiring
   fault that must stay a 400, so the comment is what changes? Either is a one-line change plus
   the spec; they are opposite behaviours for consumers.
2. **Shellcheck:** pin `koalaman/shellcheck` to the last digest that was clean and row the
   312 findings as cleanup, or rewrite the `cmd | grep -q` shapes in 76 scripts first? My default
   would be pin now, fix in a gate sweep.
3. **The red `exhaustruct` findings** sit in two files changed by work that is not mine
   (`5014ccb9`). May I fix them in place (fill the two named fields), or does the session that
   wrote them own that?

I am now waiting.
