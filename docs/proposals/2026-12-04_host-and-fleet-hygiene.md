# Host and fleet hygiene — readings 2026-12-04 (plan T20)

Plan T20; feeds TODO rows 56, 99 and 195. All readings taken live 2026-12-04 01:08–01:37 CET (plan and earlier T20 probes are dated 2026-12-03; these are fresh re-reads). HEAD `3f11ae85` (`git -C /home/lars/projects/cqrs-htmx rev-parse --short HEAD`).

## 1. /mnt/buildcache

- `df -h /mnt/buildcache` → `/dev/sdb1 220G 162G 47G 78%` (01:08); re-checked minutes later `163G / 45G / 79%` — actively moving.
- Trend vs TODO row 195's last reading (2026-10-11: 59% used / 87G free): **+19 pts used, 40G less free in ~8 weeks**; worst since the 98% spike.
- Largest entries: **not measured** — `timeout 140 du -xsh /mnt/buildcache/* | sort -rh | head -8` timed out (exit 124, twice) under load ≈200; row 195's rust/ 155G + sccache/ 20G unverified today.
- Top-level entries (`ls /mnt/buildcache`): agent-caches, cargo, ci-runner-cache, ec-hub, globgood, go, go-build, goimports, golangci-lint, golangci-lint-analysis, go-mod, go-tmp, …

## 2. BuildFlow state database (`~/.cache/buildflow/`)

- `stat -c '%s bytes, modified %y' ~/.cache/buildflow/cache.db` → `487784448 bytes` (~465 MiB), modified `2026-12-04 01:09:34 +0100`; `ls -la ~/.cache/buildflow/` shows `cache.db-wal` (613,912 B) + `cache.db-shm` touched 01:13 — DB in active use.
- `command -v sqlite3` → present (`/run/current-system/sw/bin/sqlite3`); READ-ONLY via `sqlite3 "file:…cache.db?mode=ro"` (nothing written). `.tables` → cache_entries, file_hash_memo, kv_memo, result_cache, schema_migrations.
- Row counts → cache_entries **0**, file_hash_memo 219,147, kv_memo 311, result_cache 40,265, schema_migrations 3.
- 0 rows vs ~465 MiB suggests dead pages/fragmentation; the VACUUM decision is the owner's — never vacuum a live DB. Safe sequence: stop buildflow daemons → copy cache.db + -wal + -shm aside → VACUUM the copy → `integrity_check` + row-count verify → swap in.

## 3. BuildFlow checkouts (TODO row 56's "two diverged checkouts")

