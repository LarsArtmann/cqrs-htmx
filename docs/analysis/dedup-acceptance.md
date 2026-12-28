# Dedup Acceptance Log

Accepted clone groups from `art-dupl --type-aware` that are intentional
boilerplate, not harmful duplication. Each entry lists the clone group
location and a one-line reason for accepting it.

The current state at `-t 5` (the default meaningful threshold) is **0 clone
groups**; at `-t 3` only the accepted groups below remain; `-t 1` lists only
short, idiomatic fragments.

## Context-with-cancel boilerplate

- `usermgmt/http.go:219,256`, `usermgmt/oauth2_http.go:29,57,85`,
  `usermgmt/verification_totp_http.go:118` — `ctx, cancel := h.withTimeout(r); defer cancel()`
- `ws_dispatch.go:122,174` — `ctx, cancel := a.timeoutCtx(ctx, nil); defer cancel()`
- `usermgmt/lockout.go:96,112` — `normalized, unlock := l.normalizeAndLock(email); defer unlock()`

**Reason:** `defer cancel()` must execute in the caller's scope. Extracting
into a helper would change the defer lifetime. This is idiomatic Go
resource-cleanup boilerplate, not semantic duplication.

## Generic zero-value returns

- `decoder.go:36,109` — `var out T` in `decodeJSONBody[T]` and `decodeFormBody[T]`

**Reason:** Go generics require each generic function to declare its own zero
`T` for the failure path. Language constraint, not duplication.

## Path-value destructuring in dashboardui detail handlers

- `dashboardui/handlers_aggregates.go:36-41`, `dashboardui/handlers_timetravel.go:64-69` —
  `streamType, streamID := streamPathValues(r)`

**Reason:** Two detail-page handlers consume the same shared helper. The
two-call-site destructuring is the natural result of two consumers needing the
same two-segment path; `streamPathValues` itself is already factored.

## Guard clauses

- `usermgmt/credential_http.go:95`, `usermgmt/oauth2_http.go:76` — extended guard
  with path-value validation
- `usermgmt/verification_totp_http.go:97,130` — guard + defer cancel

**Reason:** Each guard runs a different preflight (`requireUser` vs
`currentUser` vs `authContext`) and writes a different error message. The
`if !ok { return }` wrapper is the minimal caller-side boilerplate; further
extraction would require a handler-shaped helper per call site with no shared
code inside.

## HTTP header setting with different values

- `adminui/render.go:16` — `Content-Type: text/html`, `Cache-Control: no-store`
- `event_catalog_handler.go:73` — `Content-Type: application/json`, `Cache-Control: immutable`

**Reason:** Completely different content types and cache policies across
different modules. The two-line header set is too small to abstract
meaningfully, and the values are intentionally unique.

## Basic error propagation in constructors (post-refactoring)

- `usermgmt/sql_readmodel.go:76,90` — `if err != nil { return nil, err }`
  in `buildSQLUserReadModel`
- `usermgmt/sql_readmodel_extra.go:46,60` — same in buildSQLMembershipReadModel
- `usermgmt/sql_readmodel_extra.go:139,153` — same in buildSQLTenantReadModel
- `usermgmt/sql_readmodel_extra.go:226,240` — same in buildSQLBotReadModel

**Reason:** After extracting `newViewStoreOrFail` (which absorbs the
WrapTransient error-wrapping) and per-aggregate `buildSQLXReadModel` (which
absorbs the SQLite/SQL pair), the remaining `if err != nil { return nil, err }`
is basic Go error propagation. Extracting further would require a generic
constructor with 7+ parameters for 3 lines of saved code.

## Guard-method call sites (post-refactoring)

- `dashboardui/handlers_dlq.go:43,63,82` — `if !d.requireProjectionHost/DeadLetterStore(w) { return }`
- `dashboardui/handlers_projections.go:60` — `if !d.requireProjectionHost(w) { return }`

**Reason:** These 3-line guard calls replaced the original 6-line inline
nil-check blocks. The duplication is now minimal (calling the same guard
method) and each handler has different logic after the guard.

## Setup file `_ = bundle.Close(); return nil, err` blocks

- `usermgmt/postgres_setup.go:56,62`, `usermgmt/sqlite_setup.go:58,64`

