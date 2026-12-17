# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
# http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

# The version comes from the tag when there is one and from the checkout
# otherwise, so a locally built binary is always identifiable. Released builds
# take it from the tag in release.yml instead. The VERSION file is what the
# next release will be called; tag.yml turns it into a tag on master.
VERSION       ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS       := -s -w -X main.Version=$(VERSION)
BINARY        := activate
DOCKER_IMAGE  ?= goactivate/activate

# The coverage floor. Start where the suite actually is and raise it; a floor
# nobody can reach gets lowered, and a floor that is lowered once stops meaning
# anything.
COVERAGE_FLOOR ?= 70.0

# The Go release named in go.mod, as a toolchain name. golangci-lint is built
# against one Go release and cannot type-check the standard library of a newer
# one — it panics with a stack trace rather than reporting anything, which
# reads like a broken checkout rather than a mismatched linter. Pinning it to
# the version this module already asks for keeps `make lint` working on a
# machine whose default Go has moved on, and is what CI does by installing that
# version in the first place.
GO_TOOLCHAIN := go$(shell awk '/^go /{print $$2; exit}' go.mod)

.DEFAULT_GOAL := help

.PHONY: help
help: ## Show this help
	@grep -hE '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) \
		| awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-16s\033[0m %s\n", $$1, $$2}'

.PHONY: ui
ui: ## Build the web interface into build/spa
	cd frontend && npm ci && npm run build

.PHONY: ui-dev
ui-dev: ## Run the Vite dev server (it passes /api and /health to the Go server)
	cd frontend && npm run dev

# build depends on ui, and that order is the whole point of the target.
# //go:embed resolves at compile time, so a binary built before the interface
# compiles cleanly and serves the interface as it was at the last build, which
# on a clean checkout is no interface at all.
.PHONY: build
build: ui build-bin ## Build the web interface, then the binary that embeds it

.PHONY: build-bin
build-bin: ## Build the binary without rebuilding the web interface
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o build/bin/$(BINARY) .

.PHONY: run
run: ui ## Run the server from source, building the web interface first
	go run -ldflags "$(LDFLAGS)" .

.PHONY: run-bin
run-bin: ## Run the server from source without rebuilding the web interface
	go run -ldflags "$(LDFLAGS)" .

# Every test that touches the database gets its own SQLite file in a temporary
# directory, so this needs nothing installed and packages can run in parallel.
.PHONY: test
test: ## Run the suite (needs nothing installed)
	go test -race -shuffle=on ./...

# -coverpkg=./... so a package covered only by another package's tests is
# counted. Without it the api tests appear to cover nothing but api.
.PHONY: cover
cover: ## Run tests with a coverage report
	go test -coverpkg=./... -coverprofile=coverage.out ./...
	@go tool cover -func=coverage.out | tail -1

.PHONY: cover-html
cover-html: cover ## Open the coverage report in a browser
	go tool cover -html=coverage.out

.PHONY: cover-check
cover-check: cover ## Fail if coverage has fallen below the floor
	@total=$$(go tool cover -func=coverage.out | tail -1 | awk '{print $$3}' | tr -d '%'); \
	echo ">> coverage $$total% (floor $(COVERAGE_FLOOR)%)"; \
	awk -v t="$$total" -v f="$(COVERAGE_FLOOR)" 'BEGIN { exit (t+0 < f+0) }' || { \
		echo ">> coverage $$total% is below the floor of $(COVERAGE_FLOOR)%"; exit 1; }

.PHONY: lint
lint: ## Run golangci-lint
	@command -v golangci-lint >/dev/null 2>&1 || { \
		echo ">> golangci-lint is not installed: https://golangci-lint.run/welcome/install/"; exit 1; }
	GOTOOLCHAIN=$(GO_TOOLCHAIN) golangci-lint run

# The interface's packages, installed again whenever the lockfile changes. The
# frontend checks need them, and a checkout that has never run npm ci would
# otherwise fail with "eslint: command not found", which says nothing useful.
frontend/node_modules: frontend/package-lock.json
	cd frontend && npm ci
	@touch $@

.PHONY: typecheck
typecheck: frontend/node_modules ## Check the web interface: lint, format, licence lines, types, the layout of src/, and its tests
	cd frontend && npm run lint && npm run format:check && npm run license && npm run typecheck && npm run structure && npm test

# The end-to-end tests run the built binary, so they test the interface as it is
# embedded and served, not as Vite's dev server serves it.
.PHONY: e2e
e2e: build ## Run the web interface's end-to-end tests in Chromium and Firefox against the built binary
	cd frontend && npm run e2e

# The interface's packages are left out: some carry Go files of their own, which
# frontend/go.mod keeps the go command away from but find does not.
.PHONY: fmt
fmt: ## Format Go sources
	gofmt -w -s $$(find . -name '*.go' -not -path './build/spa/*' -not -path './frontend/node_modules/*')

.PHONY: vet
vet: ## Run go vet
	go vet ./...

.PHONY: tidy
tidy: ## Tidy go.mod and fail if it was not already tidy
	go mod tidy
	git diff --exit-code -- go.mod go.sum

# Only the first three lines are checked, which is where the header's first line
# is. Cheap, and enough to catch a file added without one. The interface's
# packages are left out, as in fmt; the interface's own files are checked by
# its own licence check, under make typecheck.
.PHONY: check-license
check-license: ## Fail if any Go file is missing the licence header
	@missing=$$(for f in $$(find . -name '*.go' -not -path './build/spa/*' -not -path './.gocache/*' -not -path './frontend/node_modules/*'); do \
		awk 'NR<=3' $$f | grep -Eq '(Licensed under the Apache License|generated|GENERATED)' || echo $$f; \
	done); \
	if [ -n "$$missing" ]; then echo ">> missing licence header:"; echo "$$missing"; exit 1; fi
	@echo ">> licence headers present"

.PHONY: govulncheck
govulncheck: ## Report known vulnerabilities in the dependency tree
	@command -v govulncheck >/dev/null 2>&1 || go install golang.org/x/vuln/cmd/govulncheck@latest
	govulncheck ./...

# VERSION names the next release and CHANGELOG.md must describe it before
# develop is merged to master; tag.yml refuses to tag otherwise. Checking it here
# means the mismatch is found on the release pull request, not after the merge.
.PHONY: check-changelog
check-changelog: ## Fail if CHANGELOG.md has no release heading for VERSION
	@v=$$(cat VERSION); \
	grep -Eq "^## $$v / [0-9]{4}-[0-9]{2}-[0-9]{2}$$" CHANGELOG.md || { \
		echo ">> CHANGELOG.md has no '## $$v / YYYY-MM-DD' heading for VERSION $$v"; exit 1; }
	@echo ">> CHANGELOG.md describes $$(cat VERSION)"

.PHONY: check
check: fmt vet tidy check-license lint cover-check typecheck ## Everything CI runs, locally (e2e aside: make e2e)

.PHONY: docker-build
docker-build: ## Build the container image
	docker build --build-arg VERSION=$(VERSION) -t $(DOCKER_IMAGE):$(VERSION) .

# The built interface goes too, but not the .gitkeep that keeps its directory
# in git: build/embed.go needs the directory to exist to compile.
.PHONY: clean
clean: ## Remove build artefacts
	rm -rf build/bin dist stage coverage.out
	find build/spa -mindepth 1 ! -name .gitkeep -delete 2>/dev/null || true
