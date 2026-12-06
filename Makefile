.PHONY: build vet test check clean

GO ?= $(shell command -v go 2>/dev/null || echo /usr/local/go/bin/go)
PKG ?= ./integration/
RUN ?=
VERBOSE ?= 0

build:
	$(GO) build -o git-sd ./cmd/git-sd

vet:
	$(GO) vet ./...

test:
	$(GO) test $(if $(filter 1,$(VERBOSE)),-v) -count=1 -parallel 8 -timeout 90m $(if $(RUN),-run $(RUN)) $(PKG)

check: vet build

clean:
	rm -f git-sd
