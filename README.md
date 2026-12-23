# LocalOps

LocalOps is an in-development, local-first Linux operations dashboard for Kali and Debian-based systems. Version 1 targets a single Go executable with an embedded React interface, SQLite history, localhost-only access, and controlled management actions.

**Status:** early foundation. This is not a Version 1 release. See [progress](docs/PROGRESS.md), [implementation plan](docs/IMPLEMENTATION_PLAN.md), and [security model](docs/THREAT_MODEL.md).

## Development

Requires Go 1.26 and Node 20 or newer in the current workspace. No host service installation is performed by the build.

```sh
go test ./...
go build -o bin/localops ./cmd/localops
read -rs LOCALOPS_PASS
printf '%s\n' "$LOCALOPS_PASS" | bin/localops init
unset LOCALOPS_PASS
bin/localops
```

The server defaults to `127.0.0.1:9876`. `init` reads a passphrase from standard input and creates a mode-0600 credential file below the user state directory. It refuses an interactive terminal to avoid echoing the passphrase. The current API has a health endpoint and a password-protected system snapshot; no frontend exists yet. No external telemetry is planned.

License and public release metadata remain to be selected before publication.
