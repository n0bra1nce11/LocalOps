# LocalOps

**A local-first Linux operations dashboard for Kali and Debian-based systems.** See ports, processes, services, containers, storage and network activity on the machine running LocalOps from one browser tab.

LocalOps runs as an unprivileged user and serves a React interface from a single Go executable. It listens on `127.0.0.1:9876` by default, stores history in local SQLite, and needs no cloud account or external telemetry. Optional management actions are disabled until you explicitly allow individual targets.

> **Version 1:** The release scope includes local alerts, port baselines and the change timeline. The source-paired Linux candidate is verified; download the tagged assets from [GitHub Releases](https://github.com/n0bra1nce11/LocalOps/releases) once the release is published. See the [acceptance review](docs/V1_GATE_REVIEW.md).

## What it shows

| Page          | Information and controls                                                                                                                                      |
| ------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Overview**  | Host details, live CPU/memory/storage status, running container and service counts, listening ports, recent activity and resource history.                    |
| **System**    | Overall and per-core CPU, load, RAM, swap, uptime, and temperature, battery or GPU metrics when hardware and drivers expose them.                             |
| **Ports**     | Local TCP/UDP sockets, binding address, state, protocol, PID/process where accessible, and exact-match Docker port mappings. Search and filter the inventory. |
| **Processes** | PID, parent PID, owner, state, CPU, RAM amount and percentage, and start time. Search and sort by CPU, memory or PID.                                         |
| **Docker**    | Containers, Compose project groups, health, published ports, networks, volumes, on-demand stats, logs and storage totals when the local daemon is accessible. |
| **Services**  | System and user systemd service states, failures, uptime and permitted journal tails.                                                                         |
| **Storage**   | Mounted filesystems, partitions, capacity, usage and disk I/O; an optional bounded home-directory breakdown.                                                  |
| **Network**   | Local interfaces, addresses, status, byte counters, transfer rates and saved bandwidth history.                                                               |
| **Activity**  | LocalOps startup/shutdown, availability changes, read errors, authorization failures, settings changes and management action requests/outcomes.               |
| **Settings**  | Theme, collection interval, history retention, dashboard start page, navigation visibility, optional modules and loopback port.                               |

The Console interface has responsive top navigation, dark and light themes, searchable tables, status indicators, live charts and a keyboard skip link. Unavailable metrics are shown as unavailable rather than as zero. Production mode has no simulated data.

## Local change detection and alerts

Version 1 also includes three local observability features:

- On **Ports**, review the local listening inventory and choose **Save port baseline**. Type `SAVE PORT BASELINE` to confirm. A new TCP/UDP binding appears after two successful 15-second observations. Wildcard and other non-loopback bindings are labeled as local observations, not confirmed external reachability.
- On **Settings**, opt in to disk usage (fires at 90%, clears below 85%), failed-service and unhealthy-container alerts. The **Overview** shows active alerts and lets you acknowledge an episode. The desktop notification switch is separate and off by default; it requires an existing user session D-Bus notification service. A missing desktop session is shown as unavailable and does not affect monitoring.
- On **Overview** and **System**, **What changed?** lists new ports, service failures/recoveries, and observed container restarts/health transitions beside CPU and memory history. Nearby events are correlations, not proof of cause. The list links to the relevant module.

All monitoring remains local and unprivileged. Rules, active alert episodes, notification cooldowns and the port baseline are stored in the protected SQLite state. See the [observability design](docs/POST_V1_OBSERVABILITY.md) and [API](docs/API.md). The merged source has local and hosted CI evidence. The final release candidate and matching source are verified locally.

## Requirements

- Linux, initially tested with Kali and Debian-based distributions on amd64.
- Go 1.26, Node.js 20.19+, npm and a C compiler to build from source. Go 1.26.12 is the verified release toolchain. The SQLite driver uses CGO.
- A modern browser for `http://127.0.0.1:9876`.
- Docker and systemd are optional integrations. LocalOps reports when either is absent or inaccessible.

Build dependencies may need network access when first installed. The built dashboard and its bundled font do not need an external network connection for essential operation.

## Build and run

From a source checkout:

```sh
cd web
npm ci
cd ..
make build
read -rs LOCALOPS_PASS
printf '%s\n' "$LOCALOPS_PASS" | bin/localops init
unset LOCALOPS_PASS
bin/localops
```

At the `read` command, type a passphrase of at least 12 bytes and press Enter; it will not be echoed. `init` reads it from standard input instead of a command-line argument. Then open **http://127.0.0.1:9876** and sign in. Press Ctrl-C to stop manual mode.

LocalOps creates a protected credential in `${XDG_STATE_HOME:-$HOME/.local/state}/localops`. It runs without root privileges and refuses a non-loopback listener. Use `bin/localops -listen 127.0.0.1:PORT` to select another local port. Settings saved in the dashboard take effect after restart; explicit CLI flags take precedence.

For an optional systemd **user** service, follow [installation and removal](docs/INSTALLATION.md). Building or running LocalOps does not install or enable that service automatically.

## Controlled actions

Monitoring is available without enabling management operations. Process termination, Docker lifecycle actions and systemd lifecycle actions require exact allowlists in a mode-0600 TOML configuration file, a restart, an authenticated session and a typed confirmation. The server rechecks target identity and relies on the current user's operating-system permissions.

- Processes: SIGTERM only for allowlisted, user-owned, non-protected process names; PID identity is checked with a pidfd.
- Docker: start, stop or restart only allowlisted full container IDs through the local Docker socket. LocalOps never changes Docker group or socket permissions.
- Services: start, stop or restart only allowlisted `user:name.service` or `system:name.service` units through systemd D-Bus. Existing OS authorization remains authoritative.

Actions are **off by default**. There is no arbitrary command execution, raw Docker API, container deletion, image pruning or automatic file cleanup. See the [configuration example](packaging/config.example.toml), [installation guide](docs/INSTALLATION.md) and [threat model](docs/THREAT_MODEL.md) before enabling actions.

## Data, privacy and limitations

- Metrics and audit history are stored locally in SQLite. The default collection interval is two seconds and the default retention is seven days; both are configurable.
- Docker and service logs are fetched only when opened. They may contain secrets from their producers, so LocalOps bounds their size and does not write their text to the activity database.
- A port bound to a non-loopback address is **not** proof that it is reachable from another machine. “Open as HTTP” opens a selected local port without first confirming it speaks HTTP.
- The Processes page reports memory **per process**. An application that runs multiple processes appears in multiple rows; LocalOps does not aggregate those rows into a per-application total.
- Temperature, battery and GPU metrics depend on available kernel/driver interfaces. Docker access depends on the current user's existing permissions.
- The current Linux amd64 candidate was built with the host's glibc. Validate it on the destination distribution before relying on it there.

LocalOps does not scan remote hosts or send analytics. See the [security review](docs/SECURITY_REVIEW.md) and [known limits in progress](docs/PROGRESS.md).

## Development and verification

```sh
make test                 # Go tests, Vitest, ESLint and Prettier
make e2e                  # Playwright against a disposable local instance
go test -race ./...
go vet ./...
make check-notices        # Third-party notice consistency
make integration-install  # Temporary-home install/login/serving smoke
```

`make e2e` uses `/usr/bin/chromium` by default; set `LOCALOPS_E2E_CHROMIUM` for another executable. Its test server and state are temporary. Management integration tests use fixtures or disposable environments; do not point them at existing host services, containers or processes. `make integration-docker` is an optional private-namespace Docker fixture with additional system prerequisites.

The expanded Version 1 candidate passed Go tests, Vitest 90/90, Playwright 7/7, disposable installation, focused race and security reviews. Earlier feature and merged-main hosted CI runs were reported successful by the owner; the final release revision needs its own hosted result. A 60-second idle check with alert rules off measured 0.300% of one core and 21.16 MiB sampled peak backend RSS; the cold authenticated dashboard render measured 122 ms locally. These are recorded observations, not guarantees for every machine. See [testing](docs/TESTING.md) and [benchmarks](docs/BENCHMARKS.md) for methods and limits.

After a verified commit, `make package-candidate` creates a local Linux archive and checksum under `dist/`. A public binary must be paired with the matching source revision. The source-paired candidate and checksums are recorded in [release validation](docs/RELEASE_VALIDATION.md) and [testing](docs/TESTING.md).

## Project documentation

| Document                                                                            | Purpose                                         |
| ----------------------------------------------------------------------------------- | ----------------------------------------------- |
| [Product requirements](docs/PRD.md)                                                 | Version 1 scope and acceptance criteria         |
| [Architecture](docs/ARCHITECTURE.md) and [decisions](docs/DECISIONS.md)             | Module boundaries and major tradeoffs           |
| [API](docs/API.md)                                                                  | REST/SSE routes and response behavior           |
| [Installation](docs/INSTALLATION.md)                                                | Manual setup, optional user service and removal |
| [Threat model](docs/THREAT_MODEL.md) and [security review](docs/SECURITY_REVIEW.md) | Trust boundaries, controls and residual risks   |
| [Progress](docs/PROGRESS.md) and [roadmap](docs/ROADMAP.md)                         | Current state and future work                   |

## Contributing and license

Read [CONTRIBUTING.md](CONTRIBUTING.md) before changing code. Security concerns should follow [SECURITY.md](SECURITY.md); do not put sensitive findings or logs in a public issue.

LocalOps project code is licensed under [GPL-3.0-only](LICENSE). Dependencies keep their own licenses; the runtime inventory is in [THIRD_PARTY_NOTICES.txt](THIRD_PARTY_NOTICES.txt). The roadmap includes broader distribution support, richer GPU metrics and optional future alert rules. Remote access would require a separate security design.
