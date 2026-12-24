# Testing record

On 2026-12-24, `GOTOOLCHAIN=local GOCACHE=/tmp/localops-go-cache /usr/lib/go-1.26/bin/go test ./...`, `go test -race ./...`, `go vet ./...` and `go build -o /tmp/localops-smoke ./cmd/localops` passed for config, auth/session, HTTP security, system fixture and command initialization tests. A disposable localhost smoke test returned health and authenticated system snapshots, then shut down cleanly. A rate-limit test was added after these full gates and must be included in the next full run. The Go 1.27.5 installation cannot resolve standard-library packages; use installed Go 1.26.12. Remaining gates include frontend unit/E2E, broader security and embedded-asset checks.

After the port increment on 2026-12-24, full `go test ./...`, `go vet ./...`, and `go test -race ./internal/ports ./internal/httpapi` passed using the same Go 1.26.12 and writable cache. The socket tests use fixture procfs tables and an fd symlink; no host socket or process state was changed.