- Lowercase `/home/lars/projects/buildflow`: **gone** — `ls -d …` → "No such file or directory" (exit 2). The "ahead 11" lowercase commits have no working tree anymore.
- `/home/lars/projects/BuildFlow` (capital): `git remote -v` → `git@github.com:LarsArtmann/BuildFlow.git`; HEAD `a8bb5df61`; `status -sb` → `## master...origin/master [ahead 7]`, otherwise clean; `log --oneline -3` → a8bb5df61 (AGENTS.md empty-file panic fix), 478945b75 (vendor hash after posthog-go upgrade), 779829c54 (doctor sibling-path + AGENTS.md line-count false positives).
- `git merge-base --is-ancestor c830330e3 HEAD; echo $?` → **1**: the lowercase tree's daemon-tolerance fix `c830330e3` resolves here but is NOT merged into master (fetched, never merged; 128 would mean never fetched).
- `/home/lars/projects/BuildFlow.vendor.bak`: not a git repo (all git commands exit 128).
- Also measured: `/home/lars/projects/SKILLS/buildflow` is a different repo (`LarsArtmann/SKILLS.git`, ahead 1, one modified doc) — not part of row 56.
- Fleet tie-in: `buildflow --version` → `478945b` = capital-tree commit `478945b75` — the binary is one commit behind capital master `a8bb5df61`.
- "Reconcile" options (owner's pick, nothing done): (a) cherry-pick/merge the surviving lowercase-only commits (incl. `c830330e3` + the v4.22.x cqrs-lint pin train) onto capital master and push; or (b) close row 56 as abandoned if superseded. Either way: one history (`git log --oneline origin/master..HEAD` converges) and `buildflow doctor .` ✓ on both fleet freshness checks.

## 4. Fleet cache hygiene (`cache.home.lan/*`)

- This memo only points at TODO row 99; **no probe was run** (it is a fleet substituter action, owner-gated; nothing on this host measures it).

## 5. Decisions for the owner

1. Row 56 — recover or drop: the lowercase tree is deleted but its fix `c830330e3` sits unmerged in the capital repo; cherry-pick/merge it (plus the pin train) or close the row as abandoned.
2. Row 99 — schedule the `cache.home.lan/*` prune/provenance probe; not run here (fleet substituter).
3. Row 195 — decide /mnt/buildcache reclaim (78% used, 47G free, worsening since 2026-10-11; rust/ + sccache/ candidates unverified) and whether stop-copy-vacuum-verify for the 465 MiB cache.db merits a maintenance window.

## 6. Dependabot updater failures (triaged 2026-12-04)

Closes the d9/f30 question: the five failed updater runs of 2026-11-29 (13:11–13:12 UTC) were read via `gh run view <id> --log` (public log; the network/updates detail pages need write access, but the ERROR lines are in the Actions log). Verdict: **all five are config-class, none transient or permissions-related**. The Go-module runs share one root cause: every `replace` pointing into `/home/lars/projects/go-cqrs-lite/...` is unreachable from GitHub's updater (`Dependabot::PathDependenciesNotReachable`, e.g. `/home/lars/projects/go-cqrs-lite/id/v4`), so any job whose graph reaches a replaced path dies; the green "Graph Update" jobs since (12-01, 12-02, 12-03) simply cover module sets with no such path dependency. The recurring `Failed to parse GITHUB_REGISTRIES_PROXY environment variable` warning also appears in green runs and is benign.

| Run id      | Time (UTC 11-29) | Job                                      | Conclusion | Failure reason (quoted from the log)                                                                                                                                                                                                                                |
| ----------- | ---------------- | ---------------------------------------- | ---------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 46266176263 | 13:11:53         | go_modules in /. - Update                | failure    | `Error processing modernc.org/sqlite (Dependabot::PathDependenciesNotReachable)`: "The following path based dependencies could not be retrieved: /home/lars/projects/go-cqrs-lite/id/v4"                                                                            |
| 46266176382 | 13:11:53         | go_modules in /usermgmt - Update         | failure    | `Error processing github.com/go-sql-driver/mysql (Dependabot::PathDependenciesNotReachable)`: same unreachable `/home/lars/projects/go-cqrs-lite/id/v4`                                                                                                             |
| 46266176252 | 13:11:53         | go_modules in /integration_test - Update | failure    | `Error processing modernc.org/sqlite (Dependabot::PathDependenciesNotReachable)`: same unreachable path dependency                                                                                                                                                  |
| 46266199298 | 13:12:09         | npm_and_yarn in /e2e - Update            | failure    | "Error during file fetching; aborting: Dependabot detected that Bun is misconfigured in this repository … This project has a `bun.lock` file but no `package-lock.json`, `yarn.lock` or `pnpm-lock.yaml` … Set `package-ecosystem: \"bun\"` in your dependabot.yml" |
| 46266222215 | 13:12:24         | go_modules in /huma - Update             | failure    | `Error processing github.com/danielgtaylor/huma/v2 (Dependabot::PathDependenciesNotReachable)`: same unreachable path dependency                                                                                                                                    |

- What is green again: every Dependabot run since 11-29 is success (all `Configured Graph Update` / `Graph Update` dynamic runs on 12-01, 12-02 and 12-03, incl. id 47146049621 and 47146051108), as are the 12-01 `github_actions in /` updates; the 12-01 CI failure 46660112728 is on the Dependabot actions-bump PR branch, an updater-triggered CI run, not an updater failure.
- What remains for the owner (config fixes, not re-runs):
  1. Point the go-module `replace` directives at a fetchable form (commit the go-cqrs-lite pins or use a module proxy path) so `Update` jobs stop dying on `/home/lars/projects/...` paths.
  2. Add `package-ecosystem: "bun"` (or migrate /e2e off `bun.lock`) in `.github/dependabot.yml` for the /e2e directory.
  3. After both land, confirm the next scheduled `Update` jobs (not just Graph Updates) conclude success.
