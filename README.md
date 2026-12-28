# LocalOps

LocalOps is an in-development, local-first Linux operations dashboard for Kali and Debian-based systems. Version 1 targets a single Go executable with an embedded React interface, SQLite history, localhost-only access, and controlled management actions.

**Status:** active development. This is not a Version 1 release. See [progress](docs/PROGRESS.md), [implementation plan](docs/IMPLEMENTATION_PLAN.md), and [security model](docs/THREAT_MODEL.md).

## Development

Requires Go 1.26, Node 20.19+, npm, and a C compiler for the SQLite driver. No host service installation is performed by the build. The checked-in frontend build allows direct Go builds; `make build` refreshes the frontend before compiling.

```sh
cd web && npm ci && cd ..
make test
make build
read -rs LOCALOPS_PASS
printf '%s\n' "$LOCALOPS_PASS" | bin/localops init
unset LOCALOPS_PASS
bin/localops
```

`make e2e` runs Playwright against a disposable unprivileged LocalOps instance. It uses local Chromium at `/usr/bin/chromium` by default; set `LOCALOPS_E2E_CHROMIUM` for another executable. The test stops its server and removes its temporary state. `npm audit --audit-level=moderate` checks frontend dependencies. `make integration-install` checks the documented install layout, file permissions, unit syntax, login and embedded serving in a temporary home without enabling a service. `make integration-docker` optionally exercises Docker start and stop against a daemon in private user, mount, PID, network and cgroup namespaces; it requires unprivileged user namespaces, subordinate UID/GID ranges and the Docker CLI/daemon. It uses a temporary socket and image and never connects to the host Docker socket.

After committing a verified tree, `make package-candidate` builds an embedded executable and writes a deterministic local archive and SHA256 file below `dist/`. The archive includes the executable, license and [third-party notices](THIRD_PARTY_NOTICES.txt), installation/removal instructions, service template and configuration example. It is a development candidate, not a published release.

The server defaults to `127.0.0.1:9876`. `init` reads a passphrase from standard input and creates a mode-0600 credential file below the user state directory. It refuses an interactive terminal to avoid echoing the passphrase. The dashboard displays authenticated system, port, process, Docker, systemd service, storage and local interface data, plus saved resource history and application activity. Settings can save the loopback address, collection interval and history retention to a protected TOML file; restart to apply them. Process termination, Docker and systemd start/stop/restart require manually configured allowlists and explicit confirmation. Process termination was exercised against a test-owned child; Docker start/restart/stop and user-systemd start/restart/stop were exercised in a disposable Kali VM with private test targets. Release quality gates remain open; see [Version 1 acceptance review](docs/V1_GATE_REVIEW.md). No external telemetry is planned.

The Console interface uses responsive top navigation, dark and light themes, compact metric panels and a locally bundled font. A keyboard skip link moves focus directly to the main dashboard content.

LocalOps project code is licensed under [GPL-3.0-only](LICENSE). Third-party dependencies retain their own licenses. A public release still requires final validation and source availability for the matching binary revision.

See [remaining release validation](docs/RELEASE_VALIDATION.md) for the exact evidence and disposable environments that would help complete Version 1.
