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
