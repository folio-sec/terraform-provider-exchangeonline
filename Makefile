TEST ?= ./...
TESTARGS ?=

# renovate: datasource=github-releases depName=golangci/golangci-lint
GOLANGCI_LINT_VERSION := v2.16.0
# renovate: datasource=golang-version depName=go
GOLANGCI_LINT_GO_VERSION := 1.27.5

# The same version for everyone, because the rules and the formatting differ between versions.
# The Go version is fixed as well: gofmt and vet are taken from it.
GOLANGCI_LINT := GOTOOLCHAIN=go$(GOLANGCI_LINT_GO_VERSION) go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

.PHONY: build check fmt generate lint test

build:
	go build ./...

# Everything that CI checks, except for the workflows.
check: TESTARGS = -race
check: fmt lint generate build test

fmt:
	$(GOLANGCI_LINT) fmt
	terraform fmt -recursive ./examples/

generate:
	terraform fmt -recursive ./examples/
	go run github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs generate --provider-name exchangeonline

lint:
	go mod tidy -diff
	$(GOLANGCI_LINT) run

test:
	go test $(TEST) $(TESTARGS)
