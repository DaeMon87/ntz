MAIN_PACKAGE_PATH := ./src/cmd
PRIVATE := GOPRIVATE=github.com/*
BINARY_NAME := Ntz.exe
DOCKER_IMAGE ?= daemon87/ntz
DOCKER_PLATFORMS ?= linux/amd64,linux/arm64
DOCKER_BUILDX_BUILDER ?= multiarch
DOCKER_BUILDX_DEFAULT ?= default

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
docker-build: docker-build-dev # Build the development Docker image (local coretoolkit)

.PHONY: docker-build-dev
docker-build-dev: # Build the development Docker image with local coretoolkit replace
	BUILDX_BUILDER=$(DOCKER_BUILDX_DEFAULT) docker compose build

.PHONY: docker-build-prod
docker-build-prod: # Build the production Docker image (coretoolkit from GitHub; needs GITHUB_TOKEN)
	@test -n "$$GITHUB_TOKEN" || (echo "GITHUB_TOKEN must be set (PAT with repo read access)" >&2; exit 1)
	BUILDX_BUILDER=$(DOCKER_BUILDX_DEFAULT) docker compose -f compose.prod.yaml build

.PHONY: docker-release
docker-release: # Build and push multi-arch production image to Docker Hub (needs GITHUB_TOKEN)
	@test -n "$$GITHUB_TOKEN" || (echo "GITHUB_TOKEN must be set (PAT with repo read access)" >&2; exit 1)
	docker buildx build \
		--builder $(DOCKER_BUILDX_BUILDER) \
		--target production \
		--platform $(DOCKER_PLATFORMS) \
		--build-arg VERSION="$(VERSION)" \
		--build-arg COMMIT_SHA="$(COMMIT_SHA)" \
		--secret id=github_token,env=GITHUB_TOKEN \
		-t "$(DOCKER_IMAGE):$(VERSION)" \
		-t "$(DOCKER_IMAGE):latest" \
		--push \
		.

.PHONY: docker-buildx-use-default
docker-buildx-use-default: # Select the default Docker builder for local compose builds
	docker buildx use $(DOCKER_BUILDX_DEFAULT)

.PHONY: docker-buildx-recreate
docker-buildx-recreate: # Recreate the multi-arch buildx builder (run after network/DNS changes)
	-docker buildx rm $(DOCKER_BUILDX_BUILDER)
	docker buildx create --name $(DOCKER_BUILDX_BUILDER) --driver docker-container
	docker buildx inspect $(DOCKER_BUILDX_BUILDER) --bootstrap
	docker buildx use $(DOCKER_BUILDX_DEFAULT)

.PHONY: update-packages
update-packages: # Build the project
	GOPRIVATE=code.directpay.online/* go get -u ./...
