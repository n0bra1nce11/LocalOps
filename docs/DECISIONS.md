# Architectural decisions

## ADR-001 — Modular monolith and REST/SSE

Use one Go process with module boundaries and a React client. REST supports explicit validation; SSE suits one-way live metrics. No broker or microservice deployment is needed.

## ADR-002 — Localhost-only Version 1

Reject non-loopback listeners even when configured. Remote access requires a separate TLS, identity and threat-model scope. Port is configurable.

## ADR-003 — OS authorization is authoritative

No automatic Docker group or socket permission changes, privilege escalation, or shell passthrough. Operations fail if the existing user lacks permission.

## ADR-004 — Explicit unavailability

Collectors return status/timestamp with nullable optional values. Missing temperature, battery, GPU, Docker or permissions are never rendered as numeric zero.

## ADR-005 — Development baseline

Workspace provides Go 1.26.12, Go 1.27.5, and Node 20.20.2. The installed Go 1.27.5 fails to resolve standard-library packages here, so development uses Go 1.26.12. Dependencies will be pinned and documented when added.

## ADR-006 — SQLite driver

Use `github.com/mattn/go-sqlite3` v1.14.34 through `database/sql`. This adds a C compiler requirement for builds (`CGO_ENABLED=1`) but keeps SQLite in the executable and avoids the larger pure-Go runtime footprint. The driver and its checksum are pinned in `go.mod`/`go.sum`. Revisit if release portability or measured idle memory misses target.

## ADR-007 — systemd D-Bus visibility

Use `github.com/coreos/go-systemd/v22` v22.8.0 for system and user service inventory. The adapter opens each existing D-Bus connection on demand, lists loaded units and installed unit files, then closes it. The API exposes only normalized `.service` fields and scope status; raw D-Bus access and mutating methods are absent. Collection errors are isolated per scope. No host service operation is performed during collection or tests.
