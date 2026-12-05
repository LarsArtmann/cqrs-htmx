# Status 2026-12-04 21:55 — pre-push tidy gate repaired, 22 `go.sum` fixes uncommitted, sync still parked

**Scope line.** This report covers ONE session: the `git sync` failure the owner pasted (pre-push `go-mod-tidy` gate red in 22 of 32 modules) and the repair. VERIFIED at HEAD `f5e7afa1`: the gate reproduced red before the fix (`bash scripts/checks/check-go-mod-tidy.sh` → "22 of 32 module(s) would change"), green after it ("32 module(s) tidy-clean (GOWORK=off)"), and `GOEXPERIMENT=jsonv2 go build ./...` exits 0 in the ROOT module only. NOT verified: the per-module hermetic build/vet/test battery (`nix run .#test`, `.#check-modules`), `nix run .#lint`, `nix run .#check-release-train`, the CI run `47183229450` logs beyond the job list, `go vet` (gotcha 2: `go build ./...` compiles no `_test.go`), the root-tag-gap class, and the content of the two Git Town stashes. Nothing here is a warranty about CI; the last CI run on origin is red for a reason this session did not inspect.

## a) FULLY DONE

| Item | Evidence |
| ---- | -------- |
| Diagnosed the pasted failure as the known union-graph-vs-hermetic `go.sum` residue class (gotcha 27 d) | gate diff: stale `catalog/v4 v4.15.1`/`v4.16.0` `h1:` lines, stale `a-h/templ v0.3.1100/go.mod`, stale `a-h/parse`, `brotli`, `beorn7/perks` lines; `identity-model` and `loginpage` were MISSING `/go.mod` hash lines instead |
| Reproduced the red locally on a clean tree | `check-go-mod-tidy.sh` → 22 of 32 drift, same module list as the paste |
| Applied the fix with the repo's own tool, not a hand-rolled loop | `bash scripts/tools/tidy-sweep.sh --fix` → "all 32 module(s) tidy (testdata excluded)" |
| Confirmed the fix is `go.sum`-only | `git diff -- go.mod '*/go.sum'` is empty; 22 `go.sum` files, +4 / −391 |
| Re-ran the gate green | "✓ tidy-gate: 32 module(s) tidy-clean (GOWORK=off)" |
| Root-module build | `GOEXPERIMENT=jsonv2 go build ./...` → `BUILD_OK` |
| Left foreign edits and the stashes untouched | `git status` shows the other session's docs edits intact; `stash@{0}` and `stash@{1}` ("Git Town WIP") both still present |

## b) PARTIALLY DONE

| Item | What is missing |
| ---- | --------------- |
| **The repair is not committed.** All 22 `go.sum` files were still modified at report time (21:55). The last commit on the branch is `f5e7afa1` at 17:51, so the auto-commit daemon had NOT picked them up for over four hours. My earlier message said the daemon "should pick the `go.sum` files up". That was an unverified expectation and it has not come true. | A commit of the 22 `go.sum` files (and only those), then `git town continue`. |
| Push is not done. Local `master` is **39 commits ahead of `origin/master`, 0 behind**. The owner's push never landed; everything since is local only. | A passing pre-push hook and a push. |
| Verification depth | Only gate + root build. Not run: per-module hermetic build, `go vet`, tests, lint, `check-modules`, release-train strict. |
| CI triage | The `gh` notice named run `47183229450` (2026-12-03, failure). I saw the job list only: `checks` red at "Shellcheck gate scripts", `lint (adminui)` red. The rest of the job list and every log are unread. I attributed the Shellcheck step to the 0.12.0 move on the strength of an `AGENTS.md` sentence, not the log. `lint (adminui)` is unexplained. |

## c) NOT STARTED

- Committing the `go.sum` fix (harness rule: no commit without an explicit "commit").
- Restoring or inspecting `stash@{0}` / `stash@{1}`; `git town continue` / `undo` decision.
- `lint (adminui)` red in CI run `47183229450`.
- Reading the Shellcheck step log.
- Hermetic build/vet/test after the tidy.
- Reconciling `docs/status/TAIL_BASELINE` (see d).
- Recording the lesson in project memory (`AGENTS.md` or `docs/gotchas.md`); the class is already gotcha 27 d, so the new information is only "the pre-push hook now carries the gate and blocks `git sync` on it".
- HARVEST of section (f) into `TODO_LIST.md`.

## d) TOTALLY FUCKED UP!

Nothing destroyed, nothing lost. Three things are genuinely wrong or risky:

1. **The branch cannot be pushed as the owner tried to push it.** The pre-push hook is correct; the committed `go.sum` state was wrong. 39 commits sit unpushed on top of a red gate.
2. **A concurrent session is active in the same tree.** `CHANGELOG.md`, `TODO_LIST.md`, `docs/guides/setup-vs-hand-wiring.md`, `docs/proposals/2026-12-04_owner-decision-packet.md` are modified by someone else, and `docs/status/2026-12-04_21-05_afternoon-wave-..._status.md` is untracked. Any commit must be path-scoped to the 22 `go.sum` files, or it will capture foreign in-flight work.
3. **The docs/status tail is over its baseline.** `TAIL_BASELINE` reads 15; the live `docs/status/*.md` count is 16 with the other session's untracked 21-05 report, 17 with this one. `check-docs-tail-budget --ratchet` is blocking in `check-modules` + CI, so unless that report bumps the baseline, the next CI `checks` job has a second red waiting behind the Shellcheck one. I did not bump the baseline: two of the three reports are not mine.

