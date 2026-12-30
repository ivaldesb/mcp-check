# Contributing to mcp-check

Thanks for contributing! `mcp-check` is a zero-dependency Go CLI, so setup is fast.

## Running tests

```bash
go vet ./...
go test -v -race ./...
go build -o bin/mcp-check ./cmd/mcp-check
```

## Adding a rule

1. Pick the next unused ID in the appropriate range under `internal/checks/`:
   - `MCP00x`: transport, handshake, and capability listing (`handshake.go`, `capabilities.go`)
   - `MCP01x`: schema and metadata validation (`schema.go`, `capabilities.go`)
   - `MCP02x`: token budget auditing (`tokens.go`)
   - `MCP03x`: fuzzing probes (`fuzz.go`)
2. Keep the rule message concise and include an actionable `Hint`.
3. Add a unit test (or extend `testdata/mockserver` + `internal/checks/runner_test.go`).
4. Document the rule in `README.md`.

## Pull requests

- Branch from and target **`develop`** (`main` is reserved for releases).
- Keep changes focused and dependency-free (Go standard library only). Avoid unrelated edits in docs or code.
- Ensure `gofmt -l .` is clean, and both `go vet ./...` and `go test -race ./...` pass before opening a PR.
- If you add a CLI flag, add a test in `cmd/mcp-check/main_test.go` (maintainers are happy to handle `README.es.md` translations and doc polish).
- AI-assisted PRs are welcome — please review the full diff before submitting.
