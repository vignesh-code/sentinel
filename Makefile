# =============================================================================
# Sentinel Makefile: the single entry point for every task (ADR-0006)
# =============================================================================
#
# WHY: checking this repo means running many tools (ruff, pyright, pytest,
# golangci-lint, go test, buf, docker compose), each with its own flags. If
# you run them one way and CI runs them another, results differ. So every
# command lives here under a short name, and CI only ever calls `make <target>`.
# If `make check` passes on your laptop, it passes in CI.
#
# HOW MAKE WORKS (the 30-second version):
#   target: prerequisites      <- "check: lint test" runs lint, then test
#   <TAB>command               <- recipe lines MUST start with a tab
# Make stops at the first command that fails (non-zero exit code).
# `@` before a command hides the command itself and shows only its output.
# `$$` is a literal `$` for the shell (a single `$` is a Make variable).
#
# Rules for this file:
#   - Works with GNU Make 3.81, which ships with macOS (no 4.x features).
#   - Every target has a `## description`; `make help` prints them.
# =============================================================================

# Run `make` with no target -> show help.
.DEFAULT_GOAL := help

# Run recipes with bash (macOS /bin/sh is also bash, but this makes it explicit).
# Note: .SHELLFLAGS needs Make 3.82+, so it isn't used here.
SHELL := /bin/bash

# -----------------------------------------------------------------------------
# Tool versions: use exactly the versions pinned in .mise.toml, even if your
# shell hasn't activated mise.
#   1. PATH: tools that call other tools (golangci-lint calls go) find the
#      pinned versions.
#   2. Absolute paths: Make 3.81 looks up a command with its *own* starting
#      PATH, not the exported one, so each tool is resolved to a full path.
# In CI the mise GitHub Action has already put these on PATH; same result.
# -----------------------------------------------------------------------------
HAVE_MISE := $(shell command -v mise 2>/dev/null)
MISE_PATHS := $(if $(HAVE_MISE),$(shell mise bin-paths 2>/dev/null | tr '\n' ':'))
export PATH := $(MISE_PATHS)$(PATH)

# $(call tool,NAME): full path of the mise-pinned tool, or just NAME without mise.
tool = $(or $(if $(HAVE_MISE),$(shell mise which $(1) 2>/dev/null)),$(1))
UV            := $(call tool,uv)
GO            := $(call tool,go)
BUF           := $(call tool,buf)
GOLANGCI_LINT := $(call tool,golangci-lint)
PRE_COMMIT    := $(call tool,pre-commit)

