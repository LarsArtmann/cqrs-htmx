# Status — the 21 KB tracker answer: it is 40 % comments, and its 23-case Node suite never ran

**Date:** 2026-11-30 12:51 CET · **Branch:** `master` · **HEAD:** `cc4b343d`
(`git rev-parse --short HEAD`, quoted at report time; `origin/master...HEAD` reads
`0 behind / 13 ahead` at the same moment)

**Scope line.** VERIFIED in this session, by command, at `cc4b343d`:

- `date "+%Y-%m-%d %H:%M:%S %Z"` → `2026-11-30 12:51:32 CET`.
- `wc -c tracking/tracker.js` → **21,816 bytes**; a Node byte/comment classifier (in-line
  loop over the file) split it into **8,852 comment bytes (40.6 %)**, **12,913 code bytes**
  and 50 blank-line bytes.
- `gzip -6 -c tracking/tracker.js | wc -c` → **7,713**; `gzip -9` → **7,708**;
  `esbuild tracking/tracker.js --minify --target=es2020` → **6,334 bytes**;
  `gzip -9` over that output → **2,790 bytes**.
- `node --test --test-reporter=tap tracking/jstests/tracker.test.js` → **23 tests, 23 pass,
  0 fail**; the same suite against the esbuild-minified copy in `/tmp` → **23 / 23**.
- `go list -f '{{.TestGoFiles}} {{.IgnoredGoFiles}}' .` BEFORE the fix →
  `IgnoredGoFiles: [tracking_js_test.go]`; AFTER the rename → `IgnoredGoFiles: []`;
  `go test -list 'Tracker' .` now lists `TestTrackerJSSuite`, `TestTrackerScriptHandler`,
  `TestTrackerScriptTag` (before: only the latter two).
- `GOEXPERIMENT=jsonv2 go test -v -run 'TestTracker' -count=1 .` → 3 tests pass; the wrapper
  logs `node --test ./tracking/jstests/tracker.test.js: 23 subtests ok`.
- `GOEXPERIMENT=jsonv2 go test -count=1 .` → `ok github.com/larsartmann/cqrs-htmx/v4 23.683s`;
  `GOEXPERIMENT=jsonv2 go vet .` → rc=0.
- `cd setup && GOEXPERIMENT=jsonv2 go build ./...` → rc=0 (the LSP diagnostics naming
  `b.syncPull` and deleted `setup/tracking.go` / `client_tracking_test.go` were stale at the
  time of reading; gotcha 14, not a tree error this session observed).
- `wc -c` sibling browser assets: `sync/sync-client.js` 30,601; `sync/sync-worker.js` 28,329;
  `adminui/assets/admin.js` 51,983; `loginpage/assets/login.js` 11,901; `htmx/htmx.min.js`
  52,182; `htmx/htmx4.min.js` 37,448.
- `grep -rn "Compression\|gzip" setup/*.go` → no matches: the `setup` bundle does not enable
  response compression by default.
