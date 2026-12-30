package main

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func buildMockCLI(t *testing.T) string {
	t.Helper()
	name := "mcp-mock"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	binPath := filepath.Join(t.TempDir(), name)
	cmd := exec.Command("go", "build", "-o", binPath, "../../testdata/mockserver")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("failed to build mockserver: %v\n%s", err, string(out))
	}
	return binPath
}

func TestRunCLI(t *testing.T) {
	mockBin := buildMockCLI(t)

	cases := []struct {
		name string
		args []string
		want int
	}{
		{"version flag", []string{"--version"}, 0},
		{"missing command", []string{}, 2},
		{"invalid flag", []string{"--nope"}, 2},
		{"url and cmd conflict", []string{"--url", "http://localhost:8080/mcp", "--cmd", "echo hi"}, 2},
		{"invalid format", []string{"--format", "yaml", "--", mockBin, "--mode=good"}, 2},
		{"invalid lang", []string{"--lang", "fr", "--", mockBin, "--mode=good"}, 2},
		{"invalid fail-on", []string{"--fail-on", "warn", "--", mockBin, "--mode=good"}, 2},
		{"invalid header", []string{"--url", "http://localhost:8080/mcp", "--header", "NoColon"}, 2},
		{"good text", []string{"--", mockBin, "--mode=good"}, 0},
		{"good custom proto and ignore", []string{"--protocol-version", "2025-03-26", "--ignore", "MCP012", "--fail-on", "medium", "--", mockBin, "--mode=good"}, 0},
		{"good description limit", []string{"--fail-on", "low", "--tool-description-max-chars", "1000", "--", mockBin, "--mode=good"}, 0},
		{"good json", []string{"--format", "json", "--", mockBin, "--mode=good"}, 0},
		{"good sarif", []string{"--format", "sarif", "--", mockBin, "--mode=good"}, 0},
		{"good junit", []string{"--format", "junit", "--lang", "es", "--quiet", "--", mockBin, "--mode=good"}, 0},
		{"buggy junit fails", []string{"--format", "junit", "--", mockBin, "--mode=buggy"}, 1},
		{"good es quiet", []string{"--lang", "es", "--quiet", "--", mockBin, "--mode=good"}, 0},
		{"buggy fails", []string{"--fuzz", "--", mockBin, "--mode=buggy"}, 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := run(tc.args); got != tc.want {
				t.Errorf("run(%v) = %d, want %d", tc.args, got, tc.want)
			}
		})
	}
}

func TestParseHeadersAndCSV(t *testing.T) {
	hdrs, err := parseHeaders([]string{"Authorization: Bearer tok", "X-Key: val:with:colon"})
	if err != nil {
		t.Fatalf("parseHeaders unexpected error: %v", err)
	}
	if hdrs["Authorization"] != "Bearer tok" || hdrs["X-Key"] != "val:with:colon" {
		t.Fatalf("unexpected headers: %+v", hdrs)
	}
	if _, err := parseHeaders([]string{"badheader"}); err == nil {
		t.Errorf("expected error for header without colon")
	}

	if got := parseCSV(" alpha, , beta "); len(got) != 2 || got[0] != "alpha" || got[1] != "beta" {
		t.Errorf("unexpected parseCSV output: %+v", got)
	}
	if got := parseCSV(""); got != nil {
		t.Errorf("expected nil for empty CSV, got %+v", got)
	}
}
