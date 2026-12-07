# usermgmt — Event-Sourced User Management for cqrs-htmx

## Description

Passwordless, event-sourced user management with WebAuthn/Passkey authentication,
RBAC authorization via Casbin, and opt-in event signing/encryption.

## Installation

```bash
go get github.com/larsartmann/cqrs-htmx/usermgmt/v4
```

## ServiceConfig

Everything is optional; the zero value gives the documented defaults.

| Field                                            | Type                                     | Default                      | Meaning                                                                         |
| ------------------------------------------------ | ---------------------------------------- | ---------------------------- | ------------------------------------------------------------------------------- |
| `EventStore` / `EventBus`                        | `event.Store` / `event.Bus`              | in-memory / watermill        | Event persistence and pub/sub backends                                          |
| `Authz`                                          | `*Authz`                                 | default policies             | Authorization engine                                                            |
| `SessionStore` / `SessionTTL`                    | `SessionStore` / `time.Duration`         | in-memory / 24h              | Session persistence and time-to-live                                            |
| `Logger`                                         | `*slog.Logger`                           | `slog.Default()`             | Structured auth event logging                                                   |
| `Lockout`                                        | `LockoutStore`                           | none                         | Account lockout after repeated login failures (implement it for multi-instance) |
| `WebAuthn`                                       | `WebAuthnProvider`                       | none                         | Passkey authentication; import `usermgmt/webauthn`                              |
| `TOTP`                                           | `TOTPProvider`                           | none                         | TOTP multi-factor; import `usermgmt/totp`                                       |
| `OAuth2`                                         | `OAuth2Provider`                         | none                         | External OIDC login; import `usermgmt/oauth2`                                   |
| `AuditLog`                                       | `*AuditLog`                              | none                         | Compliance projection recording all user events                                 |
| `EmailVerification`                              | `*EmailVerificationConfig`               | none                         | Enables the email verification flow                                             |
| `WebAuthnSessionStore` / `WebAuthnSessionTTL`    | `WebAuthnSessionStore` / `time.Duration` | in-memory / 5m               | In-flight WebAuthn challenge sessions                                           |
| `VerificationTokenStore`                         | `VerificationTokenStore`                 | in-memory                    | Email-verification token store                                                  |
| `PendingTOTPStore` / `TOTPPendingSecretTTL`      | `PendingTOTPStore` / `time.Duration`     | in-memory / 5m               | In-flight TOTP setup secrets                                                    |
| `OAuth2StateStore` / `OAuth2StateTTL`            | `OAuth2StateStore` / `time.Duration`     | in-memory / 10m              | OAuth2 PKCE state tokens                                                        |
| `ReadModelDB` / `ReadModelDialect`               | `*sql.DB` / `string`                     | nil (in-memory) / `"sqlite"` | SQL-backed read models; dialect `"sqlite"`, `"postgres"`/`"pgx"`, or `"mysql"`  |
| `UserViewCache`                                  | `*ViewCacheConfig`                       | nil (SQL reads)              | Write-through cache fronting the SQL user read model (requires `ReadModelDB`)   |
| `SecurityHooks` (embedded)                       | `SecurityHooks`                          | nil (unsigned/plaintext)     | Event signing + encryption — see the section above                              |
| `CheckpointStore`                                | `event.CheckpointStore`                  | nil (full replay)            | Checkpoint-based projection replay across restarts                              |
| `OnProjectionFailed`                             | `func(projectionName, lastError string)` | nil (logs only)              | Alerting hook when a projection exhausts restarts                               |
| `ProjectionHostOptions`                          | `[]projectionhost.HostOption`            | nil                          | Extra projection-host options, applied last-wins (e.g. `WithCheckpointEvery`)   |
| `SnapshotConfig` (embedded)                      | `SnapshotConfig`                         | nil (full replay)            | Aggregate snapshotting for high-event-volume aggregates                         |
| `CommandMiddleware`                              | `[]command.Middleware`                   | nil                          | Middleware on the internal command dispatcher (inside the audit chain)          |
| `IdempotencyStore` / `DisableCommandIdempotency` | `idempotency.Store` / `bool`             | nil (in-memory) / `false`    | Command replay dedupe; share a store across instances                           |
| `CommandLifecycle`                               | `*commandlifecycle.Recorder`             | nil (lifecycle-silent)       | Durable retry/dead-letter events for every dispatched command                   |
| `TokenPepper`                                    | `TokenPepper`                            | nil (bots fail)              | Server-side secret for bot token hashing                                        |
| `UniqueTenantNames`                              | `bool`                                   | `false`                      | Refuse duplicate tenant names instead of surfacing them for merging             |
| `DrainTimeout`                                   | `time.Duration`                          | 30s                          | Startup projection-drain budget (ignored with `AsyncStartup`)                   |
| `AsyncStartup`                                   | `bool`                                   | `false`                      | Return before the journal drain; gate reads on a readiness check                |
| `MaxUsers`                                       | `int`                                    | 0 (unlimited)                | Registration cap; beyond it registration answers `ErrRegistrationClosed`        |

