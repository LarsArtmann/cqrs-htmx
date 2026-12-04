# v5 Removal Inventory

**Purpose:** single source of truth for EVERYTHING scheduled to disappear in
the v5 major version, with the removal criterion per item. Complements
[ADR-0047](../adr/0047-re-export-layer-retirement-plan.md) (re-export
retirement), [ADR-0046](../adr/0046-drop-websocket-sse-only.md) (WebSocket
removal, already executed), and the CHANGELOG's `### Deprecated` sections.
**Generated:** 2026-08-30 from a `grep -rn "// Deprecated"` sweep (34 files).

## Removal classes

### 1. Root httputil/SSE re-exports — DONE as migration target, remove in v5

Files: `csrf_reexport.go`, `ratelimit_reexport.go`, `server_timing_reexport.go`
(CORRECTED 2026-12-04: 36 `// Deprecated:` markers, 33 alias declarations per
`scripts/checks/reexport-baseline.tsv` — was "39 symbols"), `security.go` (deprecated alias + delegating wrapper over
`httputil.SecurityHeadersConfig`), `sse_event.go`, `sse_store.go`,
`event_store_sse.go` (go-sse re-export shims).

- **What consumers do instead:** import `github.com/larsartmann/httputil` /
  `github.com/larsartmann/go-sse` directly (migration tables in
  [leveraging-httputil.md](leveraging-httputil.md)).
- **Status:** zero internal callers; zero SA1019 warnings in-repo.
- **Removal criterion for v5:** delete files; nothing else references them.

### 1b. Root subpackage façades — `htmx`, `httperr`, `eventcatalog` (ADR-0062)

Files: `htmx_reexport.go` (35 aliases), `httperr_reexport.go` (37),
`eventcatalog_reexport.go` (5). The 2026-11-02 decomposition MOVED these
symbols into subpackages and then aliased every one of them back into
`cqrshtmx` — with a header that said, in as many words, _"they are not
deprecated"_. [ADR-0062](../adr/0062-direct-imports-only.md) reverses that.

- **What consumers do instead:** import the owning subpackage and use the
  unprefixed name — `htmx.Target` (was `cqrshtmx.HTMXTarget`),
  `htmx.ScriptHandler` (was `HTMXScriptHandler`), `httperr.MapError`,
  `eventcatalog.New` (was `NewEventCatalog`), `eventcatalog.Handler`.
- **Status (2026-11-06):** every alias carries `// Deprecated:` naming the
  direct import; the root package's own production code no longer uses any of
  them (7 unexported plumbing aliases were deleted outright); the codemod
  rules R11/R12/R13 rewrite consumers mechanically.
- **Removal criterion for v5:** delete the three files, retire the alias half
  of `api_surface_compat_test.go`, re-baseline `scripts/checks/reexport-baseline.tsv`
  (the row count drops to zero for these paths).
- **Gate:** `nix run .#check-reexport-policy -- --strict` refuses a new alias
  file, alias growth, a missing deprecation marker, or a deprecation that never
  names the owning package.

### 2. Raw-named broadcaster API — superseded by the Hub vocabulary

Files: `sse_broadcaster.go` (`Broadcaster.Raw`, `NewBroadcasterFromRaw`,
`RawBroadcaster` interface), `datastar/broadcaster.go` (`Raw`,
`NewBroadcasterFromRaw`).

- **What consumers do instead:** `Hub()` + `NewBroadcasterFromHub`, or pass
  `*sse.Broadcaster[sse.Event]` directly. Both adapters EMBED the hub, so
  `Subscribe`/`SubscribeFilter`/`Close`/`OnSubscribe` promote automatically.
- **Status:** zero production consumers at deprecation time; test-pinned
  through v4. NOTE (2026-09-17): the datastar `Raw()` METHOD was dropped
  early with the upstream move to `go-datastar/broadcast` (a transparent
  type alias cannot carry methods) — `datastar/broadcaster.go` now contains
  the full deprecated facade (`Broadcaster` alias + constructor shims +
  `NewBroadcasterFromRaw` delegating to `broadcast.NewBroadcasterFromHub`),
  and the whole facade joins this removal class: at v5 delete
  `datastar/broadcaster.go`, point every doc/consumer at
  `github.com/larsartmann/go-datastar/broadcast`, and drop the
  `go-datastar/broadcast` require (dep budget returns to 5).
- **Removal criterion:** delete symbols + their tests; guide
  [sse-and-datastar.md](sse-and-datastar.md) already documents only Hub APIs.

### 3. usermgmt → identity-model re-export layer (~169 `// Deprecated:` markers, 23 files — corrected 2026-12-04, was ~161 symbols / 22 files)

