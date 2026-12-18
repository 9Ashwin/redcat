SHELL := /bin/bash

.PHONY: install install-macos dev dev-web build-web typecheck lint lint-js lint-go test-go fmt fmt-check go-build check serve

install:
	pnpm install

dev:
	pnpm dev

dev-web:
	pnpm dev:web

build-web:
	pnpm build:web

typecheck:
	pnpm typecheck

lint: lint-js lint-go

lint-js:
	pnpm lint

lint-go:
	golangci-lint run ./...

test-go:
	go test ./...

fmt:
	gofmt -w cmd internal web/embed.go

fmt-check:
	@out="$$(gofmt -l cmd internal web/embed.go)"; \
	if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi

go-build: build-web
	go build -o .local/redcat ./cmd/redcat

check: typecheck lint build-web fmt-check test-go go-build
	@echo "redcat check: ok"

install-macos:
	./scripts/install-macos.sh

serve: build-web
	go run ./cmd/redcat --serve
