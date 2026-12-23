# Product requirements — Version 1

LocalOps consolidates local Linux visibility and controlled management for developers and administrators. Primary target: Kali Linux, with Debian-compatible interfaces and a path to other distributions. It is local-first, offline-capable, unprivileged, and uses `http://127.0.0.1:9876` by default.

## Modules

1. **Overview:** OS, host, kernel, uptime, CPU, RAM, swap, storage, running containers, listening ports, running and failed services, top processes, history, recent activity; widget navigation.
2. **System:** total and per-core CPU, CPU metadata, load, physical and cached memory, swap, uptime, optional temperatures, battery and GPU, with history. Unsupported values differ from zero.
3. **Ports:** local socket inventory with protocol, state, binding, address family, PID/process where accessible, Docker mappings, loopback classification, search and filters. No scans or claims of confirmed remote reachability.
4. **Processes:** sortable inventory and restricted, confirmed termination of user-owned development processes with identity revalidation and protected targets.
5. **Docker:** containers, lifecycle metadata, health, ports, resources, Compose grouping, networks, volumes, logs, storage; confirmed start/stop/restart only. Absence and access denial are visible states.
6. **Services:** systemd visibility, failure status, enablement, uptime, permitted logs; confirmed start/stop/restart of explicitly allowed non-protected units using OS authorization.
7. **Storage:** mounts, partitions, filesystems, capacity, usage, disk I/O and visual breakdown. Directory scans bounded, cancellable and opt-in; no deletion.
8. **Network:** local interfaces, addresses, status, byte counters, transfer rates and history; no remote management or scanning.
9. **Activity:** startup, shutdown, module errors, management requests/outcomes, authorization failures and configuration changes, filtered with configurable retention and no secrets.
10. **Settings:** dark/light theme, collection interval, history retention, preferences, module availability, listening port and app information.

## Acceptance gates

- Real local data in production; simulated data only in explicit demo/test mode.
- Authenticated and origin/host/CSRF-protected API; validated operations and protected targets; local audit trail.
- Accessible responsive React interface with functional controls, loading/empty/error/stale states, search/sort, charts, confirmation and feedback.
- Single reproducible Go executable embeds production frontend; manual and optional systemd user-service modes documented.
- Automated backend/frontend/security/integration tests pass; release build and embedded serving verified; measured performance recorded.
- No unresolved critical/high security review findings. See `IMPLEMENTATION_PLAN.md` for sequencing.

## Engineering targets (unmeasured until benchmarked)

Default 2-second live refresh and 7-day history retention; idle CPU below 1%, backend memory below 50 MB where practical, local initial load below 2 seconds, and bounded database growth. Measurements must state reference hardware and method.