Files: every `es_*.go` event/command/state file plus `authz_types.go`,
`auth_interfaces.go`, `credential.go`, `crypto.go`, `email.go`, `errors.go`,
`external_account.go`, `id.go`, `store_interfaces.go`, `upcaster.go`,
`user.go` in usermgmt — all carrying
`// Deprecated: Import github.com/larsartmann/cqrs-htmx/identity-model/v4 directly.`

- **What consumers do instead:** import identity-model directly (type aliases
  are transparent).
- **Status:** adminui (2026-08-14) and integration_test (2026-08-15) fully
  migrated; no module uses the deprecated aliases anymore.
- **Removal criterion:** delete the alias declarations. NOTE: the constructor
  WRAPPERS (e.g. `usermgmt.NewExternalAccount`) are NOT deprecated — only the
  type/constant/fold aliases are.

### 4. Deprecated constructors with behavior consequences (remove, no alias)

- `identity-model/id.go` `NewUserID(string)` — silently SHA-256-hashes
  non-ULID input (collision risk). Replacements: `ParseUserID` (strict),
  `SyntheticUserID` (explicit), `GenerateUserID` (root). **Removal
  criterion:** v5 signature-clean break; audit guidance in CHANGELOG v4.2.x.
- Storage view API call sites in usermgmt (`sql_*.go`) — currently
  nolint-justified as the supported runtime path until the v5 migration;
  migrate to the record/listing view APIs at the same cut (see the
  ADR-0123 nolint comments).
- `systemadapter.NewProjectionLayer` (marked `// Deprecated:` 2026-09-10) —
  superseded by the declarative projections path (`DomainConfig.Projections` +
  `ProjectionTypeDecoder`, equivalence-tested by
  `TestDeclarative_EquivalenceWithProjectionLayer`). **Removal criterion:** no
  consumer examples left on the legacy path (`examples/system-demo` migrates
  with the same cut); the module's own equivalence tests keep exercising it
  until then via a scoped staticcheck exclusion in
  `systemadapter/.golangci.yml`. **Accepted limitation (CORRECTED 2026-11-07,
  was stale):** the old "`system.New` uses an internal in-memory checkpoint
  store" claim is false at the pinned `system/v4 v4.17.0` — checkpoints now
  resolve consumer store → engine-backed `system_checkpoints` Map collection
  → memory only as the no-Map-ADT fallback (`system/checkpoint.go:52-61`);
  `ResetProjection` is published too. What remains is the custom
  checkpoint/DLQ INJECTION seam (no `system.New` option for either) — the
  durable-checkpoint half is covered by engine-backed checkpoints on
  persistent engines, so the residual is DLQ injection + volatile-engine
  placements. Consumers needing those stay on `NewProjectionLayer` (with
  `WithCheckpointStore`/`WithDeadLetterStore`) until go-cqrs-lite ships the
  options; if none lands before the v5 cut, removal proceeds with this
  documented in the migration guide
  (`docs/guides/declarative-projections.md` §checkpoint-store caveat).
  Criterion verdict and waves: the 2026-11-07 migration plan
  (`docs/planning/2026-11-07_10-45_SUPERB-usermgmt-system-metaengine-migration-plan.md`).
- Root in-memory idempotency default — nolint-justified (library principle,
  consumer opts into a durable store); revisit at v5.

### 5. Module renames: discovery fix (proposed, needs a decision)

`adminui` vs `dashboardui` does not say "identity ops" vs "event-store
observability"; newcomers routinely land on the wrong module. Docs mitigation
landed 2026-09-17: cross-linked contrast sections in both module READMEs, both
doc.go package docs, the root README UI-modules table, and the loginpage
README. v5 is the only breaking window for module-path renames:

- `adminui/v4` → `identityadmin/v4` (alt: `useradmin/v4`): identity
  operations over a `*usermgmt.Service`.
- `dashboardui/v4` → `esdashboard/v4` (alt: `observui/v4`): CQRS/ES
  observability over go-cqrs-lite introspection interfaces.
- **Removal criterion:** pick final names, cut the new module paths in the v5
  train via the verify-tag protocol, keep old paths as deprecated doc-only
  shims for one cycle, then sweep README/AGENTS/guides/examples for old names
  (`check-docs-links` catches stale relative links).
- **Decision needed:** final name choice per module. If rejected, the docs
  mitigation becomes the permanent fix.

### 5b. V007 stack surface (ADR-0051, dispositioned 2026-09-21)

