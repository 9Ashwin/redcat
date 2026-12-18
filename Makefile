SHELL := /bin/bash

.PHONY: install dev dev-web build-web typecheck test-go fmt fmt-check go-build check serve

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

test-go:
	go test ./...

fmt:
	gofmt -w main.go internal web/embed.go

fmt-check:
	@out="$$(gofmt -l main.go internal web/embed.go)"; \
	if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi

go-build: build-web
	go build -o .local/redcat .

check: typecheck build-web fmt-check test-go go-build
	@echo "redcat check: ok"

serve: build-web
	go run . --serve
