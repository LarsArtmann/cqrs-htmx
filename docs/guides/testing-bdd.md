# BDD testing: adding a spec, and a suite to a package that has none

**A suite is additive and black-box: new behavior specs land in a Ginkgo suite
next to the package's older plain tests, they drive the package only through its
public surface, and the older tests stay as they are.** BDD in this repo is
Ginkgo v2 + Gomega at the root module's pins (`github.com/onsi/ginkgo/v2 v2.34.0`,
`github.com/onsi/gomega v1.44.0`); the `setup` suite (2026-12-07) is the reference.

## Where suites live

| Package           | Module        | Test package    | Bootstrap file                                                                         | `-run` name            |
| ----------------- | ------------- | --------------- | -------------------------------------------------------------------------------------- | ---------------------- |
| root (`cqrshtmx`) | root          | `cqrshtmx_test` | [`suite_test.go`](../../suite_test.go)                                                 | `TestCQRSHTMX`         |
| `htmx`            | root          | `htmx_test`     | [`htmx/suite_test.go`](../../htmx/suite_test.go)                                       | `TestHTMX`             |
| `httperr`         | root          | `httperr_test`  | [`httperr/suite_test.go`](../../httperr/suite_test.go)                                 | `TestHTTPErr`          |
| `dashboardui`     | `dashboardui` | `dashboardui`   | [`dashboardui/dashboardui_suite_test.go`](../../dashboardui/dashboardui_suite_test.go) | `TestDashboardUISuite` |
| `setup`           | `setup`       | `setup_test`    | [`setup/setup_suite_test.go`](../../setup/setup_suite_test.go)                         | `TestSetupSuite`       |

