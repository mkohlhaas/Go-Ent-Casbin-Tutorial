.PHONY: all gen build run test clean tidy

GO      ?= go
ENTC    ?= entc
ENT_DIR := ent
SCHEMA  := $(ENT_DIR)/schema

all: build

# Generate ent code from the schema definitions.
# Note: entc v0.14.6 does not work under Go 1.27+
# ("package context without types"). Temporarily downgrade go.mod to 1.26
# and use the go1.26.11 toolchain if available; otherwise fall back to the
# system `entc` binary.
gen:
	@if [ -x "$(HOME)/go/bin/go1.26.11" ]; then \
		$(GO) mod edit -go=1.26.11 && \
		GOTOOLCHAIN=local $(HOME)/go/bin/go1.26.11 run entgo.io/ent/cmd/entc@v0.14.6 generate ./$(SCHEMA) && \
		$(GO) mod edit -go=1.27; \
	else \
		$(ENTC) generate ./$(SCHEMA); \
	fi

# Build the tutorial binary.
build:
	@$(GO) build ./...

# Run the tutorial demo.
run:
	@$(GO) run .

# Run all tests.
test:
	@$(GO) test ./... -v

# Tidy go.mod / go.sum.
tidy:
	@$(GO) mod tidy

# Remove build artifacts and tutorial databases.
clean:
	@$(GO) clean -cache
	@rm -f tutorial.db test_tutorial.db go-ent-casbin-tutorial *.test
