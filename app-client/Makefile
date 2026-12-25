.PHONY: all gen build run test clean tidy

GO ?= go

ENT_DIR := ent

all: build

# Generate ent code from the schema definitions.
# Uses `go generate` so entc is compiled with the current Go version.
# After generation, strip the `// +build tools` tag from runtime.go so
# field validators are initialized in normal builds.
gen:
	$(GO) generate ./$(ENT_DIR)/
	@sed -i '/^\/\/ +build tools/d' $(ENT_DIR)/runtime.go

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
	@rm -f tutorial.db test_tutorial.db *.test
