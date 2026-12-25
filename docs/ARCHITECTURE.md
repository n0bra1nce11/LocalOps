# Architecture

LocalOps is a modular Go monolith. `cmd/localops` owns startup and shutdown. Internal packages own configuration, authentication and middleware, collectors, history, integrations, audit, and management policy. A React/TypeScript frontend consumes versioned REST endpoints and a live update stream. Production assets are embedded in the Go binary.

```text
Browser → localhost HTTP middleware → REST / SSE handlers → module interfaces
                                         ↘ SQLite history + audit
Collectors → procfs/sysfs, local sockets, Docker SDK, systemd D-Bus
Management policy → exact operation + target checks → OS-authorized adapter
```

Optional integrations return `available`, `unavailable`, or `permission_denied` with a timestamp. A collector failure is isolated from other modules. Collection uses context deadlines, bounded concurrency and snapshots. History writes are serialized through SQLite and pruned by retention policy.

The system SSE endpoint uses per-client snapshots at the configured interval, with four concurrent stream slots and a bounded per-sample context. The session is revalidated before each event. Streams close when the request or application context ends. The frontend opens one EventSource connection and uses two-second polling if it fails. Connected-client CPU and memory use remain to be benchmarked; the per-client collector cost is bounded by the stream limit.

The HTTP listener defaults to IPv4 loopback. Configuration can change the port, but Version 1 will not allow a non-loopback bind. A first-run password setup uses a local terminal flow; browser sessions use HttpOnly SameSite cookies, a CSRF token, and exact origin/host validation. Management routes require a recent confirmation bound to operation and target. No arbitrary shell or raw Docker API is exposed.

The main executable remains unprivileged. Docker access uses only existing permissions. Systemd management uses D-Bus and existing authorization. App state lives below the user's XDG state/config locations with restrictive permissions. No automatic service installation occurs.

Linux-specific collectors sit behind small interfaces so other distributions can replace platform-specific readers. REST responses distinguish missing metrics from numeric zero. The first implemented slice may use a smaller subset of these boundaries and grow incrementally.
