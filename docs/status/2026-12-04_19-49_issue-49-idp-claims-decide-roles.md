# Status 2026-12-04 19:49: Issue #49 (IdP claims decide usermgmt roles)

Scope of this report: the one session that implemented cqrs-htmx#49 ("oauth2: let a trusted IdP's claims decide usermgmt roles"), plus the two host incidents noticed during it. Nothing else was researched.

## Where it stands

The feature is implemented, tested and lint-clean in the four touched modules. Every file was already committed by the auto-commit daemon at report time (`git status` shows none of them dirty); no commit was made by hand.

| Layer | Change | State |
| ----- | ------ | ----- |
| `identity-model` | `OAuth2UserInfo.Claims map[string]any` (`json:"claims,omitempty"`) | done |
| `usermgmt/oauth2` | provider returns the full claim map (ID token for OIDC, UserInfo body for pure OAuth2) | done |
| `usermgmt` | `ServiceConfig.OAuth2RoleMapper`, reconcile on every login in the global `*` domain | done |
| `setup` | `Config.OAuth2RoleMapper` pass-through, rejected alongside an adopted `Service` | done |
| Docs | 4 CHANGELOGs, `usermgmt/README.md` section "IdP-decided roles" + trust rule, `setup/README.md` row | done |

## a) Fully done

- Claims travel from the provider to usermgmt on both paths (PKCE-only and nonce-bound): both converge in `completeLogin`, which reads `claims` from the user-info JSON.
- `OAuth2RoleMapper func(ctx context.Context, claims map[string]any) ([]Role, error)`, nil by default. With a nil mapper nothing runs and no event is written.
- Reconcile on every login through the durable membership commands: `AddMember`, `UpdateMemberRoles`, `RemoveMember` in domain `*`. Tenant memberships are never read or written.
- An unchanged mapping writes no event (role-set comparison against the membership read model).
- Failure postures, each logged and each with an `oauth_roles_unchanged` / `oauth_roles_applied` audit log line:
  - mapper error: roles untouched, login succeeds;
  - unknown role name: roles untouched, login succeeds;
  - failed grant command: login fails (no session with stale elevated roles).
