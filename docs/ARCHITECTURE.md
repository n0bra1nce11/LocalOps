# Architecture

LocalOps is a modular Go monolith. `cmd/localops` owns startup and shutdown. Internal packages own configuration, authentication and middleware, collectors, history, integrations, audit, and management policy. A React/TypeScript frontend consumes versioned REST endpoints and a live update stream. Production assets are embedded in the Go binary.

```text
Browser → localhost HTTP middleware → REST / SSE handlers → module interfaces
                                         ↘ SQLite history + audit
Collectors → procfs/sysfs, local sockets, Docker SDK, systemd D-Bus
Management policy → exact operation + target checks → OS-authorized adapter
```

Optional integrations return `available`, `unavailable`, or `permission_denied` with a timestamp. A collector failure is isolated from other modules. Collection uses context deadlines, bounded concurrency and snapshots. History writes are serialized through SQLite and pruned by retention policy.

Storage separates mounted-filesystem usage from an on-demand partition inventory. The latter reads bounded, cancellable metadata from `/sys/class/block` and includes unmounted partitions. Missing capacity remains null rather than becoming zero. No disk mutation or directory walk outside sysfs is required.

The system SSE endpoint has four concurrent stream slots. While any stream is connected, one shared worker collects a bounded system snapshot at the configured interval and sends its latest frame through a one-item channel to each subscriber. Slow subscribers skip older frames. The worker stops after the final subscriber leaves or the application shuts down; a later subscriber starts a new worker. Each HTTP stream revalidates its own session before writing every frame and closes on request or application shutdown. The frontend opens one EventSource connection and uses two-second polling if it fails. Connected CPU still includes independent browser polling of other modules.

The HTTP listener defaults to IPv4 loopback. Configuration can change the port, but Version 1 will not allow a non-loopback bind. A five-second header timeout, ten-second request read timeout and 16 KiB configured header cap bound slow or oversized clients; no server-wide write timeout is used because system SSE responses may remain open. A first-run password setup uses a local terminal flow; browser sessions use HttpOnly SameSite cookies, a CSRF token, and exact origin/host validation. Management routes require a recent confirmation bound to operation and target. No arbitrary shell or raw Docker API is exposed.

The main executable remains unprivileged. Docker access uses only existing permissions. Systemd management uses D-Bus and existing authorization. App state lives below the user's XDG state/config locations with restrictive permissions. No automatic service installation occurs.

Linux-specific collectors sit behind small interfaces so other distributions can replace platform-specific readers. REST responses distinguish missing metrics from numeric zero. The first implemented slice may use a smaller subset of these boundaries and grow incrementally.
