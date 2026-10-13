.PHONY: all build clean test

all: build

build: 
	go build -o agentbrowser ./apps/cli

clean:
	rm -f agentbrowser

sync:
	go work sync
	test -f go.work && go work sync || true

mod-tidy:
	find . -name "go.mod" -execdir go mod tidy \;

build-all:
	go build ./...
