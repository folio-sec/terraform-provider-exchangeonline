TEST      ?= $$(go list ./... | grep -v 'vendor' | grep -v 'examples')
DEV       := folio-sec
PROVIDER  := exchangeonline
VERSION   := v$(shell cat version)
PLUGINS   := ${HOME}/bin/plugins/registry.terraform.io/${DEV}/${PROVIDER}
BIN       := terraform-provider-exchangeonline_${VERSION}

default: build

.PHONY: tidy
tidy:
	@go mod tidy -v

.PHONY: install
install:
	@go mod download

.PHONY: build
build:
	@mkdir -p dist
	go build -o dist/${BIN} .

.PHONY: build_override
build_override: build
	mkdir -p ${PLUGINS}
	rm -rf ${PLUGINS}/* || true
	mv dist/${BIN} ${PLUGINS}/${BIN}

.PHONY: local_install
local_install: build_override

.PHONY: generate
generate:
	@go generate ./...

.PHONY: lint
lint:
	golangci-lint run

.PHONY: lintfix
lintfix:
	golangci-lint run --fix

.PHONY: fmt
fmt:
	golangci-lint fmt
	gofmt -s -w .

.PHONY: test
test:
	@go vet $(TEST)
	go test $(TEST) -race -v $(TESTARGS) -shuffle on

test/%:
	@go vet ./$(@:test/%=%)
	go test -race -v -shuffle on ./$(@:test/%=%)

.PHONY: testacc
testacc:
	TF_ACC=1 go test $(TEST) -race -v $(TESTARGS) -shuffle on

.PHONY: docs
docs:
	go generate ./...
