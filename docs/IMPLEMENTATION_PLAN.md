# Version 1 implementation plan

The mission specification and `PRD.md` bind product scope. On 2026-12-28 the owner included the already merged alert, port-baseline, and timeline features in Version 1. Release verification must now use a candidate containing those features; see `V1_GATE_REVIEW.md`. Work is tracked in `PROGRESS.md` and committed in verified increments. Each behavioral increment follows test → observed failure → implementation → passing test → review → commit.

## Priority order and acceptance

1. **Secure foundation:** Go module, config validation, loopback listener, local auth/session/CSRF/host checks, structured logging, state permissions, migrations and audit. Test invalid config, unauthenticated reads, rejected origins/hosts, malformed writes and permissions.
2. **Core host data:** system/procfs metrics and history, storage/network collectors, socket inventory, process inventory. Use fixtures for variable OS data; unavailable metrics differ from zero.
3. **Optional integrations:** Docker SDK and systemd D-Bus read adapters with mocks, timeouts and unavailable states. No host lifecycle changes.
4. **Frontend:** React/Vite/TypeScript strict app, navigation/pages for ten modules, authenticated live data, charts, accessible tables, theme, stale/error states and responsive layout. Vitest/Playwright cover journeys.
5. **Controlled management:** narrow process, Docker and service operations behind permission/identity checks, explicit confirmation and audit. Integration tests use fakes or disposable environments.
6. **Release:** embedded frontend, single executable, CI, race/lint/E2E/security checks, installation/removal docs, performance benchmark, final review and release notes.

## Near-term increment contracts

### Increment 1: Config and secured HTTP foundation

Files: `cmd/localops/main.go`, `internal/config/*`, `internal/httpapi/*`, tests beside packages. Deliver validated localhost address and intervals, health endpoint and secure defaults. Sensitive endpoints remain absent until session authentication is implemented. Tests demonstrate rejection of remote bind, invalid port/interval, hostile Host/Origin and bad methods. Run `go test ./...` before committing.

### Increment 2: Actual system snapshot

Files: `internal/system/*` and API integration. Deliver hostname, OS/kernel, uptime, CPU/load, memory/swap with explicit nulls for unavailable fields. Use procfs fixture parsing tests and an authenticated HTTP response test. Run `go test ./...` before committing.

### Increment 3: Persistence and session auth

Files: `internal/store/*`, `internal/auth/*`, API integration. Deliver SQLite migrations, protected local setup, password hash, session cookies, CSRF and audit with retention. Tests cover migrations, auth failures, CSRF, retention and file permissions.

Later increments follow the priority list above and must define fixture-based tests and acceptance before implementation. A cross-module review checks cancellation, stale snapshots, disclosure, and optional integration failure. No benchmark target is claimed until measured.
