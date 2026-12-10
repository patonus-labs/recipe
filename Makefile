GO ?= go
GOLANGCI_LINT ?= golangci-lint
STATICCHECK ?= staticcheck
GOVULNCHECK ?= govulncheck
ROOT_COVER_MIN ?= 75
EVAL_COVER_MIN ?= 30
FUZZTIME ?= 30s
LIB_PKGS := $(shell go list ./... | grep -v '/cmd/' | grep -v '/internal/sites')
FUZZ_PKGS := $(shell $(GO) list ./... | grep -v '/cmd/' | grep -v '/internal/sites')
EVAL_PKGS := $(shell cd eval && go list ./... | grep -v '/cmd/')

.PHONY: all check fmt fmt-check tidy-check gen-check vet staticcheck lint test test-race fuzz vuln build cover cover-check eval-cover eval-cover-check eval-check eval-staticcheck eval-tidy-check eval-conformance eval-extensions eval-correctness eval-test eval-lint eval-vet eval-vuln eval-build

all: check

check: fmt-check tidy-check gen-check vet staticcheck lint test build vuln cover-check eval-check eval-cover-check

fmt:
	gofmt -w $$(find . -name '*.go' -not -path './eval/datasets/*' -not -path './eval/.venv/*')
	cd eval && gofmt -w $$(find . -name '*.go' -not -path './datasets/*' -not -path './.venv/*')

fmt-check:
	@files="$$(gofmt -l $$(find . -name '*.go' -not -path './eval/datasets/*' -not -path './eval/.venv/*'))"; \
	if [ -n "$$files" ]; then echo "gofmt needed:"; echo "$$files"; exit 1; fi

tidy-check:
	$(GO) mod tidy
	cd eval && $(GO) mod tidy
	git diff --exit-code -- go.mod go.sum eval/go.mod eval/go.sum

gen-check:
	$(GO) generate ./internal/sites
	git diff --exit-code -- internal/sites/registry.go sites.json

vet:
	$(GO) vet ./...

staticcheck:
	$(STATICCHECK) ./...

lint:
	$(GOLANGCI_LINT) run ./...

test:
	$(GO) test ./...

test-race:
	CGO_ENABLED=1 $(GO) test -race ./...

# Run every fuzz target once, sequentially. The normal test target already runs
# each committed seed corpus entry; this target runs the coverage-guided engine.
fuzz:
	@set -eu; \
	for pkg in $(FUZZ_PKGS); do \
		targets=$$($(GO) test -list '^Fuzz' $$pkg | awk '/^Fuzz/'); \
		for target in $$targets; do \
			echo "fuzzing $$pkg $$target for $(FUZZTIME)"; \
			$(GO) test -run '^$$' -fuzz "^$$target$$" -fuzztime=$(FUZZTIME) $$pkg; \
		done; \
	done

vuln:
	$(GOVULNCHECK) ./...

cover:
	$(GO) test -coverprofile=coverage.out $(LIB_PKGS)
	$(GO) tool cover -func=coverage.out | tail -1

cover-check:
	$(GO) test -coverprofile=coverage.out $(LIB_PKGS)
	./scripts/coverage-check.sh coverage.out $(ROOT_COVER_MIN)

eval-cover:
	cd eval && $(GO) test -coverprofile=coverage.out $(EVAL_PKGS)
	cd eval && $(GO) tool cover -func=coverage.out | tail -1

eval-cover-check:
	cd eval && $(GO) test -coverprofile=coverage.out $(EVAL_PKGS)
	cd eval && ../scripts/coverage-check.sh coverage.out $(EVAL_COVER_MIN)

build:
	$(GO) build ./...

eval-check: eval-tidy-check eval-vet eval-staticcheck eval-test eval-lint eval-build eval-vuln

eval-conformance:
	cd eval && RECIPE_CONFORMANCE=1 $(GO) test -tags=conformance ./conformance -run TestFixtures -count=1

eval-extensions:
	cd eval && $(GO) test ./extensions -count=1

eval-correctness:
	cd eval && $(GO) run ./cmd/eval gate --mode correctness --status ported --since snapshots/correctness.json --candidate-command '$(GO) run ./cmd/candidate'

eval-staticcheck:
	cd eval && $(STATICCHECK) ./...

eval-tidy-check:
	cd eval && $(GO) mod tidy
	git diff --exit-code -- eval/go.mod eval/go.sum

eval-vet:
	cd eval && $(GO) vet ./...

eval-test:
	cd eval && $(GO) test ./...

eval-lint:
	cd eval && $(GOLANGCI_LINT) run --config ../.golangci.yml ./...

eval-vuln:
	cd eval && $(GOVULNCHECK) ./...

eval-build:
	cd eval && $(GO) build ./...
