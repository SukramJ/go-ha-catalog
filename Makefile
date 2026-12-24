# SPDX-License-Identifier: MIT
# Copyright (C) 2026 The go-ha-catalog Authors.
#
# go-ha-catalog — developer Makefile
#
# Tabs are required by GNU make. The whitespace rules below pin sane
# shell behaviour so a failing recipe step actually aborts the target
# instead of silently moving on.

SHELL := /usr/bin/env bash
.SHELLFLAGS := -euo pipefail -c
.DEFAULT_GOAL := help

GO            ?= go
GOFUMPT       ?= gofumpt
GOLANGCI_LINT ?= golangci-lint
MODULE        := sukramj.dev/go-ha-catalog

export CGO_ENABLED := 0

# Path to a local home-assistant/core checkout for catalog regeneration.
HA_CORE ?= ../core

# Tool versions: the only place they are pinned; Dependabot tracks neither.
# ci.yml installs both through `make setup`, and script/stamp.sh reads
# GOFUMPT_VERSION from this line with sed, so keep its shape
# (`GOFUMPT_VERSION ?= vX.Y.Z`). TestGofumptHasOnePin fails a second pin.
GOFUMPT_VERSION       ?= v0.11.0
GOLANGCI_LINT_VERSION ?= v2.14.0

# Packages whose Fuzz* targets the two fuzz recipes run: the generator, whose
# output every consumer compiles.
FUZZ_PKGS ?= ./script/gen
FUZZTIME  ?= 5m

.PHONY: help
help: ## show this help
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z0-9_-]+:.*## / {printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

.PHONY: setup
setup: ## install the pinned developer tooling (gofumpt, golangci-lint) into $(go env GOPATH)/bin
	$(GO) install mvdan.cc/gofumpt@$(GOFUMPT_VERSION)
	$(GO) install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

.PHONY: test
test: ## run the full test suite with race detector
	CGO_ENABLED=1 $(GO) test -race -count=1 -timeout=120s ./...

.PHONY: test-cover
test-cover: ## run tests + coverage report
	CGO_ENABLED=1 $(GO) test -race -count=1 -covermode=atomic -coverprofile=coverage.out ./...
	$(GO) tool cover -func=coverage.out | tail -20

.PHONY: vet
vet: ## run go vet
	$(GO) vet ./...

.PHONY: fmt
fmt: ## format with gofumpt (writes in place)
	$(GOFUMPT) -w .

.PHONY: fmt-check
fmt-check: ## fail when sources are not gofumpt-clean
	@diff=$$($(GOFUMPT) -l .); \
	if [ -n "$$diff" ]; then \
	  echo "gofumpt would rewrite:"; echo "$$diff"; exit 1; \
	fi

.PHONY: lint
lint: ## run golangci-lint
	$(GOLANGCI_LINT) run ./...

.PHONY: fuzz-smoke
fuzz-smoke: ## run every Fuzz target in FUZZ_PKGS for 10s each (CI smoke gate)
	@for pkg in $(FUZZ_PKGS); do \
	  for fn in $$($(GO) test $$pkg -list '^Fuzz' | grep '^Fuzz'); do \
	    echo "== fuzz-smoke: $$pkg $$fn (10s) =="; \
	    $(GO) test $$pkg -run '^$$' -fuzz "^$$fn$$" -fuzztime=10s; \
	  done; \
	done

.PHONY: fuzz
fuzz: ## run every Fuzz target in FUZZ_PKGS for FUZZTIME (default 5m)
	@for pkg in $(FUZZ_PKGS); do \
	  for fn in $$($(GO) test $$pkg -list '^Fuzz' | grep '^Fuzz'); do \
	    echo "== fuzz: $$pkg $$fn (fuzztime=$(FUZZTIME)) =="; \
	    $(GO) test $$pkg -run '^$$' -fuzz "^$$fn$$" -fuzztime=$(FUZZTIME); \
	  done; \
	done

.PHONY: tidy
tidy: ## sync go.mod
	$(GO) mod tidy

.PHONY: check
check: vet fmt-check lint test ## the pre-commit / pre-push gate

.PHONY: regenerate-container
regenerate-container: ## regenerate data/ + gen_vocab.go from Home Assistant $(TAG) (default: the snapshot) in a container, then test
	script/regenerate-container.sh $(TAG)
	$(MAKE) --no-print-directory test

.PHONY: regenerate
regenerate: ## regenerate on the host from $(HA_CORE) — runs Home Assistant's code; throwaway environments only (ALLOW_HOST_REGEN=1)
	@[ "$(ALLOW_HOST_REGEN)" = 1 ] || { \
	  echo "make regenerate runs Home Assistant's code and its PyPI packages with your rights."; \
	  echo "Use make regenerate-container, or set ALLOW_HOST_REGEN=1 in a throwaway environment."; \
	  exit 1; }
	script/regenerate.sh $(HA_CORE)
	# The same formatter as `generate` and the CI check, whatever the script ran.
	$(GOFUMPT) -w hacatalog.go gen_vocab.go
	$(MAKE) --no-print-directory test

.PHONY: generate
generate: ## regenerate only gen_vocab.go from the committed data/ (no venv needed)
	$(GO) run ./script/gen -data data -out gen_vocab.go
	$(GOFUMPT) -w gen_vocab.go

.PHONY: snapshot-version
snapshot-version: ## print the embedded Home Assistant snapshot version
	@sed -n 's/^const SnapshotVersion = "\(.*\)"$$/\1/p' hacatalog.go

.PHONY: snapshot-ref
snapshot-ref: ## print the exact core checkout the catalog was cut from
	@sed -n 's/^const SnapshotRef = "\(.*\)"$$/\1/p' hacatalog.go

.PHONY: clean
clean: ## remove build artefacts (keeps the venv; use clean-venv for that)
	rm -f coverage.out gen_vocab.go.broken

.PHONY: clean-venv
clean-venv: ## remove the extraction venv
	rm -rf .venv
