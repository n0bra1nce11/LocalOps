GO ?= go

.PHONY: build test e2e package-candidate check-notices benchmark-connected integration-docker integration-install web install-web

install-web:
	cd web && npm ci

web:
	cd web && npm run build

build: web
	mkdir -p bin
	$(GO) build -trimpath -o bin/localops ./cmd/localops

check-notices:
	LOCALOPS_GO="$(GO)" python3 scripts/generate_third_party_notices.py --check

package-candidate: build check-notices
	python3 scripts/package_candidate.py

test:
	$(GO) test ./...
	cd web && npm test
	cd web && npm run lint
	cd web && npm run format:check

e2e: build
	cd web && npm run test:e2e

benchmark-connected: build
	node scripts/benchmark_connected.mjs 1

integration-docker:
	python3 scripts/test_disposable_docker.py

integration-install: build
	python3 scripts/test_disposable_install.py
