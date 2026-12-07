Fixed on master. `ServiceConfig.OAuth2RoleMapper func(ctx, claims map[string]any) ([]Role, error)`: nil by default (today's `viewer` + `user`), applied on every login in the global domain, its result replaces an earlier mapping, an error leaves the roles untouched and the login still succeeds. `setup.Config.OAuth2RoleMapper` forwards it, so the role-based `AdminAuthorizer` admits what the IdP marked and a setup consumer needs no custom authorizer. Trust rule in the `OAuth2RoleMapper` doc comment (`usermgmt/service_oauth2_extracted.go`): verified ID token or TLS-fetched UserInfo only, `email_verified` gates e-mail-keyed mapping.

Tests: the `TestOAuth2RoleMapper_*` table in `usermgmt/service_oauth2_rolemapper_test.go` (groups grant admin, demotion when the group disappears, mapper error, unknown role, no event on an unchanged mapping, tenant memberships untouched). Docs: `usermgmt/README.md`, the `OAuth2RoleMapper` row in `setup/README.md`.

End to end through the bundle: `TestOAuth2RoleMapper_AdminAuthorizerSeesIdpRoles` (`setup/oauth2_rolemapper_admin_test.go`), with the mapper `GET /admin/` answers 200, without it 403.

```
go test ./setup/ -run TestOAuth2RoleMapper_AdminAuthorizerSeesIdpRoles -count=1 -v
--- PASS: TestOAuth2RoleMapper_AdminAuthorizerSeesIdpRoles (0.00s)
ok  	github.com/larsartmann/cqrs-htmx/setup/v4	0.097s
go test ./usermgmt/ -run TestOAuth2RoleMapper -count=1
ok  	github.com/larsartmann/cqrs-htmx/usermgmt/v4	0.389s
```

Unreleased until the identity-merge train tags identity-model, usermgmt and setup.
