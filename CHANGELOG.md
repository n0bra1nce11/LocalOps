# Changelog

## 1.0.0 — release candidate (unpublished)

- Added opt-in disk, failed-service and unhealthy-container alerts with persisted active episodes, acknowledgement, hysteresis, two-sample transitions and optional session D-Bus desktop delivery.
- Added confirmed local listening-port baselines and new-binding detection without network scanning.
- Added a bounded “What changed?” timeline beside resource history for new ports, service changes and container health/restart observations.

- Integrated the owner's Console dashboard redesign, including responsive top navigation, compact metric panes, segmented meters, and an offline bundled JetBrains Mono font.
- Added a keyboard skip link and prevented long storage values from clipping on narrow screens.

- Improved light-theme contrast for green status badges after a live-data axe regression in the keyboard browser journey.

- Selected GPL-3.0-only for LocalOps project code and included the license in candidate bundles.

- Added visible Docker Compose project groups and a filter that returns to All when the selected group disappears during a refresh.
- Aligned systemd action inspection with optional empty service descriptions while retaining required unit identity fields.
- Added a PRD interface checklist and deterministic local candidate packaging command.

- Established Version 1 requirements, architecture, security model and implementation backlog.
- Added protected localhost startup, session authentication, procfs system/port visibility, and an initial embedded React dashboard.
- Added authenticated read-only process inventory and its dashboard page.
- Added mounted filesystem usage and local network interface monitoring pages.
- Added SQLite migrations, metric history, audit event storage and retention pruning primitives.
- Connected timed metric sampling, authenticated history/activity APIs, and saved-data dashboard views.
- Added ten integrated dashboard pages with responsive navigation, dark/light themes, live system events, history charts, searchable and sortable inventories, unavailable states, confirmation dialogs and action feedback.
- Added per-core CPU, optional temperature/battery/GPU metrics, local socket and process details, mounted and unmounted storage visibility, disk I/O, bounded opt-in home scan, and local network traffic history.
- Added Docker container, network, volume, log, resource and storage visibility, plus systemd service state, uptime and bounded journal reads.
- Added default-off, allowlisted process termination, Docker start/stop/restart, and systemd start/stop/restart with identity checks, typed confirmation, OS permission enforcement, CSRF and audit outcomes.
- Added owner-only config and SQLite state, configurable retention, protected settings, module availability controls, and optional systemd user-service packaging.
- Added Go, Vitest and Playwright coverage, lint and format gates, race and vet checks, reproducible embedded builds, and disposable benchmarks.
- Exercised process termination against a test-owned child and Docker start/stop against a daemon confined to private namespaces. Later, a disposable Kali VM verified Docker start/restart/stop on a private daemon and user-systemd start/restart/stop on a temporary unit.
- Measured idle backend use for 60 seconds on a quiet disposable Kali VM: 0.067% of one core and 18.24 MiB sampled peak RSS.
- Pinned the CI runner to Ubuntu 24.04 after the first private run reached Playwright's unsupported Ubuntu 26.04 browser installer; updated checkout and setup actions to Node 24 based releases.
- Pinned CI Go to 1.26.12 after the next private run selected 1.26.11 and `govulncheck` identified three fixed standard-library vulnerabilities.
- Moved sandboxed Chromium CI to Ubuntu 22.04 after Ubuntu 24.04 AppArmor blocked browser startup; no browser sandbox or host protection was disabled.
- Added generated full-text third-party notices for runtime Go/npm dependencies and vendored D3 code, with a CI freshness check and candidate-bundle inclusion.
- Verified a native disposable Debian 13.8 VM: temporary install and authentication, 11 read-only API routes, graceful Docker absence, and test-owned user-systemd start/restart/stop; added a guarded repeatable read-only probe.
- Enforced hard JSON body limits on login, Settings writes and management actions after regression tests exposed acceptance of oversized trailing bodies.
- Protected user-owned `systemd-*` and `dbus-broker` processes from dashboard termination even if their names are manually allowlisted.
- Distinguished an unconfigured swap device from a measured zero-percent swap usage in the System and Overview panels.
- Replaced Overview's fixed two-second claim with the active collection interval and an explicit unavailable state when Settings cannot be read.
- Updated transitive OpenTelemetry modules to 1.47.0 after the Go vulnerability scanner found a reachable trace advisory; the repeat source scan reported no affected vulnerabilities.
- Added a disposable installation smoke test covering permissions, unit syntax, authentication, embedded serving and graceful shutdown.
- Added a Settings About section showing the dashboard version from package metadata and its local execution/storage model.
- Rejected protected process names in the manual termination allowlist so Settings cannot offer actions the runtime policy will always deny.
