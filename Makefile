TEST ?= ./...
TESTARGS ?=

.PHONY: build test testacc generate lint

build:
	go build ./...

test:
	go test $(TEST) $(TESTARGS)

testacc:
	TF_ACC=1 go test -timeout 20m -run '^TestAcc' ./internal/... $(TESTARGS)

generate:
	terraform fmt -recursive ./examples/
	go run github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs generate --provider-name exchangeonline

lint:
	golangci-lint run
