# Owner decision packet — 2026-12-04

Purpose: every decision only the owner can make, one row each, so the owner answers once; §6 items are already executed and stand unless you veto by saying so.
How to answer: write GO, NO or one word into the Answer column of a row; rows whose recommendation says "default followed" are what sessions do until told otherwise.
This packet INDEXES the four earlier proposals and the ROADMAP open questions and replaces none of them: the sources stay the record.
Layout: §0 the v4.20.0 train, §1–5 open rows by kind, §6 executed, §7 parked lanes re-verified 2026-12-03, §8 standing receipts.

## 0. One tag moves the most: the root v4.20.0 train

| # | dir | latest tag | proposed | bullets | one-line summary | owner command |
|---|-----|-----------|----------|---------|------------------|---------------|
| 1 | identity-model | identity-model/v4.18.1 | v4.19.0 | 2 | merge vocabulary (6 events/6 commands) + FoldUser refactor | `nix run .#wave-tag -- identity-model v4.19.0 --execute` |
| 2 | `.` (root) | v4.19.1 | v4.20.0 | 24 | props seam QuerySet/Views/OnLoad, TrackHandler, setup sync-pull/audit mounts, new gates | `nix run .#wave-tag -- . v4.20.0 --execute` |
| 3 | usermgmt/oauth2 | usermgmt/oauth2/v4.13.1 | v4.14.0 | 2 | OIDC nonce pair (additive API) + empty-subject rejection | `nix run .#wave-tag -- usermgmt/oauth2 v4.14.0 --execute` |
| 4 | usermgmt/totp | usermgmt/totp/v4.12.1 | v4.12.2 | 1 | negative-Window clamp fix | `nix run .#wave-tag -- usermgmt/totp v4.12.2 --execute` |
| 5 | datastar | datastar/v4.13.1 | v4.13.2 | 2 | datastartest adoption (test-only) + NewEventBridge(nil) fail-fast | `nix run .#wave-tag -- datastar v4.13.2 --execute` |
| 6 | usermgmt | usermgmt/v4.21.1 | v4.22.0 | 5 | identity merge/rename, BotService/TenantService split, blank-email fix | `nix run .#wave-tag -- usermgmt v4.22.0 --execute` |
| 7 | adminui | adminui/v4.18.1 | v4.19.0 | 32 | panel feature wave: suggest combobox, bulk actions, palette, i18n seam, merge pages | `nix run .#wave-tag -- adminui v4.19.0 --execute` |
| 8 | dashboardui | dashboardui/v4.18.1 | NEEDS DECISION | 4 | BREAKING `/-/` prefix removal + audit attribution + AdminURL + time-travel payloads | (after decision; would be `nix run .#wave-tag -- dashboardui v5.0.0 --execute`) |
| 9 | setup | setup/v4.18.1 | v4.18.2 carrier | 0 local | no module CHANGELOG; its work is receipted in root CHANGELOG; swept by legs 3/5 | `nix run .#wave-tag -- setup v4.18.2 --execute` |
| 10 | systemadapter | systemadapter/v4.14.1 | v4.15.0 | 1 | identity-merge wiring (27 commands, projections) | `nix run .#wave-tag -- systemadapter v4.15.0 --execute` |

