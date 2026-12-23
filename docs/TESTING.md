# Testing record

On 2026-12-23, `GOTOOLCHAIN=local GOCACHE=/tmp/localops-go-cache /usr/lib/go-1.26/bin/go test ./...` passed for auth credentials, config and HTTP health security checks. `go vet ./...` passed before credential addition and needs a fresh run. The Go 1.27.5 installation cannot resolve standard-library packages, so verification uses the installed Go 1.26.12. Host lifecycle operations must use fakes or disposable environments. Remaining gates include race, frontend unit/E2E, build, security and embedded-asset smoke checks.
