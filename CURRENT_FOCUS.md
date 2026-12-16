# Current focus

> One file, one thread. Every session starts here and in [AGENTS.md](AGENTS.md).
> Rewrite this file when the focus changes; never append history to it (that is what
> [CHANGELOG.md](CHANGELOG.md) and `docs/status/` are for).

**As of:** 2026-12-16 13:45 CET (the tag-train lines; every other number was re-measured 2026-12-10 12:40 CET) (every number below was re-measured by command that day unless a dated receipt says otherwise) · **Owner:** Lars · **Module count:** 32 (`go.work`)

## The active thread

**The buildflow remediation round is mechanically closed; what remains is load-gated verification and owner-gated decisions.** The owner's `buildflow --fix --build-mode=full --budget 15m` failure (exit 69, 11 failed steps) has been reduced to named, verified causes: the templ-components v1.29.0 family-bump ritual is CLOSED (CSS bundles rebuilt and byte-verified by `check-css-bundles` + `check-css-bundle-classes`, consumer suites green with zero golden drift — dashboardui 0.258s, adminui 11.226s, loginpage 8.030s, receipts 2026-12-10); the corpus/tail ratchets are green at the re-trued baselines (79577 / 18, `--ratchet` runs rc=0 2026-12-10); the BuildFlow repo itself builds (`nix build .` exit 0) and its binary is fresh (`b4156bb`, no `~/go/bin` shadow); the `.#tools` hadolint/Cabal-syntax conflict is fixed via `haskell.lib.doJailbreak` overrides (`nix build .#tools --no-link` exit 0); and the last error finding (`.#errauditBin`) is root-caused to the gotcha #133 pin-both-inputs class — the shared go-finding input moved to v1.16.0 while erraudit's go.mod pinned v1.15.1. The heal is committed locally on erraudit master (`3daae9f3`) and blocked only on the owner's push (TODO P2 row, post-push recipe + measured hash in BuildFlow's flake.nix comment). Closing report: [docs/status/2026-12-10_03-35_buildflow-hadolint-cabal-syntax-fix-round-27-archive-and-css-ritual-close_status.md](docs/status/archived/2026-12-10_03-35_buildflow-hadolint-cabal-syntax-fix-round-27-archive-and-css-ritual-close_status.md).

Remaining in this thread, in order: (1) when 15-min load < ~30, `BUILDFLOW_NO_RESULT_CACHE=1 ~/.nix-profile/bin/buildflow --failed-only --fix` to drive the original 11 failed steps green (load was 96–151 all day 2026-12-10; gotcha 51/84 starvation applies), then one `buildflow format` pass, then inspect the 1 remaining dependabot-auto-configure finding; (2) the E2E battery under the same load gate (last full receipt: chromium 154 passed, 2026-12-06 02:28); (3) the owner-gated list below. Done when: buildflow exits 0 on a named cqrs-htmx HEAD, both ratchets stay green, and the four owner decisions have recorded verdicts.

## Waiting on the owner

The [owner decision packet](docs/proposals/2026-12-04_owner-decision-packet.md) is the full list. Blocking this repo today:

- **The erraudit push** (new, 2026-12-10): `erraudit` master `3daae9f3` (the v1.16.0 tidy sweep + the sibling session's `errors.AsType` migration + a one-line compile fix) is unpushed; until it lands on GitHub, BuildFlow's `errauditBin` FOD fails and `buildflow -s nix-hash-fix` carries 1 error finding in every repo that builds it. Heal recipe: TODO P2 row "Unblock BuildFlow's errauditBin".
- **The tag train is DONE (tags pushed 2026-12-15 18:29 to 2026-12-16 13:35 CET).** Thirteen tags: identity-model v4.19.0, usermgmt/oauth2 v4.14.0, usermgmt/totp v4.12.2, root v4.20.0, legalparty-model v4.20.0 (first tag), huma v4.1.2, health v4.15.2, dashboardui v4.19.0, usermgmt v4.22.0, adminui v4.19.0, loginpage v4.19.2, systemadapter v4.14.2, setup v4.19.0 (its first release notes). Receipts: `verify-remote-tags` 13 of 13 peel to the tagged commits; every tagged module passed a hermetic build, vet, test and lint at its tag state; the strict release-train gate reads 0 unpublished and 0 lag; a fresh consumer module resolves and builds against the published tags only. What the train leaves open: read the first CI run on the tagged tip and post the proof on #49 (the TODO row "Re-read CI after the trains"), and re-true the erraudit strict total (done: 458). Closing report: `docs/status/2026-12-16_14-27_december-release-train-landed-thirteen-tags-and-ci-green-but-for-the-budget_status.md`. CI run 49803976099 on `5bf85233`: 19 jobs green, one red on the root dependency budget (C407, owner decision).
- **nix-checker `stale-go-mod` misattribution (§g2):** fix the classifier in BuildFlow source (a tidy `-diff` ground-truth guard) or file it with the repro — it reported the whole 32-module workspace stale when the only real defect was the erraudit flake input's vendored go.mod.
- **vulnix binutils CVE disposition (§g3):** record the whitelist as a documented non-fix or wait for the nixpkgs bump.
- The standing packet rows: C403 (tag train) with C101; C406 (commit-service cause not repaired); C407 (root dependency budget, 20 direct requires against 19); C130 (`audit-all` drain-or-re-pin; last measured 697 unharvested against pin 263, 2026-12-02); C404/C405 (Dependabot updaters, Z.ai usage policy).

## Known standing reds (with their most recent receipts)

- **BuildFlow `errauditBin` FOD** — blocked on the erraudit push (see above); everything else in BuildFlow's `nix-hash-fix` class is green.
- **The original 11 buildflow failed steps** — pending the load-gated `--failed-only --fix` run (this thread, step 1).
- **CI red on the train gap — closed by the train on 2026-12-16** (the six jobs that failed on the two unpublished symbols); the first CI run on the tagged tip is the receipt to read (TODO row "Re-read CI after the trains"). The `e2e` job's `sync.spec.ts` boot catch-up flake is not fixed by the train.
- **erraudit strict advisory window** — TOTAL=458 (2026-12-16 post-train receipt, reproduced ×2; 456 on 2026-12-05, the +2 are the 2026-12-06 search-page commits in root); the blocking-promotion window restarts and closes 2027-01-16.
- **docs-gates `audit-all`** — the drain-or-re-pin decision sits with the owner (C130); the other gates green per the last battery receipt.
- **Host system templ is still the unpublished v0.3.1123 poison** (gotcha 67e) — the war ends only at the owner's NixOS repin (C335).
- **Green (latest receipts):** both docs ratchets rc=0 (2026-12-10); `check-todo-hygiene` rc=0 (199 rows, 2026-12-10); CSS bundle gates rc=0 (2026-12-10); `nix build .` + `nix build .#tools --no-link` in BuildFlow exit 0 (2026-12-10); chromium battery 154 passed (2026-12-06 02:28).