No proposal (0 bullets), skip those rows: auditlog v4.13.0, health v4.15.1, huma v4.1.1, loginpage v4.19.1, webauthn v4.13.0, v4.19.1; untagged by practice: legalparty-model, gfl-usermgmt, integration_test, e2e/server, examples/*. The train closes #46 and #47; #45/#43 are only touched by the root docs-trues bullet — owner confirms closure (handover.md). wave-tag and train-preflight were not run (load 44.00 on 32 cores); the two verify-tag dry runs DID run (logs: verify-tag-identity-model.log, verify-tag-root.log).

Decisions needed before the tag:
- (a) dashboardui BREAKING `/-/` route-prefix removal: three options, no default recorded — row C349 (§1).
- (b) The tree must be committed and pushed before the verify-tag dry runs pass (guard 1 refuses: 8 modified identity-model files; 111 modified root files incl. root/adminui/usermgmt/loginpage/webauthn go.mods); re-run both dry runs before any `--execute`.
- (c) CURRENT_FOCUS drift: it says root 18 / adminui 31 bullets; the files hold 24 / 32; oauth2 (2) and totp (1) bullets dated 2026-10-25 are unreleased and unlisted — owner confirms they ride this train (table legs 3–4) or wait.

## 1. TAG (cut a tag or run a train)

| ID | Question | Recommendation | Wrong-answer cost | Recorded where | Answer |
|----|----------|----------------|-------------------|----------------|--------|
| C101 | Run the release train now — identity-model → root v4.20.0 → consumers in the recorded order, then push? [C201, C330] | default followed (order): "root tags FIRST (foreign assets APIs) then dashboardui → systemadapter → integration_test" (TODO_LIST.md:98); the tag-and-push act itself has no recorded default (TODO 22; TODO 182/183) | five hermetic gates red BY CONSTRUCTION while untagged; wrong order breaks downstream pins; every consumer one train behind | TODO 22 identity-merge release train close #46/#47 + TODO 98 + CURRENT_FOCUS root v4.20.0 + TODO 182/183 | _ |
| C106 | Push the held go-taskqueue errata commit 0d0a647d? | no default recorded (push HELD beside an active sibling session) | license errata stay unpublished to consumers | TODO 24 fleet presentation fixes | _ |
| C123 | May a session cut go-datastar's four-module v0.8.0 lockstep release? (D4) | no default recorded — "GO — the 1.0.4 bundle is verified in their master …; the cut is mechanical" (2026-11-08 sheet §B; blanket directive voided 2026-11-19 → per-row tick) | stalls the W3.2 static sweep and the QUERY wave | TODO 39 HTTP QUERY first-class read transport | _ |
| C208 | Tag the nested `cmd/cqrs-lint` module in go-cqrs-lite — and which version scheme? [C318] | default followed: "tag it — the single highest-leverage tick below" (S55 packet:16; restated TODO 216) | cqrs-lint stays un-installable and the strict CI gate (TODO 193) stays blocked; a tag itself is retractable (LOW) | TODO 126 + TODO 216 D6 + TODO 193 | _ |
| C209 | Bump the fleet cqrs-lint source pin to the 4.20.0 tag and switch? [C317] | default followed: "Bump pin to the 4.20.0 tag (steps: round14-tail §8; B024 suppressions re-add)" (2026-11-08 sheet:32) | LOW (documented FPs re-suppressed same-change); until then 21 phantom C040s and a stale linter fleet-wide; gotcha-13 caveat lingers | TODO 123 + TODO 214 D4 + round14-tail §8 + 11-08 sheet §C | _ |
| C325 | Cut httputil/server_timing/v1.0.2 so the proxy copy carries the committed LICENSE? (D14) | default followed: "cut — mechanical verify-tag release, no code delta" (TODO 224) | license scanners keep failing the proxy copy | TODO 224 D14 | _ |
| C349 | dashboardui ships a BREAKING `/-/` route-prefix removal — which version carries it? | no default recorded — (a) cut dashboardui v5.0.0 on its own (KaC-major, breaks the v4-train cadence); (b) defer the bullet to the v5 window and ship the rest as v4.19.0 (the BREAKING stays pending on consumers); (c) ship it as v4.19.0 with a migration note (semver forbids this on a shared v4 train) | hard-coded old URLs (probe config, firewall allow-list, cached script URL) break on upgrade with no aliases and no redirects; the call only sets which version number carries the break | handover.md decision 1 + dashboardui CHANGELOG Unreleased bullet 1 (2026-11-28) | _ |

## 2. FILE (file or send something in another repo or channel)

| ID | Question | Recommendation | Wrong-answer cost | Recorded where | Answer |
|----|----------|----------------|-------------------|----------------|--------|
| C109 | File the go-cqrs-lite issue offering the DispatchGate middleware shape? | no default recorded (ask drafted: "offering the middleware shape") | gate adoption stays opt-in-by-discovery; consumer waves stall | TODO 25 train first then burn the gate debt | _ |
| C119 | File the five usermgmt API asks (h)(1)–(5) upstream? | no default recorded (D2-gated; per-ask scope A–H sketched, nothing filed/sent) | panel stays on documented workarounds ("visible dead weight") | TODO 37 adminui D1–D3 | _ |
| C126 | Build the fleet release-dance helper upstream in go-cqrs-lite/scripts? | design defaults recorded: "dry-run default, per-step receipts, refusal on any red leg (wave-tag's shape is the model)" (TODO 57; nothing running yet) | every train keeps hand-running three scripts; drift risk | TODO 57 design the fleet release-dance helper | _ |
| C203 | File the `event.New` pooled-encode ask on go-cqrs-lite? | default followed: "DROP verdict — no cqrs-htmx-owned call site; upstream ask (g) instead" (pareto plan:252) | the win (245.8 vs 259.3 ns/op, 497→208 B/op) stays unreachable locally | TODO 108 upstream asks (g) | _ |
| C206 | File the go-health `RegisterRoutes` method-less-pattern ask? | default followed: "VERIFY CURRENT README FIRST — …if the README already documents the conflict, this draft is moot and gets struck, not filed" (go-health draft:4-6) | redundant/stale upstream noise, or a real README trap persists | TODO 111 upstream filings owner decision | _ |
| C212 | File the erraudit trio (config file, `--modules` hint, `generic_return` callback exemption)? | default followed: "distribution TBD — file when a public repo exists" (erraudit-trio draft:3) | flags stay per-invocation folklore; systematic FP class persists | TODO 138 file upstream erraudit asks (draft staged) | _ |
| C215 | Approve drafting + filing the upstream ask drafts batch (P15, event.New encoding, cqrs-lint forms, go-output, BuildFlow ×2, journal reverse-read)? [C301] | default followed: "approve drafting under `docs/proposals/upstream/` + filing" (S55 packet:31; packaged per TODO 152) | asks never filed and rot as folklore; the W15.6 sibling lane stays blocked | TODO 152 + TODO 111 (partially adopted: 5 drafts staged 2026-10-31; storage-stateshape filed as go-cqrs-lite#117, resolved 2026-11-24) | _ |
| C219 | Approve filing/tracking the `ReadLastN` ask on go-cqrs-lite? | default followed: "approve filing/track; SQL impl belongs upstream" (S55 packet:32) | first-connect tails stay O(maxReplay) instead of O(n) | TODO 107 ReadLastN (draft refreshed 2026-10-31; open pending the owner tick) | _ |
| C220 | File the 135-suppression rule-heuristic tuning + scorecard waiver asks upstream? | no default recorded (posture only: "warning stays as diagnostic" — TODO 106) | 135 suppressions keep masking real signal in `--strict` runs | TODO 106 cqrs-lint advisory adjudication batch | _ |
| C304 | Add a per-module go build+vet guard before heuristic commits — in the auto-commit daemon's repo? | no default recorded — "owner-gated: a change in the auto-commit daemon's repository, not this one (gotcha 73)" (TODO 177) | daemon keeps landing non-building heuristic commits (2 of 24 in one session) | TODO 177 | _ |
| C308 | Approve filing the cqrs-lint E005 cross-module-registration proposal upstream? | no default recorded — "filing is owner-gated pending cqrs-lint's installable distribution" (round45 batch:49); that precondition is now met (cmd/cqrs-lint/v4.22.3 exists), the owner tick is not | the cross-module class stays unlinted | TODO 192 | _ |
| C309 | Authorize the go-cqrs-lite cross-repo debt cleanup (CHANGELOG/AGENTS/TODO + vet/lint/-race on ~150 cmd/cqrs-lint lines)? | default followed: standing rule — "the touched repo's own 'done' is the bar" (TODO 194) | the sibling repo normalizes below this repo's bar | TODO 194 go-cqrs-lite cross-repo debt (owner-gated) | _ |

## 3. HOST (a host, CI-secret or repository-settings act)

| ID | Question | Recommendation | Wrong-answer cost | Recorded where | Answer |
|----|----------|----------------|-------------------|----------------|--------|
| C133 | VACUUM the BuildFlow state DB on the host? | no default recorded — safe sequence on record: stop daemons → copy cache.db+wal+shm → VACUUM the copy → integrity_check → swap in; never a live DB (`docs/proposals/2026-12-04_host-and-fleet-hygiene.md` §2; now ~465 MiB with cache_entries=0, i.e. dead pages) | the state DB keeps growing on the host | TODO 77 owner-verdicts §f + `docs/proposals/2026-12-04_host-and-fleet-hygiene.md` §2 | _ |
| C140 | Run the prune/provenance probe of the cache.home.lan substituter at a quiet window? [C204, C338] | default followed: "worth a fleet-side prune/provenance check" (CURRENT_FOCUS.md:33) | stale fixed-output content keeps poisoning builds fleet-wide (gotcha 10 mechanism) | TODO 99 + CURRENT_FOCUS fleet-cache bullet (no probe run; owner-gated fleet substituter action) | _ |
| C202 | Reap the 9 abandoned multi-hour golangci-lint processes as box hygiene? | no default recorded (TODO 98: "decide whether … are box hygiene") | multi-hour lint processes keep eating box resources | TODO 98 token-repair tails | _ |
| C216 | Configure the gate secret on Forgejo and keep the architecture-gate enforced? [C302] | default followed: "Enforce — the probe skips honestly today; the catalog gate deserves teeth. Tick = 'secret added'" (2026-11-08 sheet:48) | the gate stays toothless/false-green forever, or reds noisily for keyless contributors | TODO 154 (enforce-half executed: workflow fails loud without `HUB_GATE_TOKEN`; secret on host unverifiable; SSH_PRIVATE_KEY variant still open) | _ |
| C217 | Require the passing checks on master, and is `DontMergeMeYet` the merge gate? [C303] | default followed: "Require test/lint/build/checks; DontMergeMeYet is NOT a merge gate (scratch tool)" (2026-11-08 sheet:49) | a skipped job or force-push can wedge or land on master; skipped jobs flip advisory→blocking | TODO 156 repository-protection decision (re-verified today: protection 404, rulesets `[]`) | _ |
| C310 | Authorize a one-time /mnt/buildcache prune (rust/ 155G + sccache/ 20G, unverified today; not this repo's to delete)? (D5) | default followed: "one-time prune at a maintenance window" (TODO 215, D5) | gate batteries fail en masse at 100% disk | TODO 195 (fresh 2026-12-04: 78% used, 47G free, +19 pts / −40G in ~8 weeks; du timed out under load) | _ |
| C327 | Create GitHub Releases per module tag? (D16) | default followed: "create `gh release` per ROOT tag only … default DEFER" (TODO 226) | 28-module release noise, or pkg.go.dev shows no notes | TODO 226 D16 | _ |
| C335 | Repin the NixOS system templ to a published release (hook-poison's last cause), or runbook patch note first? | no default recorded — two options stated (CURRENT_FOCUS.md:30) | templ gate-hook poison recurs on every templ touch | CURRENT_FOCUS §g.1 (20-47 report) | _ |

## 4. DECIDE (a product or policy call)

| ID | Question | Recommendation | Wrong-answer cost | Recorded where | Answer |
|----|----------|----------------|-------------------|----------------|--------|
| C103 | Build the reference-catalogue at docs/reference/handler-options.md (GO/NO-GO)? (owner Q3) | no default recorded (packet carries GO/NO-GO criteria only) | dropped README tables' content lives nowhere complete | TODO 22 (ROADMAP OQ32) | _ |
| C104 | Move the ADR-0003 nixpkgs canon to a fast-moving branch (nixos-unstable-small, go 1.27.4), or revert the 1.27.4 directives? | default followed: fallback on record — "the directives revert per the 11-21 heal pattern" (TODO 23) | coverage-gate/erraudit-class apps stay red on setup (LOAD error) | TODO 23 revert CI security-job go-version pin | _ |
| C107 | Does the shipped httperr.FlashErrorHandler API shape have a veto window? | no default recorded | post-hoc veto costs a breaking change on a published surface | TODO 24 | _ |
| C108 | Cross-repo errata/sweep commits: push at once or hold? | no default recorded | concurrent sessions collide or strand commits (the go-taskqueue case) | TODO 24 | _ |
| C111 | Does the Swetty repo exist under another name, or strike the row? | no default recorded — "Name the repo or strike the row" (2026-11-08 sheet §B) | a stale row costs drift | TODO 28 | _ |
| C122 | Which browser path is sanctioned for render-verification traces (A17/X2)? | no default recorded ("sanctioned browser path decision (owner question)", fleet-libs plan A17) | render claims stay agent-unverifiable; false-negative class persists | TODO 32 | _ |
| C125 | Reconcile the two diverged BuildFlow checkouts — which tree survives? | no default recorded — owner's pick: (a) cherry-pick/merge the surviving lowercase-only commits (incl. `c830330e3` + the cqrs-lint pin train) onto capital master and push, or (b) close row 56 as abandoned (`docs/proposals/2026-12-04_host-and-fleet-hygiene.md` §5; lowercase tree deleted, capital master ahead 7) | fleet freshness/gomod checks misread binaries as foreign; 7 fixtures keep flagging; `c830330e3` sits unmerged | TODO 56 + `docs/proposals/2026-12-04_host-and-fleet-hygiene.md` §3 | _ |
| C130 | audit-all: which drain for the 137 live and 559 archived-era items (gate reads 696 vs the pin 263), and is the pin re-set? [C332] | default followed: practiced path option (a) harvest-drain; standing policy "drain the pin down, never raise it" — a re-pin "needs the owner's tick" (TODO 65; ROADMAP.md:66 OQ39; AGENTS.md Gates row) | the docs-gate stays permanently red against unreachable items (696 vs 263), or history is struck unverifiably | TODO 65 + ROADMAP OQ39 + CURRENT_FOCUS audit-all bullet | _ |
| C131 | BuildFlow file-size-check: keep advisory (99 findings per hook run) or block? | default followed: running posture advisory (TODO 77) | hook noise trains users to bypass hooks | TODO 77 owner-verdicts §f | _ |
| C132 | Add dependabot gomod entries for the 28 uncovered go.work modules? | default followed: running posture uncovered (TODO 77) | silent go.mod drift across most of the workspace | TODO 77 owner-verdicts §f | _ |
| C134 | Ratify a commit-footer convention? | no default recorded | conventions drift per session | TODO 79 housekeeping §f | _ |
| C135 | Adopt the T13 drain posture: Bundle.MarkDraining() vs RunWithAppkit docs? | no default recorded | drain semantics documented inconsistently | TODO 89 samber-do era | _ |
| C136 | docs/research: live-tail (keep updating) or historical (freeze)? | no default recorded | 31 files / 31,001 lines treated wrong (stale-as-live or deleted-as-history) | TODO 90 module-extraction corpus audit | _ |
| C137 | Split docs into two repos by audience (S26 memo) — yes/no? | no default recorded ("or no-verdict memo") | docs layout churn continues per round | TODO 91 archive-ritual authz | _ |
| C138 | Archive the 14 status HTML reports or keep them (S29)? | no default recorded ("or a keep decision like round 14") | megabytes of HTML accumulate or vanish unreviewed | TODO 91 archive-ritual authz | _ |
| C213 | Should BuildFlow's erraudit step pass `--disable generic_return`? | no default recorded (TODO 139) | strict mode unchecked → BuildFlow could red on the FP class | TODO 139 BuildFlow erraudit-step posture | _ |
| C221 | Adopt the hybrid nav (library desktop sidebar + dashboardui zero-JS mobile drawer) or keep the custom sidebar? | default followed: "custom dark sidebar STAYS" (W17 VERDICT 2026-10-25; criterion 2 unmet, still at templ-components v1.28.0) | mobile nav loses zero-JS or the dark theming regresses | TODO 127 SidebarNav revisit criteria (rides next dashboardui UI change) | _ |
| C307 | Which governs W3/W4: the sheet's "Defaults already ADOPTED — no tick needed" or the plan's "W3/W4 now hinge only on the D1/D2 owner ticks"? | no default recorded — the two statements contradict (CURRENT_FOCUS.md:35 vs migration plan:152) | cutover waves stay parked, or move without a real tick | TODO 189 / CURRENT_FOCUS §g.3 (03-09) | _ |
| C313 | usermgmt-level session gate: re-export RequireSession in usermgmt, or document setup as the gate home? | no default recorded — draft recommendation: "Option A — keep the gate in `setup` and document it (usermgmt README row + copy-paste snippet for Path B consumers)"; Option B would mint the first NON-derived codemod rule and a new ADR-0062 alias class (appendix, this packet) | consumers mounting usermgmt without setup have no exported gate; the wrong choice grows the v5 removal surface | TODO 203 | _ |
| C314 | OQ23 / D1: split setup into setup/core + identity wiring? | default followed: "GO-conditional on their flip trigger" (TODO 211; round14-tail §1) | ballast built today, or a broken promise when the consumer flips | TODO 211 D1 OQ23 (PapDashboard) | _ |
| C315 | OQ24 / D2: pluggable SSE envelope/encoder seam? | default followed: "NO-GO today" (TODO 212; round14-tail §2) | weakens a real golden pin for a hypothetical consumer | TODO 212 D2 OQ24 (PapDashboard) | _ |
| C322 | D11: scorecard evidence policy — module-root min or most-specific subpackage? | default followed: "keep root-min (deterministic, canonical)" (TODO 221) | scores drift with subpackage layout | TODO 221 D11 | _ |
| C324 | D13: ParseUserID prefix-strip — generic `<x>:` strip or known-brand whitelist? | default followed: "KEEP generic strip" — fuzz pins + memo done; whitelist adds churn without a demonstrated attack (2026-11-08 sheet §C; D13 memo) — "Owner call still outstanding" (TODO 223) | whitelisting breaks unknown brands, or the security smell stays | TODO 223 D13 | _ |
| C326 | D15 remaining halves: gomod-freshness exclusion + skip tuning — standing --no-verify or config tuning? | default followed: "Config tuning (gomod-freshness exclusion for `scripts/testdata/` + skip tuning) over standing `--no-verify`" (2026-11-08 sheet §C) | ~90s tax per Go commit under load, or a quality bypass | TODO 225 D15 (half resolved 2026-10-09) | _ |
| C328 | D17: pin securego/gosec in CI instead of @master? | default followed: "pin to a tagged release at the next CI touch" (TODO 227) | supply-chain float on a CI step | TODO 227 D17 | _ |
| C331 | Commit policy on the daemon-shared tree: is private-branch + fast-forward the norm for every session? | no default recorded — the client-tracking shape is practice, not an adopted rule (CURRENT_FOCUS.md:26; ROADMAP OQ20) | daemon mixes sibling files into undescribable commits; non-building snapshots land on master | CURRENT_FOCUS commit-policy bullet + ROADMAP OQ20 | _ |
| C333 | ADR-0038 continuation: dedicated wave or incremental? | default followed: running default "no dedicated wave; each lands when a change touches its aggregate" (CURRENT_FOCUS.md:28; ROADMAP OQ40) — unratified | a wasted dedicated wave, or four aggregates drift unextracted | ROADMAP OQ40 + CURRENT_FOCUS | _ |
| C334 | Service.ChangeEmail: ratify ships-as-changed (refuses invalid/taken, stores lower-cased)? | default followed: "ships as changed (refuses invalid and taken addresses, stores lower-cased)" — running default, unanswered since the 2026-11-27 23:08 report (CURRENT_FOCUS.md:29) | the behavior bakes in without ever being owned | CURRENT_FOCUS ChangeEmail bullet | _ |
| C336 | K2 multi-instance follow-up: reference SQL/Redis idempotency.Store guide example, or seam + docs suffice? | no default recorded (CURRENT_FOCUS.md:31) | consumers mis-implement idempotency, or effort is spent on an unused example | CURRENT_FOCUS §g.3 (20-47 report) | _ |
| C339 | Local-only gates under shared-worktree transients: one-retry tolerance the norm, or strict fail-loud + re-run-before-triage stands? | default followed: status quo "strict fail-loud + the documented re-run-before-triage rule (now gotcha 68)" (CURRENT_FOCUS.md:34) | transient-chasing hides real reds, or every blip costs a human triage | CURRENT_FOCUS §g.2 (03-09 report) | _ |
| C340 | Email-probe packet, five calls: avatar feature? branded-email constructor params? DB unique index on email? re-key UserState.Exists() onto a registered flag? second OAuth2 email normalization? (OQ41) | no default recorded — "none is written down outside the probe's output" (ROADMAP.md:68 OQ41) | five fixed-email-bug follow-ups re-open, or land the wrong way unowned | ROADMAP OQ41 | _ |
| C341 | OQ42: parse/normalise a linked OAuth2 account's email at the request layer, or leave it to the decider? | default followed: "Default until decided: no change" (ROADMAP.md:69 OQ42) — unratified | link-path emails bypass validation, or unneeded parsing lands | ROADMAP OQ42 | _ |
| C342 | OQ43a: does registration create a personal tenant for the new user? | default followed: status quo — "until then the code is the answer" (ROADMAP.md:70 OQ43) | a product invariant gets assumed that the code never promised | ROADMAP OQ43(a) | _ |
| C343 | OQ43b: what does tenant deletion mean for members and their sessions beyond the tombstone and membership cascade? | default followed: status quo — "until then the code is the answer" (ROADMAP.md:70 OQ43) | orphaned members/sessions after deletion surprise consumers | ROADMAP OQ43(b) | _ |
| C344 | OQ43c: store session tokens hashed, so a store read cannot mint a session? | default followed: status quo — "The session store files carry no hashing today" (ROADMAP.md:70 OQ43) | any store/db read mints usable sessions | ROADMAP OQ43(c) | _ |
| C350 | Codemod R4: what provenance class do `NewUserID` call sites get (user-typed vs synthetic vs generated)? | no default recorded (TODO 201) | the v5 codemod stays at R1–R3 and R9–R13 | TODO 201 codemod rules R4–R8 | _ |
| C351 | Codemod R5: which SQL setup backend does the codemod target — `NewEventSourcedSetup` or the systemadapter declarative scaffold? | no default recorded (TODO 201) | the v5 codemod stays at R1–R3 and R9–R13 | TODO 201 | _ |
| C352 | Codemod R6: `MaterializeProjection` → declarative projections is a structural rewrite — what target shape? | no default recorded (TODO 201) | the v5 codemod stays at R1–R3 and R9–R13 | TODO 201 | _ |
| C353 | Codemod R7: what does `NewProjectionLayer` durability map to, given checkpoint and DLQ stores have no declarative equivalent? | no default recorded (TODO 201) | the v5 codemod stays at R1–R3 and R9–R13 | TODO 201 | _ |
| C354 | Codemod R8: may SQL read models move onto metaengine, given the gate on upstream design spikes M16 and M17? | no default recorded (TODO 201) | the v5 codemod stays at R1–R3 and R9–R13 | TODO 201 | _ |
| C355 | Archive the June to August `docs/reviews/` HTML snapshots? | no default recorded | cost not recorded in the source (carried open from the 2026-12-03 21-32 report) | this packet §4 (2026-12-04) | _ |

## 5. TICK (confirm a recorded recommendation)

| ID | Question | Recommendation | Wrong-answer cost | Recorded where | Answer |
|----|----------|----------------|-------------------|----------------|--------|
| C102 | README demo asset: screenshot/GIF or code-only? (owner Q1) | default followed: "code-only + the README quick-start compile gate" (ROADMAP.md:59) | screenshots go stale on every redesign | TODO 22 (ROADMAP OQ33) | _ |
| C110 | browser-history domain-keyed commands: any-authenticated or admin-tier? (L5) | no default recorded — "Any-authenticated — single-operator tool class" (2026-11-08 sheet §B) | LOW — a posture is one policy row; switching later is cheap | TODO 30 dispatch-boundary authorization | _ |
| C112 | Is bot-token M2M a supported surface or a vestige to deprecate? (D1) | no default recorded — "Supported" (M2M sheet D1) | guessed "deprecate": HIGH — deletes a published surface | TODO 36 M2M owner decisions | _ |
| C113 | Bot authority: scopes, owner delegation, or consumer-owned? (D2) | no default recorded — "Bot scopes, event-derived" (M2M sheet D2) | LOW-MEDIUM — an overrule adds a step, deletes nothing | TODO 36 M2M owner decisions | _ |
| C114 | Can one agent act for several humans at once? (D3) | no default recorded — "Single-delegator in v4" (M2M sheet D3) | LOW — narrowing is the expensive direction | TODO 36 M2M owner decisions | _ |
| C115 | Machine access in the audit journal, at what granularity? (D4) | no default recorded — "Yes — per-authentication-outcome events, fingerprint-only" (M2M sheet D4) | LOW — events additive; granularity down is a projection concern | TODO 36 M2M owner decisions | _ |
| C116 | Ship impersonation in the admin panel? (D1) | no default recorded — "GO, behind an opt-in config knob" (2026-11-24 adminui packet:73) | not shipping leaves support tickets solved by password resets | TODO 37 adminui D1–D3 | _ |
| C117 | May adminui require new usermgmt APIs (asks h1–h5)? (D2) [C218] | default followed: "YES — batch ALL asks into ONE tag train" (2026-11-24 packet:78; restated 2026-11-14 packet:12) | piecemeal = four gotcha-30 tag-gap dances; the rename payload is the one irreversible bit; "no" = permanent dead-weight workarounds | TODO 37 + TODO 108 upstream asks (h) | _ |
| C118 | Next adminui wave priority: bots / sessions+impersonation / import-export / hardening? (D3) | no default recorded — "sessions+impersonation first, bots second" (2026-11-24 packet:83) | LOW — sequencing; any order works | TODO 37 adminui D1–D3 | _ |
| C124 | e2e sync offline-reads: raise the 30s catch-up ceiling or document the retry posture? | default followed: running posture "CI already retries=1" + the 30s ceiling, proven green at rest (TODO 54) | intermittent flakes erode CI trust | TODO 54 load-flake posture | _ |
| C128 | Should NavEntry.Href reject javascript:/data:/vbscript: at Validate? | no default recorded | either a live scheme-injection vector or a redundant validator | TODO 63 ExtraNav follow-through | _ |
| C129 | Add aria-current="page" to active nav links? | no default recorded | real a11y gap stays; changes every sidebar golden in both UI modules | TODO 63 ExtraNav follow-through | _ |
| C207 | Authorize the GCL gate-compliance remainder (cqrs-lint/coverage legs + teardown twin) on go-cqrs-lite? | default followed: "All owner-gated on that repo's own 'done' bar" (S55 packet §4) | go-cqrs-lint legs stay unrun; "unconfigured-ness unverified" | TODO 121 GCL hardening follow-through | _ |
| C210 | Promote `check-erraudit-strict` to blocking when the window closes 2026-12-16? | default followed: "promote only if it closes stable-or-shrinking; any future growth past a receipt restarts the window" (TODO 136) | early blocking → silent nolint farming (M01 verdict-5 rationale) | TODO 136 (window restarted 2026-11-16 at TOTAL=352) | _ |
| C214 | Tick the art-dupl accept-baseline: re-identify + re-pin the clone ratchet? | default followed: "HELD per the round-34 §g1 default" (TODO 150); the re-identification half is pre-stageable without the tick | regrowth stays un-red; pinning now would freeze the huma/ session's live work | TODO 150 (drift +7/−3/~168, deliberately not re-pinned) | _ |
| C311 | datastar-demo rebrand-or-remove, and loginpage templ-components posture? (D9) | default followed: "KEEP / defer-to-next-touch" (TODO 219 D9; round14-tail §4–5) | a working proof module removed, or churn for its own sake | TODO 197 (no owner-call receipt exists anywhere — parked audit 2026-12-03) | _ |
| C312 | Send the drafted PapDashboard reply (it carries OQ23 GO-conditional + OQ24 NO-GO)? | default followed: recommendations recorded "OQ23/24 GO-conditional / NO-GO" — "Send remains yours" (TODO 199) | consumer waits, or gets an unratified design answer | TODO 199 PapDashboard reply (owner channel) | _ |
| C319 | D7: ratify the feedback-inbox epoch 2026-08-01 and the moved SEC file? | default followed: "epoch 2026-08-01, move ratified" (TODO 217; t23 packet §2) | the checker's spec stays ambiguous; the move unratified | TODO 217 | _ |
| C337 | Answer the M2M D1–D4 / adminui D1–D3 packets per decision via the native decision tool? [covers C112–C116, C118] | default followed: answer per decision — recommendations recorded in the 2026-11-08 sheet §A and the 2026-11-24 packet; packets parked per the owner's 2026-11-19 per-row-ticks verdict | wrongly deprecating a published surface is HIGH + irreversible (sheet cost column) | CURRENT_FOCUS per-row M2M/adminui bullet | _ |

## 6. Already answered, adopted or executed (retire candidates — veto by saying so)

Executed 2026-12-04:
- E1 — Nil loader result (21-32 report g.1): `LoadQuery` now passes a nil dispatch result through as the zero value when V is an interface type and rejects it otherwise (the documented contract restored) — root CHANGELOG Fixed.
- E2 — Shellcheck: scripts rewritten clean under shellcheck v0.12.0 (SC2337 ×312, SC2336 ×3); CI image pinned `koalaman/shellcheck:v0.12.0`; no pin-back to the old version — CI image pin + 21-32 report g.2.
- E3 — exhaustruct findings in files another session wrote: fixed in place (the two embedded fields are named) — 21-32 report g.3.
- E4 — README "unreleased" labels (owner question open since 2026-12-02): the plan default was executed — the props-seam and client-tracking bullets say unreleased until root v4.20.0, enforced by the new gate `check-readme-unreleased` — README + the new gate.
- C139 — Role/Action validation: executed — the imperative write paths validate, the projection replay paths stay permissive, the `Valid()` docs tell the truth — TODO 96.
- E5 — StreamId form (TODO 116, N5): adjudication in progress; its record is landed as `docs/decisions/2026-12-04_streamid-wire-form-decision.md` — TODO 116.

Earlier retire candidates:
- C105 — oauth2 go-jose JWK-DoS hotfix tag rode the published train (adopted 2026-11-21) — TODO 24.
- C120 — CommandIdempotency default-on approved and executed (owner GO 2026-11-19) — TODO 33 / K2 proposal.
- C121 — templ-components popover PR sent (adopted: PR #101 merged 2026-11-17) — TODO 33.
- C127 — firefox e2e chromium-blocking + firefox-advisory-first, then blocking (adopted 2026-11-08) — TODO 61.
- C205 — samber/do `InvokeAs` map-order issue: FILE UPSTREAM (answered 2026-10-31; draft staged, push unrecorded) — TODO 111.
- C211 — strict sweep gate policy: advisory flake app first (answered 2026-10-31, adopted at flake.nix:1502) — TODO 137.
- C305 — Stripe lane: S00 GATE CLOSED per ADR 0065, M01+M02 executed (2026-11-20) — TODO 187.
- C306 — migration D1–D5 defaults already adopted; W1 probes GO (2026-11-07) — TODO 189.
- C316 — D3 rawIDToken suppress confirm-and-close, executed (2026-10-01) — TODO 213.
- C320 — D8 toolchain patch pin KEEP, answered in substance (2026-10-01) — TODO 218.
- C321 — D10 pkce_verifier echo treatment executed: all code/pkce_verifier echoes removed, d05585e8 (2026-10-18) — TODO 220.
- C323 — D12 gotcha-25 grep-guard landed BLOCKING as check-streamid-identity + CI (2026-10-07) — TODO 222.
- C329 — D18 HTTP QUERY plan §9 recommendations adopted verbatim by the blanket directive (2026-11-07) — TODO 228.

## 7. Parked lanes, re-verified 2026-12-03 (t22)

- Frontend Sync Protocol N5 (TODO 116): TRIGGER FIRED — the branded id module shipped upstream (id/v4.7.6, 2026-11-24), so the `.String()`-vs-`.Get()` adjudication became executable → executed today (E5, §6); sub-watch N4 stays demand-parked (no Go sync client).
- DataStar Tier 4 panel variants (TODO 129): still parked — no consumer-demand evidence since the W17 verdict 2026-10-25 (ADR-0050 §Decision 1).
- Props-seam adoption across adminui (TODO 181): still parked — the batched-membership-count ask is not even filed upstream (D2 unanswered, packet DRAFT).
- Props-seam deferred tail (TODO 184): still parked — no go-cqrs-lite v5 tag exists, so the named v5-window revisit has not opened.
- Stripe billing bounded context (TODO 187): TRIGGER FIRED — S00 gate closed (ADR 0065, paying consumers named 2026-11-21); milestone M03 `billing-model` scaffold is executable, lane held off the active thread.
- usermgmt v5-removed APIs W3/W4 gate (TODO 190): still parked — migration-plan D1/D2 owner decisions unrecorded (W1.2 condition (a) MET; see also C307).
- Adopt appkit as setup server layer (TODO 191): still parked — no v5 window, and the appkit-master split-module fix remains unpushed.
- File cqrs-lint E005 cross-module proposal (TODO 192): still parked — no owner-approval receipt; the installability precondition is NOW MET (cmd/cqrs-lint/v4.22.3 exists) → row C308 (§2).
- Remove ProjectionLayer in v5 bundle (TODO 196): still parked — no v5 to anchor the removal bundle; upstream escape hatch half-landed (checkpoint default yes, DLQ injection seam no) → relates to C353.
- datastar-demo rebrand-or-remove (TODO 197): still parked — no owner-call receipt findable; recommendation keep-as-is recorded (row C311).
- ROADMAP OQ39–43 (rows C130[C332], C333, C340, C341, C342–C344): none is gated by any parked-lane trigger — each needs its own owner answer (t22).

## 8. Standing receipts 2026-12-04

- Strict release-train RED: 14 train lags — go-cqrs-lite catalog/v4 pinned v4.16.0 while v4.16.1 is published, across 14 modules; a bump sweep is queued for a quiet tree.
- SidebarNav criterion (2) still unmet at templ-components v1.28.0 — the custom sidebar stays (row C221).
- erraudit TOTAL, bench-spike and coverage receipts not run — machine load far above the quiet threshold.

## Sources

- `/tmp/cqrs-plan/t08/part-1.md`
- `/tmp/cqrs-plan/t08/part-2.md`
- `/tmp/cqrs-plan/t08/part-3.md`
- `/tmp/cqrs-plan/t02/handover.md`
- RequireSession home options: merged into this packet as the final appendix (scratch source `/tmp/cqrs-plan/docs/require-session-home-options.md`)
- `/tmp/cqrs-plan/t22/parked.md`
- Landed in this repo as `docs/proposals/2026-12-04_host-and-fleet-hygiene.md` (scratch source `/tmp/cqrs-plan/docs/2026-12-03_host-and-fleet-hygiene.md`)
- Secondary (quoted via the parts above, not read directly): /home/lars/projects/cqrs-htmx TODO_LIST.md, CURRENT_FOCUS.md, ROADMAP.md, docs/proposals/*, docs/decisions/*, and the 2026-12-03 21-32 report.
## Appendix: RequireSession home options (C313)

The T21 step 120 draft (2026-12-04), merged verbatim as row C313 (§4) evidence; headings demoted one level under this heading; repo paths stay repo-root-relative and true as cited.

### Facts (all verified in-repo 2026-12-04)

- `setup/session_gate.go:15` `func RequireSession(next http.Handler) http.Handler` — 401 JSON gate; `:32` `RequireSessionRedirect(loginURL)` — 303 redirect gate. Both read `usermgmt.UserFromContext` (`usermgmt/middleware.go:33`) and depend on nothing beyond net/http + usermgmt/v4.
- usermgmt has NO blocking gate: only the non-blocking enricher `NewSessionMiddleware` (`usermgmt/middleware.go:63` — enriches the context, never blocks) and `RequireBot` (`usermgmt/api_token_middleware.go:87`).
- Callers outside setup: ZERO code callers; the only reference is a doc comment naming `setup.RequireSessionRedirect` (`loginpage/config.go:169`).
- Dependency direction: `AGENTS.md:78` pins "Root → usermgmt is zero imports (clean boundary)"; the reverse already exists — usermgmt imports the root package in 6 production files (`audit_context.go`, `api_token_middleware.go`, `es_projection_health.go`, `authz_types.go`, `http.go`, `command_postures.go`; context-key helpers only). Neither option adds a new module edge: Option A keeps the existing setup→usermgmt import; Option B needs no import at all (UserFromContext is usermgmt's own).
- Codemod (`cmd/cqrs-htmx-upgrade/main.go:7-21`): rules R1/R2/R3/R9/R10/R11/R12/R13; symbol tables are DERIVED at run time from alias declarations so they "can never drift"; default dry-run, `-apply` writes.

### Option A — the home stays in `setup` (document it)

- Consumers: unchanged; Path B consumers (mount usermgmt WITHOUT setup) keep using a copy-paste gate snippet — the f28 sheet's stated mitigation.
- The move requires: docs only — the usermgmt README names setup as the gate home; ADR-0055 (`docs/adr/0055-owner-session-gated-credential-ceremonies.md:66-67`) already states "setup exports its gates".
- Codemod rule: none.
- Risk: lowest; follows the owner decision sheet's decided direction ("Document setup as the home … avoids the ADR-0062 alias class", `docs/proposals/2026-11-08_owner-decision-sheet.md:52`).

### Option B — the gate moves to `usermgmt`; setup re-exports

- Consumers: `usermgmt.RequireSession`/`RequireSessionRedirect` become the primary names; existing `setup.*` callers keep compiling only while the setup re-export alias lives.
- The move requires: relocating two small funcs that depend only on usermgmt + net/http (trivial); the setup side must become an alias — a NEW ADR-0062 deprecated-alias class that v5 must then remove — and the gate no longer sits beside `Bundle.SessionMiddleware`, the middleware it must be mounted after.
- Codemod rule: a new `setup.RequireSession → usermgmt.RequireSession` rewrite; it would be the first NON-derived rule (no alias declaration exists to derive from), breaking the `main.go:18-21` never-drifts contract.
- Risk: grows the v5 removal surface by one alias class and cuts against ADR-0062's no-permanent-alias doctrine; TODO 203's verify clause would flip to its export branch (`rg -n RequireSession usermgmt/` shows the export).

### Recommendation (a recommendation, not a decision)

Option A — keep the gate in `setup` and document it (usermgmt README row + copy-paste snippet for Path B consumers). Reasons: zero code and zero codemod surface; it follows the f28 sheet's already-recorded direction and ADR-0055's wording; Option B would mint exactly the deprecated-alias class ADR-0062 exists to prevent. TODO row 203 stays the decision record; closing it means naming setup as the home in the usermgmt README.

### TODO row 203's own words (mapping for the packet)

- Label/audience: "**usermgmt-level `RequireSession` export decision (Path B, round-18 §f28; harvested 2026-10-24).** … consumers mounting usermgmt WITHOUT setup have no exported session gate."
- The two alternatives: "Decide: re-export in usermgmt or document setup as the gate home."
- Sheet §f28 row: "Re-export a session gate in usermgmt, or document setup as the home?" → decided "**Document setup as the home** in the usermgmt README (avoids the ADR-0062 alias class; Path B consumers get a copy-paste gate snippet)".
- Mapping: sheet's "Document setup as the home" = this draft's Option A; sheet's "Re-export a session gate in usermgmt" = Option B. The row never says "Path A"; its "(Path B …)" label names the audience (SKILL.md's "Path B -- add user accounts (root + usermgmt)" consumers).