**Reason:** Both files carry `//go:build ignore` and are reference templates
consumers copy to wire their own SQL backend. The duplication is deliberate
to keep each file self-contained as a copy-and-customize starting point.
Production code is factored into `es_setup_core.go`.

## Refactors applied this session

- `dashboardui`: extracted `renderStreamIndex(title, basePath, render)` shared
  by `aggregatesIndexHandler`, `snapshotsIndexHandler`, `timeTravelIndexHandler`.
- `adminui`: extracted templ `stateBadge(cond, labelIf, kindIf, labelElse,
kindElse)` shared by `verifiedBadge` and `totpBadge`.
- `usermgmt`: extracted `buildSQLUserReadModel`, `buildSQLMembershipReadModel`,
  `buildSQLTenantReadModel`, `buildSQLBotReadModel` (each backing the
  SQLite/generic SQL constructor pair).
- `usermgmt`: extracted `Service.dispatchUserCommand(ctx, userID, build, kv...)`
  for the 5-line `aggIDFromUser` + `Dispatch` + `classifyDispatchError` boilerplate
  in `ChangeEmail`, `ChangeDisplayName`, `DeleteUser`, `AddCredential`,
  `RemoveCredential`.

## 404 error-page flow across the ready-made UIs

- `adminui/errorpage.go` `notFoundHandler`, `dashboardui/handler.go` `notFoundHandler` —
  `errorpage.NotFound404` render + no-store headers + HTMX-fragment-or-full-page branch

**Reason:** adminui and dashboardui are deliberately independent ready-made
UIs; the reusable 404 view already lives in templ-components (`errorpage`).
The remaining glue differs per module (templ `Layout` vs `renderErrorShell`
full-page fallback, content-type constant, link props). Unifying would couple
the two UIs' page shells through the root module for ~6 lines each.

## Cross-module idioms (below the abstraction threshold)

- `systemadapter/declarations.go` `rolesToStrings`, `usermgmt/webauthn/provider.go` `fromProtocolTransports` — 5-line `[]T` → `[]string` loops

**Reason:** Different modules (systemadapter vs usermgmt/webauthn) with
different element types and different nil semantics (`rolesToStrings(nil)`
returns an empty slice, `fromProtocolTransports(nil)` preserves nil). A
shared generic helper would need new cross-module dependency edges or public
API surface for an idiom Go developers write inline.

- `app.go` `MustNew`, `setup/setup.go` `MustNew` — `New` + `panic` wrapper

**Reason:** The same 6-line idiom in different modules over different types.
A shared generic `Must[T]` would add public API to two libraries to save
five lines each; `MustNew` is the idiomatic name consumers already know.

- `usermgmt/email_verification.go` `Consume`, `usermgmt/service_store_hatches_contract_test.go` `Consume` — mutex + map lookup + delete

**Reason:** Production token store (expiry + sentinel error) versus test
double (counting fake, different error type). The shared shape is the
mutex-guarded map idiom, not shared logic; coupling the test double to
production internals would defeat its purpose.

## Refactors applied 2026-09-22 (dedup-to-zero sweep, `-t 3`)

- `datastar`: extracted `newTestResponse` (recorder+Response fixture, 9
  sites) and `requireBodyContains` (SSE-body assertions, 9 sites across
  `response_test.go` + `coverage_test.go`).
- `systemadapter`: extracted `startDeclarativeSystem` (context + system boot
  - `t.Cleanup` close, 7 sites in `declarative_test.go`).
- `transport`: deleted `filtered_sse_spike_test.go` — the /sse posture spike
  it documented shipped in v4.12.0 as `WithSSEFilter`;
  `serve_test.go` `TestServeDomainEvents_FilteredLive`/`FilteredReplay` now
  prove the mechanism through the production API.
- `usermgmt`: extracted `createAndStoreSession` shared by
  `Service.createSession` and `OAuth2Service.createSession`.
- root/adminui/dashboardui: `htmxBoolField`/`htmxStringField` are nil-request
  safe, and both UI modules dropped their private `isHTMXRequest` copies in
  favor of `cqrshtmx.IsHTMXRequest` (dogfood; raw-header copies were flagged
  by past reviews).

## Verification

- 2026-09-22: `art-dupl --type-aware -t 5` → 0 clone groups; `-t 3` → 2
  accepted groups (generic zero-value returns, 404 error-page flow).
