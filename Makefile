GO ?= go
GOLANGCI_LINT ?= golangci-lint
STATICCHECK ?= staticcheck
GOVULNCHECK ?= govulncheck

.PHONY: all check fmt fmt-check tidy-check vet staticcheck lint test test-race vuln build eval-check eval-test eval-lint eval-vet eval-vuln eval-build

all: check

check: fmt-check tidy-check vet staticcheck lint test build vuln eval-check

fmt:
	gofmt -w $$(find . -name '*.go' -not -path './eval/datasets/*' -not -path './eval/.venv/*')
	cd eval && gofmt -w $$(find . -name '*.go' -not -path './datasets/*' -not -path './.venv/*')

fmt-check:
	@files="$$(gofmt -l $$(find . -name '*.go' -not -path './eval/datasets/*' -not -path './eval/.venv/*'))"; \
	if [ -n "$$files" ]; then echo "gofmt needed:"; echo "$$files"; exit 1; fi

tidy-check:
	$(GO) mod tidy
	git diff --exit-code -- go.mod go.sum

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

vuln:
	$(GOVULNCHECK) ./...

build:
	$(GO) build ./...

eval-check: eval-tidy-check eval-vet eval-test eval-lint eval-build eval-vuln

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
