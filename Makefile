BINARY      := openresourcebuild
PKG 		:= ./cmd/openresourcebuild
IMAGE       := openresourcebuild-builder
GO_VERSION  := 1.26.5-trixie
DIST        := dist

# Cache Go modules/build between runs for faster rebuilds
CACHE_FLAGS := -v openresourcebuild-go-mod:/go/pkg/mod -v openresourcebuild-go-cache:/root/.cache/go-build

.PHONY: all pi amd64 builder-arm64 builder-amd64 clean local \
        fmt vet test tidy check

all: pi amd64

## Format all Go source; fails if anything needed reformatting
fmt:
	@test -z "$$(gofmt -l .)" || (echo "gofmt needs to be run on:"; gofmt -l .; exit 1)

## Static analysis
vet:
	go vet ./...

## Unit tests with the race detector
test:
	go test -race ./...

## Verify go.mod/go.sum are tidy
tidy:
	go mod tidy
	git diff --exit-code go.mod go.sum

## Everything CI should run before a build
check: fmt vet test

## Build the builder image for a platform (runs once per platform, then cached)
builder-arm64:
	docker build --platform linux/arm64 -t $(IMAGE):arm64 -f Dockerfile.build .

builder-amd64:
	docker build --platform linux/amd64 -t $(IMAGE):amd64 -f Dockerfile.build .

## Raspberry Pi (64-bit OS: Pi 3/4/5)
pi: builder-arm64
	mkdir -p $(DIST)
	docker run --rm --platform linux/arm64 \
		-v "$(PWD)":/src -w /src $(CACHE_FLAGS) \
		$(IMAGE):arm64 \
		go build -trimpath -ldflags "-s -w" -o $(DIST)/$(BINARY)-linux-arm64 $(PKG)
	@file $(DIST)/$(BINARY)-linux-arm64

## Linux x86_64 (servers, most cloud VMs)
amd64: builder-amd64
	mkdir -p $(DIST)
	docker run --rm --platform linux/amd64 \
		-v "$(PWD)":/src -w /src $(CACHE_FLAGS) \
		$(IMAGE):amd64 \
		go build -trimpath -ldflags "-s -w" -o $(DIST)/$(BINARY)-linux-amd64 $(PKG)
	@file $(DIST)/$(BINARY)-linux-amd64

## Native macOS build (for running tests/tooling locally; NOT for the Pi)
local: check
	mkdir -p $(DIST)
	go build -o $(DIST)/$(BINARY)-local $(PKG)

clean:
	rm -rf $(DIST)
	-docker volume rm openresourcebuild-go-mod openresourcebuild-go-cache 2>/dev/null || true
