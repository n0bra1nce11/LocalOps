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

`make e2e` runs Playwright against a disposable unprivileged LocalOps instance. It uses local Chromium at `/usr/bin/chromium` by default; set `LOCALOPS_E2E_CHROMIUM` for another executable. The test stops its server and removes its temporary state. `npm audit --audit-level=moderate` checks frontend dependencies.

The server defaults to `127.0.0.1:9876`. `init` reads a passphrase from standard input and creates a mode-0600 credential file below the user state directory. It refuses an interactive terminal to avoid echoing the passphrase. The dashboard displays authenticated system, port, process, Docker, systemd service, storage and local interface data, plus saved resource history and application activity. Settings can save the loopback address, collection interval and history retention to a protected TOML file; restart to apply them. Process termination, Docker and systemd start/stop/restart require manually configured allowlists and explicit confirmation; these operations have only been tested with fake adapters. Several detailed metrics and release quality gates remain under development. No external telemetry is planned.

License and public release metadata remain to be selected before publication.
