# Buildflow failure triage, templ stamp drift, and release-train prep — status report

**Date:** 2026-12-09 14:02 CET
**Session:** triage of the `buildflow --fix --build-mode=full --budget 15m` run (exit 69, 11 failed steps, 92 findings)
**Author:** Crush (glm-5.3-flash), executor session

## 0. One-paragraph verdict

The 11 buildflow failures decompose into exactly three real defects (ruff findings in two Python scripts, the
gotcha-30 root-tag-gap class behind the `go-mod-update [setup]`/`[usermgmt]` six-run failure loop, and a stale
`result` symlink poisoning vulnix), one root-caused tooling hazard found mid-session (PATH-resolved templ
regeneration flipping committed `_templ.go` stamps to the host's unpublished v0.3.1123), and a large class of
load-starvation transients (machine 15-min load was 119 during the run). The ruff, statix, vulnix-target, and
templ-directive fixes are committed; the release train that closes the go-mod-update loop has its CHANGELOG
receipts committed but the tags are NOT cut, and the stamp restoration commit is still blocked by a
pre-commit guard bug I root-caused but have not fixed yet.

## a) FULLY DONE

1. **ruff-check-fix findings fixed and verified** — `scripts/checks/check-pr-secrets.py`: SIM102 nested-if
   collapsed to one combined condition; `scripts/tools/rebase_links.py`: PERF402 `append`-loop → `extend`;
   both scripts `chmod +x` (EXE001). Local `ruff check` clean, `python3 -m py_compile` clean, and
   `scripts/selftests/test-check-pr-secrets.sh` all green.
2. **vulnix poisoned target removed** — the stale `result` symlink (Nov 24, → templ-0.3.1118 store path)
   trashed per the documented gotcha; vulnix's "scan target may be stale" cause eliminated.
3. **statix findings fixed** — flake.nix `settings.*` (4 assignments) and `packages.*` (3 assignments)
   merged into single attrsets (`formatter = { ... }` nesting + `inherit benchstat templGen;`); statix clean,
   `nix-instantiate --parse` OK, scoped `nix fmt flake.nix` reports 0 changed (formatting canonical).
4. **Root-tag-gap diagnosis** — `OAuth2RoleMapper` (commit aef21302, usermgmt) and `OAuth2UserInfo.Claims`
   (commit 5957a6de, identity-model) are on HEAD but in NO published tag; `check-module-isolation.sh`
   (26m9s hermetic run) confirms exactly `setup` and `usermgmt` fail standalone builds; the strict
   release-train gate reads 0 unpublished / 0 train lag (internal requires are fine — the gap is
   symbol-level, invisible to that gate).
5. **CHANGELOG release receipts committed** — identity-model `[v4.19.0] - 2026-12-09` gains the
   `OAuth2UserInfo.Claims` Added entry; usermgmt `[v4.22.0] - 2026-12-09` gains the full
   `OAuth2RoleMapper` entry (committed by the daemon as f6eee53a + 80d5d90c).
6. **Both modules' test suites green in workspace mode** — identity-model `ok ... 0.018s`, usermgmt
   `ok ... 20.350s` (rc=0 both).
7. **Templ stamp flip root-caused and directive fixed** — `adminui/doc.go:40` was bare
   `//go:generate templ generate`, resolving the generator from PATH (= the host's unpublished system
   templ v0.3.1123). Fixed to `//go:generate go run github.com/a-h/templ/cmd/templ generate` (go.mod-pinned
   v0.3.1118); verified live: `go generate ./...` in adminui now produces 0 × 1123 stamps. Committed as
   77cb10f3.
8. **Buildflow state/cache DBs VACUUMed** — state DB 1.40 GB → 1.36 GB (marginal; advisory remains), cache
   DB unchanged at 0.5 GB.
9. **library-policy findings fully triaged** — all 23 are known advisory classes: the
   `examples/admin-demo/seed.go` crypto/sha1 finding is TOTP (RFC 4226/6238 mandates HMAC-SHA1; already
   `//nolint:gosec`-documented — switching to sha256 would break authenticator compatibility), the rest are
   the tracked idemtest/ssetest companion rules (fleet TODO row 31), the encoding/json v2 migration
   (ADR-0036), and testify-in-go.mod warnings. None gate; none are new.
10. **Release playbook + wave-tag mechanics researched and planned** — §1 train-preflight mandate, §2
    hermetic pre-tag checklist, §3 verify-tag-only rule, §4a wave order and the CHANGELOG-before-tag
    requirement; wave-tag's five legs (guards → push → tag → sweep → carriers) mapped to this train.

## b) PARTIALLY DONE

1. **Templ stamp canonicalization** — HEAD currently carries v0.3.1123 stamps on exactly the 9 adminui
   `_templ.go` files (committed by the daemon in a89e1e73 after the hook's go-generate ran with the system
   templ). My restoration (`nix run .#gen`, verified 0 × 1123) was staged, but the pre-commit guard
   `check-templ-codegen-staged.sh` REFUSES the commit because the guard itself regenerates with PATH templ
   (1123) and sees drift against the staged 1118 files. Root cause understood (guard assumes `nix develop`
   PATH; hook runs outside it), fix designed (`go run` resolution + `TEMPL_GENERATE_CMD` env override +
   self-test stub update), NOT yet applied. The worktree/HEAD is currently clean at 1123 again.
2. **The release train (the actual go-mod-update fix)** — receipts committed (§a5), tests green (§a6),
   versions chosen (identity-model v4.19.0, usermgmt v4.22.0), wave order planned (identity-model →
   usermgmt → consumer sweep; setup pin gets bumped by the sweep). NOT executed: train-preflight, the two
   wave-tag runs, the consumer sweep, carrier re-tags.
3. **Buildflow binary freshness** — rebuild attempted in /home/lars/projects/BuildFlow; `nix build .`
   FAILS with a hash mismatch in BuildFlow's own go-modules fixed-output derivation (BuildFlow's own
   vendorHash is stale — same class as this repo's vendorHash warning). Not repaired yet.
4. **vulnix CVE findings** — the stale target is gone, but the underlying findings (binutils-2.46 CVEs
   incl. CVE-2026-6846, CVE-2025-69649/650/651/652) were never assessed against a FRESH closure: they will
   re-appear when the step rebuilds a target if nixpkgs still ships binutils 2.46. Whitelist-vs-wait
   decision pending.
5. **Session loop-closure items** — the sha1/TOTP deliberate non-fix and the two templ PATH-templ lessons
   are NOT yet written into AGENTS.md/docs/gotchas.md; the report you are reading is the first durable
   record.

## c) NOT STARTED

1. `check-templ-codegen-staged.sh` guard fix + `scripts/selftests/test-check-templ-codegen-staged.sh`
   update (stub via env override).
2. The canonical stamp restoration commit (blocked by item c1; the hook will refuse until then).
3. `buildflow -s nix-hash-fix --fix` for THIS repo's stale `vendorHash.nix` (preflight warned twice).
4. The same nix-hash-fix + binary rebuild + reinstall inside the BuildFlow repo (its go-modules FOD hash
   is stale), then `BUILDFLOW_NO_RESULT_CACHE=1` for the first post-rebuild run, and a `type -a buildflow`
   PATH-precedence check (BuildFlow#81 shadow-binary class).
5. `bash scripts/tools/tidy-sweep.sh --fix` — 30 modules need `go mod tidy` (my 26-minute hermetic
   isolation run added go.sum graph lines; gotcha 78; the pre-push hook blocks on the tidy gate).
6. `nix run .#train-preflight` (mandatory per S52; e2e stage needs a recorded skip reason under this load).
7. `nix run .#wave-tag -- identity-model v4.19.0 --execute` then `usermgmt v4.22.0 --execute`.
8. Carrier re-tag decision after the sweeps (root, setup, adminui, dashboardui, loginpage, datastar,
   huma, systemadapter, auditlog, health... whichever published go.mods the sweeps touch).
9. Post-train verification: `check-module-isolation.sh` (setup + usermgmt must pass), `check-release-train
   --refresh-cache --strict-lag 0`, `buildflow --failed-only --fix` (the 11 failed steps), CI watch via
   `.#push-and-watch`, `.#verify-remote-tags`.
10. d2-fmt prettier ownership-table entry — located the table
    (`/home/lars/projects/BuildFlow/tools/providers/format_ownership.go`, warn at line 201) but made no
    change; the "report so the ownership table grows" instruction is still open.
11. The remaining detect-only finding classes: lychee (6: localhost 404s + dead PDFs), md-go-validator
    (27 illustrative snippets needing `// skip-validate`), module-inventory (28 dependabot gomod info
    rows), file-size-check (130 over-limit files), pytest-test ("collected 0 items" — the nix-run pytest
    finds no tests), dependabot 20-entry cap vs 32 modules. None gate; none touched.
12. docs-gates (annotate/audit-all/cadence/freshness red) — known tracked states (audit_all pinned 263 vs
    697 unharvested; ROADMAP open question 39); untouched by design this session.

## d) TOTALLY FUCKED UP

1. **The daemon-vs-me commit race produced a bad commit on HEAD.** My first CHANGELOG commit ran the
   pre-commit hook; the hook's BuildFlow `go-generate` step regenerated 9 adminui `_templ.go` files with
   the system templ (1123), the daemon committed those FIRST (36bb69be), and my commit died with
   `cannot lock ref 'HEAD'` (expected 80d5d90c, found 36bb69be). The 1123 stamps are ON HEAD right now
   (a89e1e73 re-flipped them even after my `nix run .#gen` restoration 459ef131 — the flip source ran
   again before my doc.go directive fix landed). Net: two wasted commit attempts, one drift commit on
   HEAD, and the restoration is still pending. The mitigating fact: the drift was STAMP-ONLY (1123's
   generator output is otherwise byte-identical to 1118's, proven by the 459ef131 one-line-per-file
   diff), and the directive fix (77cb10f3) closes the flip source for `go generate` runs.
2. **I did not check for a concurrent templ regenerator before staging templ files.** With the daemon +
   unknown concurrent sessions active, staging `_templ.go` files without first neutralizing the
   PATH-templ hazard guaranteed a race. The correct order (guard fix → gen → single commit) was only
   reached after two failed attempts.
3. **The hermetic isolation check left the tree untidy.** The 26-minute `check-module-isolation.sh` run
   (necessary diagnosis) added go.sum graph lines to 30 modules (gotcha 78) — I did not queue the
   tidy-sweep immediately, and the pre-push hook WILL block on it. Before any train push this must run,
   and the vendorHash must be repaired AFTER it (hash depends on go.sum).
4. **The buildflow binary rebuild attempt was not checked for prerequisites.** BuildFlow's own repo has a
   stale vendorHash; `nix build .` could never succeed. A 5-second preflight (`nix build` dry or the
   vendor-hash-freshness doctor check) would have saved the cycle.

## e) WHAT WE SHOULD IMPROVE

1. **Every tool that regenerates templ must resolve the generator from the go.mod, never PATH.** Two
   poison sources found: the `adminui/doc.go` directive (FIXED) and `check-templ-codegen-staged.sh:53`
   (open). The BuildFlow `go-generate` step inherits whatever `go generate` resolves — now safe via the
   directive. The `nix run .#check-codegen` app should be audited for the same class.
2. **The host's system templ (v0.3.1123, unpublished master build) should be re-pinned to a published
   release** — it is the root environmental cause; every PATH-resolved templ consumer on this host is a
   latent drift source (the 2026-11-19 §g.1 report documented the same version).
3. **The pre-commit hook and the daemon both mutate the tree during commits** — the hook's re-stage + the
   daemon's heuristic commits raced me twice this session. A per-session advisory (`committing — daemon
   hold`) or a lockfile handshake would prevent the lock-ref failures.
4. **Load starvation needs an explicit policy for buildflow runs** — 5 go-fix timeouts + 2 compile-gate
   deadlines at load 119 were pure starvation; `--step-timeout` overrides or a quieter window (or
   `BUILDFLOW_MAX_CONCURRENCY=1`, already the config default) should be the recorded choice, not a
   re-run-and-hope.
5. **Root-tag-gap should be caught BEFORE go-mod-update's compile gate** — the strict train gate reads
   0 lag while two modules cannot build hermetically; a symbol-level gate (check-train-consumers-hermetic
   in the pre-push hook, not just before trains) would turn the 6-run buildflow loop into one local red.
6. **vulnix's scan-target design** — the step scanning a directory-local `result` symlink is fragile
   (stale-target poison, and `--no-link` builds defeat it). A pinned target path or an explicit
   build-then-scan step in the provider would remove the class.

## f) UP TO 50 THINGS TO DO NEXT (priority-ordered)

**Templ block (the commit blocker):**
1. Fix `scripts/checks/check-templ-codegen-staged.sh`: default `go run github.com/a-h/templ/cmd/templ generate`
   + `TEMPL_GENERATE_CMD` env override (wave-tag's env-array pattern), swap the `command -v templ` guard
   for a `go` guard, update the header comment.
2. Update `scripts/selftests/test-check-templ-codegen-staged.sh` stubs to the env override; run it green.
3. `nix run .#gen`; verify 0 × 1123; commit the stamp restoration (hook guard must now pass).
4. Audit `nix run .#check-codegen` (and CI's templ lanes) for the same PATH-templ class.
5. Record the directive + guard lessons (extend AGENTS.md gotcha 67 or a new gotcha; add to
   docs/agents-notes.md).

**Train block (closes the go-mod-update loop):**
6. `bash scripts/tools/tidy-sweep.sh --fix` (30 modules).
7. `buildflow -s nix-hash-fix --fix` (vendorHash.nix — AFTER the sweep, hash keys on go.sum).
8. `nix run .#train-preflight` (record e2e skip reason if load persists; `e2e-fast-slice` before push).
9. `nix run .#wave-tag -- identity-model v4.19.0 --execute` (leg 0 dry-run first).
10. `nix run .#wave-tag -- usermgmt v4.22.0 --execute`.
11. Review leg-5 carrier report; re-tag carriers at next patch OR record the deferral as the next train's
    alignment list.
12. `check-release-train.sh --refresh-cache --strict-lag 0` → 0/0.
13. `check-module-isolation.sh` → setup + usermgmt OK.
14. `buildflow --failed-only --fix` → all 11 previously-failed steps green (go-fix five may need a quiet
    machine or explicit step-timeouts).
15. `nix run .#push-and-watch` + `.#verify-remote-tags` post-push.
16. Watch CI's hermetic test leg (integration_test resolves published siblings).

**BuildFlow tooling block:**
17. Fix BuildFlow repo's own stale go-modules vendorHash (`buildflow -s nix-hash-fix --fix` there).
18. Rebuild + reinstall buildflow binary (`nix build . && nix run .#reinstall`), verify `buildflow --version`
    shows the new commit; check `type -a buildflow` for ~/go/bin shadowing.
19. `BUILDFLOW_NO_RESULT_CACHE=1` on the first post-rebuild run.
20. Add the prettier entry to the d2-fmt ownership table in BuildFlow
    (`tools/providers/format_ownership.go`) — or file it there per close-the-loop.
21. Re-run `buildflow doctor` when idle: gomod-freshness stalls, formatter fingerprint drift
    (templ-fmt 1118→1123 identity), db-size advisory.
22. Decide vulnix policy: trash-and-let-it-rebuild vs whitelist the binutils CVEs vs wait for nixpkgs;
    document the choice in .buildflow.yml skip rationale or AGENTS.md.
23. Consider `--step-timeout` baselines for go-fix under load (its p95 hint) or record load-gating in the
    buildflow-noise-policy runbook.

**Advisory findings block (detect-only, non-gating):**
24. md-go-validator: add `// skip-validate` to the 27 illustrative snippets (batch, one commit).
25. lychee: decide localhost-link exclusions + the two dead PDFs (fix or config-exclude).
26. module-inventory: 28 go.work modules without dependabot gomod entries — add entries or record intent.
27. file-size-check: 130 over-limit files — split worst offenders or ratchet with a baseline.
28. pytest-test "collected 0 items": wire pytest to real test paths or exclude the step.
29. dependabot 20-entry cap vs 32 modules: raise the cap in BuildFlow or record.
30. vulture `STEP_USES_SECRET_RE` (check-pr-secrets.py:29, 60% confidence): verify whether my SIM102 edit
    orphaned it; remove or use.
31. library-policy sha1/TOTP: write the deliberate non-fix into AGENTS.md (scanner does not read nolint).
32. docs-gates: the audit_max drain-or-re-pin decision (ROADMAP open question 39) — needs an owner tick.
33. encoding/json v2 migration (ADR-0036) scheduling — adminui/util.go + handler_credential_restore.go are
    the flagged entry points.
34. idemtest adoption in usermgmt (fleet TODO row 31) — closes 4 companion findings.
35. ssetest adoption for the 7 flagged streaming files (companion rule).

**Repo hygiene block:**
36. `git branch --no-merged HEAD` — parked lanes (gotcha 82; preflight probe warns).
37. `df -h /mnt/buildcache` watch (91% full; gotcha 81 — `go clean -cache` at 100%).
38. erraudit strict re-run: baseline 456, window restarted 2026-12-05, closes 2027-01-05 — confirm no
    growth from this session's code.
39. Update AGENTS.md Quick Reference with the new tags after the train (docs-freshness gate otherwise
    reds CI).
40. Harvest this report into TODO_LIST.md rows (docs-health HARVEST mode) and check the tail/corpus
    budgets after writing (adding this report moves the live tail — `--ratchet` may need the baseline
    lowered in the same commit as any archive).
41. Check `journalctl -u projects-management-automation.service` if daemon behavior repeats (gotcha 76).
42. Verify the untracked `/home/lars/projects/BuildFlow/tools/providers/ruff_format_check_test.go`
    belongs to a live session (leave untouched; do not absorb).
43. Confirm `setup` has no CHANGELOG.md by design (receipts live in usermgmt's entry) — or create one for
    consistency with the other published modules.
44. Post-train: re-run `check-permission-surface`/route-posture gates if the sweep touches adminui/setup
    (hermetic tag-lag sensitivity, gotcha 30).
45. Decide whether `go-fix`'s five timeout failures should become `skip_steps` under load or get
    per-module step-timeout entries in .buildflow.yml.
46. Keep the `check-todo-hygiene` gate in mind: this report's follow-ups must land as bounded TODO_LIST
    rows, not §-dead sections.
47. Re-verify the 2026-11-28 hermetic-test-battery leg (integration_test) after the tags land.
48. Confirm go.sum/go.work tidy state post-sweep with `check-go-mod-tidy.sh` LAST in the wave (gotcha 78).
49. Schedule the fleet-templ re-pin (host-level) with the owner — it unblocks several PATH-templ
    workarounds permanently.
50. Close the session loop: every remaining finding above ends fixed, filed upstream, or documented as a
    deliberate non-fix — none stays "mentioned".

## g) QUESTIONS I CANNOT FIGURE OUT MYSELF

1. **May I cut and push the two tags now** (identity-model v4.19.0, usermgmt v4.22.0 — receipts committed,
   tests green, wave order planned), or is another session mid-way through work that must join this train
   first? The [Unreleased] sections release everything accumulated since 2026-11-21 (identity merge
   vocabulary included).
2. **The host's system templ v0.3.1123 is an unpublished owner build** — is it intentional on this host
   (a build you are testing), or should the system re-pin to the published v0.3.1118? My guard/directive
   fixes make the repo immune either way, but the host-level drift keeps generating warnings.
3. **vulnix binutils CVEs (5 CVEs, CVSS up to 7.8) live in the nixpkgs closure the step scans** — do you
   want a whitelist now, or do we surface them and wait for the nixpkgs bump? (This decides whether the
   vulnix step's exit 2 is a real red or a documented advisory.)

## Session metrics

- Background jobs used: 8 (isolation check 26m9s; two test suites; two VACUUM; BuildFlow build ×2; templ
  regen). 6 completed, 1 failed (BuildFlow nix build), 1 failed (my first commit, raced).
- Commits landed this session (all via daemon race or direct): f6eee53a, 80d5d90c (CHANGELOG receipts),
  459ef131 (gen restoration), a89e1e73 (DRIFT — 1123 stamps, to be reverted by the pending restoration),
  36bb69be (DRIFT, superseded), 77cb10f3 (doc.go directive fix).
- Machine context: 15-min load 119 → 81 over the session; /mnt/buildcache 91%; buildflow binary stale
  (6287ca2 vs BuildFlow HEAD 751630f).
