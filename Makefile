TEST ?= ./...
TESTARGS ?=

.PHONY: build test generate lint

build:
	go build ./...

test:
	go test $(TEST) $(TESTARGS)

generate:
	terraform fmt -recursive ./examples/
	go run github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs generate --provider-name exchangeonline

lint:
	golangci-lint run