- `GOEXPERIMENT=jsonv2 go test ./... -count=1 -race` → all 7+ tested modules pass
  (root, openapi, usermgmt, dashboardui, adminui, webauthn, totp, oauth2).

## Refactors applied 2026-12-19 (two dedup waves, `-t 2`)

Wave 1 touched test helpers (record: `docs/status/2026-12-19_08-10_art-dupl-clone-triage-extraction-wave.md`).
Wave 2 extracted production twins; every helper below is unexported and
behavior-preserving (module suites green with `-race`, pinned lint at 0 issues).

- root: `App.resolveHandlerConfig` (app.go; the option fold every handler
  kind repeated), `writeStrings` (partial.go), the openapi clone family
  (`opBuilder.addResponse`, `marshalCanonObject`, `clonedSchema`,
  `cloneEntryMap`, `cloneHeaders`, `cloneHeader`, `cloneMediaType`), and
  `LoadScope` now derives its values and `String` from `htmx.LoadScope`
  instead of restating them.
- usermgmt: `mergePointers` (es_merge_pointers.go; the retired-stream and
  survivor-chain logic the user read model, the tenant read model and the SQL
  hydrate each carried), `payloadFieldsOf` (es_event_catalog.go; the payload
  reflection walk the three event families repeated).
- usermgmt/webauthn: `Provider.finishCeremony` (the registration and login
  finish twins).
- dashboardui: `auditJournal[T, C]` (handlers_audit.go; the command and query
  audit pages and exports over one cursor-typed seam; a zero cursor addresses
  the journal head by construction), `fateFromPayload[P]`
  (core/command_fates.go; the five fate builders keep only their field maps),
  `auditedDetail` (audit.templ; command and query detail pages).
- adminui handlers: `parseUserTenantPath`, `matchesSearch`, `renderHTML`.
- adminui templates: `compactTable`, `filterChipLink` (one chip type, the
  users and audit pages; `auditChip` deleted), `sortLink`, `roleEditorCell`,
  `mergeSurvivorFields` (three merge forms), `primaryLoadingSubmit`,
  `auditChangeMark`, `auditEmailCell`, `auditWhenCell`.
- adminui users list sort links (follow-through, 2026-12-28): `userSortOptions`
  (util.go; the value and label key of every ordering, read by the URL parser
  and by the links) and `userSortLinks` (users.templ; five hardcoded link rows
  became one loop over that table, and the "Sort" word plus the five labels
  speak through the label seam: new keys `label.sort.default`, `email`,
  `display_name`, `created`, `recent`).
- authztest: `GrantSuite.arrange` (verify, grant, prove the grant; the
  isolation and revocation proofs).
- setup tests: `mustNewBundle` (one per test package; 40 sites, plus
  `newBundleServer`, `newAuthSeamBundle`, `bundleForGateTest` now call it);
  `newLivenessBundleServer` deleted (a byte-level twin of `newBundleServer`).
- usermgmt tests (follow-through, 2026-12-28): `mustOAuth2Callback` (the callback
  half of the OAuth2 flow twins in `oauth2_http_test.go` and
  `session_audit_test.go`; wave 1 had extracted the begin half).

## Accepted at `-t 2` (2026-12-19)

- adminui and dashboardui page furniture: `@display.Table`, `@display.Card`,
  `@empty(...)`, `@display.PageHeader`, `@forms.Input`, `@display.Button`,
  `@htmx.CSRFToken`, the pager buttons (`adminui/components.templ`), stat
  cards, sort-link and chip call rows, single `<td>` cells. The same library
  component with per-page props; a wrapper would only move the props.
- adminui list search bars (`members_directory.templ`, `tenants.templ`): the
  route literals sit on `hx-get` attribute lines, where `check-adminui-surface`
  validates them; a parameterized component would take them off the gate's
  radar.
- adminui empty-note-or-table cards (`users.templ`, 4 sites): the copy and the
  padding differ per panel; three lines each.
- dashboardui POST forms (`dlq.templ`, `snapshots.templ`): one library
  component per form with a per-action label, confirm text and button kind.
- dashboardui `commandsIndexHandler`/`queriesIndexHandler` skeletons and the
  detail loaders: a generic handler needs about ten callbacks, more machinery
  than the mirrored lines save (the `//nolint:dupl` directives stay).