- `git log --follow -- tracking_node_test.go` → the rename is in `042c8156` (0-byte content
  diff); the gotcha/AGENTS/CHANGELOG edits are in `cc4b343d` (daemon heuristic commit, 30
  files, shared with another session's archive pass).

NOT VERIFIED here, and why: no browser run of the tracker on this tree (the Chromium spec
`e2e/tests/tracker.spec.ts` exists only on `feat/client-tracking-setup`; `git log --all --
e2e/tests/tracker.spec.ts` names `7ec4147d` on that branch, not master); the served
`Content-Length` / wire transfer through `TrackerScriptHandler` (only the file bytes were
measured; the handler test checks content, ETag and 304, not size); CI on `cc4b343d`
(the branch is 13 commits ahead of origin and nothing has run on them); `nix run
.#check-modules`, `.#coverage-gate`, `.#lint`, `.#e2e-fast-slice`, `.#check-branching-flow`,
`.#check-docs-tail-budget` and `.#check-docs-corpus-budget` as a battery (the shared tree
carried another session's edits in `CHANGELOG.md`, `TODO_LIST.md`, `flake.nix` and two
`check-skill-claims` scripts; tree-wide gates were deferred rather than red-herringed);
whether the CI test job has Node on `PATH` (no `setup-node` step found by grep; GitHub-hosted
runners ship Node, but the job's environment was not read); brotli compression (the binary is
not installed); and the `sync/sync-client.js` device-key block was not diffed line-by-line
against `tracking/tracker.js` (the constant names and storage key were read, not compared
byte-for-byte).

Everything below is limited to this run's own work and what it noticed on the way.

---

## Self-review — what I forgot, what I could have done better, what I can still improve

### What I forgot

1. **I trusted the claim that Go runs the Node suite.** The CHANGELOG says "the 23-case Node
   suite … that Go runs through one shared helper"; I only discovered it never ran because a
   `go test -run` invocation came back "no tests to run". I should have run
   `go test -list` / `go list -f '{{.IgnoredGoFiles}}'` as step one.
2. **I checked the tail budget only after writing this report.** The live tail was already 25
   against a target of 3; adding a report is a known ratchet event and should have been
   planned before the first paragraph.
3. **I did not measure the served response.** 21,816 bytes is the file; the handler could
   still add headers or a different body on a future change. The missing assertion is a
   `Content-Length` / exact-body test through `TrackerScriptHandler`.
4. **I did not verify Node in the CI test job.** The wrapper skips silently when `node` is not
   on `PATH` (`runJSSuite` → `t.Skip`). The fix is only durable if CI actually has Node.
5. **I did not diff the device-key block against `sync/sync-client.js`.** The duplication is
   deliberate; the drift risk is real and a line-level comparison (or a small test) was not
   done this session.
6. **I did not restart the language server.** Stale diagnostics for deleted `setup/tracking.go`
   and `client_tracking_test.go` remained in the tool output (gotcha 14); `go build` was the
   authoritative verdict, but the noise invites a wrong triage next time.

### What I could have done better

1. Start from the executable truth: `go test -list`, `go list IgnoredGoFiles`, and a direct
   `node --test` run, before reading prose claims about verification.
2. Do the report bookkeeping (tail/corpus baselines, ledger sentence) as a planned step, not
   as an afterthought on a shared tree.
3. Use a private worktree for AGENTS/CHANGELOG/gotchas edits while another session is active;
   the daemon merged my two-file fix into a 30-file heuristic commit, which muddies the
   provenance even though the content is correct.
4. Answer the size question with the in-repo artifact (a size script/test) rather than a chat
   table only — the next session will have to re-derive the numbers.
5. Scope the CHANGELOG e2e claim in the same pass instead of leaving a known false statement in
   `[Unreleased]`.

### What I can still improve

1. Add a name guard for Go files whose final token is a GOOS/GOARCH (`*_js.go`, `*_js_test.go`)
   so a silently ignored suite cannot recur.
2. Make `runJSSuite` fail loudly (or at least log at test-output level) when Node is absent,
   and require Node in CI.
3. Add a browser-asset size report (raw / gzip / minified) with a budget for `tracker.js`.
4. Put the size economics and the no-build-step decision in one durable place (AGENTS or a
   tracking guide) so the question is answered without a session.
5. Bring the live status tail down by archiving settled reports — it is far over its target;
   adding one more report should have been paired with an archive, not a baseline bump.
6. Wire the deferred gate battery on an idle tree; this session's verification is deliberately
   root-scoped.

---

## a) FULLY DONE

| # | Item | Receipt |
| --- | --- | --- |
| a1 | **Answered "why `.js`" from the architecture.** The tracker is browser code; the Go half is `tracking.go` + `tracking_embed.go:15`; `tracking/` holds the asset and its Node suite, mirroring `sync/`, and is embedded with `go:embed` so consumers need no build step | `tracking_embed.go` (embed + `TrackerScriptHandler` + `TrackerScriptTag`), `tracking.go` (`TrackHandler`), `tracking/tracker.js` header, `sync/sync-client.js` header |
| a2 | **Measured "why 21 KB" instead of guessing.** 21,816 raw; 8,852 comment (40.6 %); 12,913 code; 7,708 gzip -9; 6,334 esbuild-minified; 2,790 min+gzip. Served once per version with a content ETag and `max-age=31536000, immutable` | the measurement commands in the scope line; `internal/hx/immutable.go:78` (`ServeJS`) |
| a3 | **Found and fixed a ghost test suite.** `tracking_js_test.go` was parsed by Go as a `GOOS=js` file (final `_js` token), so `go test` compiled it on no non-js platform. Renamed to `tracking_node_test.go`; `IgnoredGoFiles` is now empty and the suite runs | `042c8156` (0-byte rename); `go test -v -run TestTracker` logs `23 subtests ok` |
| a4 | **Recorded the trap in the repo's canonical memory.** Gotcha 74 in `docs/gotchas.md`, an index row in `AGENTS.md`, and a `[Unreleased] → Fixed` entry in `CHANGELOG.md` | `cc4b343d` (AGENTS +1 line, CHANGELOG +4/−1, gotchas +4) |
| a5 | **Proved the minification option without shipping it.** esbuild output is 6,334 bytes; the full 23-case Node suite passes 23/23 against the minified copy, so a future "serve minified" decision has a verified artifact path | `/tmp/tracker.min.js`; `node --test --test-reporter=tap` → 23/23 |
| a6 | **Verified the tracker's compiled tests and the root package.** Three tracker tests pass (Node wrapper, handler, tag); the full root suite is green and vet is clean | `go test -v -run 'TestTracker'`; `go test -count=1 .` 23.683s; `go vet .` rc=0 |
| a7 | **Checked the sibling-asset posture.** `sync-client.js` 30.6 KB, `sync-worker.js` 28.3 KB, `admin.js` 52 KB, `login.js` 11.9 KB — all served as source; only third-party dists (`htmx.min.js`, `htmx4.min.js`, idiomorph) are minified. `setup` does not enable compression | `wc -c`; `grep setup/*.go` for Compression/gzip → no matches |
| a8 | **Audited the repository for the same filename trap.** Only `tracking_js_test.go` was affected; `sync_js_worker_test.go` (final token `worker`) and `loginpage/js_smoke_test.go` (final token `smoke`) are safe; `options_json.go` is safe | `find . -name '*_js*.go'`; `go list` output |
| a9 | **Kept the size decision explicit:** do not add a minification build step for a one-time 15.5 KB raw / ~4.9 KB gzip saving; the repo's no-build-step posture and the sibling assets make source-serving the consistent choice | this report, §a2 and §b1; the esbuild proof in §a5 |

## b) PARTIALLY DONE

| # | Item | What works / what remains | Blocker / effort |
| --- | --- | --- | --- |
| b1 | **Size decision record** | The recommendation and the numbers exist in this report and the chat answer, but not in a durable repo doc. Remains: a short AGENTS/guide paragraph or a small size script | None; S |
| b2 | **Ghost-suite fix provenance** | The rename and the docs are committed, but the rename landed in `042c8156` and the docs in `cc4b343d` — both daemon heuristic commits shared with another session's work. Remains: a dedicated commit only if the owner wants history rewritten (not proposed) | Shared worktree; S if accepted as-is |
| b3 | **Real-browser proof on `master`** | The Node suite proves the logic in a VM sandbox; the Chromium spec (`e2e/tests/tracker.spec.ts`) exists only on `feat/client-tracking-setup`. Remains: land the branch or port the spec | Branch parked behind the root tag; M |
| b4 | **CI verification of the new wrapper** | `go test` now compiles the wrapper; whether CI's test job has Node and prints the subtest count was not read. Remains: read the job / add an explicit `node --test` step | None; S |
| b5 | **Report bookkeeping** | The report is written; the tail/corpus baselines and the ledger sentence are being pinned after the file exists (measure-once). Remains: the addendum at the end of this file | Shared-tree drift can change the count mid-write; S |
| b6 | **CHANGELOG e2e claim** | The `[Unreleased]` entry says the tracker is pinned by `e2e/tests/tracker.spec.ts`; that file is not on `master`. Remains: scope the sentence to the branch or land the spec | Branch work in flight; S |
| b7 | **Device-key duplication check** | The constant names/storage key were read; the two blocks were not diffed line by line. Remains: a comparison or a test asserting the same key and ULID shape | None; S |
| b8 | **Served-byte assertion** | The handler test checks content, ETag and 304; no `Content-Length` or exact 21,816-byte body assertion exists. Remains: add it | None; S |

## c) NOT STARTED

| # | Item | Why not started / priority |
| --- | --- | --- |
| c1 | A gate (or repo test) refusing `*_js.go` / `*_js_test.go` names, or a `go test -list` assertion for every JS suite | Not started; high value, S |
| c2 | A size budget/composition script for `tracking/tracker.js` (raw/gzip/minified, budget) | Not started; prevents silent bloat, S |
| c3 | Serving the tracker minified with a committed esbuild artifact + drift gate | Deliberate no; requires an owner decision |
| c4 | Handler-side gzip / `Vary: Accept-Encoding` support | Deliberate no for now; consumer middleware (`httputil.Compression`) is the established answer |
| c5 | Durable size-economics note in AGENTS or a tracking guide | Not started; S |
| c6 | Fixing the CHANGELOG e2e-spec claim | Not started; blocked by the branch/owner wording decision |
| c7 | HARVEST of §f into `TODO_LIST.md` / `ROADMAP.md` | Not started; the user asked to wait for instructions, and another session holds the TODO file |
| c8 | Browser e2e on `master` | Not started; depends on the branch |
| c9 | Reading the CI test job for Node and the subtest count | Not started; S |
| c10 | `lsp_restart` to clear stale setup diagnostics | Not started; tooling-only |
| c11 | The deferred full gate battery (`check-modules`, coverage, lint, e2e) | Deferred; shared tree mid-edit |
| c12 | Compression guidance in the tracker docs / setup README | Not started; S |
| c13 | Brotli comparison for the asset | Not possible on this host (`brotli` absent) |
| c14 | Exact served-body / `Content-Length` test | Not started; S |
| c15 | Line-level device-key comparison with `sync/sync-client.js` | Not started; S |
| c16 | A CI check that all `*/jstests/*.test.js` files are reachable from a Go wrapper (or run directly) | Not started; S |
| c17 | A `check-tracker-version` gate wiring the `VERSION` const to the Go const and the CHANGELOG | Partially covered by `TestTrackerVersion`; CI wiring not added |
| c18 | Open-question record for minify-vs-source in an ADR or decision note | Not started |
| c19 | Re-running the Node suite under a real browser for the minified copy | Not started; Node sandbox only |
| c20 | Re-truing the live tail toward 3 rather than bumping to 26 | Not started; requires the archive ritual and a successor choice |

## d) TOTALLY FUCKED UP

| # | Item | Severity | Root cause / mitigation |
| --- | --- | --- | --- |
| d1 | **The tracker's 23-case Node suite had never run under `go test` since the feature landed (2026-11-27 → 2026-11-30).** The package line was green, so the missing suite was invisible | **High** for confidence, not user-facing | Go's `GOOS=js` filename rule; fixed in `042c8156`; the suite now reports 23 subtests ok. Gotcha 74 records it |
| d2 | **`[Unreleased]` claims a Chromium e2e spec that is not on `master`.** A reader of the changelog would believe the tracker has browser proof on this tree | **Medium** (documentation truth) | The entry was written for `feat/client-tracking-setup`; not fixed here because the branch is in flight and the wording is an owner call |
| d3 | **My fix was absorbed into a 30-file daemon heuristic commit** (`cc4b343d`) carrying another session's archive pass; the commit message names nothing I changed | **Low–Medium** (provenance, reviewability) | Shared worktree + auto-commit; the content is correct and the rename is separately pinned in `042c8156` |
| d4 | **Stale LSP diagnostics named deleted `setup/tracking.go` / `client_tracking_test.go` and `b.syncPull` while `go build ./setup` was green.** A future session could triage ghosts | **Low** (tooling) | Gotcha 14; `lsp_restart` not run this session |
| d5 | **The live status tail is 25 reports against a target of 3; this report makes it 26.** The ratchet is designed to make that visible, not silent | **Medium** (cadence/gate) | Accumulated sessions; the next docs-health archive round owns a proper drain. The baseline bump is recorded in the addendum |
| d6 | **My first verification attempt (`go test -run TestTrackerJSSuite`) reported "no tests to run" and I could have mistaken that for a missing test rather than a GOOS exclusion** | **Low** (process) | The diagnosis is now explicit; the rule is in gotcha 74 |
| d7 | **The minified proof lives in `/tmp`, not in CI.** It is evidence, not a gate; a future edit could invalidate it silently | **Low** | Repeat the esbuild + Node run if the tracker changes; a gate is §c2 |

## e) WHAT WE SHOULD IMPROVE

1. **Make filename traps impossible, not documented.** Add a tiny gate that fails on any
   tracked Go file whose final name token is `js`, `wasm`, `linux`, etc. unless it is a real
   platform file; or assert every expected test appears in `go test -list`. Impact: one silent
   suite cost four days of false confidence. Effort: S.
2. **Make a skipped JS suite loud.** `runJSSuite` currently skips through `t.Skip` when Node is missing, and
   the skip is only visible in verbose output. In CI, fail; locally, log the count. Impact: the
   verification seam cannot quietly disappear. Effort: S.
3. **Give browser assets a size report.** One script that prints raw / gzip / minified for the
   embedded scripts, with a budget. Impact: answers the recurring "why 21 KB" question and
   catches accidental bloat. Effort: S.
4. **Write the no-build-step decision down once.** A single paragraph in AGENTS or a tracking
   guide: source is served, comments are 40 %, gzip is 7.7 KB, minified would be 6.3 KB, and
   why that trade is not worth a build pipeline today. Impact: removes a repeated derivation.
   Effort: S.
5. **Keep verification claims branch-accurate.** The CHANGELOG must not claim a spec that is
   not on the tree it describes; either name the branch or land the spec. Impact: docs truth.
   Effort: S.
6. **Plan tail/corpus bookkeeping before writing a report.** The convention requires a ledger
   sentence and a baseline pin in the same change; doing it last races sibling sessions.
   Impact: fewer red ratchets. Effort: S.
7. **Prefer a private worktree for shared docs.** `AGENTS.md`, `CHANGELOG.md` and the status
   corpus are the most contended files in the repo; a daemon commit can merge unrelated work.
   Impact: reviewable history. Effort: M.
8. **Measure the served response, not just the file.** Add `Content-Length` / exact-body and
   `Vary` assertions to the asset handler tests. Impact: the wire contract is pinned. Effort: S.
9. **Check the CI Node assumption.** Read the test job and pin Node explicitly if it is only
   inherited from the runner image. Impact: the suite cannot vanish on a runner change.
   Effort: S.
10. **Keep the device-key duplication honest.** Add a comparison test or a generator note so
    `tracking/tracker.js` and `sync/sync-client.js` cannot drift on the storage key or ULID
    shape. Impact: one device, one key. Effort: S.

## f) Top 30 things we should get done next

Ranked by impact; effort S < 30 min, M 30 min–2 h, L > 2 h. Category: Bug / Feature / Quality /
Cleanup / Documentation.

| # | Task | Impact | Effort | Category |
| --- | --- | --- | --- | --- |
| 1 | Add a gate/test that fails on Go filenames whose final token is a GOOS/GOARCH (`*_js.go`, `*_js_test.go`) | Critical | S | Quality |
| 2 | Verify CI on `cc4b343d` and the 13 unpushed commits (read the run list; nothing has run on them) | Critical | S | Quality |
| 3 | Run the CI test job locally with `CI=true` and confirm the 23-subtest line appears | High | S | Quality |
| 4 | Make `runJSSuite` fail on missing Node under `CI=true` (keep the local skip with a log) | High | S | Quality |
| 5 | Scope or remove the `[Unreleased]` claim that `e2e/tests/tracker.spec.ts` pins the tracker on `master` | High | S | Documentation |
| 6 | Add a `Content-Length` / exact-body / `Vary` test through `TrackerScriptHandler` | High | S | Quality |
| 7 | Add a size-report script for `tracking/tracker.js` (raw / gzip / minified) with a budget | High | S | Quality |
| 8 | Bring the live status tail toward 3: archive settled reports with the archive-status tool and lower `TAIL_BASELINE` | High | M | Cleanup |
| 9 | Run the deferred gate battery on an idle tree: `check-modules`, `coverage-gate`, `lint`, `e2e-fast-slice` | High | L | Quality |
| 10 | Record the no-build-step / 21-KB size decision in AGENTS or a tracking guide | Medium | S | Documentation |
| 11 | Diff the device-key block against `sync/sync-client.js` and add a drift test | Medium | S | Quality |
| 12 | Add a CI step that runs every `*/jstests/*.test.js` directly, independent of Go wrappers | Medium | S | Quality |
| 13 | Read the CI test job and pin Node explicitly if it is inherited from the runner image | Medium | S | Quality |
| 14 | Restart the language server and confirm the stale `setup` diagnostics disappear | Low | S | Tooling |
| 15 | Add a `check-tracker-version` gate tying the JS `VERSION`, `TrackingVersion()` and the CHANGELOG | Low | S | Quality |
| 16 | Decide and record whether the tracker will ever ship minified (ADR or decision note) | Medium | S | Documentation |
| 17 | Add the esbuild + Node-suite command to the tracker's development notes, so the proof is repeatable | Low | S | Documentation |
| 18 | Add a browser e2e on `master` (land the branch spec or port it) | High | L | Feature |
| 19 | Verify the tracker under a strict nonce CSP in the browser (script tag and endpoint) | Medium | M | Quality |
| 20 | Document that `setup` does not compress and show the `httputil.Compression` wrapper for consumers | Medium | S | Documentation |
| 21 | Compare the tracker's `MAX_BATCH=20` with the server's 50 and document the 64 KiB `fetchLater` quota rationale | Low | S | Documentation |
| 22 | Add a test for `clampBytes` surrogate pairs and the server's byte caps (if not already covered) | Low | S | Quality |
| 23 | Check the `data-track-url` attribute is always developer-controlled and add an injection test | Low | S | Quality |
| 24 | Add a test that the tracker's `VERSION` bump changes the served ETag | Low | S | Quality |
| 25 | Review the tracker's `visibility-state` timeline fallback on Firefox/Safari with the browser battery | Medium | M | Quality |
| 26 | Add a `tracking` guide section that names the four signal kinds and their privacy boundaries | Low | M | Documentation |
| 27 | Harvest this report's §f into `TODO_LIST.md` / `ROADMAP.md` (docs-health HARVEST) | High | S | Cleanup |
| 28 | Re-run the minified proof after any tracker edit and record the receipt in the changelog | Low | S | Quality |
| 29 | Add a `go test -list` assertion to CI that every expected JS suite is compiled | High | S | Quality |
| 30 | Review the status-report skill to require the tail/corpus bookkeeping step before the report body | Low | S | Skill |

## g) Questions I cannot answer myself (up to 3)

1. **Minify or keep source?** Do you want the tracker served as esbuild-minified bytes
   (6,334 raw / 2,790 gzip) with a committed artifact plus a drift gate, or keep the readable
   commented source (21,816 / 7,708 gzip) as the deliberate no-build-step posture? I verified
   both pass the 23-case suite; the trade is a one-time ~15 KB saving against a new build
   pipeline.
2. **Archive now or accept the tail bump?** The live tail is 25 against a target of 3. This
   report takes it to 26. Do you want me to run the archive ritual now (choose a successor and
   move the oldest settled report) or leave the tail at 26 for the next docs-health round?
   The repo convention prefers an archive over a bump, but the choice of successor is yours.
3. **What should the CHANGELOG say about the browser proof?** `[Unreleased]` claims
   `e2e/tests/tracker.spec.ts` pins the tracker, but that file is only on
   `feat/client-tracking-setup`. Should the entry name the branch explicitly, drop the claim
   until the branch lands, or is the branch's merge imminent enough that the forward-looking
   sentence is intentional?

---

## Addendum — bookkeeping pinned after this file was written

Measured after the report body and the `docs/status/README.md` ledger sentence landed:
`CORPUS_BASELINE` 73,206 → 73,483 (+277: this 271-line report, the ledger line and its blank separator, and 4 lines of committed sibling drift above the last pin); `TAIL_BASELINE` 25 → 26.
Both files are pinned in this change, per the measure-once convention (report first, ledger and
baselines last).
