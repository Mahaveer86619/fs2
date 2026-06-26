VERSION  := 0.0.1
MODULE   := github.com/Mahaveer86619/fs2
OUT_DIR  := bin/builds/v$(VERSION)
LDFLAGS  := -ldflags "-X $(MODULE)/internal/cli.Version=v$(VERSION)"

# ── OS detection ──────────────────────────────────────────────────────────────
ifeq ($(OS),Windows_NT)
    BINARY := fs2.exe
    MKDIR  = powershell -Command "New-Item -ItemType Directory -Force -Path '$(OUT_DIR)' | Out-Null"
    CLEAN  = powershell -Command "if (Test-Path 'bin') { Remove-Item -Recurse -Force 'bin' }"
    LIST   = powershell -Command "if (Test-Path 'bin/builds') { Get-ChildItem -Name 'bin/builds' } else { Write-Host '(no builds yet - run: make build)' }"
else
    BINARY := fs2
    MKDIR  = mkdir -p $(OUT_DIR)
    CLEAN  = rm -rf bin/
    LIST   = ls -1 bin/builds/ 2>/dev/null || echo "(no builds yet - run: make build)"
endif

OUT := $(OUT_DIR)/$(BINARY)

.DEFAULT_GOAL := help

.PHONY: build run test test-integration clean list help

build: ## Compile and place binary at bin/builds/v$(VERSION)/$(BINARY)
	$(MKDIR)
	go build $(LDFLAGS) -o $(OUT) ./cmd/fs2/
	@echo   built: $(OUT)

run: ## Run without building (dev version); pass ARGS="<flags>" to forward args
	go run ./cmd/fs2/ $(ARGS)

test: ## Run unit tests
	go test ./...

test-integration: ## Run integration tests (requires Docker); set PKG=./internal/docker/ to target one package
	go test -tags integration $(if $(PKG),$(PKG),./...) -v -timeout 300s

clean: ## Remove all build artifacts under bin/
	$(CLEAN)

list: ## List all versioned builds under bin/builds/
	@$(LIST)

help:
	$(info )
	$(info Available targets:)
	$(info   build             Compile to bin/builds/v$(VERSION)/$(BINARY) with version baked in)
	$(info   run               go run without building; version shows as dev)
	$(info   list              List all versioned builds under bin/builds/)
	$(info   test              Run unit tests)
	$(info   test-integration  Run integration tests against live Docker)
	$(info   clean             Remove all build artifacts under bin/)
	$(info   help              Show this message)
	$(info )
	@:
