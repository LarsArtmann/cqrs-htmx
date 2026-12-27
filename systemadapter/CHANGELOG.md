# Changelog

All notable changes to this module are documented here. Format based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [v4.14.2] - 2026-12-15

### Changed

- **The `go` directive reads `go 1.27`.** The fleet canon: any go1.27.x toolchain satisfies the module.
- **Doc comments state the identity domain as it is: 33 event types and 27 commands.**
- **Dependencies aligned to the identity-merge train.** identity-model, usermgmt and root at their December 2026 tags; no API change.

## [v4.14.1] - 2026-11-24

### Added

- **Add identity-merge wiring (cqrs-htmx #46/#47).** All 27 commands registered (merge six included), 33-event decoder, 33-event schema universe, declarative projections following the merge semantics (loser rows and policies removed, rename/transfer applied, survivor records the absorbed).

## [v4.14.0] - 2026-11-21

### Fixed

- **The tenant-deletion cascade deriver no longer builds its TenantID from the display form (T04, 2026-11-17).** `tenant_deletion_deriver.go` read `evt.StreamID().String()` — the PREFIXED display form — while membership rows key tenants by the bare form (`MemberAddedPayload.TenantID` stores `tenantID.Get()`), so for real ULID tenants the cascade's per-member lookup matched NOTHING and deleting a tenant would silently strand every member. Fixed to `.Get()`; the two remaining slog sites are pinned as display surfaces in the gate allowlist, and both fixture sets (systemadapter + gfl-usermgmt helpers) now seed bare IDs so the display form cannot re-enter an identity position without reddening — the GFL suite had stayed green over the dead path precisely because its fixtures mirrored the bug's shape (gotcha 64).
- **Presets now declare the projections instance — single-engine presets no longer lose every view on restart (found by the W1.2 migration starvation probe, 2026-11-08).** `RecommendedSQLiteDeployment`, `RecommendedMemoryDeployment`, and the shared `singleEngineDeployment` core (pebble/bbolt/postgres/duckdb/turso breadth presets) declared only the source-of-truth role, so `system.New` wired projection state into its IMPLICIT in-memory fallback: a persistent single-file deployment kept its journal and engine-backed checkpoints across a restart, but every declarative view came back empty — nothing signalled a replay was needed because the checkpoints said nothing remained. Each preset now declares `{Role: RoleProjections}` on its engine (state engine-resident, restart-safe); `presets_test.go` pins the two-instance shape. Hand-rolled `DeploymentConfig` values without a projections instance keep the previous behavior, with the existing plan-diagnostic WARN in `ProjectionExplain()`.

### Added

- **Migration probes (W1.1/W1.2, the 2026-11-07 migration plan §7):** `migration_probe_test.go` compile-pins the façade seam surface (every system accessor a future `NewServiceFromSystem` consumes, as method-value type pins), proves the composed wiring end-to-end on a preset boot, proves both persistent presets re-serve views after a full restart, and asserts the starvation-prone mismatch deployment (volatile projections engine + surviving checkpoint store) is NEVER silent — data or a surfaced volatility diagnostic. The §6 migration gate's condition (a) is met with this fix.

## [v4.13.0] - 2026-11-07

### Added

- **Engine-breadth presets: every metaengine engine is now one preset call (2026-11-06; fleet-plan A16, closing the 2026-11-03 deep-dive's "presets stop at memory/sqlite/split" finding).** `RecommendedPebbleDeployment(dir)`, `RecommendedBBoltDeployment(path)`, `RecommendedPostgresDeployment(dsn)`, `RecommendedDuckDBDeployment(path)`, and `RecommendedTursoDeployment(dsn)` each build the one-engine-holding-every-role `DeploymentConfig` (the correct topology for embedded engines and single-server deployments), sharing a `singleEngineDeployment` core with the existing presets. Dependency discipline is deliberate: the four heavy engines (pebble ~30-module tree, postgres/pgx, duckdb prebuilt bindings, turso/purego) are CONFIG-ONLY here — their drivers self-register in the consumer's binary via a one-line blank import (documented per preset and in the README table), so this module's graph grows by exactly one leaf: bboltengine (pure Go, dependency-light), linked as the family's construction proof. `TestRecommendedBBoltDeployment_EndToEnd` drives `system.New` → dispatch `RegisterUser` → drain → `FindByEmail` on a real bbolt file; `TestRecommendedBreadthPresets_Shape` pins driver/DSN/role shape for all five (incl. no SQLite pragmas leaking into non-SQLite engines). `examples/system-demo` gains `-engine memory|sqlite|bbolt` + `-dsn` flags selecting presets (README updated); dep budget 17 → 18 same-change. Also fixed in passing: `ArchitectureCatalog`'s unwrapped passthrough return (wrapcheck nolint with the passthrough verdict) — a pre-existing finding that would have reddened CI's lint matrix.

### Fixed

- **Declarative `Enforce` answers what legacy Casbin answers (S42a/b).** The role ladder previously invented grants legacy never made — viewer→read, user→write, owner≡admin — so migrating from `NewProjectionLayer` to the declarative path silently widened permissions. The verdict now mirrors the legacy default policies: only `admin` and `super_admin` hold wildcard allows, every other role denies, and the action string does not participate (the default policies are object/action-agnostic wildcards). Pinned by a live parity test that drives BOTH paths per role×action and asserts equality.
- **Declarative audit Action vocabulary is the `usermgmt.AuditAction*` vocabulary (S42b).** The invented `change_email`/`enable_totp`-style verbs are gone; every audited event now records the legacy action constant, and the three auth-audit events legacy covers (`LoginSucceeded`, `LoginFailed` with its bounded reason class as `Detail`, `RegistrationClosed`) are folded too. The two external-account events keep their past-tense labels (legacy does not audit them; pinned as declarative-only constants).
- **Declarative audit entries carry the actor (S42c).** `AuditEntryView` gains `ActorID` (self-describing `kind:raw` wire form) and `Detail` fields, populated from the journaled record's metadata. Records written by an enriching writer against a shared store (the usermgmt service path wires `event.ActorEnricher`) replay through the declarative projections with "who did it" intact. Known limit, documented: the declarative dispatch path itself attaches no actors until `system.Execute` propagates context (upstream v5 ask).

### Added

- **`RecordCredentialUse` is registered in `DomainConfig` (21 -> 22 commands).** The usermgmt v4.15.0 sign-counter persistence shipped the command, the decide logic, and the `updateCredentialUsed` fold — but this module's command table never registered a handler, so `system.New()` consumers could not record assertion state and the declarative `UserView` kept the registration-time signature counter forever (clone detection dead on the system path). Found by the Lane-D R02 proof test (`declarative_credential_test.go`), which now pins the SignCount + UP/UV/backup lift end-to-end. Requires usermgmt v4.16.0+ (`DecideRecordCredentialUse`).
- **`EventTypeDecoder` maps the three identity-model v4.13.0 auth audit events** (`LoginSucceeded`, `LoginFailed`, `RegistrationClosed`) so `system.New()` projection hosts decode them for metaengine fold handlers. Registration count 21 -> 24.

## [v4.12.4] - 2026-10-11

### Changed

- **Test train migrated to `systemscenario/v4` (2026-10-09/10):** the full user-train test suite now runs through the published scenario harness (resolved from the proxy — the go.mod filesystem replace that made the module un-hermetic is gone). The M22/M23 receipts above are retroactive notes for work that shipped inside v4.12.3; this tag adds the migration plus the 2026-10-11 dependency/floor rides (go-retry v0.8.0, httputil v1.4.2, identity-model v4.12.2, root v4.14.x, 1.27.2 floor).

### Added

- **Deployment presets — the three common topologies as one-liners (M23):** `RecommendedMemoryDeployment()` (dev/test), `RecommendedSQLiteDeployment(dsn)` (single WAL file, every role), and `RecommendedSplitSQLiteDeployment(eventsDSN, projectionsDSN)` (journal and projections on separate files — the production shape where replays never contend with the write path). Each returns a plain `system.DeploymentConfig` to inspect or tweak; SQLite presets set `journal_mode=wal`. The module gets a README (declarative-first quick start, preset table, projection knobs, legacy note), the package doc points at `examples/system-demo/` and the presets, a godoc `ExampleDomainConfig` pins the one-call wiring, and the leveraging-system-metaengine guide's three hand-rolled DeploymentConfig snippets dedupe onto the presets. The memory preset is live-proven — `setupDeclarativeSystem` in the test suite now boots through it.

- **Durable checkpoints + host tuning on the declarative path — `DomainConfig` grows options (M22):** `DomainConfig(opts ...DomainOption)` now accepts `WithCheckpointStore` (becomes `system.DomainConfig.CheckpointStore` — left nil, system.New's engine-backed ADR-0142 default applies), `WithDeadLetterStore` (replaces the in-memory DLQ default), and `WithHostOptions(...)` (projectionhost options appended after systemadapter's curated defaults — memory DLQ threshold 10, 3 restarts, capped backoff, batch 256, the same tuning the legacy ProjectionLayer ships; consumer per-field options win). `DomainOption` and `ProjectionLayerOption` are now the same underlying option type, so the checkpoint/dead-letter vocabulary works at both call sites unchanged. Pinned by `TestDomainConfig_DefaultsAndOverrides` and `TestDeclarative_DurableCheckpointSurvivesRestart` — the restart proof runs a file-backed SQLite journal through two `system.New` boots with one shared checkpoint store and asserts the second boot resumes at exactly the saved positions. Guide § Custom checkpoint / dead-letter stores rewritten accordingly, including the durable-checkpoint + fresh-in-memory-read-model semantics (no replay = stays empty; pair with durable read models or rebuild). Backward compatible: the no-option `DomainConfig()` call is unchanged.

# [v4.11.0] - 2026-09-20

First published tag, cut in lockstep with the cqrs-htmx v4.11.0 family train (all sibling modules v4.11.0, go-cqrs-lite aligned to the 2026-09-19/20 release wave).

### Added

- **Bridge from cqrs-htmx's identity domain into go-cqrs-lite's `system.New()` composition root and `metaengine` storage planner:** `DomainConfig()` pre-wires all 4 deciders + 20 commands + the 21-event TypeDecoder; `EventTypeDecoder()` maps event types to payload structs for `metaengine/projectionadapter`; `NewProjectionLayer(sys)` builds usermgmt read models, Casbin authz, and the audit log on the system's event store + bus, with `WithCheckpointStore`/`WithDeadLetterStore` options. Typed query helpers (`FindTenantByID`, `FindUserByEmail`, bot/membership lookups, ...) run over `metaengine` views. Declarative-projection declarations (`DeclarativeProjections()`) cover the `system.New` projection route. Guide: `docs/guides/leveraging-system-metaengine.md`; runnable proof: `examples/system-demo/`.

### Changed

- **Dependency alignment:** requires bumped to the published go-cqrs-lite maxima (notably `metaengine/projectionadapter/v4 v4.5.0`, which carries `OccurredAt` on `EventWithID`, and `metaengine/v4 v4.14.0` with the Reset API) — the long-standing local sibling `replace` directives are gone and the module now builds hermetically (`GOWORK=off`) from published tags alone.
