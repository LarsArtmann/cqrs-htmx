# Upstream filing drafts — verify-before-filing pass (2026-12-04)

Drafts only — NOTHING filed, read-only gh searches. Existing drafts live in
the cqrs-htmx repo at docs/proposals/upstream/ (paths below); new drafts live
beside this README.

| Ask | Upstream repo | Draft | Existing issue or PR (step 1) | Owner action |
| --- | --- | --- | --- | --- |
| cqrs-lint: C033 family form / one-verdict-one-suppression / `explain` walk modes / dispatch-loader rule | LarsArtmann/go-cqrs-lite | go-cqrs-lite_cqrs-lint-four-asks.md (NEW) | none; closest #178 OPEN (stale-suppression gate), #148 CLOSED (anchoring) — different asks | file (owner-gated) |
| Batched tenant membership counts (admin N+1) | LarsArtmann/cqrs-htmx (`usermgmt/v4`) | cqrs-htmx_usermgmt-batched-membership-counts.md (NEW) | none; closest PR #48 OPEN (unrelated membership cascade) | file (D2-gated, owner-gated) |
| Deterministic signals ordering | LarsArtmann/go-datastar | go-datastar_31-signals-ordering.md (NEW — do-NOT-file supplement) | #31 OPEN — exact mechanism match | comment repro on #31 / watch; no new filing |
| BF1 fixture pruning in surface.Discover | LarsArtmann/BuildFlow | buildflow_bf1-fixture-pruning.md (NEW) | none (issue+PR) | file (owner-gated; BF2/BF3 already shipped upstream) |
| Journal newest-N reads (ReadLastN) | LarsArtmann/go-cqrs-lite | docs/proposals/upstream/journal-readlastn.md | none (issue+PR search 'ReadLastN newest tail' → []) | file (owner-gated) |
| erraudit trio (config file, `--modules` hint, `generic_return` exemption) | erraudit — NO public repo (program closed 2026-10-01, distribution TBD) | docs/proposals/upstream/erraudit-trio.md | cannot search — no repo exists | hold until a public repo exists |
| samber/do `InvokeAs` map-order nondeterminism | samber/do | docs/proposals/upstream/samber-do-invokeas-map-order-scan.md | #75 OPEN "`InvokeAs` problems" (body item 2 = random selection); #86 CLOSED (run-to-run behavior) | dedupe/link #75 before filing; watch |
| go-health method-less route patterns | LarsArtmann/go-health | docs/proposals/upstream/go-health-registerroutes-methodless.md | #8 CLOSED "DefaultRoutes uses method-less patterns that panic overlapping muxes" | likely moot — check #8's fix scope, strike or narrow to Probe.RegisterRoutes |
| Storage SQL snapshot StateShape stamp | LarsArtmann/go-cqrs-lite | docs/proposals/upstream/storage-stateshape-stamp.md | #117 CLOSED — fix shipped (storage v4.11.2) | decline / mark resolved — do NOT file |
| treefmt-nix templ wrapper Go pin | treefmt-nix (`programs/templ.nix`) | docs/proposals/upstream/2026-10-01_treefmt-nix-templ-go-pin.md | not searched this pass (outside the step-1 repo list) | review separately |
| Round-45 pack (index of rows 1-5 below it) | (meta) | docs/proposals/upstream/2026-10-31_round45-pack.md | — | superseded row-by-row by this table |

TODO_LIST.md:108 (h) items 1/3/4/5 (bot listing, tenant rename, session
listing/revocation, tenant-attributed audit entries) remain UNDRAFTED — out of
scope for this pass; they ride the same D2 gate as the batched-counts ask.
