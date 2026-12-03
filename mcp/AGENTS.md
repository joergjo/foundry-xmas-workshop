# MPC server

This is a Go based MCP server that provides various tools for AI agents that help Santa Claus operate his X-mas present deliveries.

## Code Standards

### Required Before Each Commit

- Run `go fmt` before committing any changes to ensure proper code formatting

### Development Flow

This Go project is located in `./mcp`. This is the base directory for all Go toolchain operations.

- Acquire packgage: `go get -u <package_name> && go mod tidy`
- Build: `go build .`
- Test: `go test ./...`

## General Guidelines

1. Follow Go best practices and idiomatic patterns
2. Maintain existing code structure and organization
3. Write unit tests for new functionality. Use table-driven unit tests when possible.
4. Use the "got" and "want" pattern for assertions in unit tests to clearly indicate expected and actual values.
5. Ensure that all new code is properly documented with comments explaining the purpose and functionality of the code.
6. Follow the existing error handling patterns and conventions used throughout the codebase.
7. Ensure that all new dependencies are properly managed and included in the `go.mod` file.
8. Avoid introducing breaking changes to the public API unless absolutely necessary and properly documented.
9. Ensure that all configuration and deployment scripts are kept up-to-date and consistent with the codebase.
10. Follow the existing logging and output conventions to maintain consistency in how information and errors are reported.

## Special Guidelines

1. This project is extremey simple. Don't create additonal packages and just use a `main` package.
2. The `main` function must only call a `run` function with the following signature: `func run() int`. If `run` returns and the exit code is > 0, is calls `os.Exit()` with that exit code. Otherwise `main` also returns.
3. `run` bootstraps the applications.
4. Use http/net with the latest routing features introduced in Go 1.22 and later to build web servers.
5. Use `log/slog`for structured logging.
6. Always log times in UTC.
7. Prefer `any`over the `interface{}`.
8. Prefer the Go standard library over third-party packages if it has a suitable package.

## MPC Server Implementation

1. Use the official MCP SDK fpr Go.
2. Implement the contract as defined in [this document](data/operations/capacity-tool-contract.json).
3. The MCP server's tools return data served from static JSON files:
    - [delivery-policies.json](data/operations/delivery-policies.json)
    - [delivery-requests.json](data/operations/delivery-requests.json)
    - [gift-types.json](data/operations/gift-types.json)
    - [regions.json](data/operations/regions.json)
    - [reindeer-availability.json](data/operations/reindeer-availability.json)
    - [reindeer.json](data/operations/reindeer.json)
    - [weather-conditions.json](data/operations/weather-conditions.json)
4. Embed the JSON files directly in the Go binary.
