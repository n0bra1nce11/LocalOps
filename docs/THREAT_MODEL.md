# Threat model

Assets: process and container metadata, local service state, metrics, settings, authentication material, SQLite history, and management authority. Boundaries: browser ↔ loopback HTTP, API ↔ OS, API ↔ Docker socket, API ↔ systemd D-Bus, API ↔ SQLite/filesystem.

| Threat | Control | Verification |
| --- | --- | --- |
| Malicious website calls loopback API | Exact Host/Origin checks, SameSite session, CSRF on writes, no permissive CORS | HTTP security tests |
| A local client holds an HTTP request body open after sending headers | Ten-second server request read timeout in addition to the five-second header timeout; streaming responses have no global write timeout | Disposable slow-body socket test and SSE tests |
| A local client sends oversized HTTP headers to consume parser memory | 16 KiB configured header cap; malformed oversized requests are rejected before API handlers | Disposable oversized-header socket test |
| A valid JSON write hides trailing data past a decoder read limit | Hard 2048-byte login and 4096-byte management/Settings body caps with a second decode requiring EOF | Login and Docker-action oversized trailing-body regressions, existing write-route tests |
| Opening another local service receives a port-shared dashboard cookie | Explicit Open as HTTP links use `localhost`, distinct from the numeric loopback host that owns the dashboard cookie; links use `noopener noreferrer` | local URL eligibility and rendered-link tests |
| Local user reads app state | 0700 directories, 0600 config/database, password hash only | permission tests |
| Session theft/replay | HttpOnly cookie, Secure with HTTPS, expiry, CSRF binding, logout | auth tests |
| Unsafe process termination or PID reuse | default-off allowlist, configuration rejection and runtime protection of infrastructure names (including truncated `systemd-*` names and `dbus-broker`), ownership check, typed confirmation, pidfd with identity recheck, SIGTERM only | configuration and policy regressions, adapter and API tests with fake signaling; real pidfd SIGTERM test against a test-owned disposable child |
| Docker socket grants broad authority | existing permissions only, default-off full-ID allowlist, inspect identity/state, exact operations, typed confirmation, no raw API | policy, adapter, API and UI tests with fake clients; official SDK transport test against a disposable Unix socket fixture; start/stop against a daemon in private user/mount/PID/network/cgroup namespaces |
| Privilege escalation through services | allowlist, non-protected units, existing D-Bus authorization, no shell; action inspection requires unit ID, absolute fragment path and active state, while description may be empty | policy tests with fake buses and a private D-Bus transport fixture with a fake manager; missing-field regressions |
| SQL injection or unbounded growth | parameterized statements, migrations, retention | database tests |
| Sensitive data in logs/API | minimal inventory responses, no environment/token capture, authenticated and bounded on-demand container and service logs, lifecycle details reduced from inspect to times/state only, no log text in audit, no-store header | disclosure, log and Docker-details API tests |
| On-demand read errors leak target text or flood activity | record only module and generic `read_error`/`failed` state; coalesce to one event per module per five minutes; omit target and source error text; skip canceled clients | on-demand failure, cancellation, cooldown and concurrency tests |
| Unexpected input is silently ignored on inventory reads | Authenticated inventory and Settings reads reject query strings they do not use; parameterized reads validate their keys | inventory query route test, parameter-validation tests |
| Optional integration hangs/crashes | deadlines, recoverable errors, bounded workers | timeout tests |
| Unmounted partition metadata reveals device layout or a malformed sysfs entry consumes resources | session-gated on-demand API, no user-supplied path, 512-entry/64-byte value limits and request cancellation; no block-device writes | sysfs fixture, API authorization and unavailable-state tests |
| Long-lived stream outlives authorization or exhausts workers | session recheck per event, four-client limit, context cancellation and shutdown signal | SSE authentication, revocation and browser tests |
| Client disconnect loses management action outcome | pre-action audit write must succeed; outcome write uses an independent bounded context after the action | cancellation regression test, HTTP race suite |
| Client disconnect loses saved settings outcome | pre-save audit write must succeed; post-save outcome uses an independent bounded context | saved-file and post-save cancellation test, command race suite |
| Malformed or ambiguous query changes read scope | strict query parsing, key and cardinality checks, bounded values | authenticated API regression tests for unknown, duplicate and malformed parameters |
| Vulnerable transitive SDK code is reachable through Docker calls | Pinned fixed OpenTelemetry 1.47.0 modules; run official Go source vulnerability scan during dependency review | `govulncheck@v1.11.0 ./...` initially found GO-2026-6974 in reachable trace symbols and reported zero affected vulnerabilities after upgrade; a remaining x/sys advisory applies to Windows only |

This is an initial model, not a completed security review. Residual risks include other local users with browser-profile access, privileged Docker group membership, secrets printed into container or service logs, a local service redirecting the browser to the numeric dashboard host, storage failure during an outcome audit write, and Linux permission differences by distribution.
