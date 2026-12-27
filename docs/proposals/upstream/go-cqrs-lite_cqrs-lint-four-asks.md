# [go-cqrs-lite] cqrs-lint: C033 fix-it form, one-verdict-one-suppression, `explain` walk modes, dispatch/loader rule

Target: LarsArtmann/go-cqrs-lite `cmd/cqrs-lint` (consumer receipts from the
2026-11-25 close-out session, cqrs-htmx TODO_LIST.md:59-62 (the old cqrs-lint improvement-asks row, split into six rows); filing owner-gated
per the #113/#117 filing pattern).

## 1. C033's suggestion must propose the family-preserving form, not `fmt.Errorf`

The no-stdlib-error-constructors policy bans `fmt.Errorf` repo-wide, so every
C033 finding forces either a policy violation or a suppression (sites:
`usermgmt/service_tenant.go:112`, `e2e/server/main.go:165`). The proven
alternative exists as a consumer receipt: `withDispatchContext`
(`usermgmt/service_tenant_merge.go:21`) attaches context via
`errors.AsType[*event.Error]` + `WithContextAny(...)` — satisfies C033, keeps
`errorfamily.Classify` mapping intact, retires the paired wrapcheck nolint.
Ask (proposed shape): C033's fix-it suggests the family-preserving attach
(`AsType` + `WithContextAny`) instead of `fmt.Errorf`.

## 2. One verdict, one suppression

The identical "this return is deliberately unwrapped" verdict costs TWO
annotations at one site: `e2e/server/main.go:165-166` carries
`//cqrs-lint:ignore(C033)` AND `//nolint:wrapcheck` with the same reason text.
Ask (proposed shape): C033 honors an adjacent wrapcheck directive (or the
toolchain dedupes the class) so one verdict costs one annotation.

## 3. `cqrs-lint explain <file>:<line>` — walk-mode diagnostics

Suppression anchoring is site- AND walk-mode-sensitive (CLI workspace walk vs
`--scope=module` vs the toolsdk per-module walk); a mis-anchored directive
fails SILENTLY in one mode while working in another — gotchas 28/29
(docs/gotchas.md:118,122, incl. the 2026-11-25 multi-line-reason anchor break)
and the v4.21 anchor-drift incident (dashboardui/core/capabilities.go:13 →
adminui/accent_color.go:1, AGENTS cqrs-lint row).
Ask (proposed shape): `cqrs-lint explain <file>:<line>` names which directives
bind at a site under each walk mode.

## 4. A component that dispatches, a loader that renders — mechanical rule

ADR-0068's two props-seam invariants
(docs/adr/0068-props-seam-query-set-to-view-set.md; "a query never returns a
component, a component never dispatches", docs/DOMAIN_LANGUAGE.md:88) are
review-only today (16-39 report §f44, harvested 2026-11-28).
Ask (proposed shape): a review-severity rule flagging a dispatch call reachable
from a component/render path, and a query returning a component.

## Repro (per ask)

1/2: run cqrs-lint over usermgmt + e2e/server — observe the C033 suggestion
text and the paired directives at e2e/server/main.go:165-166.
3: plant an inline directive that binds only under `--scope=module`; the
workspace walk leaks it with NO stale-suppression flag (gotcha 29 shape).
4: a component that dispatches passes today's review-only gate unchanged.

## Non-goals

P011 stays as-is (conservative warning + inline suppression; TODO row 49 ask 4);
no auto-fix for C033; no change to per-module gate semantics (§g3 decision).

## Verification done (verify-before-filing, 2026-12-04, read-only)

- `gh issue list -R LarsArtmann/go-cqrs-lite --state all --search 'C033 wrapcheck suppression'` → none.
- `gh issue list -R LarsArtmann/go-cqrs-lite --state all --search 'cqrs-lint explain walk mode'` → none.
- `gh issue list -R LarsArtmann/go-cqrs-lite --state all --search 'dispatch loader rule'` → none.
- Closest adjacent: #178 OPEN (stale-suppression gate blind across packages),
  #148 CLOSED (project-level finding anchoring), #126 CLOSED (doctor audit
  classification) — none covers these four asks.
