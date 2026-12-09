# SUPERB — Improve Our BDD Testing: the `setup` Suite and the Config Contract Made Executable (Pareto Plan)

**Created:** 2026-12-07 13:22 CET · the planning session (Crush, glm-5.4) · backlog basis:
`TODO_LIST.md` at `2ad1cbf6`, the four existing Ginkgo suites, the `bdd-testing` and
`how-to-golang` house policies, and the `setup/` module read end to end on 2026-12-07.
**Plan of record for:** "ALSO IMPROVE OUR (BDD) TESTING!" (the second request of the
2026-12-07 session; the first, the setup architecture brief, is
`docs/architecture-understanding/2026-12-07_07-23_setup-deepening.html`). It supersedes
no earlier plan: `docs/planning/` holds no testing or BDD plan (checked by `ls | grep`).

**Machine load when this was written:** 68 (1 min average, 32 cores). `/mnt/buildcache`
95 percent used. Every z.ai, hyper, huggingface and synthetic sub-agent route was
refused earlier in the session (usage limit, missing credits, rate limit), so this plan
is executed directly, not fanned out.

## 0. The one-line truth

BDD in this fleet means Ginkgo (the `how-to-golang` policy), and the module with the
largest configuration contract, `setup/`, has no suite: its central promise ("nothing is
silently ignored", `setup/README.md`) is prose that no test executes, and the promise is
false for three fields. **One suite, driven by one setter table, turns that promise into
30 executable examples and closes the hole.** Everything else in this wave is the 20
percent that makes the suite repeatable in the next module.

## 1. Context, verified by command on 2026-12-07

| Fact                                                                                                                                              | Evidence                                                                                                            |
| ------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------- |
| Four Ginkgo suites exist: root, `htmx`, `httperr`, `dashboardui`                                                                                   | `rg -l "RunSpecs"`; root `suite_test.go` (501 `It`, 21 `DescribeTable`), htmx 30/5, httperr 40/3, dashboardui 21/0 |
| No committed focus (`FDescribe`/`FIt`/`PIt`) anywhere                                                                                             | `rg -n "\bF(It|Describe|Context)\b\|\bP(It|Describe)\b"` over every suite                                         |
| `setup/go.mod` requires neither ginkgo nor gomega, not even indirectly                                                                             | `grep -n -E "ginkgo\|gomega" setup/go.mod` → empty                                                                 |
| Root and dashboardui pin `ginkgo/v2 v2.34.0`, `gomega v1.44.0`                                                                                     | `go.mod:28-29`, `dashboardui/go.mod:30-31`                                                                            |
| `setup/` has 43 test files (15 internal `package setup`, 28 external), 215 `Test` funcs, 8,388 test lines; coverage 93.0 against a threshold of 80 | `ls setup/*_test.go`, `rg -c "^func Test"`, `scripts/checks/coverage-thresholds.tsv`                                 |
| Six `Config` fields are named by no setup test at all: `CommandMiddleware`, `LoginCSSPath`, `OAuth2RoleMapper`, `ProjectionHostOptions`, `SyncClientPath`, `UserViewCache` | `rg -l "\.<Field>\b" setup/*_test.go` → 0 files for each                                                             |
| `Config` has 78 exported fields                                                                                                                   | `go doc -all` field count                                                                                           |
| **Defect:** `resolveServiceConfig` copies 14 flattened fields; `serviceConstructionConflicts` rejects 12                                                           | `setup/setup.go:228-244` vs `setup/config_validate.go:319-335`                                                       |
| The three un-rejected fields are `UserViewCache`, `ProjectionHostOptions`, `CommandMiddleware`; beside `Service` or `ServiceConfig` they are read nowhere and dropped silently | reads exist only at `setup/setup.go:232,241,243` (flattened branch)                                                  |
| The doc lists are a third, different list (10 names, missing `OAuth2RoleMapper` and `Observability`, which the code does reject)                    | `setup/config.go:62-64`, `:83-84`, `:689-691`                                                                        |
| The documented contract is rejection: "Service-construction fields ... are rejected as conflicts in this mode — nothing is silently ignored"        | `setup/README.md:298-299`; `setup/config_validate.go:62-66`                                                          |
| setup's dependency budget is 25 and it requires exactly 25                                                                                        | `scripts/checks/check-dep-budgets.sh:40`                                                                             |
| `setup/.golangci.yml` has no `ginkgolinter`; root and dashboardui run it with `forbid-focus-container` and `forbid-spec-pollution`                  | `grep -n ginkgolinter` in the three configs                                                                          |

Related facts that shape the journey specs:

- `kv.NewCacheForViewStore` answers a rejection for a capacity at or below zero
  (`kv/v4@v4.4.1/view_cache.go:48`), so an invalid `UserViewCache` fails `setup.New`
  loudly once `ReadModelDB` is set.
- `projectionhost.WithMetrics` is a `HostOption`, and usermgmt appends
  `ProjectionHostOptions` after its curated defaults (`usermgmt/es_setup.go:331`), so a
  consumer recorder is an observable proof that the option reached the host.
- The admin panel's default authorizer admits `super_admin` and `admin`
  (`adminui/authz.go:18-24`), so "the IdP marks the user admin" is observable as
  `GET /admin` answering 200.
- A duplicate registration answers 409 (`setup/setup_sql_restart_test.go:191`).

## 2. Step 0 verdicts (errata)

| Checked                                  | Verdict                                                                                                                                                                                      |
| ---------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Earlier testing or BDD plan in `docs/planning/` | **None exists.** Nothing is already done, nothing is misfiled.                                                                                                                             |
| `TODO_LIST.md` rows about Ginkgo or BDD  | None open (the only hit is a verification-battery row).                                                                                                                                       |
| `gfl-usermgmt` as the BDD vehicle         | **Not applicable.** `gfl-usermgmt/VALUE-MAP.md` places HTTP and wiring behavior outside GFL's reach; `setup/` is exactly that.                                                                 |
| Playwright e2e battery                    | **Already the browser-level BDD layer** (154 tests). Left untouched: it tests rendered behavior, not the composition contract.                                                                |
| `stash@{0}` ("On master: Git Town WIP", 2026-12-04 19:46) | Holds 35 files of another session's work, among them a new `setup/oauth2_role_mapper_test.go` that is not in HEAD. Not this session's work: left untouched and reported, never popped (gotcha 77). |

## 3. The Pareto split

| Share of the effort            | What it is                                                                                                                                                                  | Cumulative result | Why it carries that much                                                                                                                                                                                                                                                                 |
| ------------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **The 1 percent (51 percent)** | Suite bootstrap, the two rejection tables that `DescribeTable` generates from one setter table (15 fields x adopted `Service` / `ServiceConfig`), and the fix that adds the 3 names   | 51 percent         | It converts the module's central promise into 30 executable examples, closes a real silent-drop defect in the composition root, and creates the suite every later spec lands in. Zero of that exists today.                                                                                   |
| **The 4 percent (64 percent)** | Journey specs for the six knobs no test has ever named, plus the reflection specs that make the hole impossible to reopen                                    | 64 percent         | Each journey pins one documented behavior of a public field through the public surface. The completeness specs tie the conflict table to `usermgmt.ServiceConfig` by name, so the next flattened field is caught without touching the spec.                                       |
| **The 20 percent (80 percent)** | Black-box helpers, `ginkgolinter` parity, the dependency budget with the README footprint, the README "Tests" section, CHANGELOG, a repo-canonical BDD recipe, this plan, the verification battery and the landing | 80 percent         | The helpers keep the next ten specs cheap. The linter guard is what keeps a committed `FIt` from silencing the suite. The recipe is what makes the next module's suite a copy instead of a re-derivation.                                                                      |
| **The other 20 percent (100 percent)** | Follow-up rows in `TODO_LIST.md`, deliberately not executed in this wave: BDD suites for `usermgmt`, `adminui`, `loginpage`, `identity-model` and `systemadapter`; converting the 15 internal `package setup` test files to black-box specs one subject at a time; replacing the two `time.Sleep` calls in root specs (`query_set_test.go:200`, `sse_event_test.go:227`) with `Eventually` | 100 percent         | Each is a full session of its own and each would be a rewrite of passing tests if forced into this wave. A rewrite of 215 passing tests is the VERSCHLIMMBESSER risk this plan refuses.                                                                                           |

## 4. Scope and anti-goals

**In scope**

1. A Ginkgo suite for `setup/`, additive: the 215 existing tests stay exactly as they are.
2. The Config contract as executable tables, and the production fix it exposes.
3. Journey specs for the six untested knobs, each with a control.
4. Lint parity, dependency budget, README, CHANGELOG, guide, TODO rows, plan, commit, push.

**Anti-goals (each would make the system worse)**

- No rewrite or conversion of existing passing tests.
- No new production API and no behavior change besides the three rejections.
- No GFL work, no e2e work, no change to `usermgmt`.
- No sleeps in specs; a spec that needs one is replaced by `Eventually` or deleted.
- No second suite in a second module in this wave (it gets a TODO row with a recipe pointer).
- No padding of the dependency budget (exact count, as every earlier bump in that file).

## 5. Design decisions

| #    | Decision                                                                                                                                   | Alternative dismissed, and why                                                                                                                                                                       |
| ---- | ------------------------------------------------------------------------------------------------------------------------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| D1   | Additive suite: `*_suite_test.go`, `helpers_test.go`, one `*_spec_test.go` per subject                                                      | A rewrite of the plain tests: 215 passing tests churned for no new information (the dashboardui precedent, 2026-10, says the same).                                                                   |
| D2   | Black-box only: `package setup_test`, every assertion through `setup.New`, `Bundle`, HTTP or the exported `Service`                          | Internal specs reach unexported seams and freeze them; the 15 internal files stay as they are and get a follow-up row.                                                                                |
| D3   | One test-local setter table (field name plus "set it to a realistic value") generates both rejection tables                                 | Two hand-written tables: they would drift exactly like the production lists did.                                                                                                                     |
| D4   | The fix REJECTS the three fields beside `Service`/`ServiceConfig` (and in shell mode)                                                      | Honoring them there: an adopted service is already built and `ServiceConfig` is documented as passed verbatim; there is nothing to honor without breaking that promise. The README already promises rejection. |
| D5   | Completeness by reflection: `Config` fields that mirror a `usermgmt.ServiceConfig` field by name, plus one explicit extra, must equal the setter table; every other field sits in a named category | A third hand-maintained list in a test: it would be as stale as the doc lists within a month.                                                                                                         |
| D6   | A journey asserts an outcome, and carries a control wherever the assertion could pass vacuously                                            | Wiring-only assertions ("the option is in the slice"): they cannot tell a wired option from an applied one.                                                                                           |
| D7   | `ginkgolinter` with `forbid-focus-container` and `forbid-spec-pollution`; exclusions scoped to `_test.go`                                  | Trusting review to catch a committed `FIt`: the root module already learned that lesson.                                                                                                             |
| D8   | Dependency budget 25 to 27, the exact new count, with the reason in the row's comment                                                       | 32 with slack: a ratchet with slack stops ratcheting; every earlier bump in that file is exact.                                                                                                       |
| D9   | All work in a private worktree, landed as reviewed commits, never as loose files the auto-commit daemon sweeps up (gotchas 47, 73, 77)       | Editing the shared tree: a half-finished spec would be committed within minutes under a heuristic message.                                                                                           |

## 6. Coarse plan (13 tasks of 30 to 100 minutes, sorted by importance, then execution order)

| #   | Task                                                                                     | Fine tasks | Est.  | Importance | Impact | Effort | Customer value                                                                                     |
| --- | ---------------------------------------------------------------------------------------- | ---------- | ----- | ---------- | ------ | ------ | -------------------------------------------------------------------------------------------------- |
| C1  | Plan of record: context, Pareto split, both tables, mermaid graph, corpus baseline        | F01 to F08 | 75    | 1          | Medium | Low    | The plan the owner asked for, readable without this session                                         |
| C2  | Private worktree, ginkgo and gomega at the fleet pins, green baseline receipt             | F09 to F11 | 30    | 2          | Medium | Low    | Zero risk to the shared tree (D9)                                                                   |
| C3  | Suite bootstrap and black-box helpers                                                     | F12 to F20 | 70    | 3          | High   | Medium | The next ten specs cost minutes instead of an hour                                                 |
| C4  | Contract spec part 1: the two rejection tables (RED first)                                | F21 to F24 | 40    | 4          | High   | Low    | The 1 percent: 30 executable examples of the promise                                                |
| C5  | Production fix: three names in `serviceConstructionConflicts`, three doc lists trued      | F25 to F30 | 45    | 5          | High   | Low    | A consumer's `UserViewCache`, `ProjectionHostOptions` or `CommandMiddleware` can no longer vanish |
| C6  | Contract spec part 2: completeness by reflection, classification, flattened acceptance    | F31 to F35 | 60    | 6          | High   | Medium | The hole cannot reopen silently                                                                      |
| C7  | Journeys A: first five minutes, `CommandMiddleware`, `LoginCSSPath`                       | F36 to F42 | 60    | 7          | High   | Medium | Three documented behaviors become guaranteed                                                        |
| C8  | Journeys B: `SyncClientPath`, `ProjectionHostOptions`                                     | F43 to F46 | 45    | 8          | Medium | Medium | Two more knobs get their first test                                                                  |
| C9  | Journeys C: `OAuth2RoleMapper`, `UserViewCache`                                           | F47 to F54 | 80    | 9          | High   | High   | The security-relevant knob (who is admin) and the persistence knob get their first tests            |
| C10 | Lint parity: `ginkgolinter` focus and pollution guards, sabotage-proven                   | F55 to F58 | 35    | 10         | Medium | Low    | The suite cannot be silenced by one committed letter                                                |
| C11 | Dependencies and docs: budget 27, README footprint, "Tests" section, CHANGELOG, guide, AGENTS bullet, TODO rows | F59 to F66 | 80    | 11         | Medium | Medium | The next module's suite is a copy, not a re-derivation                                               |
| C12 | Verification battery and the verschlimmbessern review                                     | F67 to F72 | 60    | 12         | High   | Medium | Nothing shipped is weaker than what it replaced                                                     |
| C13 | Land on master, detailed commits, push, execution ledger, report                         | F73 to F78 | 60    | 13         | High   | Medium | The work exists for anyone but this machine                                                          |

## 7. Fine plan (78 tasks of at most 12 minutes, sorted by importance, then execution order)

| ID   | Task                                                                                                                                                             | Coarse | Min | Verify (done when)                                                                                        |
| ---- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ | --- | --------------------------------------------------------------------------------------------------------- |
| F01 | Plan header: the verified facts table with evidence commands                                                                                                     | C1     | 10  | Every row carries a command or a file:line                                                              |
| F02 | Plan sections 0, 3, 4, 5: one-line truth, Pareto split, scope and anti-goals, design decisions                                                                   | C1     | 12  | Each dismissed alternative names its reason                                                              |
| F03 | Plan section 6: the coarse table                                                                                                                                 | C1     | 8   | 13 rows, each 30 to 100 minutes, sorted                                                                  |
| F04 | Plan section 7: the fine table                                                                                                                                   | C1     | 12  | Every row at most 12 minutes, with a Verify cell                                                         |
| F05 | Plan sections 8 to 10: mermaid execution graph, verification battery and landing protocol, kill points                                                           | C1     | 10  | Graph renders (node ids unique, every phase reachable)                                                   |
| F06 | Re-read the plan against the six numbered demands of the request                                                                                                 | C1     | 6   | Each demand maps to a section or a task id                                                               |
| F07 | Corpus baseline `--update-baseline` and one ledger line in `docs/status/README.md`                                                                                | C1     | 6   | `check-docs-corpus-budget.sh --ratchet` exits 0                                                          |
| F08 | Commit 1 in the worktree: plan, baseline, ledger                                                                                                                 | C1     | 10  | `git log -1` shows the detailed message; hook green                                                      |
| F09 | Create the private worktree on a branch from HEAD                                                                                                               | C2     | 3   | `git worktree list` shows it; `git status` clean                                                          |
| F10 | `go get` ginkgo v2.34.0 and gomega v1.44.0 into `setup` with `GOWORK=off`                                                                                         | C2     | 8   | Both are direct requires in `setup/go.mod`                                                               |
| F11 | Baseline receipt: `go test ./setup/ -count=1 -race` before any change                                                                                            | C2     | 10  | Green; the count of tests is recorded                                                                     |
| F12 | `setup/setup_suite_test.go`: `TestSetupSuite`, `RunSpecs(t, "Setup Suite")`                                                                                       | C3     | 4   | `go test ./setup/ -run TestSetupSuite` passes with 0 specs                                               |
| F13 | Helpers `newSpecBundle` and `mountSpecBundle`, both registering cleanup                                                                                          | C3     | 8   | `go vet` clean                                                                                            |
| F14 | Helpers `registerSpecUser` (201 plus session cookie) and `fetchSpecPath` (status plus body)                                                                      | C3     | 10  | `go vet` clean                                                                                            |
| F15 | Helpers `newSpecAdoptedService` and `openSpecSQLite` (temp-file DSN)                                                                                             | C3     | 8   | `go vet` clean                                                                                            |
| F16 | Helper `expectSpecConflict(err, field, source)`: code, family, field named, source named                                                                          | C3     | 8   | `go vet` clean                                                                                            |
| F17 | Helper `specCommandSpy`: a `command.Middleware` that records every command type                                                                                   | C3     | 8   | `go vet` clean                                                                                            |
| F18 | Helpers `specOAuthProvider` (state echo, claims in the user info) and `specMetricsRecorder`                                                                      | C3     | 12  | `go vet` clean                                                                                            |
| F19 | Helper `exportedFieldNames`: exported field names of any struct type                                                                                             | C3     | 6   | `go vet` clean                                                                                            |
| F20 | `go vet ./setup/`; the suite runs with zero specs                                                                                                                | C3     | 5   | Green                                                                                                     |
| F21 | `config_contract_spec_test.go`: `serviceConstructionSetters`, 15 name and setter pairs                                                                            | C4     | 12  | Compiles                                                                                                  |
| F22 | Describe "a consumer adopts an existing service": `DescribeTable` over the setters                                                                                | C4     | 8   | Compiles                                                                                                  |
| F23 | Describe "a consumer passes a ServiceConfig override": same table, plus the "inside ServiceConfig" pointer                                                        | C4     | 8   | Compiles                                                                                                  |
| F24 | RED receipt: run the suite, record which entries fail                                                                                                            | C4     | 6   | Exactly 6 of 30 fail: the three fields, two sources each                                                  |
| F25 | `serviceConstructionConflicts`: add `UserViewCache`, `ProjectionHostOptions`, `CommandMiddleware`                                                                | C5     | 6   | The three names are in the table with honest "set" predicates                                             |
| F26 | True the `Service` field doc list to all 15 names                                                                                                               | C5     | 6   | List equals the table                                                                                     |
| F27 | True the `ServiceConfig` doc list and the `DisableService` list                                                                                                 | C5     | 6   | Both lists equal the table plus the EventStore/EventBus exception                                         |
| F28 | True the README "Bringing your own service" and escape-hatch paragraphs                                                                                          | C5     | 6   | README names the three fields                                                                             |
| F29 | GREEN receipt: 30 of 30; the internal resolve, conflict and shell tests still green                                                                              | C5     | 8   | `go test ./setup/ -count=1` green                                                                         |
| F30 | Grep every in-repo consumer for the three fields beside `Service` or `ServiceConfig`                                                                              | C5     | 5   | Zero hits in `examples/`, `e2e/`, `integration_test/`, other modules                                     |
| F31 | Spec: `Config` fields mirroring a `ServiceConfig` field by name, plus `Observability`, equal the setter table                                                     | C6     | 12  | Passes; fails if a setter entry is removed                                                                |
| F32 | Spec: the classification table, 13 categories covering the other 63 fields                                                                                       | C6     | 12  | Compiles; names typed from the `go doc` list                                                              |
| F33 | Spec: every exported `Config` field is classified exactly once, with a failure message that names both fixes                                                     | C6     | 10  | Passes                                                                                                    |
| F34 | Spec: each construction field alone is accepted on the flattened path (15 entries)                                                                                | C6     | 10  | 15 of 15 pass; the `ReadModelDB` entry uses the sqlite helper                                             |
| F35 | Sabotage proof in a scratch copy: comment out one conflict entry, the suite reds naming it                                                                        | C6     | 8   | Red observed, then restored; the scratch copy is trashed                                                 |
| F36 | `consumer_journey_spec_test.go`: Describe with a fresh zero-config bundle and server in `BeforeEach`                                                              | C7     | 6   | Compiles                                                                                                  |
| F37 | "The first five minutes": `/` renders the login page, `/health` is 200 right after `New`                                                                          | C7     | 10  | Passes                                                                                                    |
| F38 | Register, session cookie, `/auth/me` answers the email, `/dashboard` opens                                                                                        | C7     | 10  | Passes                                                                                                    |
| F39 | `CommandMiddleware`: the spy sees `RegisterUser` exactly once per `Register`                                                                                      | C7     | 10  | Passes                                                                                                    |
| F40 | `CommandMiddleware`: a middleware that returns an error without calling `next` blocks the write                                                                   | C7     | 8   | Passes; the user does not exist afterwards                                                                |
| F41 | `LoginCSSPath`: the login page links the configured path; the default is `/app.css`                                                                               | C7     | 10  | Passes                                                                                                    |
| F42 | `LoginCSSPath`: a `javascript:` value is rejected at `New` with the stylesheet message                                                                            | C7     | 6   | Passes                                                                                                    |
| F43 | `SyncClientPath`: custom client and worker paths serve both scripts publicly, the defaults are not mounted                                                        | C8     | 12  | Passes                                                                                                    |
| F44 | `SyncClientPath`: `"-"` opts out (404 and an empty script tag); no `SyncPullPath` mounts nothing                                                                  | C8     | 8   | Passes                                                                                                    |
| F45 | `ProjectionHostOptions`: a `WithMetrics` recorder sees `UserRegistered` processed (`Eventually`)                                                                 | C8     | 12  | Passes three times in a row                                                                               |
| F46 | `ProjectionHostOptions`: control, without the option the recorder stays silent                                                                                    | C8     | 5   | Passes                                                                                                    |
| F47 | `OAuth2RoleMapper`: begin answers 302 carrying the state, callback sets the session cookie                                                                        | C9     | 12  | Passes                                                                                                    |
| F48 | `OAuth2RoleMapper`: the mapper receives the IdP claims                                                                                                           | C9     | 10  | Passes                                                                                                    |
| F49 | `OAuth2RoleMapper`: a mapping that grants `admin` opens `/admin` for that session                                                                                  | C9     | 10  | Passes                                                                                                    |
| F50 | `OAuth2RoleMapper`: a later login whose mapping grants nothing replaces the roles (`/admin` answers 403)                                                         | C9     | 12  | Passes                                                                                                    |
| F51 | `OAuth2RoleMapper`: control, a nil mapper keeps the first-login roles (`/admin` answers 403)                                                                      | C9     | 6   | Passes                                                                                                    |
| F52 | `UserViewCache`: with a SQL read model the write-through survives a restart (register, close, new bundle, duplicate email answers 409)                          | C9     | 12  | Passes                                                                                                    |
| F53 | `UserViewCache`: `Capacity: 0` with a SQL read model fails `New` loudly                                                                                           | C9     | 8   | Passes; the error names the capacity                                                                      |
| F54 | `UserViewCache`: without `ReadModelDB` the knob is harmless                                                                                                       | C9     | 5   | Passes                                                                                                    |
| F55 | `setup/.golangci.yml`: enable `ginkgolinter` with `forbid-focus-container` and `forbid-spec-pollution`                                                            | C10    | 5   | Config parses (`golangci-lint config verify`)                                                              |
| F56 | Exclusions: revive `dot-imports` on `_test.go`, `gochecknoglobals` on the spec trees                                                                               | C10    | 5   | Scoped to test files only                                                                                 |
| F57 | Run `golangci-lint run ./...` in `setup`; fix every finding in the new files                                                                                      | C10    | 12  | Zero findings in the new files                                                                            |
| F58 | Sabotage proof in a scratch copy: a planted `FDescribe` reds the linter; remove                                                                                     | C10    | 8   | Red observed, then restored                                                                               |
| F59 | Dependency budget: setup 25 to 27 with the reason in the row comment                                                                                             | C11    | 5   | `check-dep-budgets.sh` prints setup OK                                                                    |
| F60 | Regenerate the README "Dependency footprint" table                                                                                                               | C11    | 10  | The setup row shows 27; the table equals the renderer's output                                            |
| F61 | `setup/README.md`: a "Tests" section (what the suite covers, how to run it, where helpers live, the additive rule)                                                 | C11    | 10  | Section present; commands in it were run                                                                   |
| F62 | Root `CHANGELOG.md` `[Unreleased]`: Added (the suite) and Fixed (the three fields)                                                                                | C11    | 8   | Two entries with the date                                                                                 |
| F63 | `docs/guides/testing-bdd.md`: the repo-canonical recipe (layout, helpers, tables, `Eventually`, lint parity, anti-patterns, commands)                             | C11    | 12  | Guide reads on its own; links resolve                                                                      |
| F64 | `AGENTS.md`: one Key Patterns bullet naming the five suites and the guide                                                                                         | C11    | 6   | Bullet present and true                                                                                    |
| F65 | Corpus baseline and ledger line for the guide                                                                                                                    | C11    | 5   | Ratchet exits 0                                                                                            |
| F66 | `TODO_LIST.md` P2 follow-up rows with Verify clauses (other modules' suites, internal-to-black-box conversion, two sleeps in root specs)                         | C11    | 10  | Three rows, each with a Verify clause                                                                      |
| F67 | Full `go test ./setup/ -count=1 -race` receipt                                                                                                                   | C12    | 12  | Green; spec count and total recorded                                                                       |
| F68 | `go vet` and `go build` in `setup`; `GOWORK=off` hermetic build recorded as it is                                                                                 | C12    | 8   | Workspace green; hermetic state written down                                                              |
| F69 | `tidy-sweep.sh --fix -- setup` as the LAST hermetic step (gotcha 78)                                                                                              | C12    | 8   | go.sum minimal; the tidy gate passes for setup                                                             |
| F70 | Coverage receipt for `setup` against the 80 threshold                                                                                                            | C12    | 8   | At or above 93.0, the level before this wave                                                              |
| F71 | `check-conflict-markers.sh`, `check-dep-budgets.sh`, the docs link check for the new guide                                                                         | C12    | 8   | All three exit 0                                                                                          |
| F72 | Verschlimmbessern review: read the whole diff once, delete ceremony, confirm no existing test changed                                                              | C12    | 12  | The diff touches no existing `_test.go` file                                                              |
| F73 | Fill this plan's execution ledger with the receipts                                                                                                              | C13    | 8   | Every F id has a receipt or a stated deviation                                                             |
| F74 | Commit 2 in the worktree (hook runs; on a hook red, retry once)                                                                                                   | C13    | 12  | `git log` shows the detailed message                                                                       |
| F75 | Rebase onto master, fast-forward master in the shared tree, verify the landed content                                                                              | C13    | 10  | `git diff bdd/setup-spec-suite master` is empty                                                            |
| F76 | `git push` (pre-push hook respected; never `--no-verify`, never force)                                                                                             | C13    | 12  | Push accepted, or the blocking hook leg is named with its cause                                           |
| F77 | Post-push receipt: ahead and behind counts, CI state as it is                                                                                                     | C13    | 5   | `git rev-list --left-right --count origin/master...HEAD`                                                  |
| F78 | Final report: both tables, plan path, receipts, the open question of the first request                                                                             | C13    | 8   | Delivered                                                                                                  |

## 8. Execution graph

```mermaid
flowchart TD
    P["C1 Plan of record<br/>F01-F08"] --> W["C2 Worktree + ginkgo/gomega + baseline<br/>F09-F11"]
    W --> B["C3 Suite bootstrap + black-box helpers<br/>F12-F20"]
    B --> R1["C4 Contract spec: rejection tables<br/>F21-F24"]
    R1 -->|"6 of 30 RED"| X["C5 Fix: 3 names + 3 doc lists<br/>F25-F30"]
    X -->|"30 of 30 GREEN"| R2["C6 Contract spec: completeness by reflection<br/>F31-F35"]
    R2 --> J1["C7 Journeys A: first five minutes,<br/>CommandMiddleware, LoginCSSPath<br/>F36-F42"]
    J1 --> J2["C8 Journeys B: SyncClientPath,<br/>ProjectionHostOptions<br/>F43-F46"]
    J2 --> J3["C9 Journeys C: OAuth2RoleMapper,<br/>UserViewCache<br/>F47-F54"]
    J3 --> L["C10 Lint parity: ginkgolinter<br/>F55-F58"]
    L --> D["C11 Budget, README, CHANGELOG,<br/>guide, AGENTS bullet, TODO rows<br/>F59-F66"]
    D --> V{"C12 Verification battery<br/>F67-F72"}
    V -->|"red"| X
    V -->|"green"| LA["C13 Land, commit, push, report<br/>F73-F78"]
    LA --> END(["Done"])
```

## 9. Verification battery and landing protocol

Per step, inside the worktree: `GOEXPERIMENT=jsonv2 go test ./setup/ -count=1 -race -run TestSetupSuite`
(then the whole package), `go vet ./setup/`.

Before landing, in this order (hermetic runs add go.sum lines, so tidy is last, gotcha 78):

1. `GOEXPERIMENT=jsonv2 go test ./setup/ -count=1 -race`
2. `GOEXPERIMENT=jsonv2 go vet ./setup/ && GOEXPERIMENT=jsonv2 go build ./...`
3. `GOEXPERIMENT=jsonv2 golangci-lint run ./...` in `setup`
4. `bash scripts/tools/tidy-sweep.sh --fix -- setup`
5. `bash scripts/checks/check-dep-budgets.sh`
6. `bash scripts/checks/check-conflict-markers.sh`
7. `bash scripts/checks/check-docs-corpus-budget.sh --ratchet`

Landing: commit in the worktree (the pre-commit hook runs there), `git rebase master`,
`git merge --ff-only bdd/setup-spec-suite` in the shared tree, verify `git diff` between
the branch and master is empty, `git push`. Never `--no-verify`, never force, never a
stash of someone else's files.

## 10. Kill points (stop and re-derive, do not patch around)

| #   | Signal                                                                                                           | Response                                                                                                                       |
| --- | ---------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------ |
| K1  | Any existing setup test turns red after the fix                                                                  | The fix is wrong for a real consumer path: stop, find the consumer, decide                                                     |
| K2  | An in-repo consumer sets one of the three fields beside `Service` or `ServiceConfig`                              | Fix that consumer in the same change, or drop that field from the fix                                                           |
| K3  | A journey spec is flaky twice or wants a sleep                                                                   | Replace with `Eventually`, or delete the spec: a flaky spec is worse than none                                                  |
| K4  | The hermetic (`GOWORK=off`) build of `setup` is red at HEAD for an unrelated untagged symbol                     | Record it, do not fix it here (the tag train owns it, gotcha 30)                                                                |
| K5  | The shared tree is dirty on a file this wave touches at landing time                                             | Wait and retry the fast-forward; never stash, restore or revert another session's edits                                        |
| K6  | The pre-push hook reds on drift this wave did not cause                                                          | Name the leg and its cause in the report; repair only this wave's own drift                                                    |

## 11. Execution ledger

One line per coarse task. Every number below was taken by command on 2026-12-07.

| Coarse | State | Receipt |
| ------ | ----- | ------- |
| C1     | done  | Plan committed as the first commit of the branch and rebased onto master together with the wave; corpus 77855 to 78134 with its ledger line |
| C2     | done  | Worktree `/home/lars/.cache/ch-bdd/wt` on `bdd/setup-spec-suite`; ginkgo v2.34.0 and gomega v1.44.0 are direct requires (`setup/go.mod:32-33`); baseline green: 215 tests, `ok` in 15.8 s under `-race` |
| C3     | done  | `setup/setup_suite_test.go` (`TestSetupSuite`) and `setup/helpers_test.go`; `go vet` clean |
| C4     | done  | RED receipt before the fix: 80 specs, 68 passed, 12 failed. Nine of the twelve were the defect (three fields, each beside an adopted `Service`, a `ServiceConfig` override and the shell); three were authoring errors corrected in place: a sorted list compared with a declaration-ordered one, a 404 assumption, and a journal assumption |
| C5     | done  | Three entries added to `serviceConstructionConflicts` (`setup/config_validate.go`); the three doc lists in `setup/config.go` and two README paragraphs trued; focused run green; no in-repo consumer sets the three fields beside a source (K2 clear) |
| C6     | done  | Mirror spec, no-stray spec, classification spec (78 fields in 13 categories) and the 15-entry acceptance table green. Sabotage proof: with the `CommandMiddleware` entry dropped, 3 of 4 focused specs fail; the file was restored byte-identical |
| C7     | done  | Eight specs: the first five minutes (three), `CommandMiddleware` (two), `LoginCSSPath` (three) |
| C8     | done  | Four specs: `SyncClientPath` (three; the opt-out asserts on what is NOT served, because the login page at `/` answers 200), `ProjectionHostOptions` (one) |
| C9     | done  | Seven specs: `OAuth2RoleMapper` (four, plus the nil-mapper control) and `UserViewCache` (two) |
| C10    | done  | `golangci-lint run ./...` in `setup`: 0 issues, after `golangci-lint fmt`, two one-line fixes and the `gochecknoglobals` exclusion scoped to the suite's own files. Sabotage proof: a planted `FDescribe` is refused ("Focus container found"); the file was restored byte-identical |
| C11    | done  | Budget row 25 to 27 (`setup` prints 27 of 27 OK; the root's 22 of 19 OVER is older and not this wave's); README footprint regenerated, byte-identical to the renderer (five rows moved); two CHANGELOG entries; the `setup/README.md` "Tests" section; `docs/guides/testing-bdd.md` (139 lines, 2637 links checked); one AGENTS.md bullet; three TODO rows; corpus 78134 to 78287, re-measured on the rebased tree |
| C12    | done  | Full `go test ./setup/ -count=1 -race` green (13.4 s); coverage 94.7 percent against the threshold of 80 (93.0 before); tidy sweep "setup tidied"; conflict markers clean over 2,289 files. Hermetic `GOWORK=off` build of `setup` is red by construction at HEAD (the untagged `usermgmt.OAuth2RoleMapper`, owned by the tag train), K4 as foreseen |
| C13    | done  | The plan landed on master with the wave it sequenced (two rebases while master moved 8 then 25 commits, fast-forwarded 2026-12-08 12:17, HEAD `e97177eb`). The push was then refused by the pre-push hook on two drifts the wave did not cause, and K6 was deliberately not followed to the letter: both were repaired with their sanctioned one-command sweeps, because the push was an explicit demand. A daemon chore (`ad067008`) had committed 646 untidy go.sum graph lines in 30 modules (tidy gate red; this wave's restore commit became redundant on rebase, master carried the identical restore at `d0d14ff6`), and four modules pinned `httputil/endpoints` v0.1.0 against the published v0.2.0 since `2ad1cbf6` (strict train gate red; this wave's alignment commit passed the hook on the third attempt only, gotcha 84, and became redundant the same way when a sibling session's byte-identical alignment landed). Pushed 2026-12-08 21:11, `5f7a096b` to `3de9ebe2`. The docs follow-up (this row, gotcha 84 and the registration of the wave's status report) landed on 2026-12-09 from the same worktree |

### Deviations from the fine list

- F36 is three `It` blocks under one `Describe`, not one spec.
- F43 and F44 lost two assertions: "the defaults mount when no path is set" is already `TestMount_SyncPull_ServesBothSyncScripts`, and "the defaults are not mounted beside custom paths" follows from the field holding one value.
- F46, the control for `ProjectionHostOptions`, was dropped: without the option the recorder is connected to nothing, so the control proves nothing.
- F52 was re-based on the persistence config the README documents (a SQLite journal and a SQLite read model). The first draft used an in-memory journal with `ReadModelDB` alone, and the user did not survive the restart: hydration runs only with a `CheckpointStore`, and an in-memory journal replays nothing. That is the documented behavior, not a defect, and the journey now asserts the row is in the database the moment the registration returns, then the 409 after a restart.
- F54 was dropped as ceremony: it would have asserted that a field without a read model does nothing.
- F35 and F58 ran as in-place sabotage proofs, each restored byte-identical and followed by a clean run.
- Twelve of the 78 fine tasks were executed by subagents in manager mode, one file each, every edit reviewed from the diff by the manager.
- Context true-up at landing: the context table was measured at `2ad1cbf6`. While the wave ran, master gained `setup/oauth2_rolemapper_admin_test.go` (the nine-issue pass: an internal test that the IdP-mapped roles reach the default admin authorizer). So five of the six fields in the last context row, not six, were unnamed on the tree the suite landed on. The four `OAuth2RoleMapper` journeys and the nil-mapper control stay: through the public surface they pin the claims the mapper sees and that the admin role follows the provider at the next login, which that test does not assert; its nil-mapper case and this suite's control pin the same behavior.
- Landing (C13): master moved while the wave ran, so the branch was rebased before it landed. The four files both sides touched (`README.md`, `AGENTS.md`, `TODO_LIST.md`, `docs/status/README.md`) keep both sides, the other sessions' text byte-identical and this wave's after it, and `docs/CORPUS_BASELINE` was re-measured on the rebased tree at each commit: 77855 to 78134 to 78287.
