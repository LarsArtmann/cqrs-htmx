# Status: the December 2026 release train is prepared and not one tag is cut yet

**Session:** the owner ordered "Publish all new versions we should release!" on 2026-12-15 at 02:23 CET; this report was written at 05:15 CET, while the release notes commit was still passing through the pre-commit hook. **HEAD at writing:** `2e8f9aff` (an auto-commit of the daemon that holds the release notes of nine modules and the new Go pin of the CI security job), being amended with its real message. Local master is one commit ahead of origin; nothing of the train is tagged or pushed. **Verdict:** the train is fully prepared (which modules, which versions, which order, which sweeps) and its first commit is landing; the thirteen tags, the sweeps between them and the pushes are not started.

## Scope line: what this report verified, and what it did not

**Verified by command on 2026-12-15 (02:23 to 05:15)**

- The newest published tag of every library module (`git ls-remote --tags origin`) and what changed in each module since that tag (commit count, Go files, `go.mod` lines).
- The strict release-train gate at about 02:50: 1086 internal requires, 0 unpublished, 0 train lag.
- `verify-tag.sh identity-model v4.19.0 --dry-run`: all guards pass.
- The tag signing key signs (an SSH test signature; the last published tag verifies).
- `train-preflight --keep-going`, 02:3x to 04:12: quiescence green, surprise green, train green; lint red (usermgmt typecheck, `info.Claims undefined`; one module "Timeout exceeded", its name is not in the tail); tests red (setup build failed on `usermgmt.OAuth2RoleMapper`, every module listed before it `ok`, the modules after it were not reached); e2e red (its tail is a Node stack trace inside the Playwright config loader; `playwright test --list` in the same directory lists 154 tests a few minutes later and reports another session's battery live).
- CI run 49270449985 (tip `04723cc0`, 2026-12-14): the jobs that read `go.mod` resolve Go 1.27.4; the security job's `govulncheck` names GO-2026-7052 and GO-2026-7038, both "Fixed in go1.27.5"; `GOTOOLCHAIN=go1.27.5 go version` answers go1.27.5 on this machine.
- The release notes: every symbol a new entry names exists on HEAD (`OAuth2UserInfo.Claims`, the two `oauth2` error codes, the `totp` window clamp, `Service.MergeUsers`, `OAuth2RoleMapper`).

**NOT verified here**

- Everything after the first commit: no tag exists, no sweep ran, no module was re-tested after a sweep.
- Which lint module timed out in the preflight, and whether the e2e stage failed only because of the other session's battery.
- The hermetic build, vet and test of the five modules of the first tag commit (identity-model, oauth2, totp, legalparty-model, root): started at 05:0x in the background, not finished at 05:15.
- That CI's security job is green with Go 1.27.5 (the pin is committed locally, never run).

## a) FULLY DONE (verified, receipts included)

1. **The BDD thread's closing report and the go-etag sweep** (2026-12-14, on origin): report `ff390b55`, sweep `04723cc0`, push at 11:57 with the hook gates green.
2. **The lint disagreement is explained and recorded.** CI and the flake pin golangci-lint 2.15.0; the system binary is 2.16.0; the `errchkjson` findings preview the next pin. Written into the closing report, one `TODO_LIST.md` row and the `AGENTS.md` Lint cell (daemon commits `4416eeb7`, `ee1b9400`).
3. **The release list.** Thirteen modules: identity-model v4.19.0, usermgmt/oauth2 v4.14.0, usermgmt/totp v4.12.2, legalparty-model v4.20.0 (first tag), root v4.20.0, huma v4.1.2, health v4.15.2, dashboardui v4.19.0, usermgmt v4.22.0, adminui v4.19.0, loginpage v4.19.2, systemadapter v4.14.2, setup v4.19.0. Not released: auditlog and datastar (no code change and no internal require), usermgmt/webauthn (tests only), the examples and the test-only modules (never tagged).
4. **The release notes** for the nine modules whose section was not cut yet (the list above without identity-model, usermgmt, health and setup): root's unreleased entries folded into its untagged v4.20.0 section, a new bullet for the claim map on `OAuth2UserInfo`, dependency-alignment notes for the carriers.
5. **The CI security job's Go pin, 1.27.4 to 1.27.5**, with the toolchain row in `AGENTS.md` and the revert TODO row updated.

## b) PARTIALLY DONE

1. **The train.** Prepared end to end; 0 of 13 tags cut. The plan: commit the notes and push; tag identity-model at that commit; sweep its consumers, commit; tag oauth2, totp, legalparty-model and root at that commit; sweep root's consumers, commit; tag huma, health, dashboardui and usermgmt; sweep usermgmt's consumers, commit; tag adminui, loginpage and systemadapter; sweep them and setup; tag setup last; then the strict gate must read 0 and 0 again. Blocker at 05:15: the machine. Load between 90 and 270 all night; the first commit through the hook starved (two BuildFlow steps lost), the warming run of the one real step took 38 minutes.
2. **The preflight.** Three of five stages green; the two red lint and test findings are the train gap itself (unpublished symbols in usermgmt and setup), which cannot be green before the train; the e2e stage is unresolved (another session's battery was live).
3. **The release-notes commit.** The daemon committed ten of the twelve files as a heuristic chore at 04:39; the amend that gives them their message is inside the hook at the time of writing.

## c) NOT STARTED

1. The thirteen tags, the five sweeps, the pushes.
2. The post-train verification: lint, the hermetic battery, `check-train-consumers-hermetic`, `verify-remote-tags`, the proxy, CI.
3. The post-train documents: the TODO rows that the train closes, the runbook's stage floor table, `CURRENT_FOCUS.md`.
4. Everything the closing report of 2026-12-14 lists as not started (the `setup` candidate, the archive round, the BDD follow-ups).

## d) TOTALLY FUCKED UP (honest accounting)

1. **Master has been red in CI for twelve days and the fix is still not tagged.** The 2026-11-24 wave is consumable by nobody; six CI jobs fail on two unpublished symbols. This session spent two hours and fifty minutes preparing a train that cuts no tag, because every commit on this machine goes through a hook that dies above a load of 30 and the load was 90 to 270 all night.
2. **The pre-commit hook is unusable under load, and nothing in the tooling says so before the attempt.** First attempt: two steps lost to spawn starvation, the build-cache mount judged dead, caches rewritten cold. The documented remedy (warm the step outside the hook) took 38 minutes for one step.
3. **BuildFlow's Go-version checker and the CI security pin contradict each other on this machine.** The checker reports a `go-version` pin above the installed toolchain; the installed toolchain is 1.27.4; the two advisories need 1.27.5. The pin is right and the checker is right, and the commit only passes with `GOTOOLCHAIN=go1.27.5` in the hook's environment, which nobody would guess.
4. **The daemon shreds a release commit.** Ten of the twelve release files landed as "chore: auto-commit 10 changed file(s) (heuristic)" while the hook was starving; the message that explains them exists only if the amend finishes.
5. **The preflight cannot pass before a train by construction.** Two of its five stages are red exactly when a train is needed most; the mandate says every train needs it or a recorded reason, so every train session writes the same two reasons by hand.
6. **Mistakes of this session.** I started the publish order at 02:23 without first asking whether another session was already running a train (it was not; a Playwright battery was live, which I only noticed when the e2e stage failed). I ran a second lint comparison with the wrong binary again before remembering the first finding. I let the release files sit staged for an hour while a hook starved, which is what handed them to the daemon.

## e) WHAT WE SHOULD IMPROVE

1. **Tag sooner.** A train that waits twelve days for an owner decision reds every CI run in between; a standing rule "a wave that lands unreleased API cuts its tags in the same session" would have made the 11-24 wave the 11-24 train.
2. **A pre-train preflight profile.** The lint and test stages should expect the train-gap reds and compare them with the release list, instead of failing a session for the thing it came to fix.
3. **A load guard with a way out.** The hook should refuse in one second above a named load and print the warm command, instead of starving for ten minutes.
4. **One Go-version truth for CI pins.** The checker should accept a pin that a comment names as a security floor, or the host toolchain should follow the pin.
5. **The daemon should not absorb a staged release.** A staged index is a declared intent; an "in-progress commit" marker file could keep the daemon off it.
6. **The sweep tool should take the linter from the flake**, so its lint leg does not depend on which binary is first on the PATH.

## f) THINGS TO DO NEXT (12 items; the 22 of 2026-12-14 and the 12 of its closing report still stand)

| # | Task | Impact | Effort | Category |
|---|------|--------|--------|----------|
| 1 | Cut the thirteen tags in the planned order, with the five sweeps, and push | Critical | M | Release |
| 2 | After the train: `nix run .#lint`, `nix run .#test`, `check-train-consumers-hermetic`, strict gate 0 and 0 | Critical | M | Quality |
| 3 | Read the first CI run on the tagged tip: train-gap jobs and the security job on Go 1.27.5 | Critical | S | Release |
| 4 | `nix run .#verify-remote-tags` for the thirteen tags; proxy and `go get` probe for two of them | High | S | Release |
| 5 | Close the TODO rows the train fulfils; update the runbook stage table and `CURRENT_FOCUS.md` | High | S | Documentation |
| 6 | A pre-train preflight profile that expects the train-gap reds | Medium | S | Quality |
| 7 | A one-second load guard in the pre-commit hook that prints the warm command | Medium | S | Quality |
| 8 | `bump-dep.sh`: linter from the flake; re-runnable after a failed run | Medium | S | Quality |
| 9 | A standing rule: a wave that lands unreleased API cuts its tags in the same session | Medium | S | Process |
| 10 | Keep the daemon off a staged index | Medium | M | Tooling |
| 11 | Decide the dashboardui route-prefix question (question 1) before its tag if the answer can still change the version | High | S | Decision |
| 12 | Archive round for the live tail: 22 live reports against a budget of 3 | Low | M | Documentation |

## g) QUESTIONS ONLY THE OWNER CAN ANSWER

1. **dashboardui's unreleased notes carry a line marked BREAKING: the `/-/` route prefix is gone.** It has been on master since 2026-11-28. I plan to publish it as v4.19.0, a minor, because the repository's rule is one breaking window per major version (v5) and because setup cannot be tagged while dashboardui lags. Tried: searched `docs/adr` for a decision record (none found). Should it ship as v4.19.0, or stay unpublished until v5?
2. **legalparty-model has never been tagged.** I plan its first tag as v4.20.0, the family's headline version, following the precedent that a new module joins the current family version. Is v4.20.0 the number you want, or should a new module start at v4.0.0?
3. **`setup` has no CHANGELOG.** I plan to tag setup v4.19.0 without release notes, as every earlier setup tag was. Or should the train stop until `setup/CHANGELOG.md` exists?
