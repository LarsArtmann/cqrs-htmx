Fixed on master. `Service.RenameTenant` and `Service.MergeTenants` exist; `TenantRenamed`, `TenantMerged` and `TenantMergedInto` are published through the event catalog; memberships move through `AddMember`/`RemoveMember` (union per actor, highest role wins); names are unique per normalized name behind the tenant service's switch. The recreate rule is decided in the decider: a plain tombstone can be recreated, a merged-away tenant ID is terminal.

Panel: the duplicates report, the rename form, the merge action on the tenant detail page, and a create form that names the existing tenant on a collision instead of the bare `usermgmt.tenant.already_exists`.

Tests: `TestService_MergeTenants_Issue47Scenario`, `TestService_RenameTenant`, `TestService_UniqueTenantNames` (`usermgmt/service_tenant_merge_test.go`); `TestTenantDetail_MergeActionMovesTheRoster`, `TestTenantMergeAndRenameRoutes`, `TestActionErrorMessage_TenantNameExistsNamesTheTenant` (`adminui`).

```
go test ./usermgmt/ -run 'TestService_MergeTenants|TestService_RenameTenant|TestService_UniqueTenantNames' -count=1
ok  	github.com/larsartmann/cqrs-htmx/usermgmt/v4	1.162s
go test ./adminui/ -count=1
ok  	github.com/larsartmann/cqrs-htmx/adminui/v4	11.011s
```

Unreleased until the identity-merge train tags identity-model, usermgmt and adminui.
