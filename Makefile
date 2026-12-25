.PHONY: all gen-a gen-b build-a build-b run-a run-b test-a test-b clean-a clean-b tidy

GO      ?= go
ENTC    ?= entc

all: build-a build-b

# ---------------------------------------------------------------------------
# Option A: adapter-client — adapter opens its own ent client (NewAdapter)
# ---------------------------------------------------------------------------
gen-a:
	@cd adapter-client && $(MAKE) gen

build-a:
	@cd adapter-client && $(MAKE) build

run-a:
	@cd adapter-client && $(MAKE) run

test-a:
	@cd adapter-client && $(MAKE) test

clean-a:
	@cd adapter-client && $(MAKE) clean

# ---------------------------------------------------------------------------
# Option B: app-client — application owns the ent client, custom casbin.Adapter
# ---------------------------------------------------------------------------
gen-b:
	@cd app-client && $(MAKE) gen

build-b:
	@cd app-client && $(MAKE) build

run-b:
	@cd app-client && $(MAKE) run

test-b:
	@cd app-client && $(MAKE) test

clean-b:
	@cd app-client && $(MAKE) clean

# ---------------------------------------------------------------------------
# Shared
# ---------------------------------------------------------------------------
build: build-a build-b

test: test-a test-b

clean: clean-a clean-b

tidy:
	@cd adapter-client && $(MAKE) tidy
	@cd app-client && $(MAKE) tidy
