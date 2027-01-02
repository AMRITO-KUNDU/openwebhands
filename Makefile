# Makefile for openwebhands
#
# The workspace root is a go.work over the registered modules, so anything that has to
# touch every package loops over the module list rather than using ./...

VERSION := 0.43.0
BINARY  := openwebhands

GO_BUILD_FLAGS := -ldflags "-X github.com/AMRITO-KUNDU/openwebhands/sdk.Version=$(VERSION) -s -w"
DOCKER_IMAGE   := ghcr.io/amrito-kundu/openwebhands

MODULES := $(shell go work edit -json 2>/dev/null | jq -r '.Use[].DiskPath')
GOFILES := $(shell find . -name '*.go' -not -path './.git/*')

.PHONY: help check build build-all test test-unit test-browser test-http test-sdks smoke vet fmt fmt-check lint tidy deps docker docker-run install uninstall clean version

help:
	@echo "openwebhands $(VERSION)"
	@echo ""
	@echo "  make build        build ./openwebhands"
	@echo "  make check        fmt-check + vet + lint + test (the gate CI runs)"
	@echo "  make test         unit and browser tests, per module"
	@echo "  make test-unit    unit tests without launching Chrome"
	@echo "  make test-browser the browser tests alone, verbose (needs Chrome)"
	@echo "  make test-http    the HTTP daemon end to end (needs Chrome)"
	@echo "  make test-sdks    the Python and JavaScript clients"
	@echo "  make smoke        build, then drive the login fixture over MCP"
	@echo "  make fmt          gofmt -s -w"
	@echo "  make lint         golangci-lint, per module"
	@echo "  make docker       build the image"

build:
	go build $(GO_BUILD_FLAGS) -o $(BINARY) ./apps/cli

build-all:
	go build all

test:
	@set -e; for m in $(MODULES); do echo "== test $$m =="; (cd $$m && go test ./...); done

test-unit:
	@set -e; for m in $(MODULES); do echo "== unit test $$m =="; (cd $$m && go test -short ./...); done

test-browser:
	cd plugins/browser-cdp && go test -v -count=1 -run TestFixtureLookAndClick ./...
	cd sdk && go test -v -count=1 -run "TestSnapshot|TestObserve|TestAct|TestExtract|TestAgent|TestCoordinate" ./...

test-http:
	OPENWEBHANDS_LIVE=1 go test -count=1 -v ./plugins/protocol-http/...

# The clients are proved against a real daemon when one can be built, and against
# nothing but their own shapes when one cannot. Neither test needs a network.
test-sdks: build
	cd sdks/python && python3 -m unittest -v test_auth.py
	cd sdks/typescript && node test.mjs

smoke: build
	python3 scripts/mcp-smoke.py ./$(BINARY)
	python3 scripts/agent-ref-smoke.py ./$(BINARY)
	python3 scripts/cli-smoke.py ./$(BINARY)
	python3 scripts/advanced-cli-smoke.py ./$(BINARY)
	python3 scripts/navigation-smoke.py ./$(BINARY)
	python3 scripts/agent-observe-smoke.py ./$(BINARY)
	python3 scripts/agent-profile-smoke.py ./$(BINARY)
	python3 scripts/navigation-context-smoke.py ./$(BINARY)
	python3 scripts/layout-context-smoke.py ./$(BINARY)
	python3 scripts/pointer-control-smoke.py ./$(BINARY)

vet:
	@for m in $(MODULES); do (cd $$m && go vet ./...) || exit 1; done

fmt:
	gofmt -s -w $(GOFILES)

fmt-check:
	@out="$$(gofmt -s -l $(GOFILES))"; if [ -n "$$out" ]; then echo "not gofmt'd:"; echo "$$out"; exit 1; fi

lint:
	@for m in $(MODULES); do echo "== lint $$m =="; (cd $$m && golangci-lint run --timeout 5m ./...) || exit 1; done

tidy:
	go work sync
	@for m in $(MODULES); do (cd $$m && go mod tidy); done

deps:
	go mod download
	go work sync

check: fmt-check vet lint test
	@echo "all checks passed"

docker:
	docker build -t $(DOCKER_IMAGE):$(VERSION) -t $(DOCKER_IMAGE):latest .

docker-run:
	docker run -i --rm --network host $(DOCKER_IMAGE):latest

install: build
	install -m 0755 $(BINARY) /usr/local/bin/$(BINARY)

uninstall:
	rm -f /usr/local/bin/$(BINARY)

clean:
	rm -f $(BINARY) $(BINARY)-* $(BINARY).exe
	rm -rf bin/ dist/ coverage.out coverage.html

version:
	@echo $(VERSION)
