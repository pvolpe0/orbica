# Orbital Atlas — ingester
#
# Go must be on PATH (per environment):
#   export PATH="$PATH:/home/pablo/.local/go/bin"

GO        ?= go
DIST      ?= dist
REPO_ROOT := $(abspath ..)
WEB_DATA  := $(REPO_ROOT)/web/static/data

.PHONY: all build run sync test fmt vet clean

all: build

## build: compile everything (no network).
build:
	$(GO) build ./...

## run: pull OMM + SATCAT once, derive, write dist/catalog.json(.gz).
run:
	$(GO) run . -dist $(DIST)

## sync: copy the canonical artifact into the web app's static assets.
sync:
	@mkdir -p "$(WEB_DATA)"
	cp "$(DIST)/catalog.json" "$(WEB_DATA)/catalog.json"
	cp "$(DIST)/meta.json" "$(WEB_DATA)/meta.json"
	@echo "synced catalog.json + meta.json -> $(WEB_DATA)/"

## test: run unit tests (offline; TLE synthesis, Alpha-5, derivation).
test:
	$(GO) test ./...

## fmt: gofmt the module.
fmt:
	$(GO) fmt ./...

## vet: static checks.
vet:
	$(GO) vet ./...

## clean: remove build artifacts.
clean:
	rm -f "$(DIST)/catalog.json" "$(DIST)/catalog.json.gz"