- Tests (all passing, `go test -count=1`):
  - `usermgmt/service_oauth2_rolemapper_test.go`: 8 tests (groups grant admin; no mapper keeps today's roles; demotion on re-login; mapper error; unknown role; no event on unchanged mapping; tenant membership untouched; mapper receives provider claims).
  - `usermgmt/oauth2/provider_test.go`: 2 tests (OIDC carries nested claims; pure OAuth2 carries claims and invents none).
  - `setup/oauth2_role_mapper_test.go`: 3 tests (flattened field end to end incl. `HasAdminGrant`; rejected with adopted `Service`; nil keeps the default).
- Lint: `golangci-lint run ./...` reports 0 issues in `usermgmt`, `usermgmt/oauth2`, `identity-model`, `setup`.
- Doc gates run green: `check-skill-snippets`, `check-skill-claims`.

## b) Partially done

- **"setup.Config.AdminAuthorizer sees the result"**: proven indirectly. The setup test asserts the global admin grant the default authorizer reads (`HasAdminGrant`, `RolesForUser`). There is no test that drives a request through the mounted admin panel as an IdP-mapped admin.
- **Nonce-bound path**: covered structurally (same `completeLogin`) and by the provider test for `FinishLogin`, but there is no usermgmt-level test with a nonce-capable stub provider plus a mapper.
- **Trust rule "written down"**: in the usermgmt README and CHANGELOG only. No ADR (see d).

## c) Not started

- No update to the skill reference `.agents/skills/cqrs-htmx/references/usermgmt.md` (the file was being edited by another session, so I stayed out of it).
- No mention in `FEATURES.md`, `docs/DOMAIN_LANGUAGE.md` (a "Role Mapper" term would fit) or the root README.
- Not exercised: `nix run .#check-modules`, `check-route-postures`, `check-service-methods`, `nix fmt`, e2e. Only module-local tests and lint were run.
- Out of scope by the issue and not started: tenant mapping from claims, role refresh without re-login.
- The issue was not commented on or closed.

## d) What went wrong

- **Wrote an ADR, then deleted it.** I added ADR 0070 plus its INDEX row, remembered the docs corpus ratchet only afterwards, and removed both. Result: no ADR for a security-relevant decision, and churn. Should have decided the home of the trust rule before writing.
- **A wrong model, caught by a test.** My first reconcile kept a "plain-user floor" (`viewer`, `user`) in the `*` domain because I assumed the first-login roles live there. The unknown-role test returned `[]` and showed the registration roles sit in the user's own domain, not `*`. I dropped the floor. Cost: one rewrite of the function and three test expectations.
- **Sloppy test scaffolding.** I wrote placeholder helpers (`membershipEventCount`, `errUnused`, `fmt.Sprintf` no-op) into the test file before knowing how to count events, then patched them out over four rounds. Two `sed` line-number edits also hit the wrong lines. The file ended correct; the path was messy.
- **golines reflowed a line I never touched** in `provisionLinkedUser` (pushing it over the `funlen` limit). I restored the original one-line call. Lesson: format only the hunks I own in a shared file.
- **Ran the repo-root lint config first** (958 pre-existing findings) before switching to per-module lint.
- **Verified on a side cache.** The final verification used `GOCACHE=/tmp/go-build-cache` because the shared cache disk was full (see below). That is valid, but it is not the canonical `nix` path.

## Host incidents noticed (not caused by this work)

- `.git/config` had `core.bare = true`, file mtime 2026-12-04 18:08:52. Every `git` command in the shared tree failed with "must be run in a work tree". I set it back to `false`. I did not find what wrote it; worth watching, because it would also stall the auto-commit daemon.
- `/mnt/buildcache` was at 100% (0 bytes free) around 19:15, producing "no space left on device" and phantom `typecheck` lint failures. At report time it is 73% used, 57G free; something else freed it. I did not delete anything there.

## e) What we should improve

1. **Decide the ADR question properly.** Either add the ADR with the corpus baseline bump in the same commit, or state in the README that the README section is the record. Right now the trust rule has no decision record.
2. **A real admin-panel test for the mapper**: mount the setup bundle, log in as an IdP-mapped admin, assert the admin panel answers 200; drop the group, re-login, assert 403. That is the sentence the issue is really about.
3. **Nonce-path test with a mapper** (nonce-capable stub provider + nonce state store).
4. **Read-your-writes on the response.** `FinishOAuthLoginResponse.User` carries no roles, so a consumer cannot see the mapped roles from the response alone. Consider nothing (the authorizer reads the engine), or document it.
5. **Mapper signature.** It gets `claims` only. A mapper that wants the provider name or the normalized `OAuth2UserInfo` cannot have them; `claims["iss"]` / `claims["aud"]` are the workaround. Fine for now, worth a note in the doc comment.
6. **`email_verified` is the mapper's job.** The library cannot enforce "a mapping keyed on e-mail must be gated". A helper (for example `usermgmt.StringClaim(claims, "groups")` and a documented example that checks `email_verified`) would reduce the chance of a consumer getting it wrong.
7. **Skill reference**: add `OAuth2RoleMapper` to `references/usermgmt.md` once that file is quiet.
8. **Concurrency**: two logins of the same user running the mapper at once could both dispatch `AddMember`; the second gets a Conflict and the login fails. Narrow window, same user, two tabs. Worth either handling Conflict by retrying as an update, or a test that pins the behavior.
9. **SQL-backed read models**: `membershipReadModel` is the SQL wrapper when `ReadModelDB` is set. Not tested with the mapper.

## f) Next (ordered, most valuable first)

1. Add the admin-panel e2e-style test for the mapper (e2 above).
2. Resolve the ADR question (e1) in one commit with the baseline bump.
3. Nonce-path mapper test (e3).
4. Concurrent-login test for the `AddMember` Conflict window (e8); fix if it fails the login.
5. Mapper test under `ReadModelDB` (SQLite) (e9).
6. Handle Conflict from a concurrent `AddMember` by falling back to `UpdateMemberRoles`.
7. Run `nix run .#check-modules` and `nix fmt` scoped to the touched files.
8. Add `OAuth2RoleMapper` to the skill reference `references/usermgmt.md` (e7).
9. Add a "Role Mapper" row to `docs/DOMAIN_LANGUAGE.md`.
10. Add `FEATURES.md` row for IdP-decided roles.
11. Add a small claim-reading helper (string slice / string) next to the mapper type (e6).
12. Extend the `OAuth2RoleMapper` doc comment to name the provider-name and `email_verified` caveats (e5).
13. Comment on issue #49 with the landed behavior and the two decisions that differ from the issue text.
14. Add an example (`examples/setup-demo` or a new `oauth-roles-demo`) mapping `groups` to roles.
15. Release-train the four modules (identity-model, usermgmt/oauth2, usermgmt, setup) in dependency order; `setup` cannot see the mapper before the `usermgmt` tag exists.
6. 16. Check whether `check-readme-unreleased` / `check-features-claims` want an "unreleased" marker for the README snippet.
17. Investigate what set `core.bare = true` at 18:08 (a `git worktree` tool under disk-full is the likely class) and whether a guard belongs in `scripts/tools/land.sh`.
18. Record the buildcache-full incident in `docs/gotchas.md` if gotcha 12 does not already cover "phantom typecheck failures".
19. Tenant mapping from claims (the issue's named follow-up): same seam, `claims` to tenant memberships.
20. Role refresh without re-login (out of scope by the issue; a ROADMAP row).
21. Audit trail: decide whether `oauth_roles_applied` should become a journalled audit event (today it is a log line only).
22. Dashboards: surface IdP-mapped roles in the adminui user detail (source of the grant).
23. `FinishLoginWithToken` consumers (no usermgmt): document the `claims` field in the oauth2 README.
24. `gfl-usermgmt`: a scenario for the mapper in `usermgmt.gfl`.
25. Coverage thresholds: confirm `scripts/checks/coverage-thresholds.tsv` rows for `usermgmt` and `setup` still hold.
26. cqrs-lint gate on the four modules (`nix run .#check-cqrs-lint`).
27. `check-permission-surface` on the new code paths (it flags grant anti-patterns).
28. Browser e2e: none needed for this change; state that in the PR/issue comment.
29. Make `reconcileIdPRoles` return the applied roles so a caller could log or expose them.
30. Consider an `OAuth2RoleMapper` variant that also receives `provider` in v5 (breaking-window material, record it in the v5 list).
31. Docs for Pocket ID: it defaults `email_verified` to false per user; put that in the README example comment.
32. Docs for Keycloak: the `realm_access.roles` shape and the `roles` scope in `ProviderConfig.Scopes`.
33. Document Authentik custom claims scope syntax in the README section.
34. Pin "no mapper = byte-identical JSON" with a golden test on the provider's user-info bytes.
35. `setup/doc.go` feature list: mention `Config.OAuth2RoleMapper` next to `AdminAuthorizer`.
36. `setup/README.md` "which authorizer for which case" note: with a mapper, the default authorizer is enough.
37. Decide whether an empty mapping should be allowed to strip `super_admin` (today: yes, the mapper is authoritative). Write it down either way.
38. Guard: a mapper returning `owner` in `*` is legal but odd; document that `owner` is a tenant role.
39. TODO_LIST row for the follow-ups above so they survive this report.
40. Close issue #49 once 15 has landed.

## g) Questions I could not answer myself

1. **Where does the trust rule belong as a record: an ADR (with the corpus baseline bump), or is the README section enough?** I removed the ADR because of the ratchet and do not want to bump a fleet-wide baseline on my own.
2. **Should an IdP mapping be allowed to grant and revoke `super_admin` in `*`?** Today it can. Pocket ID `admins` to `admin` is the common case; allowing an IdP misconfiguration to mint a super admin is a real risk. A deny-list for `super_admin` (opt-in or default) is a product decision.
3. **On a failed grant command, should the login really fail?** I chose "fail the login" over "log in with stale roles". The issue does not say. If you prefer availability over strictness here, it is a two-line change plus one test flip.
