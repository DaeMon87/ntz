MAIN_PACKAGE_PATH := ./src/cmd
PRIVATE := GOPRIVATE=github.com/*
BINARY_NAME := Ntz.exe

# Get application version
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "v0.0.0")
COMMIT_SHA ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")

PKG := main
LDFLAGS := -X '$(PKG).Version=$(VERSION)' -X '$(PKG).CommitSHA=$(COMMIT_SHA)'

.PHONY: help
help: # Show this message
	@grep -E '^[a-zA-Z_-]+:.*?# .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?# "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

.PHONY: add-deps
add-deps: # Add a dependency (make add-deps dep=<dependency>)
	${PRIVATE} go get -v $(dep)
	go mod tidy

.PHONY: upgrade-deps
upgrade-deps: # upgrade all dependencies to latest
	${PRIVATE} go get -u -t -v all
	go mod tidy

.PHONY: audit
audit: # run quality control checks
	go mod verify
	go vet ./...
	go run honnef.co/go/tools/cmd/staticcheck@latest -checks=all,-ST1000,-U1000 ./...
	go run golang.org/x/vuln/cmd/govulncheck@latest -show=verbose ./...
	go test -race -buildvcs -vet=off ./...

.PHONY: setup-output
setup-output: # Create the output location
	mkdir -p ./output

.PHONY: frontend
frontend: # Build the frontend assets
	npm run dev

.PHONY: frontend-install
frontend-install: # Install frontend dependencies
	npm ci

.PHONY: local-build
local-build: setup-output frontend # Build the project for local
	go build -o=./output/${BINARY_NAME} ${MAIN_PACKAGE_PATH}

.PHONY: local-run
local-run: local-build # Run the project locally
	./output/${BINARY_NAME}

.PHONY: test
test:
	go test -v ./...

.PHONY: build
build: setup-output # Build the Go binary
	go build -ldflags="$(LDFLAGS)" -o=./output/${BINARY_NAME} ${MAIN_PACKAGE_PATH}

.PHONY: docker-build
docker-build: # Build the Docker image (compose runs Makefile build for Version/CommitSHA)
	docker compose build

.PHONY: update-packages
update-packages: # Build the project
	GOPRIVATE=code.directpay.online/* go get -u ./...