- **usermgmt stack surface** — `es_materialize_adapter.go`
  (`MaterializeProjection`/`NewMaterializeProjection`/`.Materialize()` — zero
  in-repo consumers, `// Deprecated:` since 2026-09-21),
  `stack_repositories.go`'s `buildStackRepositories`, the `Bundle` field on
  `eventSourcedSetupCore` (deprecated), and the three `//go:build ignore` SQL
  setup templates (sqlite/postgres/mysql) + `sql_setup_shared.go`.
  - **Removal criterion:** delete all of the above in the v5 bundle; consumers
    migrate to `NewEventSourcedSetup` (raw store+bus) or the systemadapter
    declarative path (`docs/guides/declarative-projections.md`). The
    equivalence tests in systemadapter are the proof of replacement soundness.
  - **Still gated (NOT v5-blocked for this repo):** the 68 `SQLViewStore`
    findings (the SQL read models) wait for go-cqrs-lite metaengine
    layout-planning to cover secondary-index semantics + a declarative
    hydration equivalent (ADR-0051 cluster-1 criterion).

### 5c. Finding-count reconciliation (re-verified 2026-10-03)

Three counters measure the same removal surface; none is stale — they
count different file sets:

- **78** — `cqrs-upgrade -dry-run --workspace` per-identifier findings
  (2026-09-20; ADR-0051's input). Includes test files and the
  `//go:build ignore` setup templates.
- **68** — staticcheck SA1019 `storage.SQLViewStore`-family sites including
  tests (cluster 1).
- **41** — `cqrs-lint scorecard` "v5-removed API uses" (rule V007:
  non-test, package-loaded files only; templates are invisible to it).
  Breakdown: 5 stack findings (clusters 2+3 — `es_materialize_adapter.go`
  ×3, `es_setup_core.go` ×1, `stack_repositories.go` ×1) + 36 view-tier
  findings (cluster 1 — `sql_readmodel.go`, `sql_readmodel_extra.go`,
  `sql_readmodel_mysql.go`). All 41 sit in usermgmt; no other module has
  any.

Cluster-1 go/no-go criterion re-checked 2026-10-03: upstream
`metaengine.LayoutPlan.Indexes`/`PlannedIndex` exists (ADR-0124), but the
second half of the AND-gate is still unmet — `system.New`'s projection
host uses an internal in-memory checkpoint store
(`docs/guides/declarative-projections.md` §Custom checkpoint / dead-letter
stores) and there is no declarative equivalent of the `Hydrator` restart
contract. The SQL read models therefore stay on the v4 trains unchanged.

**SUPERSEDED 2026-11-07** (migration-plan research, source-verified at
`system/v4 v4.17.0` + `metaengine/v4 v4.22.0`): the 2026-10-03 paragraph's
premises are stale — checkpoints now resolve consumer store → engine-backed
`system_checkpoints` Map collection → memory only as the no-Map-ADT fallback,
and the hydration contract is met by construction on persistent engines
(fold state is engine-resident; rebuilds ride `ResetProjection`), not by a
`Hydrator` symbol. The residual gap is durability-pairing enforcement
(volatile-engine placements can starve) plus the DLQ injection seam. The
criterion verdict is PARTIALLY MET with a local test path, not
upstream-blocked; waves and owner decisions live in the migration plan
(`docs/planning/2026-11-07_10-45_SUPERB-usermgmt-system-metaengine-migration-plan.md`).

**Re-verified 2026-11-04** (post R1–R9 of the leverage plan,
`cqrs-upgrade -dry-run --workspace` at go-cqrs-lite master `6e117971a`):
the 41/41/78 triple is STABLE — all 41 V007 findings still sit in usermgmt
(no new v5-removed API shipped this wave; the R9 view cache deliberately
sits on the `kv.ViewStore` interface, which survives the v5 cut). Two
caveats for the next re-run:

- 5 modules (root, adminui, dashboardui, loginpage, setup) currently FAIL
  the hermetic package load — they consume HEAD-only cqrs-htmx symbols not
  yet tagged (the root-tag-gap class, gotcha 30). Their historical V007
  count is zero, so the 41 is not understated, but a post-train re-run must
  come back green-loaded before this reconciliation can be called fresh.
- **`record.Cause` migration is v5-gated, not shippable v4 code**: the
  replacement home for causation exists as a TYPE upstream
  (`record/cause.go` on master), but `metadata.Metadata` still carries only
  `CausationID` — no `Cause` field or accessor exists in any v4 release.
  The three dashboardui `meta.CausationID` reads (detail_items.go) migrate
  at the v5 cut together with the metadata change; pre-porting them is a
  plan erratum (leverage plan R10/B33–B35), not executable work.

### 6. Already removed (for completeness — do NOT re-plan)

- **WebSocket transport** — ADR-0046 (executed): `WSBroadcaster`,
  `WSMessage`, `WSOOBHTML`, dispatch/encoder helpers, `HTMXExtWS`, all WS
  tests. Library is SSE-only.
- **Aggregate→Stream API family** — migrated 2026-08-14 (`id.AggregateID`→
  `id.StreamID`, `evt.AggregateType`→`evt.StreamType`,
  `event.ErrAggregateNotFound`→`event.ErrStreamNotFound`).
- `metaengine.OnTyped` — migrated to `OnRecordTyped` 2026-08-14
  (systemadapter).

### 7. Added since the last inventory pass (2026-11/12)

Four surfaces landed after the 2026-08-30 sweep; v5 carries a disposition
for each. KEEP unless an ADR/ROADMAP row quoted below says otherwise.

- **Client tracking (root)** — `TrackHandler` (`tracking.go:195`),
  `TrackerScriptHandler`, `TrackerScriptTag`, `TrackingVersion`
  (`tracking_embed.go:27`/`:36`/`:46`) and the embedded
  `tracking/tracker.js` (`//go:embed`, `tracking_embed.go:14`). No
  ROADMAP/ADR row names them. **Disposition: KEEP in v5 (no removal
  planned).**

- **The props seam (ADR-0068)** — root `QuerySet`/`Loader`/`Load`/
  `LoadQuery` (`query_set.go`), `Views`/`View`/`Region`/`Page`/`OOB`/
  `LoadScopeFor` (`views.go`), `RenderTemplResult` (`options_render.go`),
  `OnLoad`/`OnLoadError` (`query_set.go`). **Disposition: KEEP in v5 (no
  removal planned)** — but the home package is v5-revisit material,
  quoted from `ROADMAP.md:182` (ADR-0068 amendment 3): "The v5 breaking
  window is the revisit trigger: move the family to one package with its
  config seam in one cut, retire `RenderPartialOrFull` in favour of
  `Views`" — a package MOVE with a codemod rule, not a removal. `sync/`,
  `openapi/` and the seam stay in the root package because they need
  `App` internals (`AGENTS.md:60`: "v5 material behind an ADR").

- **Frontend sync pull/push (ADR-0056)** — mount
  `setup.Config.SyncPullPath` + `Config.SyncPullFilter`
  (`setup/config.go:310`/`:312`); root `SyncPullHandler`
  (`sync_pull.go:186`) and `App.SyncPushHandler` (`sync_push.go:170`).
  The only ROADMAP ask is additive (an opt-in backend-ID default knob,
  `ROADMAP.md:150`). **Disposition: KEEP in v5 (no removal planned).**

- **`transport/`** — the canonical SSE domain-event surface
  (`transport/event_sse.go`, `transport/journalsse.go`,
  `transport/serve.go`; the `/sse` envelope `DomainEventToSSE` +
  `EventPayload`, golden-pinned per `ROADMAP.md:50`). WebSocket
  transport was already removed in v4.7.0 (ADR-0046, class 6); SSE-only
  is the end state (`ROADMAP.md:17`). **Disposition: KEEP in v5 (no
  removal planned).**

## Sweep protocol for the v5 cut

0. Run the migration codemod on consumer trees: `go run github.com/larsartmann/cqrs-htmx/v4/cmd/cqrs-htmx-upgrade@latest ./...` (dry-run report; `-apply` writes). It mechanically executes classes 1, 1b, 2 and 3 (rules R1/R2/R3/R9/R10/R11/R12/R13 — including the R3 `.Raw()` manual findings) with symbol tables DERIVED from the installed version's own alias declarations, so it cannot drift from this inventory's source files. (Note: the `cqrs-upgrade` tool referenced in §5c's 2026-09-20 count is go-cqrs-lite's separate `cmd/cqrs-upgrade`; `cqrs-htmx-upgrade` is this repo's.)
1. Delete classes 1-3 files/symbols (mechanical — the aliases are transparent;
   no consumer-invisible behavior changes). Class 1b removes the three root
   subpackage façades and the alias half of `api_surface_compat_test.go`.
2. Apply class 4 decisions per item (each has a written rationale).
3. Run: `nix run .#build`, `.#test`, `.#lint`, `bash
scripts/checks/check-module-isolation.sh`, `nix run .#check-release-train`,
   `nix run .#check-docs-links` — then a docs sweep for
   `cqrshtmx.CSRF|cqrshtmx.SecurityHeaders|Broadcaster.Raw|usermgmt.User.*Payload`
   references in guides/examples — and, for class 1b,
   `cqrshtmx\.(HTMX|Swap|IsHTMX|RenderPartial|MapError|ErrForbidden|EventCatalog)`.
4. Bump via the coordinated family train (runbook
   `docs/runbooks/release-next-train-prep.md` + verify-tag protocol).

## See Also

- [ADR-0047](../adr/0047-re-export-layer-retirement-plan.md) — why the
  re-export layers exist and the retirement plan
- [ADR-0062](../adr/0062-direct-imports-only.md) — Direct Imports Only: no
  permanent cross-package alias, one breaking window per major, and the gate
  that makes it hold
- [ADR-0046](../adr/0046-drop-websocket-sse-only.md) — WebSocket removal
- [sse-and-datastar.md](sse-and-datastar.md) — Hub-first broadcaster vocabulary
