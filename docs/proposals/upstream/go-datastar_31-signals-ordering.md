# [go-datastar] Deterministic signals ordering — DO NOT FILE: #31 already open

Status: verify-before-filing found the ask ALREADY FILED and OPEN —
LarsArtmann/go-datastar#31 "MarshalSignals emits non-deterministic bytes for
map-backed signals (jsonv2 does not sort map keys)" (checked 2026-12-04 via
`gh issue view 31`). This file is a repro/evidence supplement for a possible
COMMENT on #31, not a new filing (TODO_LIST.md:67 names #31 as the target).

## Consumer evidence to attach (if the owner asks for receipts)

- `datastar/patch.go:137` — cqrs-htmx marshals multi-key signal maps through
  `godatastar.NewSignalsPatch(signals, opts...)`; no key sort at the seam.
- `datastar/signals_assert_test.go:12-17` — both serializations observed LIVE
  on 2026-11-18 (the CI datastar-submodule red): map-backed signals serialize
  in either byte order across runs, so the byte-exact
  `datastartest.RequireSignals` pin is flaky by construction. The consumer
  now asserts such payloads semantically (`requireSignalsSemantically`) and
  keeps only single-key payloads byte-pinned (`datastar/response_test.go:64`).
- TODO row 55 receipt chain: filtered rerun passes; `-count=12` intermittents;
  pre-sweep worktree failure — one root cause.

## Ask (as recorded on TODO row 55; matches #31)

Sort keys at marshal (jsonv2 does not sort map keys) or normalize inside
`datastartest.RequireSignals` — either single change removes the flake class.

## Repro (consumer-side, one file)

Marshal a two-key signals map through `NewSignalsPatch` repeatedly
(`-count=12`) and compare bytes — both orders appear; a `RequireSignals` pin
on that payload fails intermittently (signals_assert_test.go records the live
observation; single-key payloads never flake).

## Non-goals

No consumer-side sorting helper as the "fix" (normalization belongs at the
marshal or the test helper, not in every consumer); no `NewSignalsPatch`
signature change.

## Verification done (2026-12-04, read-only)

- `gh issue view 31 -R LarsArtmann/go-datastar --json state,title` → OPEN, exact mechanism match → no new issue.
- `gh issue list -R LarsArtmann/go-datastar --state all --search 'signals order'` → #31 only.
