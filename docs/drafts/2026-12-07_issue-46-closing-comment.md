Fixed on master. `Service.MergeUsers(ctx, survivor, losers, reason)` adopts the losers' credentials (deduped by credential id), external accounts, TOTP secret and `EmailVerified`; memberships move through `AddMember`/`RemoveMember` (union per tenant, highest role wins); bots re-point to the survivor, the losers' sessions are revoked. A loser account another live user already holds is the typed conflict `usermgmt.merge_users.external_account_conflict`, and its context names both rows. `UserMerged` lands on the survivor and a `UserMergedInto` tombstone on each loser; `FindByEmail`/`FindByExternalAccount` resolve a merged id to the survivor.

Panel: `GET /users/duplicates`, `POST /users/{id}/merge` with a survivor picker, and the submitted reason is journaled.

Tests: `TestService_MergeUsers_Issue46NineRowsOneHuman`, `TestService_MergeUsers_ExternalAccountConflictNamesBothRows`, `TestService_MergeUsers_JournalCarriesExactlyOneUserMerged` (`usermgmt`); `TestUserMergeRoute_MergesAndRedirects`, `TestUserMergeRoute_JournalsTheSubmittedReason` (`adminui`).

```
go test ./usermgmt/ -run 'TestOAuth2RoleMapper|TestService_MergeUsers|TestService_MergeTenants' -count=1
ok  	github.com/larsartmann/cqrs-htmx/usermgmt/v4	1.162s
go test ./adminui/ -count=1
ok  	github.com/larsartmann/cqrs-htmx/adminui/v4	11.011s
```

The eight extra rows on history.home.lan are an operator step in that panel once the deployment runs the new tags.

Unreleased until the identity-merge train tags identity-model, usermgmt and adminui.