HTTP-layer knobs (per-group rate limiters, cookie `Secure`/`SessionMaxAge`,
handler `Timeout`, OAuth2 redirect URLs, import/export authorizer) live in
`HandlerConfig` — see `go doc github.com/larsartmann/cqrs-htmx/usermgmt/v4.HandlerConfig`.

### Letting the IdP decide roles (`OAuth2RoleMapper`)

An OAuth2 login authenticates a user. `ServiceConfig.OAuth2RoleMapper` lets it authorize one: the hook derives the user's global (`*`) roles from the identity provider's claims. It is opt-in; nil keeps the fixed first-login roles (`viewer`, `user`).

```go
svc, err := usermgmt.NewService(usermgmt.ServiceConfig{
	OAuth2:       provider,
	OAuth2RoleMapper: func(_ context.Context, claims map[string]any) ([]usermgmt.Role, error) {
		groups, _ := claims["groups"].([]any)
		for _, group := range groups {
			if group == "admins" {
				return []usermgmt.Role{usermgmt.RoleAdmin, usermgmt.RoleUser}, nil
			}
		}

		return []usermgmt.Role{usermgmt.RoleViewer, usermgmt.RoleUser}, nil
	},
})
```

The contract:

- **Every login, not only the first.** The result replaces the roles an earlier mapping granted, so a user removed from the IdP's admin group loses `admin` on the next login. An empty result leaves a plain user. Tenant memberships are never touched.
- **The claims are the IdP's statement.** They come from the verified ID token or the TLS-fetched UserInfo response; nothing the client submits reaches the hook. Map from the `email` claim only when `email_verified` is true: an IdP may echo an unverified address the user typed.
- **An error fails closed.** The roles stay as they were and the login still succeeds.
- **`setup` consumers** pass the same hook as `setup.Config.OAuth2RoleMapper`; `setup.Config.AdminAuthorizer` then sees a user whose roles reflect the IdP.

Pinned by the `TestOAuth2RoleMapper_*` tests in `service_oauth2_rolemapper_test.go` (group grant, demotion on re-login, mapper error, no mapper).

## Event Signing & Encryption (Opt-in)

Signing and encryption are **zero-dependency by default** — consumers who don't
need crypto pull nothing extra. To enable, import `go-cqrs-lite/signing/v4` and/or
`go-cqrs-lite/encryption/v4` and wire them via `ServiceConfig`:

### Encryption-at-rest + bus-level signing (recommended)

```go
import (
    "github.com/larsartmann/go-cqrs-lite/encryption/v4"
    "github.com/larsartmann/go-cqrs-lite/signing/v4"
)

signer, _ := signing.NewHMAC(signingKey)       // 32+ bytes
cipher, _ := encryption.NewAES256GCM(encKey)   // exactly 32 bytes

svc, _ := usermgmt.NewService(usermgmt.ServiceConfig{
    StoreWrapper: func(s event.Store) (event.Store, error) {
        return encryption.NewEncryptedStore(s, cipher)
    },
    PublishMiddleware: []event.PublishMiddleware{signing.SignMiddleware(signer)},
    HandlerMiddleware: []event.Middleware{signing.RequireSignatureMiddleware(signer)},
})
```

### Asymmetric signing (Ed25519)

```go
pubKey, privKey, _ := signing.GenerateEd25519KeyPair()
signer, _ := signing.NewEd25519(privKey)
verifier, _ := signing.NewEd25519Verifier(pubKey)

svc, _ := usermgmt.NewService(usermgmt.ServiceConfig{
    PublishMiddleware: []event.PublishMiddleware{signing.SignMiddleware(signer)},
    HandlerMiddleware: []event.Middleware{signing.RequireSignatureMiddleware(verifier)},
})
```

See `docs/adr/0011-event-signing-encryption.md` for the full decision record.

## HTTP route posture

