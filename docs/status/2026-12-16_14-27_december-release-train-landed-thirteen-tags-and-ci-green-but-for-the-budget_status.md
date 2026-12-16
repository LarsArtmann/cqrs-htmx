# Status: the December 2026 release train landed: thirteen tags, and CI green but for one owner decision

**Session:** the owner ordered "Publish all new versions we should release!" on 2026-12-15 at 02:23 CET and answered the three version questions on 2026-12-15 at 15:13 CET (dashboardui ships its route-prefix change as v4.19.0; legalparty-model's first tag is v4.20.0; setup gets release notes before its tag). This report was written on 2026-12-16 at 14:27 CET. **Tip at writing:** `5bf85233`, equal to origin. **Verdict:** all thirteen tags are published and verified; the six CI jobs that failed on the unpublished symbols are green; the security job is green on Go 1.27.5; one job stays red on a decision the owner recorded without a default, the dependency budget of the root module.

## The thirteen tags

| Module | Tag | Commit | Pushed |
|--------|-----|--------|--------|
| identity-model | v4.19.0 | `697b8b78` | 2026-12-15 18:29 |
| usermgmt/oauth2 | v4.14.0 | `80f0c5f3` | 2026-12-15 19:04 |
| usermgmt/totp | v4.12.2 | `80f0c5f3` | 2026-12-15 19:05 |
| root | v4.20.0 | `80f0c5f3` | 2026-12-15 19:06 |
| legalparty-model | v4.20.0 (first tag) | `80f0c5f3` | 2026-12-15 19:10 |
| huma | v4.1.2 | `458fd542` | 2026-12-16 03:48 |
| health | v4.15.2 | `458fd542` | 2026-12-16 03:48 |
| dashboardui | v4.19.0 | `458fd542` | 2026-12-16 03:48 |
| usermgmt | v4.22.0 | `458fd542` | 2026-12-16 03:48 |
| adminui | v4.19.0 | `29c7aaa3` | 2026-12-16 06:00 |
| loginpage | v4.19.2 | `29c7aaa3` | 2026-12-16 06:00 |
| systemadapter | v4.14.2 | `29c7aaa3` | 2026-12-16 06:00 |
| setup | v4.19.0 (first release notes) | `5851d6a5` | 2026-12-16 13:35 |

Not released, on purpose: auditlog, datastar and usermgmt/webauthn (no code change a consumer needs, and nothing requires a new patch).

## Verification receipts (every line was read by command)

- **Tags:** `verify-remote-tags` over the thirteen tags: 13 candidates, 13 peel to the same commit locally and on origin.
- **Train gate:** `check-release-train.sh --refresh-cache --strict-lag 0` on the final tree: 1108 internal requires, 0 unpublished, 0 train lag.
- **Per tag:** every tagged module passed a hermetic build, vet, test and lint (golangci-lint 2.15.0 from the flake) at its tag state before the tag was cut; setup at its final dependency state on 2026-12-16 (lint 0 issues at 13:34).
- **Whole workspace:** `nix run .#lint` on 2026-12-16 13:50: 18 modules, 0 issues each.
- **Consumers:** `check-train-consumers-hermetic`: the three modules whose dependencies changed after the last push (examples/async-startup-demo, examples/setup-demo, integration_test) are green in build, vet and test.
- **A fresh consumer:** a throwaway module that requires root v4.20.0 and setup v4.19.0 only, with `GOWORK=off`, resolves the published graph (adminui v4.19.0, dashboardui v4.19.0, identity-model v4.19.0, loginpage v4.19.2, usermgmt v4.22.0) and builds and runs.
- **CI:** run 49803976099 on `5bf85233` (13:08 to 13:17 UTC): 19 jobs success, 2 skipped (the architecture gates, which wait for a secret), 1 failure. `checks`, `test`, `build`, `lint (usermgmt)` and `lint (setup)` are green; in the `test` job the steps "Test setup submodule" and "setup coverage check" concluded success (`ok` for the setup package, 16.056 s, 94.7 percent of statements), the first time since 2026-12-08.
- **erraudit strict:** TOTAL=458 on 2026-12-16, reproduced twice (456 on 2026-12-05; the two more are the search-page commits of 2026-12-06 in root).

## What was fixed on the way

1. **The security job really runs Go 1.27.5 now.** The first form, a `go-version` pin, failed every pre-commit hook (the Go-version checker reports a CI pin with a patch component); the second, a job-level `GOTOOLCHAIN`, was overridden by setup-go's `GOTOOLCHAIN=local` (run 49762935860 still found the two advisories in go1.27.4). The job now writes `GOTOOLCHAIN=go1.27.5` to `GITHUB_ENV` after setup-go; run 49803976099 has the `security` job green.
2. **Shellcheck gate scripts:** three findings in the self-test of the self-symlink gate (a `sed` indentation and a `grep -q` after a pipe) are gone; the self-test passes 14 of 14 and the gate reads 174 scripts clean.
3. **setup has a CHANGELOG** (`setup/CHANGELOG.md`, v4.19.0), each entry checked against the module's code.

## What stayed red, and why

- **`module-architecture`, step "Dependency budget check":** the root module has 22 direct requires against a budget of 19. Owner decision C407 (`docs/proposals/2026-12-04_owner-decision-packet.md`) records no default: raise the budget entry with a justification, or move the test-only imports out of the root module. The train did not cause it and did not decide it.

## Lessons of this train

1. **The hook and the daemon.** Two commits starved for an hour each on 2026-12-15 under a load of 90 to 445; the auto-commit daemon then landed every sweep as heuristic chores. The train is complete, and its history carries no release message.
2. **One sweep per module.** A 22-module sweep has no per-module timeout and was lost after 70 minutes on one example; the per-module form existed only through a fixture bypass. Harvested as a TODO row.
3. **Two actors, one tree.** A second session ran its own dashboardui sweep in the same working tree at 04:59 on 2026-12-16 and committed the adminui, loginpage and systemadapter bumps at 07:39; the result agrees with the train, and nothing was lost.

## a) FULLY DONE

1. Thirteen tags, five sweep batches, every push through the pre-push hook or the daemon's own gate (the receipts above).
2. The release notes of nine modules and the first CHANGELOG of setup.
3. The CI security job on Go 1.27.5; the shellcheck self-test.
4. The proof comment on issue 49 (posted 2026-12-16 13:25 UTC, run id and test named).
5. The documents: the TODO row of the train and the two CI follow-up rows closed, the harvest row of the report of 2026-12-15, `CURRENT_FOCUS.md`, the toolchain and erraudit cells of `AGENTS.md`, two README bullets.

## b) PARTIALLY DONE

None of the train. Open beside it: the erraudit blocking promotion (advisory window restarts at 458, closes 2027-01-16).

## c) NOT STARTED

1. The four tooling rows harvested from the report of 2026-12-15 (pre-train preflight profile, load guard, sweep tool, daemon and a staged index) and the playbook rule.
2. The archive round for the live tail (23 live reports against a budget of 3).
3. Everything the earlier reports list as not started.

## d) TOTALLY FUCKED UP

1. **Master's CI is still red, on one job, for a decision nobody has made since 2026-12-06.** The budget is over by three dependencies; every CI run stays red until the owner raises it or someone moves the test-only imports.
2. **From the publish order to the last tag took 35 hours for about ninety minutes of work.** The machine was saturated by other sessions and by the night backups; the hooks could not pass; the sweeps starved.
3. **The release message of this train exists nowhere in git history.** The daemon's chores carry the content; this report and `CURRENT_FOCUS.md` carry the explanation.
4. **Mistakes of this session:** I first shipped the CI pin in a form that broke every hook in the repository; I ran the root sweep as one 22-module invocation and lost 70 minutes; my first consumer probe had two import errors of its own.

## e) WHAT WE SHOULD IMPROVE

1. Cut the tags in the session that lands the wave; twelve days of red CI were the price of waiting.
2. A load guard in the hook and a per-module sweep tool (the two harvested rows with the largest effect).
3. The daemon should leave a staged index alone, and a sweep should keep one commit with one message.

## f) THINGS TO DO NEXT

| # | Task | Impact | Effort | Category |
|---|------|--------|--------|----------|
| 1 | Decide C407: raise the root dependency budget to 22 with a justification, or move the test-only imports out | Critical | S | Decision |
| 2 | The five harvested tooling rows of the report of 2026-12-15 | Medium | S each | Tooling |
| 3 | Archive round for the live tail | Low | M | Documentation |
