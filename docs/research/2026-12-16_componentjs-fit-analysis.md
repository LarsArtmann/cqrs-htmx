# ComponentJS (rse) — UI Component System and cqrs-htmx Fit Analysis

**Date:** 2026-12-16
**Status:** Research synthesis (one small adoption shipped from it, two parked rows corroborated, one learning retracted in part)
**Scope:** What a study of [ComponentJS](https://github.com/rse/componentjs) teaches `cqrs-htmx`, checked against this repository's code by file and line
**Source:** the clone at commit `c2de041c` (version 1.6.4 of 2023-07-20): `README`, `CHANGES`, `VERSION`, the API docs under `doc/`, the core modules under `src/core/`, the plugins under `src/plugin/`; repository facts by `gh api repos/rse/componentjs` on 2026-12-16

---

## TL;DR

ComponentJS is a dormant MPL-2.0 JavaScript library for structuring the user interface of a single-page application as a tree of components, each on a six-state lifecycle ladder, with hooks, events, services, sockets, models and a plugin system that includes a debugger and a test-drive plugin. `cqrs-htmx` is a server-side Go library that renders HTML over htmx. The two share one problem: making the composition of a view explainable to the person who has to debug it.

Of the five learnings the study produced, two corroborated rows that were already parked in `TODO_LIST.md`, one was retracted in part because the capability exists, and two are new and small. What came out of it: one additive change to `LoadReport` (per-loader timing and the selected view), one paragraph of field vocabulary in the Props guide, and three backlog rows. Nothing else is worth importing.

---

## Table of Contents

1. [What ComponentJS Is](#1-what-componentjs-is)
2. [Health Signals](#2-health-signals)
3. [The Five Learnings, Checked](#3-the-five-learnings-checked)
4. [What Does Not Transfer](#4-what-does-not-transfer)
5. [Source-Verified Semantics](#5-source-verified-semantics)
6. [Decisions and Dispositions](#6-decisions-and-dispositions)
7. [Process Lessons](#7-process-lessons)
8. [Appendix: Sources](#appendix-sources)

---

## 1. What ComponentJS Is

| Fact            | Value                                                                               |
| --------------- | ----------------------------------------------------------------------------------- |
| Author, license | Ralf S. Engelschall; MPL 2.0 (`README`, `package.json` line 6)                     |
| Repository created | 2012-06-02 (`gh api`) |
| Last push       | 2023-07-20 (`gh api`); `VERSION` reads 1.6.4 of 20230720                           |
| Attention       | 85 stars, 11 forks (`gh api`, 2026-12-16)                                           |
| Shape           | one core file per pattern (`src/core/component-3-patt-*.js`), 24 plugins           |
| Stated purpose  | a component system for rich clients under "maximum applied Separation of Concerns" |

Its mechanisms, each one core module:

- **Component tree.** Every component has a name, a parent and children; components are looked up by path (`src/core/component-3-patt-1-tree.js`).
- **Lifecycle ladder.** Six states: created, configured, prepared, materialized, visible, enabled. Each state pairs an enter method with a leave method (create with destroy, setup with teardown, prepare with cleanup, render with release, show with hide, enable with disable; `doc/component-api-9-states.txt` lines 41 to 46).
- **Guards.** A lifecycle method can be suspended by a counting guard and resumed when the count reaches zero (`component-3-patt-9-state.js`).
- **Hooks, events, services, sockets, models, properties, markers, spools.** One module each under `src/core/`: a hook is a named call chain, an event is delivered in four phases through the tree, a service is a named function with a contract, a socket is a named content slot, a model is an observable tree with a validation grammar.
- **Plugins.** Among them a debugger (a live tree colored by state and role, a logbook of every event, service call and state change; eight files `component.plugin.debugger*.js`) and a test-drive plugin (named, parameterized use-cases over ensure, await, poll, once, sleep and promise; ten files `component.plugin.testdrive*.js`).

## 2. Health Signals

The project is dormant: no push since 2023-07-20, its README still names Travis CI as its build service, and its own test suite runs on jQuery (`README` lines 99 and 100). That does not make its ideas wrong. It makes three things true for anyone who wants to borrow: there is no upstream to ask, a bug found in its source stays a bug, and the documentation is the only support channel.

## 3. The Five Learnings, Checked

The first column is what the study proposed. The others are what this repository's code says.

| #   | Learning as proposed                               | Verdict                                   | Evidence on this side                                                                                                                                                        | Where it went                                                                                                                                    |
| --- | -------------------------------------------------- | ----------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------ |
| 1   | Make the view composition observable               | Corroborates a parked row; one part is new | `LoadReport` carries `Ran`, `Skipped` and `Failures` only (`query_set.go` lines 221 to 225); the view selection runs twice and its result is never recorded (`views.go` lines 149, 297 and 326) | Shipped 2026-12-16: `Timings`, `Scope`, `View` and `Defaulted` on `LoadReport` (ADR-0068 amendment 4). The dashboard panel was declined: no demand signal |
| 2   | Ship a test-drive kit                              | Corroborates a parked row                 | `TODO_LIST.md` line 224 item (e) parks a `View` introspection accessor for tests; a consumer sends `HX-Target` by hand today (`htmx/htmx.go` line 101)                      | Stays parked in that row, extended by the missing half: a request builder with the real htmx headers. It opens with an ADR, as the row demands    |
| 3   | Named, scoped sockets in the layout hook           | New; not urgent                           | Both layout hooks take one content value (`adminui/layoutfunc.go` line 42, `dashboardui/layoutfunc.go` line 40)                                                               | `ROADMAP.md`, "Props-seam leftovers": generalize when a third extension axis arrives at the hook                                                 |
| 4   | A lifecycle ladder with counting guards            | Retracted in part                        | Consumer readiness waiters exist: `Config.HealthChecks` (`setup/config.go` lines 256 to 265), appended after the built-ins by `bundleReadinessChecks` (`setup/mount.go` lines 153 to 169) | Nothing to build. The payload names the pending stage already: every check is keyed by name (`readiness.go` lines 20 to 28 and 90 to 96)           |
| 5   | A role vocabulary for model fields                 | New; cheap                                | The Props guide had no vocabulary for the kinds of field a props struct holds                                                                                               | Shipped 2026-12-16: one paragraph in `docs/guides/query-set-to-templ.md`                                                                           |

Two more things the study confirmed rather than taught:

- **Diagnostics belong in an optional plugin.** ComponentJS ships its debugger as a plugin; `cqrs-htmx` ships its diagnostics as opt-in handlers and hooks and enforces no default (the library principle).
- **ADR-0068 enforces by construction what ComponentJS only marks.** ComponentJS labels fields with role markers; the props seam makes a query return data and a view render it, by type.

## 4. What Does Not Transfer

- **The component tree and its four-phase event delivery.** A server renders one response per request; there is no long-lived tree to walk.
- **Observer-driven DOM binding.** htmx swaps fragments; the server never holds client state.
- **The class system, the validation grammar and the spools.** Go types, `defer` and `context` cover them.
- **The lifecycle ladder as a server-side pattern.** A request has no states to climb; a projection lifecycle already exists (`projectionhost`), with its own status surface.

## 5. Source-Verified Semantics

The first study rested on the documentation. A second, read-only pass over the source on 2026-12-16 checked the semantics the learnings leaned on. Paths are relative to the clone at `c2de041c`; `S` is `src/core/component-3-patt-9-state.js`. Three passages were re-read in the main session after the pass (lines 83, 181 to 188 and 494 to 506 of `S`); the rest is reported by that pass and not re-read.

| Semantic                              | What the source does                                                                                                                                                                                      |
| ------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Where a guard lives                   | Per component and per method name, in `comp.__state_guards[method]`, created on first use (`S` lines 478 and 479), counted up and down (lines 485 and 490), deleted on deactivation (line 501)            |
| What a blocked transition does        | It returns and stays pending: the request stays in `_cs.state_requests` until it completes (`S` lines 114 to 126, 181 to 188, 272 to 279)                                                                  |
| How it resumes                        | A count that reaches zero deletes the slot and calls `_cs.state_progression()`, which re-spawns the pending requests (`S` lines 494 to 506, 110 to 131)                                                   |
| `await`                               | A one-shot subscription to the publish event `ComponentJS:state:<state>:enter` or `leave` (`S` lines 509 to 571); it fires asynchronously because publish dispatches through `setTimeout` (`component-3-patt-7-event.js` lines 349 to 353) |
| State transitions                     | Asynchronous by default (`sync` is false, `S` line 387): the request is enqueued and scheduled with `setTimeout(..., 0)` (lines 422 to 428)                                                               |
| Order of a multi-state transition     | Up: ascending, one enter per intermediate state, parent first (`S` lines 159 to 178). Down: descending, children first (lines 248 to 269)                                                                |
| Automatic raise and lower of children | `state_auto_increase` and `state_auto_decrease`, both off by default (`S` lines 369 and 370, 226 to 243, 327 to 343)                                                                                     |

Six discrepancies between source and documentation, found by the same pass:

1. `S` line 83 reads `result === "object"` where it means `typeof result === "object"`. The comparison can only be true for the string `"object"`, so the branch that guards the next lifecycle method of a promise-returning method is unreachable. `CHANGES` lines 22 to 24 announce that guard for 1.6.3.
2. `doc/component-api-9-states.txt` lines 137 to 146 present `direction` and `spool` of `await` as required; the implementation defaults them to `upward` and none (`S` lines 515 and 516).
3. `S` line 515 validates `direction` with `/^upward|downward$/`, which by alternation precedence accepts any string that starts with `upward` or ends with `downward`.
4. `doc/component-api-H-testdrive.txt` lines 199 and 200 name the leave direction `enter`; the implementation takes `leave` (`component.plugin.testdrive-await.js` lines 74 and 75).
5. The poll examples of the same document (lines 122 to 126, 244 to 248) show `check` as a function of `fulfill` and `reject`; the implementation calls it with no arguments and reads its return value (`component.plugin.testdrive-poll.js` lines 33 to 36).
6. `CHANGES` line 56 names the counterpart of `await` `unwait`; the method is `unawait` (`S` line 574).

The lesson for this repository is the one the first report already drew: a documented mechanism is a claim until its definition is opened.

## 6. Decisions and Dispositions

| Item                                   | Decision | Reason                                                                                                                   |
| -------------------------------------- | -------- | ------------------------------------------------------------------------------------------------------------------------ |
| Timing and selection on `LoadReport`   | Shipped  | Additive to one exported struct, no wire change, two independent sources (the 2026-11-28 wave and this study)           |
| Field vocabulary in the Props guide    | Shipped  | One paragraph; it names what every consumer of the seam already has to decide                                            |
| Test-drive kit with an introspection accessor | Parked, in `TODO_LIST.md` line 224 item (e) | New public API; the row asks for an ADR first                                                                       |
| Named slots at the layout hook         | Roadmap  | Two extension axes exist today; the third is the trigger                                                               |
| A dashboard panel for views            | Declined | A new panel and wire surface without a consumer asking for it                                                           |
| A default timing header                | Declined | The library never enforces a default a consumer might reject; `OnLoad` carries the data                                 |
| Lifecycle guards                       | Dropped  | The readiness seam already does the job, and it names the pending stage                                                 |

The plan, the execution ledger and the harvest ledger of the wave that shipped these two items are in `docs/planning/2026-12-16_19-07_SUPERB-componentjs-lessons-pareto-plan.md`.

## 7. Process Lessons

1. **Read the backlog before proposing.** Two of five learnings were already parked. A hit is corroboration, which is worth more than a "new" label: two independent sources for one item are a priority signal.
2. **Open the definition behind a gap claim.** A grep of call sites shows where a thing is used, never what it does. The readiness seam was one function call away.
3. **Match each claim to its evidence.** "No shipped helper" instead of "cannot"; one bug as evidence instead of two.
4. **Write the durable artifact with the answer.** This note is the precedent the first answer skipped; the iroh note of 2026-08-02 is the one before it.
5. **Say when a library is dormant.** A reader who takes a dormant project for a living one plans around an upstream that will not answer.

## Appendix: Sources

- Repository facts: `gh api repos/rse/componentjs`, 2026-12-16.
- The clone at `c2de041c`: `README`, `CHANGES`, `VERSION`, `package.json`, `doc/component-api-*.txt`, `src/core/component-3-patt-9-state.js`, `src/core/component-3-patt-7-event.js`, `src/plugin/component.plugin.testdrive-*.js`.
- This repository: `query_set.go`, `views.go`, `readiness.go`, `htmx/htmx.go`, `setup/config.go`, `setup/mount.go`, `adminui/layoutfunc.go`, `dashboardui/layoutfunc.go`, `docs/adr/0068-props-seam-query-set-to-view-set.md`, `docs/guides/query-set-to-templ.md`, `TODO_LIST.md` line 224.
- The status report the study was corrected in: `docs/status/2026-12-16_14-55_componentjs-comparison-answered-two-learnings-already-parked-one-retracted-nothing-harvested_status.md`.