Only `setup` follows the layout below in full; the four older suites predate it
(specs in plain `_test.go` files, `dashboardui`'s suite in the internal package)
and stay as they are. No suite yet: `usermgmt`, `adminui`, `loginpage`,
`identity-model` and `systemadapter` (the `TODO_LIST.md` follow-up rows), and
every other package (`auditlog`, `datastar`, `health`, `huma`, `openapi`, ...).

## The layout

| File                     | Holds                                                                                                                                                                                                                                                                                   |
| ------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `<pkg>_suite_test.go`    | The ONE bootstrap per package: `func Test<Pkg>Suite(t *testing.T)` calls `RegisterFailHandler(Fail)` and `RunSpecs(t, "<Pkg> Suite")`. A second `RunSpecs` aborts, since Ginkgo does not support rerunning suites. Copy [`setup/setup_suite_test.go`](../../setup/setup_suite_test.go). |
| `helpers_test.go`        | Helpers and fakes. Every helper that asserts calls `GinkgoHelper()` first, so a failure points at the spec line. Cleanup goes through `DeferCleanup`, never `t.Cleanup`. The model is [`setup/helpers_test.go`](../../setup/helpers_test.go).                                           |
| `<subject>_spec_test.go` | One file per subject, named for the subject (`config_contract_spec_test.go`, `consumer_journey_spec_test.go`); never a `bdd_test.go`-style grab bag (the root's [`bdd_test.go`](../../bdd_test.go) predates the rule).                                                                  |
| `package <pkg>_test`     | All three files are black-box: a spec imports the package the way a consumer does and cannot reach an unexported seam.                                                                                                                                                                  |

## How a spec is written

- **Behavior in the title**: what a consumer gets, not what a function does.
  The root writes `Describe("As a consumer, I want ...")`; a setup journey reads
  `Describe("who brands the login page with their own stylesheet", ...)` and
  `It("sees the login page link the stylesheet it configured", ...)`.
- **A fresh subject per spec**: built in `BeforeEach` when several specs share
  the construction, inside the `It` when only one uses it.
- **Shared state is assigned in `BeforeEach`, never reassigned inside an `It`.**
  `forbid-spec-pollution` adds the linter's side: `ginkgolinter` refuses an
  assignment in the body of a `Describe`, `Context` or `When` ("use BeforeEach()
  to assign variable x"). When a spec must change a helper's behavior mid-spec,
  give the helper a method: `policy.grant(...)`, `spy.refuseWith(...)`.
- **`DescribeTable` for same-shape cases**, generated from ONE table when
  several tables share cases: `serviceConstructionFields` (a field name plus
  "set it the way a consumer would") feeds four tables of the Config contract.
- **`Eventually` for anything asynchronous; `Consistently` with an explicit
  duration for "must not happen", as in the root's
  `Consistently(subscriber, 100*time.Millisecond)`; never `time.Sleep`.
- **Every journey that could pass by accident carries a control**: the
  role-mapping journeys sit next to "who signs in through a provider but maps
  no roles", and the sync opt-out journey asserts on what is NOT served.

## Commands

```bash
# one suite
GOEXPERIMENT=jsonv2 go test ./setup/ -count=1 -race -run TestSetupSuite
# the same run, printing every spec name
GOEXPERIMENT=jsonv2 go test ./setup/ -count=1 -race -run TestSetupSuite -args -ginkgo.v
# focus one spec from the command line (a regular expression over the spec text)
GOEXPERIMENT=jsonv2 go test ./setup/ -count=1 -race -run TestSetupSuite -args -ginkgo.focus="stylesheet"
```

Never focus in code: a committed `FIt` or `FDescribe` silences the rest of the
suite, and `forbid-focus-container` makes `ginkgolinter` refuse it. Ginkgo
rejects `-count` above 1; `-count=1` only bypasses the test cache.

## Lint parity

Enable `ginkgolinter`, set these two flags under `linters.settings`, and append
these two rules to `linters.exclusions.rules` of the module's `.golangci.yml`:

```yaml
ginkgolinter:
  forbid-focus-container: true
  forbid-spec-pollution: true
# Ginkgo spec trees are package-level `var _ = Describe(...)` by design.
# Scoped to the suite's own files: an older test file carries its own
# directive, which a module-wide exemption would turn into a dead one.
- path: (_spec|_suite|helpers)_test\.go$
  linters:
    - gochecknoglobals
# Ginkgo's dot imports are the documented idiom for Describe/It/Expect.
- path: _test\.go
  text: dot-imports
  linters:
    - revive
```

The `gochecknoglobals` rule, as in [`setup/.golangci.yml`](../../setup/.golangci.yml),
is scoped by path on purpose: the older `setup/exported_api_surface_test.go`
carries its own `//nolint:gochecknoglobals`; a module-wide `- path: _test.go`
exemption would turn that directive into a dead one, which `nolintlint` reports.

## Adding a suite to a package that has none

1. Add the two dependencies at the root module's pins:
   `cd <module> && GOEXPERIMENT=jsonv2 GOWORK=off go get github.com/onsi/ginkgo/v2@v2.34.0 github.com/onsi/gomega@v1.44.0`.
2. Write `<pkg>_suite_test.go`, `helpers_test.go` and one `<subject>_spec_test.go`,
   all in `package <pkg>_test`. The older tests stay untouched.
3. Add the `ginkgolinter` block and both exclusions above to the module's `.golangci.yml`.
4. Raise the module's row in
   [`scripts/checks/check-dep-budgets.sh`](../../scripts/checks/check-dep-budgets.sh)
   to the exact new count, with the reason in the row comment.
5. Regenerate the README "Dependency footprint" table with
   `scripts/checks/dep-footprint.sh --markdown`; its numbers are never hand-edited.
6. From inside the module, run `GOEXPERIMENT=jsonv2 go test ./... -count=1 -race`
   and `golangci-lint run ./...`.

## The setup Config contract (the worked example)

[`setup/config_contract_spec_test.go`](../../setup/config_contract_spec_test.go)
makes "nothing is silently ignored" executable. A new `setup.Config` field that
mirrors a `usermgmt.ServiceConfig` field by name is copied on the flattened path,
so it must join `serviceConstructionConflicts` in
[`setup/config_validate.go`](../../setup/config_validate.go) AND the spec's
setter table `serviceConstructionFields`; a service-construction field with no
such namesake (today only `Observability`) goes in `constructionFieldsWithoutNamesake`.
Any other field joins exactly one category of `configFieldCategories`, the row it
shapes. Skip either, and the suite reds by itself and names the missing table in
its failure message.

## Traps

| What happens                                                                                                                                                                               | Do this instead                                                                                                                                         |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `DescribeTable` in Ginkgo v2.34 is `DescribeTable(description string, args ...any)`, variadic over `any`, so a generated table passes the body inside the argument slice.                  | Assemble the arguments with the body first, as `specTableArgs` does in the Config contract spec: `DescribeTable("...", specTableArgs(body, names)...)`. |
| `GinkgoT()` returns a `FullGinkgoTInterface`, not a `*testing.T`: a helper that takes `*testing.T` cannot be reused.                                                                       | Write a Ginkgo-native sibling of the helper. `GinkgoT().TempDir()` still works for a temp dir; teardown is `DeferCleanup`.                              |
| A default `setup` bundle mounts the login page at `/`, so an unknown or unmounted path answers 200 with that page, not 404. A status-only assertion on a missing route passes by accident. | Assert on what is NOT in the body: `Expect(client.body).NotTo(ContainSubstring("SharedWorker"))`.                                                       |
| `gofumpt`, `gci` or `golines` report findings on a new spec or helper file.                                                                                                                | Fix them with `golangci-lint fmt <files>`, run from inside the module.                                                                                  |

## Plan of record

The decisions behind the `setup` suite, and the follow-up rows for the packages
that have none: [`docs/planning/2026-12-07_13-22_SUPERB-setup-bdd-spec-suite-pareto-plan.md`](../planning/2026-12-07_13-22_SUPERB-setup-bdd-spec-suite-pareto-plan.md).
