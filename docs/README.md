# docs/ — documentation map

**Start here:** the session-start runbook [runbooks/session-start.md](runbooks/session-start.md), the master plan [planning/2026-12-02_05-16_SUPERB-whole-backlog-pareto-plan.md](planning/2026-12-02_05-16_SUPERB-whole-backlog-pareto-plan.md), the root [../CURRENT_FOCUS.md](../CURRENT_FOCUS.md), and [gotchas.md](gotchas.md).
`*/archived/` directories are closed history — not documentation, kept out of the reading path (AGENTS.md).

## Sub-directories

| path                                                       | purpose                                          | read first                                                                                                                                                             |
| ---------------------------------------------------------- | ------------------------------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| [adr/](adr/)                                               | numbered architecture decision records           | [adr/INDEX.md](adr/INDEX.md)                                                                                                                                           |
| [analysis/](analysis/)                                     | static-analysis ratchet findings                 | [analysis/README.md](analysis/README.md)                                                                                                                               |
| [architecture-understanding/](architecture-understanding/) | HTML deep-dives on module composability          | [architecture-understanding/2026-08-09_05-36_module-integration-composability.html](architecture-understanding/2026-08-09_05-36_module-integration-composability.html) |
| [benchmarks/](benchmarks/)                                 | performance benchmark notes and results          | [benchmarks/README.md](benchmarks/README.md)                                                                                                                           |
| [brainstorming/](brainstorming/)                           | dated HTML research and ideation decks           | [brainstorming/2026-06-21_actor-tenant-impersonation-redesign.html](brainstorming/2026-06-21_actor-tenant-impersonation-redesign.html)                                 |
| [decisions/](decisions/)                                   | dated owner-decision notes for plan waves        | [decisions/2026-12-04_streamid-wire-form-decision.md](decisions/2026-12-04_streamid-wire-form-decision.md)                                                             |
| [design/](design/)                                         | feature design documents                         | [design/durable-scheduling.md](design/durable-scheduling.md)                                                                                                           |
| [drafts/](drafts/)                                         | unpolished drafts awaiting promotion or eviction | [drafts/2026-10-04-go-directive-patch-floor.md](drafts/2026-10-04-go-directive-patch-floor.md)                                                                         |
| [evaluations/](evaluations/)                               | library and option evaluations with verdicts     | [evaluations/catchup-subscriber-evaluation.md](evaluations/catchup-subscriber-evaluation.md)                                                                           |
| [feedback/](feedback/)                                     | staging folder for fresh owner feedback          | — (empty)                                                                                                                                                              |
| [guides/](guides/)                                         | how-to guides per subsystem                      | [guides/setup-vs-hand-wiring.md](guides/setup-vs-hand-wiring.md)                                                                                                       |
| [integrations/](integrations/)                             | external-library integration guides              | [integrations/go-cqrs-lite-middleware.md](integrations/go-cqrs-lite-middleware.md)                                                                                     |
| [migrations/](migrations/)                                 | storage and upgrade how-tos                      | [migrations/adding-mysql.md](migrations/adding-mysql.md)                                                                                                               |
| [modularization/](modularization/)                         | module-extraction proposals and execution plan   | [modularization/EXECUTION_PLAN.md](modularization/EXECUTION_PLAN.md)                                                                                                   |
| [planning/](planning/)                                     | historical plans and execution graphs            | [planning/README.md](planning/README.md)                                                                                                                               |
| [proposals/](proposals/)                                   | owner-decision packets and release-notes drafts  | [proposals/2026-12-04_owner-decision-packet.md](proposals/2026-12-04_owner-decision-packet.md)                                                                         |
| [recipes/](recipes/)                                       | end-to-end feature recipes                       | [recipes/offline-command-sync.md](recipes/offline-command-sync.md)                                                                                                     |
| [research/](research/)                                     | deep-dive research reports                       | [research/README.md](research/README.md)                                                                                                                               |
| [review/](review/)                                         | fleet-library code reviews                       | [review/libs/cqrs-htmx.md](review/libs/cqrs-htmx.md)                                                                                                                   |
| [reviews/](reviews/)                                       | historical audit and review reports              | [reviews/README.md](reviews/README.md)                                                                                                                                 |
| [runbooks/](runbooks/)                                     | operational runbooks                             | [runbooks/session-start.md](runbooks/session-start.md)                                                                                                                 |
| [screenshots/](screenshots/)                               | e2e-captured UI renders (bytes churn per run)    | [screenshots/README.md](screenshots/README.md)                                                                                                                         |
| [spikes/](spikes/)                                         | time-boxed spike outputs                         | [spikes/2026-11-24_adminui-idiomorph-tables/README.md](spikes/2026-11-24_adminui-idiomorph-tables/README.md)                                                           |
| [status/](status/)                                         | historical session snapshots                     | [status/README.md](status/README.md)                                                                                                                                   |

## Top-level documents

| file                                                       | purpose                                                |
| ---------------------------------------------------------- | ------------------------------------------------------ |
| [agents-notes.md](agents-notes.md)                         | long-form archive of the former AGENTS.md              |
| [ARCHIVE_EVICTED.md](ARCHIVE_EVICTED.md)                   | receipt of the executed docs-eviction pass             |
| [CORPUS_BASELINE](CORPUS_BASELINE)                         | docs line-count ratchet baseline (bumped deliberately) |
| [DOMAIN_LANGUAGE.md](DOMAIN_LANGUAGE.md)                   | the domain's ubiquitous language                       |
| [gotchas.md](gotchas.md)                                   | dated gotcha catalog — read before touching anything   |
| [goth-stack.md](goth-stack.md)                             | the GOTH stack overview                                |
| [LIBRARY_INTEGRATIONS.md](LIBRARY_INTEGRATIONS.md)         | report on integrated fleet libraries                   |
| [MIGRATION-v2-to-v3.md](MIGRATION-v2-to-v3.md)             | migrating from v2 to v3                                |
| [MIGRATION-v3-incremental.md](MIGRATION-v3-incremental.md) | migrating within v3 (v3.0 → v3.3)                      |
| [observability-wiring.md](observability-wiring.md)         | OpenTelemetry and Prometheus wiring                    |
| [PERMISSIONS.md](PERMISSIONS.md)                           | the permissions maturity system                        |
| [PERMISSIONS_BASELINE](PERMISSIONS_BASELINE)               | permissions-gate baseline                              |
| [snapshot-testing-options.md](snapshot-testing-options.md) | snapshot-testing options appraisal                     |
