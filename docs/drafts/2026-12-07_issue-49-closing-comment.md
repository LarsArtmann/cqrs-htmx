Fixed on master. `ServiceConfig.OAuth2RoleMapper func(ctx, claims map[string]any) ([]Role, error)`: nil by default (today's `viewer` + `user`), applied on every login in the global domain, its result replaces an earlier mapping, an error leaves the roles untouched and the login still succeeds. `setup.Config.OAuth2RoleMapper` forwards it (`resolveServiceConfig` in `setup/setup.go`), so the role-based `AdminAuthorizer` admits what the IdP marked and a setup consumer needs no custom authorizer. Trust rule in the `OAuth2RoleMapper` doc comment (`usermgmt/service_oauth2_extracted.go`): verified ID token or TLS-fetched UserInfo only, `email_verified` gates e-mail-keyed mapping.

Tests: the `TestOAuth2RoleMapper_*` table in `usermgmt/service_oauth2_rolemapper_test.go` (groups grant admin, demotion when the group disappears, mapper error, unknown role, no event on an unchanged mapping, tenant memberships untouched). Docs: `usermgmt/README.md`, the `OAuth2RoleMapper` row in `setup/README.md`.

```
go test ./usermgmt/ -run TestOAuth2RoleMapper -count=1
ok  	github.com/larsartmann/cqrs-htmx/usermgmt/v4	0.427s
```

Unreleased until the identity-merge train tags identity-model, usermgmt and setup.
