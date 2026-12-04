# docs/screenshots/ — captured UI renders

**Rule:** the e2e batteries re-capture these files every run and their bytes churn at an identical render — the test verdicts are the render-behavior proof, never byte equality (AGENTS.md, 2026-11-21).
Light and dark are 1280×900 desktop captures; mobile is a 375×812 full-page capture.
Everything below is written by the two Playwright specs named in the table; nothing here is committed as a deliberate render change unless the battery verdict says so.

| file                                                                   | what it shows                                          | captured by                           |
| ---------------------------------------------------------------------- | ------------------------------------------------------ | ------------------------------------- |
| [light/admin-tenant-detail.png](light/admin-tenant-detail.png)         | admin tenant detail: access, identity, lifecycle cards | `e2e/tests/admin-screenshots.spec.ts` |
| [light/admin-tenants.png](light/admin-tenants.png)                     | admin tenants list with lifecycle chips and switcher   | `e2e/tests/admin-screenshots.spec.ts` |
| [light/admin-user-detail.png](light/admin-user-detail.png)             | admin user detail: roles, tenants, auth surfaces       | `e2e/tests/admin-screenshots.spec.ts` |
| [light/admin-users.png](light/admin-users.png)                         | admin users list page                                  | `e2e/tests/admin-screenshots.spec.ts` |
| [light/dashboard-aggregates.png](light/dashboard-aggregates.png)       | aggregates page, light mode, full page                 | `e2e/tests/screenshots.spec.ts`       |
| [light/dashboard-commands.png](light/dashboard-commands.png)           | command inbox page, light mode, full page              | `e2e/tests/screenshots.spec.ts`       |
| [light/dashboard-dead-letters.png](light/dashboard-dead-letters.png)   | dead-letter queue page, light mode, full page          | `e2e/tests/screenshots.spec.ts`       |
| [light/dashboard-events.png](light/dashboard-events.png)               | event store browse page, light mode, full page         | `e2e/tests/screenshots.spec.ts`       |
| [light/dashboard-overview.png](light/dashboard-overview.png)           | dashboard landing page, light mode, full page          | `e2e/tests/screenshots.spec.ts`       |
| [light/dashboard-projections.png](light/dashboard-projections.png)     | projections status page, light mode, full page         | `e2e/tests/screenshots.spec.ts`       |
| [light/dashboard-queries.png](light/dashboard-queries.png)             | query side page, light mode, full page                 | `e2e/tests/screenshots.spec.ts`       |
| [light/dashboard-snapshots.png](light/dashboard-snapshots.png)         | snapshots page, light mode, full page                  | `e2e/tests/screenshots.spec.ts`       |
| [light/dashboard-time-travel.png](light/dashboard-time-travel.png)     | time-travel query page, light mode, full page          | `e2e/tests/screenshots.spec.ts`       |
| [dark/admin-tenant-detail.png](dark/admin-tenant-detail.png)           | tenant detail card stack, dark mode                    | `e2e/tests/admin-screenshots.spec.ts` |
| [dark/admin-tenants.png](dark/admin-tenants.png)                       | tenants list with lifecycle chips, dark mode           | `e2e/tests/admin-screenshots.spec.ts` |
| [dark/admin-user-detail.png](dark/admin-user-detail.png)               | user detail: roles, tenants, auth, dark mode           | `e2e/tests/admin-screenshots.spec.ts` |
| [dark/admin-users.png](dark/admin-users.png)                           | users list page, dark mode                             | `e2e/tests/admin-screenshots.spec.ts` |
| [dark/dashboard-aggregates.png](dark/dashboard-aggregates.png)         | aggregates page, dark mode, full page                  | `e2e/tests/screenshots.spec.ts`       |
| [dark/dashboard-commands.png](dark/dashboard-commands.png)             | command inbox page, dark mode, full page               | `e2e/tests/screenshots.spec.ts`       |
| [dark/dashboard-dead-letters.png](dark/dashboard-dead-letters.png)     | dead-letter queue page, dark mode, full page           | `e2e/tests/screenshots.spec.ts`       |
| [dark/dashboard-events.png](dark/dashboard-events.png)                 | event store browse page, dark mode, full page          | `e2e/tests/screenshots.spec.ts`       |
| [dark/dashboard-overview.png](dark/dashboard-overview.png)             | dashboard landing page, dark mode, full page           | `e2e/tests/screenshots.spec.ts`       |
| [dark/dashboard-projections.png](dark/dashboard-projections.png)       | projections status page, dark mode, full page          | `e2e/tests/screenshots.spec.ts`       |
| [dark/dashboard-queries.png](dark/dashboard-queries.png)               | query side page, dark mode, full page                  | `e2e/tests/screenshots.spec.ts`       |
| [dark/dashboard-snapshots.png](dark/dashboard-snapshots.png)           | snapshots page, dark mode, full page                   | `e2e/tests/screenshots.spec.ts`       |
| [dark/dashboard-time-travel.png](dark/dashboard-time-travel.png)       | time-travel query page, dark mode, full page           | `e2e/tests/screenshots.spec.ts`       |
| [mobile/dashboard-aggregates.png](mobile/dashboard-aggregates.png)     | aggregates page at mobile width, full page             | `e2e/tests/screenshots.spec.ts`       |
| [mobile/dashboard-commands.png](mobile/dashboard-commands.png)         | command inbox page at mobile width, full page          | `e2e/tests/screenshots.spec.ts`       |
| [mobile/dashboard-dead-letters.png](mobile/dashboard-dead-letters.png) | dead-letter queue page at mobile width, full page      | `e2e/tests/screenshots.spec.ts`       |
| [mobile/dashboard-events.png](mobile/dashboard-events.png)             | event store browse page at mobile width, full page     | `e2e/tests/screenshots.spec.ts`       |
| [mobile/dashboard-overview.png](mobile/dashboard-overview.png)         | dashboard landing page at mobile width, full page      | `e2e/tests/screenshots.spec.ts`       |
| [mobile/dashboard-projections.png](mobile/dashboard-projections.png)   | projections status page at mobile width, full page     | `e2e/tests/screenshots.spec.ts`       |
| [mobile/dashboard-queries.png](mobile/dashboard-queries.png)           | query side page at mobile width, full page             | `e2e/tests/screenshots.spec.ts`       |
| [mobile/dashboard-snapshots.png](mobile/dashboard-snapshots.png)       | snapshots page at mobile width, full page              | `e2e/tests/screenshots.spec.ts`       |
| [mobile/dashboard-time-travel.png](mobile/dashboard-time-travel.png)   | time-travel query page at mobile width, full page      | `e2e/tests/screenshots.spec.ts`       |