- Event-handler skeletons: `usermgmt/es_readmodel.go` and the tenant read
  model (decode, find the aggregate, mutate, stamp `UpdatedAt`),
  `sql_readmodel_extra.go` tombstone handlers (the shared part is already
  `deleteViewOnTombstone`). The user read model's six sites are a named
  follow-up in TODO_LIST.md: the stamp is a per-handler convention today.
- Constructor and manifest idioms: `app.go`/`setup/setup.go` `MustNew`,
  `setup/route_postures.go` (three declarative posture tables),
  `setup/config_validate.go` (table loops that append),
  `setup/run.go`/`run_appkit.go` (two server lifecycles over different
  servers), `setup/setup.go` and `usermgmt/es_setup.go` default-store
  fallbacks (cross-module), `usermgmt/es_setup.go` fail-fast cleanup chain.
- Filter and walk idioms across modules: the `out := make; for; append` loop
  (`adminui/audit_labels.go`, `handler_bulk.go`, `handler_tenants.go`,
  `usermgmt/es_bot_readmodel.go`, `es_membership_readmodel.go`,
  `es_tenant_decide.go`), the merge-chain walks (`service_merge.go`,
  `service_tenant_merge.go`), `identity-model`/`legalparty-model` accessor
  and ID idioms, `datastar`/`usermgmt/oauth2` option folds.
- `identity-model/authz_roles.go` `RolesForActor`/`ImplicitRolesForActor`: a
  helper would add more lines than the two statements it removes, and the
  three actor-to-user functions return deliberately different verdicts
  (nil, error, false).
- `usermgmt/service_oauth2_extracted.go` begin login: two protocol paths
  (nonce-capable and plain) that share only the error wrap.
- `adminui/accent_color.go` and `dashboardui/accent_color.go`: the CSS color
  literal validator is a byte-level twin in two modules. Accepted for this
  wave only because a shared home is a cross-module (or upstream) decision;
  it is the first TODO_LIST.md row below, since a bypass fixed in one copy
  stays open in the other.
- Test preamble: `t.Parallel()` plus a constructor call, create-fatal-defer
  over different resources (`usermgmt/service_infrastructure_accessors_test.go`,
  `sql_session_store_test.go`).

## Verification 2026-12-19 (wave 2)

- `art-dupl --sort total-tokens -t 2 --suggest-generics --type-aware`: shown
  groups 154 before the wave, 130 after (wave 1 had taken 160 to 154), 129
  groups and 305 clones after the sort-link follow-up.
- At the skill's canonical `-t 5`: 3 groups after the wave (accent-color
  twins, users sort links, SQL tombstone handlers), 2 after the follow-up.
  Both survivors are recorded under "Accepted": the twins wait on the
  TODO_LIST row, the tombstone handlers are accepted outright.
- `GOEXPERIMENT=jsonv2 go test ./... -count=1 -race` in root, usermgmt,
  usermgmt/webauthn, dashboardui, adminui, setup and authztest: all `ok`.
- golangci-lint 2.15.0 (the pinned devShell binary) in root, usermgmt,
  dashboardui, adminui and setup: 0 issues.
- Coverage thresholds: root 92.8 (90), usermgmt 83.2 (74), webauthn 91.7 (80),
  adminui 68.7 (67), dashboardui 74.7 (60), dashboardui/core 89.7 (80),
  setup 94.7 (80).
- Template extractions were proven byte-for-byte: 76 adminui captures (every
  GET surface as a page and as an HTMX fragment, in both panel modes, plus
  the two duplicates pages rendered from constructed clusters) and 4
  dashboardui audit pages, captured before and after and compared with ULIDs,
  timestamps and random element ids normalized. Two differences were reviewed
  and kept: a whitespace text node between two inline elements inside a flex
  container disappeared on the audit chip row and on the tenant merge form,
  which now match their sibling pages.
- After landing, `nix run .#check-modules` on the shared tree: 123 of 128 legs
  pass; the CSS class leg passed on a re-run after `dashboardui/assets/dashboard-tw.css`
  was rebuilt (it lacked one templ-components v1.30.0 class). The four red
  legs predate the wave: the root dependency budget (22 of 19), four upstream
  pins behind latest, and the agents-notes "uniform at v1.29.0" claim against
  the partial v1.30.0 sweep.
- The chromium battery on the landed tree
  (`nix run .#e2e-firefox -- --project=chromium`): 156 passed.
