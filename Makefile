VERSION  := 0.1.0
MODULE   := github.com/Mahaveer86619/fs2
BINARY   := fs2.exe
OUT_DIR  := bin/builds/v$(VERSION)
OUT      := $(OUT_DIR)/$(BINARY)
LDFLAGS  := -ldflags "-X $(MODULE)/internal/cli.Version=v$(VERSION)"

.DEFAULT_GOAL := help

.PHONY: build run test test-integration clean list help

build: ## Compile and place binary at bin/builds/v$(VERSION)/fs2.exe
	@mkdir -p $(OUT_DIR)
	go build $(LDFLAGS) -o $(OUT) ./cmd/fs2/
	@echo "  built → $(OUT)"

run: ## Run without building (dev version); pass ARGS="<flags>" to forward args
	go run ./cmd/fs2/ $(ARGS)

test: ## Run unit tests
	go test ./...

test-integration: ## Run integration tests (requires Docker); pass PKG=./internal/docker/ to target one package
	go test -tags integration ${PKG:=./...} -v -timeout 300s

clean: ## Remove all build artifacts under bin/builds/
	rm -rf bin/builds/

list: ## List all versioned builds
	@ls -1 bin/builds/ 2>/dev/null || echo "(no builds yet — run 'make build')"

help:
	$(info )
	$(info Available targets:)
	$(info   build    Compile to bin/builds/v$(VERSION)/fs2.exe with version baked in)
	$(info   run      go run without building; version shows as dev)
	$(info   list     List all versioned builds under bin/builds/)
	$(info   test               Run unit tests)
	$(info   test-integration  Run integration tests against live Docker)
	$(info   clean    Remove all build artifacts under bin/builds/)
	$(info   help     Show this message)
	$(info )
	@:
