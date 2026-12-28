# Session start — four commands

> The smallest reliable orientation for a fresh session. Everything else is optional reading.

```bash
git fetch origin --tags && git branch --show-current && git status --short && git log --oneline -5   # 1. WHERE AM I — fetch FIRST (a stale local origin/master silently omits just-landed merges), then branch: the auto-commit daemon + owner branch switches relocate work silently (round-42 split-brain)
cat CURRENT_FOCUS.md                            # 2. the ONE active thread + its "done when"
nix run .#check-modules                         # 3. is the tree green before I touch it?
nix run .#check-release-train -- --refresh-cache --strict-lag 0   # 4. has upstream tagged anything since? (a docs-only commit can redden master)
bash scripts/checks/check-docs-tail-budget.sh --ratchet && bash scripts/checks/check-docs-corpus-budget.sh --ratchet && bash scripts/checks/check-conflict-markers.sh   # 5. one line, ~5s: the docs ratchets + conflict markers — the 18:35 closeout shipped BOTH ratchets red unnoticed (found only by the next session's report ritual); make the start-check the habit (18-49 report §f30)
```

> **Cache-disk probe before any heavy run:** `df -h /mnt/buildcache`. The Go build
> cache disk fills within hours under fleet load (100% on 2026-12-04, and again at the
> start of the 2026-12-19 dedup session), and a full disk fails builds with misleading
> errors before it fails loudly; `go clean -cache` reclaims (gotcha 81).
>
> **A long session keeps a notes file.** The compaction transcript that replaces a
> long chat can be empty (3 bytes on 2026-12-28): write receipts, commit hashes and
> incident notes into a file under `/home/lars/.cache/<topic>/` at every phase
> boundary, not only into the chat.
>
> **One writer per worktree.** The daemon commits whatever branch is checked out in the
> shared tree, so a second session working there collects work it never wrote. Start
> queue/release work in a dedicated worktree (`git worktree add /tmp/cqrs-work -b <branch>`.
> Before ANY tree-mutating batch step (sweeps, trains, archive passes), run
> `PREFLIGHT_EXPECTED_BRANCH=master bash scripts/tools/preflight-tree-check.sh` — it aborts
> on a dirty tree / foreign in-flight commits and WARNS on a sibling's branch or a
> dependency sweep in flight (round-45 M17).
> **A push that hangs is a credential prompt, not a slow remote.** `origin` is SSH
> (`git@github.com`), but a stray HTTPS remote or helper (the configured
> `credential.helper` names libsecret; the `gh` helper is absent from PATH) can sit
> on a hidden prompt for minutes. Fail it fast and read the real error:
> `GIT_ASKPASS=/bin/false GIT_TERMINAL_PROMPT=0 git push ...` (observed 2026-12-27,
> closeout of the morning report §f9).
> Sibling-lane input check: a sibling session may have modified shared gate inputs —
> `flake.lock`, gate baselines under `scripts/checks/*.baseline*` and `docs/analysis/`,
> configs — before your run. `nix run` consumes the WORKING TREE's flake.lock, so a green
> local run under modified flake inputs is NOT a CI-parity receipt (20-25 report §f25/§f26);
> diff those inputs before trusting a verdict you did not produce.
> Sync check: `git rev-list --left-right --count origin/master...HEAD` reads how far the branch is
> ahead of and behind `origin/master` — after the fetch above.
> **Sibling-session probe, before attributing any change:** `git worktree list` plus
> `git log --since='<session start>' --name-only --format='%h %s'` grouped by directory show
> which files are another session's — a branch they fast-forwarded into `master` is not your
> diff; leave those paths to them (gotcha 73).
> **Verify documentation against the PUBLISHED API:** `GOWORK=off GOEXPERIMENT=jsonv2 go doc -short
<pkg> <Sym>` from the module directory — workspace mode resolves `go.work` replaces to
> unreleased trees and shows symbols no consumer can call.
> **Hermetic before trusting a workspace run:** a workspace-mode green is not a receipt while the hermetic build is red; run `GOWORK=off go build ./...` and `GOWORK=off go vet ./...` from the module directory first (2026-11-30: about an hour of green workspace tests over a red hermetic build).

## What is loaded automatically (and what is not)

- `AGENTS.md` — auto-loaded by Crush for this project. It is deliberately small; the long form
  lives in `docs/gotchas.md`, `docs/agents-notes.md`, and the per-module READMEs.
- `docs/agents-notes.md` — **not** auto-loaded. Open it only for a provenance question ("when/why
  was this decided?"), never as a backlog source.
- `docs/status/*.md` — not auto-loaded, and the tail is ratcheted to shrink. Use
  `CURRENT_FOCUS.md` and `TODO_LIST.md` first.

## Before you finish

1. Run the milestone's named gate and capture the rc before any other assignment.
2. Commit at the milestone boundary — never batch two milestones.
3. If the live status tail grew, archive a replaced report and lower
   `docs/status/TAIL_BASELINE` in the same commit (the ratchet gate fails otherwise).
4. Same rule for the whole corpus: markdown under `docs/` past `docs/CORPUS_BASELINE`
   fails `check-docs-corpus-budget --ratchet`, so either shrink something or bump the
   baseline in the commit that justifies the growth.
5. If the session touched error construction or `//nolint:erraudit` directives: run the
   canonical strict audit per module — `GOEXPERIMENT=jsonv2 erraudit lint ./... --max
--disable generic_return` — plus `nix run .#erraudit-inventory`. The disable flag is
   the recorded posture, not an escape hatch (gotcha 44: `--max` bypasses ALL nolints,
   and `generic_return` fires on the decoder's callback-bound identity, a documented FP
   class — an annotation asserts an invariant a test backs, never the reverse).
