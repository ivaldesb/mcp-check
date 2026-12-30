## Summary

Describe the problem solved and why this change is needed.

## Checklist

- [ ] Base branch is `develop` (not `main`)
- [ ] Diff is focused on the issue (no unrelated docs or code edits)
- [ ] Go standard library only (no third-party dependencies added)
- [ ] `gofmt -l .` returns no files
- [ ] `go vet ./...` passes
- [ ] `go test -race ./...` passes
- [ ] If you add a CLI flag, include a test in `cmd/mcp-check/main_test.go` (optional: update `README.md`; maintainers handle `README.es.md` and polish)
- [ ] No secrets, tokens, or third-party private data included
