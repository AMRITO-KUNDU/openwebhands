# Makefile for openwebhands
#
# Two modules: this one and contracts/. Everything else is a package in this one,
# so ./... means every package and there is no module list to loop over.

VERSION := 0.43.0
BINARY  := openwebhands

GO_BUILD_FLAGS := -ldflags "-X github.com/AMRITO-KUNDU/openwebhands/sdk.Version=$(VERSION) -s -w"
DOCKER_IMAGE   := ghcr.io/amrito-kundu/openwebhands

GOFILES := $(shell find . -name '*.go' -not -path './.git/*')

.PHONY: help check build build-all test test-browser smoke vet fmt fmt-check lint tidy deps docker docker-run install uninstall clean version

help:
	@echo "openwebhands $(VERSION)"
	@echo ""
	@echo "  make build        build ./openwebhands"
	@echo "  make check        fmt-check + vet + lint + test (the gate CI runs)"
	@echo "  make test         unit and browser tests"
	@echo "  make test-browser the browser tests alone, verbose (needs Chrome)"
	@echo "  make smoke        build, then drive the login fixture over MCP"
	@echo "  make fmt          gofmt -s -w"
	@echo "  make lint         golangci-lint"
	@echo "  make docker       build the image"

build:
	go build $(GO_BUILD_FLAGS) -o $(BINARY) ./apps/cli

build-all:
	go build ./...

test:
	go test ./...

test-browser:
	go test -v -count=1 -run "TestSnapshot|TestObserve|TestAct|TestExtract|TestAgent|TestCoordinate" ./sdk/

smoke: build
	python3 scripts/mcp-smoke.py ./$(BINARY)

vet:
	go vet ./...

fmt:
	gofmt -s -w $(GOFILES)

fmt-check:
	@out="$$(gofmt -s -l $(GOFILES))"; if [ -n "$$out" ]; then echo "not gofmt'd:"; echo "$$out"; exit 1; fi

lint:
	golangci-lint run --timeout 5m ./...

tidy:
	go mod tidy
	cd contracts && go mod tidy

deps:
	go mod download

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
