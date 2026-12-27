# Changelog

All notable changes to the `setup` module. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.0.0/). This file starts
with v4.19.0; the earlier tags of this module shipped without release notes.

## [v4.19.0] - 2026-12-15

### Added

- **`Config.SyncPullPath` mounts the read half of the frontend sync protocol (ADR-0056, 2026-11-30).** The pull answers from the shared journal with a cursor, a permission filter and an ETag, and `Config.SyncPullFilter` is REQUIRED beside it: `New` rejects a pull path without a filter (`setup.invalid_config`), because the identity journal carries payloads and an unfiltered pull would expose every one of them. The shell then serves the two offline-sync scripts; their paths default to `/sync-client.js` (`Config.SyncClientPath`) and `/sync-worker.js` (`Config.SyncWorkerPath`).
- **`Config.CommandStore` and `Config.QueryStore` feed the dashboard's command and query audit panels (2026-11-26).** Each store must be able to list its whole trail (`command.CommandJournal`, `query.QueryJournal`). `New` rejects both while `DisableService` or `DisableDashboard` is set, where the panels they feed are not built and the stores would be ignored.
- **`Config.OAuth2RoleMapper` forwards an IdP-driven role mapping into `usermgmt.ServiceConfig` (2026-12-04).**
- **A Ginkgo suite pins the `Config` contract (2026-12-07):** `config_contract_spec_test.go` and `consumer_journey_spec_test.go` are black-box specs, and `testdata/exported_api_surface.golden` pins the exported API surface.

### Fixed

- **Three flattened config fields were silently dropped (2026-12-07): `UserViewCache`, `ProjectionHostOptions` and `CommandMiddleware`.** Beside an adopted `Service`, beside a `ServiceConfig` and in the shell mode (`DisableService`) the bundle accepted the config and ignored the value. They now count as service-construction conflicts, so `New` names them; a flattened field that mirrors a `usermgmt.ServiceConfig` field must join that conflict table, or the suite is red.

### Changed

- Every audit-store rejection lives in one validator, `validateAuditStores` (2026-11-27). The messages are unchanged.
- The module declares `go 1.27` and moves with the December 2026 family train: root v4.20.0, usermgmt v4.22.0, identity-model v4.19.0, adminui v4.19.0, dashboardui v4.19.0, loginpage v4.19.2, datastar v4.13.1, go-cqrs-lite otel v4.5.5 and go-etag v0.7.0.
