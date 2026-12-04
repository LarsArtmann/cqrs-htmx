# [BuildFlow] BF1 — prune testdata/fixture trees from surface.Discover's walk

Target: LarsArtmann/BuildFlow. Recorded 2026-09-26 as BF1-BF3 in the BuildFlow
repo's TODO_LIST; tracked cqrs-htmx-side at TODO_LIST.md:128 (filing
owner-gated). BF2 and BF3 shipped; **BF1 is the one live ask** (W17 verdict
2026-10-25, S55 packet §3 watch).

## The asks, quoted (TODO_LIST.md:128)

"(BF1) prune `testdata`/fixture trees from `surface.Discover`'s walk; (BF2) a
policy knob for the go-directive rule (major.minor vs this repo's deliberate
1.27.1 patch floor); (BF3) `exclude:` should MERGE with `DefaultExcludePatterns`
instead of replacing them."

- BF2 SHIPPED as `tool_options: respect_patch_floor` (gvac v0.2.5, verified
  live 2026-10-07).
- BF3 SHIPPED upstream b27f4f05b (2026-09-30); cqrs-htmx `.buildflow.yml:30-32`
  confirms user excludes now ADD to defaults ("vendor/testdata/*_templ.go/lock
  files stay protected").

## Why BF1 is still needed (evidence in this repo)

BF3 protects files from FORMATTING/linting, but `surface.Discover` still WALKS
fixture trees, so rule providers scan poison fixtures as repo surface. The
class is proven: gotcha 34 (docs/gotchas.md:142) — `scripts/testdata/
verify-tag/` fixtures are deliberately untidy (unpublished requires,
pseudo-versions, family dev-replaces); a sweep that scanned them stripped the
lines the fixtures exist to carry, and the auto-commit daemon captured the
damage within a minute. BuildFlow fixed this PER-RULE for gomod-freshness
("gomod-freshness (testdata fixtures now excluded, gotcha 34)", AGENTS.md
cqrs-lint row) — BF1 asks for the generic pruning in `surface.Discover` so
every rule benefits without per-rule patches.

## Ask

Prune `testdata/`-class fixture trees in `surface.Discover`'s walk (proposed
shape: a default discovery exclusion that a rule which genuinely needs
fixtures can opt out of).

## Repro / re-enable gate (from TODO row 128)

Point BuildFlow at a repo with poison fixtures under scripts/testdata/
(cqrs-htmx); rules other than gomod-freshness still see fixture content during
discovery. Re-enable condition once BF1 lands: `buildflow --build-mode
pre-commit --staged-only --dry-run` shows no fixture/directive churn.

## Non-goals

No change to BF2's shipped knob or BF3's merge semantics; no blanket ban on
reading testdata (rules opt in); no consumer-side `.buildflow.yml` workaround
as the fix.

## Verification done (2026-12-04, read-only)

- `gh issue list -R LarsArtmann/BuildFlow --state all --search 'testdata fixture discover'` → none.
- `gh pr list -R LarsArtmann/BuildFlow --state all --search 'testdata exclude'` → none.