# -----------------------------------------------------------------------------
# What exists in the repo right now. Targets skip a language that has no code
# yet, so `make check` works from day one and grows as code is added.
# -----------------------------------------------------------------------------
# Every folder with a go.mod (shared libs and services; tasks 5-6).
GO_MODULES := $(patsubst %/go.mod,%,$(wildcard libs/go/go.mod services/*/go.mod))
# Any .proto file at all (contracts arrive in M2).
PROTO_FILES := $(shell find proto -name '*.proto' 2>/dev/null)

# Images are tagged with the current git commit (design doc §6.2).
GIT_SHA := $(shell git rev-parse --short HEAD 2>/dev/null || echo dev)

# -----------------------------------------------------------------------------
# Local stack settings. .env (copied from .env.example) overrides the defaults.
# `-include` = include if present, no error if missing.
# -----------------------------------------------------------------------------
-include .env
ROUTER_HOST_PORT  ?= 8080
RUNTIME_HOST_PORT ?= 8081

COMPOSE_FILE := deploy/compose/compose.yaml
COMPOSE      := docker compose -f $(COMPOSE_FILE) --env-file .env
# Profiles started by `make up` (design doc §6.4). Override: make up PROFILES="infra"
PROFILES     ?= infra app
PROFILE_FLAGS := $(foreach p,$(PROFILES),--profile $(p))

.PHONY: help setup fmt fmt-check lint typecheck test test-integration check \
        proto build up down logs smoke clean _require-compose _require-env

# =============================================================================
# Help
# =============================================================================

help: ## Show this help
	@echo "Usage: make <target>"
	@echo
	@grep -E '^[a-zA-Z_-]+:.*## ' $(MAKEFILE_LIST) | \
		awk -F':.*## ' '{printf "  \033[36m%-17s\033[0m %s\n", $$1, $$2}'

# =============================================================================
# Setup
# =============================================================================

setup: ## Install dependencies and git hooks (run after `mise install`)
	$(UV) sync --locked
	@for m in $(GO_MODULES); do echo "go mod download ($$m)"; (cd $$m && $(GO) mod download) || exit 1; done
	@if [ -f .pre-commit-config.yaml ]; then $(PRE_COMMIT) install; \
	else echo "skip: no .pre-commit-config.yaml yet (M0 task 11)"; fi
	@if [ ! -f .env ]; then cp .env.example .env && echo "created .env from .env.example"; fi

# =============================================================================
# Code quality: format, lint, type-check, test
# =============================================================================

fmt: ## Format all code in place (Python, Go, Protobuf)
	$(UV) run ruff format .
	$(UV) run ruff check --select I --fix .
	$(GOLANGCI_LINT) fmt
ifneq ($(PROTO_FILES),)
	$(BUF) format -w
endif

fmt-check: ## Fail if any file is not formatted (changes nothing; used by CI)
	$(UV) run ruff format --check .
	$(GOLANGCI_LINT) fmt --diff
ifneq ($(PROTO_FILES),)
	$(BUF) format --diff --exit-code
endif

lint: ## Lint Python, Go and Protobuf
	$(UV) run ruff check .
	@for m in $(GO_MODULES); do echo "golangci-lint run ($$m)"; (cd $$m && $(GOLANGCI_LINT) run ./...) || exit 1; done
ifneq ($(PROTO_FILES),)
	$(BUF) lint
else
	@echo "skip: buf lint (no .proto files yet)"
endif

typecheck: ## Type-check Python with pyright (strict)
	$(UV) run pyright

# pytest exits with code 5 when it finds no tests. Until tests exist
# (M0 task 7) that is not a failure, so treat 5 as success.
test: ## Run unit tests (Go with -race, Python with coverage)
	@for m in $(GO_MODULES); do echo "go test ($$m)"; (cd $$m && $(GO) test -race -cover ./...) || exit 1; done
	$(UV) run pytest --cov --cov-report=term-missing || [ $$? -eq 5 ]

test-integration: ## Run integration tests (needs Docker; uses Testcontainers)
	@for m in $(GO_MODULES); do echo "go test integration ($$m)"; (cd $$m && $(GO) test -race -tags integration ./...) || exit 1; done
	$(UV) run pytest -m integration || [ $$? -eq 5 ]

check: fmt-check lint typecheck test ## Everything CI runs: fmt-check, lint, typecheck, test

# =============================================================================
# Code generation
# =============================================================================

proto: ## Generate Go and Python code from .proto files (buf generate)
ifneq ($(PROTO_FILES),)
	$(BUF) generate
else
	@echo "skip: no .proto files yet (M2)"
endif

# =============================================================================
# Containers and the local stack (need Docker running)
# =============================================================================

build: _require-compose _require-env ## Build all service images, tagged with the git commit
	IMAGE_TAG=$(GIT_SHA) $(COMPOSE) $(PROFILE_FLAGS) build

up: _require-compose _require-env ## Start the local stack; returns when every container is healthy
	IMAGE_TAG=$(GIT_SHA) $(COMPOSE) $(PROFILE_FLAGS) up -d --wait

down: _require-compose _require-env ## Stop the local stack (data volumes are kept)
	$(COMPOSE) $(PROFILE_FLAGS) down

logs: _require-compose _require-env ## Follow logs of one service: make logs s=router
	@if [ -z "$(s)" ]; then echo "usage: make logs s=<service>"; exit 2; fi
	$(COMPOSE) logs -f $(s)

# Liveness (/healthz): the process is alive. Readiness (/readyz): its
# dependencies are reachable and it can take traffic. Both must return 200.
smoke: ## Call every service's /healthz and /readyz; fail on anything but 200
	@fail=0; \
	for svc in router:$(ROUTER_HOST_PORT) runtime:$(RUNTIME_HOST_PORT); do \
		name=$${svc%%:*}; port=$${svc##*:}; \
		for path in healthz readyz; do \
			code=$$(curl -s -o /dev/null -w '%{http_code}' --max-time 5 "http://localhost:$$port/$$path" || true); \
			if [ "$$code" = "200" ]; then echo "ok    $$name /$$path"; \
			else echo "FAIL  $$name /$$path (HTTP $$code)"; fail=1; fi; \
		done; \
	done; \
	exit $$fail

clean: ## Remove caches and build output (keeps .venv and .env)
	rm -rf .pytest_cache .ruff_cache .coverage coverage.xml htmlcov
	find . -name __pycache__ -type d -prune -not -path './.venv/*' -exec rm -rf {} +

# -----------------------------------------------------------------------------
# Internal guards (no `##`, so they don't show in help)
# -----------------------------------------------------------------------------
_require-compose:
	@if [ ! -f $(COMPOSE_FILE) ]; then \
		echo "error: $(COMPOSE_FILE) does not exist yet (M0 task 9)"; exit 1; fi

_require-env:
	@if [ ! -f .env ]; then \
		echo "error: no .env file. Run: cp .env.example .env"; exit 1; fi
