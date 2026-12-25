GO ?= go

.PHONY: build test e2e benchmark-connected web install-web

install-web:
	cd web && npm ci

web:
	cd web && npm run build

build: web
	mkdir -p bin
	$(GO) build -trimpath -o bin/localops ./cmd/localops

test:
	$(GO) test ./...
	cd web && npm test

e2e: build
	cd web && npm run test:e2e

benchmark-connected: build
	node scripts/benchmark_connected.mjs 1
