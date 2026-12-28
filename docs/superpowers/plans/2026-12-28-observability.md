# Post-Version 1 Observability Implementation Plan

> **For agentic workers:** Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add local listening-port baselines, deduplicated alerts with opt-in Linux desktop notifications, and an event timeline beside resource graphs.

**Architecture:** A small backend observation engine compares bounded collector snapshots and persists transitions in the existing protected SQLite store. Authenticated REST reads and CSRF-protected writes expose baseline/rule/acknowledgement state. React renders alerts, settings and timeline annotations; all detection continues without an open tab.

**Tech Stack:** Go, procfs, systemd D-Bus, local Docker SDK, SQLite, React/TypeScript, Recharts, Vitest and Playwright.

**Spec:** `docs/POST_V1_OBSERVABILITY.md`.

## Global Constraints

- No scanning, remote connection, host management operation or privilege change.
- Keep optional integrations and desktop notification delivery nonfatal.
- Use existing session, Host, Origin, CSRF and bounded-body middleware patterns.
- Keep `HANDOVER.md` local and ignored; update `docs/PROGRESS.md` and commit verified increments.

## Review Focus

- First run without an approved baseline: no port alert.
- Temporary port or collector failure: no false fire or clear.
- Repeated failing snapshots: one alert episode, one desktop notification.
- Multiple browser tabs: no duplicate system notification.
- Unavailable Docker/systemd/desktop session: show unavailable and preserve prior state.

## Task 1 — Port baseline and transition core

**Files:** `internal/observability/ports.go`, `internal/observability/ports_test.go`, `internal/store/store.go`, `internal/store/store_test.go`.

- [x] Write fixture tests for normalized TCP/UDP binding keys, two consecutive new observations, duplicate suppression, absent baseline and replacement; run them and observe expected failures. Collector errors are exercised at the worker boundary in Task 2.
- [x] Add protected SQLite baseline persistence and retained transition event type with migration/retention tests; run store tests and observe expected failures.
- [x] Implement only the interfaces exercised by the tests: `Bindings([]ports.Socket) []PortBinding`, `(*PortDetector).Observe([]PortBinding) []PortBinding`, and store baseline/event methods.
- [x] Run focused Go tests, full Go suite and race tests; review failure behavior, document and commit.

## Task 2 — Background collection and guarded API

**Files:** `cmd/localops/main.go`, `internal/httpapi/httpapi.go`, focused route/worker tests, `web/src/App.tsx` and a Ports component.

- [x] Write failing tests for authenticated baseline read, CSRF/Origin/confirmation on baseline creation, malformed bodies and unavailable collection.
- [x] Add an independent bounded port worker, wire the detector/store, then expose normalized baseline and new-port reads plus the narrow baseline replacement action.
- [x] Add a Ports UI for reviewing new bindings and setting the baseline; write rendering/action tests first.
- [x] Run relevant Go/Vitest/browser checks, audit no host writes, document and commit.

## Task 3 — Stateful rule engine and notification delivery

**Files:** `internal/observability/alerts.go`, store migration/methods, `internal/observability/notifications.go`, worker and API tests, Settings/Overview UI tests.

- [ ] Write failing tests for disk threshold/hysteresis, failed service, unhealthy container, two-sample transitions, acknowledgement, unavailable inputs and notification cooldown.
- [ ] Implement persisted rule/episode state with an independent bounded sampler; keep alert rules and desktop delivery off by default.
- [ ] Test a fake session D-Bus notification service before adding a narrow `org.freedesktop.Notifications.Notify` adapter; never invoke a real host notification in tests.
- [ ] Add authenticated alert reads and guarded rule/acknowledgement writes; test auth, CSRF and body limits before implementation.
- [ ] Add rule controls and alert status to Settings/Overview; test frontend behavior, run full relevant suites, document and commit.

## Task 4 — Event timeline and final verification

**Files:** event store/observer tests, `web/src/HistoryPlot.tsx`, Overview/System/Activity UI tests, API/docs.

- [ ] Write failing tests for service failure/recovery, container restart/health changes, timeline ordering/filtering and bounded retention.
- [ ] Persist only normalized transition metadata; add authenticated bounded timeline read.
- [ ] Render accessible event markers/list beside CPU/memory charts with links to affected modules and explicit correlation wording; test light/dark and mobile behavior.
- [ ] Run Go/Vitest/Playwright, race/vet, notices, audits and disposable idle benchmark; fix findings, update docs/progress/local handover, commit and push.
