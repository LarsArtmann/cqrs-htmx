# [cqrs-htmx/usermgmt] Batched tenant membership counts — the admin tenants surface is N+1 today

Target: LarsArtmann/cqrs-htmx, module `usermgmt/v4` (tenants API surface;
D2-gated per docs/planning/2026-11-14_08-45_SUPERB-adminui-tenant-user-
management-next-wave-pareto-plan.md §7 D2 and TODO_LIST.md:108 (h)(2);
filing owner-gated).

## Evidence

The adminui tenants/directory surfaces resolve member counts one query per
tenant:

- `adminui/handler_members_directory.go:132-139` — `directoryRows`
  "resolves every tenant's memberships into display rows ... per-tenant over
  one `AllTenants()` pass — one `TenantMembers` query per tenant" (the code
  comment itself notes the upstream ask).
- `adminui/handler_tenants.go:68-86` — `tenantMemberCounts` "resolves one
  member-count read per tenant"; `countTenantMembers` is
  `len(svc.TenantMembers(ctx, tenantID))`.
- The API has no batched form: `usermgmt/service_tenant.go:166-172` exposes
  `AllTenants()` and per-tenant `TenantMembers(ctx, id)` only
  (`rg 'MemberCounts|CountsForTenants|BatchMember' usermgmt/` → zero hits).

Consumer receipt: `adminui/render_cache_test.go:274
TestTenantMemberCounts_BoundedToScope` and `adminui/tenant_ux_test.go:79
TestTenantsIndex_SearchAndMemberCounts` exercise the per-tenant loop; a
directory render costs tenants × membership reads for counts the store could
answer in one aggregate query.

## Ask

Add a batched count read to the tenant service — proposed shape:
`TenantMemberCounts(ctx context.Context, tenantIDs []identitymodel.TenantID)
(map[identitymodel.TenantID]int, error)` — counts only (not membership rows)
so one aggregate query can serve it; unknown-tenant key handling is the
owner's call. Consumers (`directoryRows`, `tenantMemberCounts`) drop to one
call per render regardless of tenant count.

## Repro

`go test ./adminui -run 'TestTenantsIndex_SearchAndMemberCounts|TestTenantMemberCounts_BoundedToScope'`
passes today against the per-tenant loop; instrument `TenantMembers` or read
adminui/handler_members_directory.go:136-141 to see one call per tenant.

## Non-goals

No change to `TenantMembers` semantics; no adminui-side caching layer (the
count belongs to the store); the sibling asks (bot listing, tenant rename,
session listing/revocation, tenant-attributed audit entries — TODO 108(h)
items 1/3/4/5) ride the same D2 gate as separate filings.

## Verification done (verify-before-filing, 2026-12-04, read-only)

- `gh issue list -R LarsArtmann/cqrs-htmx --state all --search 'batched membership counts TenantMembers'` → none.
- `gh pr list -R LarsArtmann/cqrs-htmx --state all --search 'membership counts'` → closest: PR #48 OPEN (UserDeleted→RemoveMember cascade — unrelated count API).