`AuthHandler.RegisterRoutes` (and the `Register*Routes` variants) enforce the
auth posture themselves — no external middleware required:

- **Public:** `POST /auth/register` (sets the session cookie), the WebAuthn
  _login_ ceremonies, `POST /auth/email/verify` (token is the credential),
  OAuth2 begin/callback, and logout.
- **Owner-session-gated:** the WebAuthn _enrollment_ ceremonies answer 401
  without a session and 403 when the target `user_id` is not the session user.
- **Session-required, self-wrapped:** `/auth/me`, credentials, TOTP,
  email-verify/send, import/export, and OAuth2 unlink run behind an enrich-only
  session pass — reachable with a valid cookie even on a bare mount, 401
  without one.

Full route table: the `RegisterRoutes` godoc and the root README. Decision
record: `docs/adr/0055-owner-session-gated-credential-ceremonies.md`.

### Gating your own routes behind a session

The exported gates live in `setup`, not here: `setup.RequireSession` (401, the
JSON/API convention) and `setup.RequireSessionRedirect(loginURL)` (303, the HTML
convention), each mounted after the session middleware. That is their decided
home (2026-11-28): usermgmt does not re-export them, because a second copy would
be a split brain, a cross-package alias is a dated bridge at best
(`docs/adr/0062-direct-imports-only.md`), and `setup` builds on usermgmt, never
the reverse. A consumer that mounts usermgmt without `setup` already holds every
part the gates are made of: `UserFromContext` is exported, so the gate is three
lines,

```go
package yourapp

import (
	"net/http"

	"github.com/larsartmann/cqrs-htmx/usermgmt/v4"
)

func requireSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := usermgmt.UserFromContext(r.Context()); !ok {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}
```

mounted after `NewSessionMiddleware`, which enriches the context and never
blocks.

## Projection readiness (health checks)

`*Service` implements `ProjectionStatuses()` — the worker state of every
registered projection (`idle`, `running`, `backoff`, `draining`, `live`,
`stopped`, `failed`). Wire it into a readiness endpoint so a projection
still replaying its journal, or one that exhausted its restart budget,
fails the probe instead of quietly serving a degraded read model:

```go
mux.Handle("GET /readyz", cqrshtmx.ReadinessHandler(
	cqrshtmx.ProjectionReadinessCheck(svc),
))
```

`ServiceConfig.OnProjectionFailed` is the log-side twin: the func is
called when a worker exhausts its restart budget. Neither is a
constructor error by design — startup drain failures surface through
`ProjectionStatuses()` and this hook, never from `NewService`.

## Published language (33 events / 27 commands)

The identity domain's events (`identity-model` constants; `DefaultEventCatalog()`
serves every schema — see `docs/guides/event-catalog-guide.md`):

