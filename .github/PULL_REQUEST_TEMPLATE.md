## Summary

Describe the problem solved and why this change is needed.

## Checklist

- [ ] Base branch is `develop` (not `main`)
- [ ] Diff is focused on the issue (no unrelated docs or code edits)
- [ ] Go standard library only (no third-party dependencies added)
- [ ] `gofmt -l .` returns no files
- [ ] `go vet ./...` passes
- [ ] `go test -race ./...` passes
- [ ] Added a CLI test in `cmd/mcp-check/main_test.go` if a flag was added
- [ ] Updated `README.md` and `README.es.md` if flags or rules changed
- [ ] No secrets, tokens, or third-party private data included