## e) WHAT WE SHOULD IMPROVE

**What I forgot or did badly in this session**

- I predicted daemon behaviour ("should pick up") instead of stating that a commit was needed and who must make it. Wrong for 4+ hours and counting.
- I did not check `git rev-list HEAD...origin/master` in the first pass. The 39-ahead fact changes the picture (nothing is on origin) and I reported "fixed" without it.
- I verified with `go build ./...` from the root, which covers the root module only (gotcha 2), and said "the workspace builds". Overclaim; corrected in the scope line.
- I cited `AGENTS.md` for the CI Shellcheck cause without opening the log. Cheap to have done, and it left `lint (adminui)` unseen.
- I did not flag the tail-budget consequence of a shared tree before suggesting a report path; I only found it now.

**What the repo/tooling could do better**

- The tidy gate exists twice in spirit: `check-go-mod-tidy.sh` (gate, wired into pre-push) and `tidy-sweep.sh` (fixer). The gate's failure text says "run 'go mod tidy' in the named module(s)", which in workspace mode makes the residue class WORSE (gotcha 27 a/d). It should name `bash scripts/tools/tidy-sweep.sh --fix`.
- The residue was COMMITTED by heuristic daemon commits (`5957a6de`, `beb5c7d6` touch the affected `go.sum` files), which means whatever swept the dependency versions did not finish with a hermetic tidy before the daemon captured the tree. The commit-time hook has release-train advisory but no tidy gate; the class is only caught at push, hours later.
- `tidy-sweep.sh --fix` on a shared tree rewrites 22 files at once while another session is mid-edit; that is the gotcha 47/73 shape from the other side. A `--check` in the pre-commit hook would move the catch to the moment of the cause.
- `bump-dep.sh` is documented as green-gated and can leave edits uncommitted (gotcha 38 a); the daemon then lands them as heuristic commits with no tidy. If this drift came from a bump sweep, the tidy belongs inside the sweep, not after it. (Cause not attributed; the daemon commits hide the author.)

## f) Things to get done next (ordered by impact; honest count 14, not padded to 50)

| # | Task | Why first |
| - | ---- | --------- |
| 1 | Commit the 22 `go.sum` files only (path-scoped; exclude the 4 foreign docs) | nothing else can move until the gate input is committed |
| 2 | Run `bash scripts/checks/check-go-mod-tidy.sh` once more on the committed tree | proves the commit carries the whole fix |
| 3 | Run `nix run .#preflight-tree-check` / `wait-tree-quiet`, then `git town continue` | resumes the parked sync without racing the daemon |
| 4 | After push: `nix run .#push-and-watch` and read EVERY red job, not the first | CI shows first failure per job (gotcha 27 c) |
| 5 | Open `lint (adminui)` in run `47183229450` and the Shellcheck step log | two unexplained reds on origin |
| 6 | Decide `docs/status/TAIL_BASELINE`: bump to the real count with a ledger line, or archive reports via `.#archive-status` | ratchet is blocking and already over |
| 7 | Decide the two Git Town stashes: `git stash show -p stash@{0}` / `stash@{1}`, then apply or drop deliberately | `stash@{1}` may be an older orphan of an earlier interrupted sync |
| 8 | Hermetic battery before any tag: `nix run .#test`, `.#lint`, `.#check-modules`, `check-release-train --refresh-cache --strict-lag 0` | the strict train gate is what the push hook runs next |
| 9 | Change `check-go-mod-tidy.sh` failure text to name `tidy-sweep.sh --fix` | removes the workspace-tidy trap from the error message itself |
| 10 | Evaluate a tidy `-diff` check in the pre-commit hook for commits that touch any `go.mod`/`go.sum` | catches the residue at cause time, not at push |
| 11 | Make `bump-dep.sh` end every sweep with a hermetic per-module tidy of the touched modules | the likely origin of this class |
| 12 | Record in `docs/gotchas.md` (27 d or a new entry): the pre-push hook now blocks `git sync` on this class; fix is `tidy-sweep.sh --fix`, commit, `git town continue` | session lesson belongs in the project |
| 13 | Run docs-health HARVEST on this section (rows 9-12 are TODO candidates, the rest are this-session actions) | report must not be a tomb |
| 14 | After the tree is quiet and pushed: `nix run .#check-upstream-treadmill` | the `catalog v4.16.1` bump that left the residue may have siblings mid-sweep |

## g) Questions I can NOT figure out myself

1. **The two stashes.** `stash@{0}` and `stash@{1}` are both "On master: Git Town WIP". I can read them but I cannot know which one you want kept: should `git town continue` restore `stash@{0}` into the tree, and is `stash@{1}` an orphan from an earlier interrupted sync that I may leave alone (not drop)?
2. **Foreign in-flight edits.** `CHANGELOG.md`, `TODO_LIST.md`, `docs/guides/setup-vs-hand-wiring.md` and `docs/proposals/2026-12-04_owner-decision-packet.md` are modified by another session. Is that session finished, or must I keep avoiding those four files after the `go.sum` commit (which affects whether the daemon captures a half-edit)?
3. **Commit authority.** My harness forbids committing without an explicit instruction. Do you want me to commit the 22 `go.sum` files myself (path-scoped), or leave that to the daemon and only run `git town continue` once it has landed?