| Aggregate       | Events                                                                                                                                                                                                   |
| --------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| User            | `UserRegistered`, `RolesUpdated`, `EmailChanged`, `DisplayNameChanged`, `UserDeleted`, `EmailVerified`, `TOTPEnabled`, `TOTPDisabled`, `ExternalAccountLinked`, `ExternalAccountUnlinked`                |
| User credential | `CredentialAdded`, `CredentialRemoved`, **`CredentialUsed`** (assertion state after each login: signature counter + UP/UV/backup flags — the clone-detection high-water mark, identity-model v4.14.0+)   |
| Auth audit      | `LoginSucceeded`, `LoginFailed`, `RegistrationClosed`, `SessionStarted`, `SessionEnded` (own Auth-typed streams, best-effort append — the session pair closes the impersonation-forensics gap, ADR 0060) |
| Membership      | `MemberAdded`, `MemberRolesChanged`, `MemberRemoved`                                                                                                                                                     |
| User merge      | **`UserMerged`** (survivor side: adopted assets + recorded losers), **`UserMergedInto`** (loser tombstone, terminal) — the #46 identity-merge vocabulary                                                 |
| Tenant          | `TenantCreated`, `TenantSuspended`, `TenantReactivated`, `TenantDeleted`, **`TenantRenamed`**, **`TenantMerged`**, **`TenantMergedInto`** (the #47 rename/merge vocabulary)                              |
| Bot             | `BotRegistered`, `BotDeleted`, **`BotTransferred`** (owner moves, ID + token hash unchanged)                                                                                                             |

Commands (27): `RegisterUser`, `ChangeEmail`, `ChangeDisplayName`, `DeleteUser`,
`AddCredential`, `RemoveCredential`, `RecordCredentialUse`, `VerifyEmail`,
`EnableTOTP`, `DisableTOTP`, `LinkExternalAccount`, `UnlinkExternalAccount`,
`AddMember`, `UpdateMemberRoles`, `RemoveMember`, `CreateTenant`,
`SuspendTenant`, `ReactivateTenant`, `DeleteTenant`, `RegisterBot`, `DeleteBot`,
plus the merge vocabulary: `MergeUsers`, `MergeUserInto`, `RenameTenant`,
`MergeTenants`, `MergeTenantInto`, `TransferBot`.
All 27 are registered both on the usermgmt dispatcher and in
`systemadapter.DomainConfig()` for `system.New()` consumers.

The service layer orchestrates the merges: `Service.MergeUsers` (validation,
typed rejections, external-account conflict check, atomic adoption, membership
role-union, bot transfer, session revocation, loser tombstones last —
resumable and idempotent) and `Service.RenameTenant`/`MergeTenants`
(the tenant twins), with `Service.DuplicateUsers`/`DuplicateTenants` feeding
the admin panel's duplicates pages and `ServiceConfig.UniqueTenantNames`
as the opt-in creation guard.

**Composition (ADR-0038, unreleased until the next tag).** `Service` embeds the focused
`BotService` and `TenantService` by value. Every method they declare is promoted, so
`svc.RegisterBot(...)` is unchanged and `svc.TenantService.MergeTenants(...)` names the
owner of the aggregate. The split follows the aggregate: a method lives on the sub-service
that owns its read model and repository, and `*Service` keeps the shared infrastructure.
A new bot or tenant method goes on its sub-service, never back on `*Service`.

## Consuming domain events

There is no callback API — the legacy `EventHandler` was removed. Consumers
subscribe to the service's event bus directly (imports:
`github.com/larsartmann/go-cqrs-lite/event/v4` as `event`,
`github.com/larsartmann/cqrs-htmx/identity-model/v4` as `identitymodel`):

```go
svc, _ := usermgmt.NewService(usermgmt.ServiceConfig{ /* ... */ })
defer svc.Close()

_ = svc.EventBus().Subscribe(identitymodel.EventCredentialUsed,
    func(_ context.Context, evt event.Event) error {
        var p identitymodel.CredentialUsedPayload
        _ = json.Unmarshal(evt.Payload(), &p) // SignCount, UserPresent, UserVerified...
        return nil
    })

// or receive every identity event:
_ = svc.EventBus().SubscribeAll(func(_ context.Context, evt event.Event) error {
    logger.Info("identity event", "type", evt.Type(), "stream", evt.StreamID())
    return nil
})
```

- **Where events come from:** every dispatched command appends its events to
  the journal and publishes them on the bus (`Service.EventBus()`; bring your
  own via `ServiceConfig.EventBus`, default is watermill-backed). Handler
  ordering across subscribers is not guaranteed — treat handlers as
  projections, not orchestrations.
- **Payload types:** every event's payload struct is re-exported from this
  package (`usermgmt.CredentialUsedPayload`, `usermgmt.UserDeletedPayload`, …)
  and aliased 1:1 to `identity-model`, the domain source of truth. The full
  schema set is served by `DefaultEventCatalog()`.
- **Replay instead of live-only:** for rebuildable state prefer projecting
  from the journal (`Service.Journal()`, or the declarative
  `systemadapter` path) — the bus is at-least-once and in-memory by default;
  the journal is the durable record.
- **Relationship to the audit trail:** the built-in audit log is itself a
  projection of these events (see `Service.AuditLog()`); you are consuming
  the same published language it folds. Auth-audit events (`LoginSucceeded`,
  `LoginFailed`, `RegistrationClosed`) ride their own Auth-typed streams and
  are appended best-effort. The full actor/causation/correlation model —
  auto-wired by `NewService` onto every dispatch — is the
  [actor-and-audit-trail guide](../docs/guides/actor-and-audit-trail.md).
- **Bounded audit window:** the in-memory audit log retains the most recent
  `DefaultAuditLogLimit` (10,000) entries and evicts the oldest as new events
  arrive, so a long-running service cannot grow the slice for the lifetime of
  the process; `NewAuditLogWithLimit(n)` sizes the window and `Dropped()`
  counts the evictions. The projection is a bounded recent-window; the journal
  (and the Auth-typed audit streams) is the durable record.

## Development

```bash
# Build the project
nix run .#build

# Run tests
nix run .#test

# Run linter
nix run .#lint
```

## License

See [LICENSE](LICENSE) file for details.
