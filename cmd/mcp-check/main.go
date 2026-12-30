package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ivaldesb/mcp-check/internal/checks"
	"github.com/ivaldesb/mcp-check/internal/protocol"
	"github.com/ivaldesb/mcp-check/internal/report"
)

var version = "0.6.0"

type headerFlags []string

func (h *headerFlags) String() string { return strings.Join(*h, ", ") }
func (h *headerFlags) Set(val string) error {
	*h = append(*h, val)
	return nil
}

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	defaultLang := "en"
	if strings.EqualFold(os.Getenv("MCP_CHECK_LANG"), "es") {
		defaultLang = "es"
	}

	fs := flag.NewFlagSet("mcp-check", flag.ContinueOnError)
	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), `mcp-check %s - Contract tester, schema validator, and token auditor for MCP servers

Usage:
  mcp-check [flags] -- <command> [args...]
  mcp-check [flags] --cmd "<command> [args...]"
  mcp-check [flags] --url https://mcp.example.com/mcp [--header "Key: Value"]

Examples:
  mcp-check -- node dist/index.js
  mcp-check --fuzz --format sarif -- node dist/index.js > mcp-check.sarif
  mcp-check --format junit -- node dist/index.js > mcp-check.xml
  mcp-check --lang es --quiet --url https://mcp.example.com/mcp

Flags:
`, version)
		fs.PrintDefaults()
		fmt.Fprintf(fs.Output(), `
Exit codes:
  0  Pass (no findings at or above --fail-on)
  1  Fail (one or more findings at or above --fail-on)
  2  CLI usage error, failed to launch server, or failed to write report
`)
	}

	cmdFlag := fs.String("cmd", "", "Command string to launch the MCP stdio server (alternative to -- <cmd...>)")
	configPath := fs.String("config", "", "Path to .mcpcheck.json configuration file (auto-loads .mcpcheck.json if present)")
	outputFile := fs.String("output", "", "Write report to file path instead of stdout")
	fs.StringVar(outputFile, "o", "", "Shorthand for --output")
	urlFlag := fs.String("url", "", "MCP Streamable HTTP endpoint URL (alternative to stdio command)")
	var rawHeaders headerFlags
	fs.Var(&rawHeaders, "header", "HTTP header in \"Key: Value\" format (repeatable, used with --url)")
	protoVersion := fs.String("protocol-version", "", "MCP protocolVersion for initialize (default: 2024-11-05 stdio, 2025-03-26 HTTP)")
	ignoreFlag := fs.String("ignore", "", "Comma-separated rule IDs to suppress (e.g. MCP012,MCP020)")
	failOnFlag := fs.String("fail-on", "high", "Minimum severity that exits with code 1: critical, high, medium, or low")
	timeout := fs.Duration("timeout", 10*time.Second, "Per-request JSON-RPC timeout")
	maxTokens := fs.Int("max-tokens", 4000, "Total estimated tool-schema token budget")
	toolMaxTokens := fs.Int("tool-max-tokens", 800, "Per-tool estimated token warning threshold")
	toolDescMaxChars := fs.Int("tool-description-max-chars", checks.DefaultMaxDescriptionChars, "Per-tool description character warning threshold (MCP018)")
	format := fs.String("format", "text", "Output format: text, json, sarif, or junit")
	lang := fs.String("lang", defaultLang, "Output language for text reports: en or es (env: MCP_CHECK_LANG)")
	quiet := fs.Bool("quiet", false, "Print only findings and final pass/fail result")
	fs.BoolVar(quiet, "q", false, "Shorthand for --quiet")
	_ = fs.Bool("no-color", true, "Disable color output (always plain ANSI-free text; respects NO_COLOR)")
	fuzz := fs.Bool("fuzz", false, "Enable safe tools/call fuzzing probes (readOnlyHint=true only by default)")
	fuzzToolsFlag := fs.String("fuzz-tools", "", "Comma-separated list of tool names to fuzz")
	fuzzUnsafe := fs.Bool("fuzz-unsafe", false, "Allow fuzzing tools without readOnlyHint=true (including destructive tools)")
	showVersion := fs.Bool("version", false, "Print version and exit")

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *showVersion {
		fmt.Printf("mcp-check %s\n", version)
		return 0
	}

	visited := map[string]bool{}
	fs.Visit(func(f *flag.Flag) {
		visited[f.Name] = true
	})

	cfg, err := loadFileConfig(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 2
	}
	var ignoreRules []string
	if visited["ignore"] {
		ignoreRules = parseCSV(*ignoreFlag)
	} else if cfg != nil && len(cfg.IgnoreRules) > 0 {
		ignoreRules = cfg.IgnoreRules
	}
	var fuzzTools []string
	if visited["fuzz-tools"] {
		fuzzTools = parseCSV(*fuzzToolsFlag)
	} else if cfg != nil && len(cfg.FuzzTools) > 0 {
		fuzzTools = cfg.FuzzTools
	}
	if cfg != nil {
		if cfg.ProtocolVersion != nil && !visited["protocol-version"] {
			*protoVersion = *cfg.ProtocolVersion
		}
		if cfg.Timeout != nil && !visited["timeout"] {
			d, derr := time.ParseDuration(*cfg.Timeout)
			if derr != nil {
				fmt.Fprintf(os.Stderr, "error: invalid config timeout %q: %v\n", *cfg.Timeout, derr)
				return 2
			}
			*timeout = d
		}
		if cfg.MaxTokens != nil && !visited["max-tokens"] {
			*maxTokens = *cfg.MaxTokens
		}
		if cfg.ToolMaxTokens != nil && !visited["tool-max-tokens"] {
			*toolMaxTokens = *cfg.ToolMaxTokens
		}
		if cfg.ToolDescriptionMaxChars != nil && !visited["tool-description-max-chars"] {
			*toolDescMaxChars = *cfg.ToolDescriptionMaxChars
		}
		if cfg.Format != nil && !visited["format"] {
			*format = *cfg.Format
		}
		if cfg.Lang != nil && !visited["lang"] {
			*lang = *cfg.Lang
		}
		if cfg.Quiet != nil && !visited["quiet"] && !visited["q"] {
			*quiet = *cfg.Quiet
		}
		if cfg.FailOn != nil && !visited["fail-on"] {
			*failOnFlag = *cfg.FailOn
		}
		if cfg.Fuzz != nil && !visited["fuzz"] {
			*fuzz = *cfg.Fuzz
		}
		if cfg.FuzzUnsafe != nil && !visited["fuzz-unsafe"] {
			*fuzzUnsafe = *cfg.FuzzUnsafe
		}
		if cfg.Output != nil && !visited["output"] && !visited["o"] {
			*outputFile = *cfg.Output
		}
	}

	targetURL := strings.TrimSpace(*urlFlag)
	var cmdArgs []string
	var headers map[string]string

	if targetURL != "" {
		if strings.TrimSpace(*cmdFlag) != "" || len(fs.Args()) > 0 {
			fmt.Fprintf(os.Stderr, "error: specify either --url or a stdio command, not both\n")
			return 2
		}
		headers, err = parseHeaders(rawHeaders)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			return 2
		}
	} else {
		cmdArgs, err = protocol.ParseCommand(*cmdFlag, fs.Args())
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			return 2
		}
	}

	switch *format {
	case "text", "json", "sarif", "junit":
	default:
		fmt.Fprintf(os.Stderr, "error: unsupported format %q (expected text, json, sarif, or junit)\n", *format)
		return 2
	}

	normLang := strings.ToLower(strings.TrimSpace(*lang))
	switch normLang {
	case "en", "es":
	default:
		fmt.Fprintf(os.Stderr, "error: unsupported language %q (expected en or es)\n", *lang)
		return 2
	}

	failOn := checks.Severity(strings.ToLower(strings.TrimSpace(*failOnFlag)))
	switch failOn {
	case checks.SeverityCritical, checks.SeverityHigh, checks.SeverityMedium, checks.SeverityLow:
	default:
		fmt.Fprintf(os.Stderr, "error: unsupported --fail-on %q (expected critical, high, medium, or low)\n", *failOnFlag)
		return 2
	}

	rep, err := checks.Run(context.Background(), checks.Options{
		Command:                 cmdArgs,
		URL:                     targetURL,
		Headers:                 headers,
		ProtocolVersion:         strings.TrimSpace(*protoVersion),
		IgnoreRules:             ignoreRules,
		FailOn:                  failOn,
		Timeout:                 *timeout,
		MaxTokens:               *maxTokens,
		ToolMaxTokens:           *toolMaxTokens,
		ToolDescriptionMaxChars: *toolDescMaxChars,
		Fuzz:                    *fuzz,
		FuzzTools:               fuzzTools,
		FuzzUnsafe:              *fuzzUnsafe,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 2
	}

	var buf bytes.Buffer
	var fmtErr error
	switch *format {
	case "text":
		fmtErr = report.FormatTextWithOptions(&buf, rep, report.TextOptions{
			Lang:  normLang,
			Quiet: *quiet,
		})
	case "json":
		fmtErr = report.FormatJSON(&buf, rep)
	case "sarif":
		fmtErr = report.FormatSARIF(&buf, rep)
	case "junit":
		fmtErr = report.FormatJUnit(&buf, rep)
	}
	if fmtErr != nil {
		fmt.Fprintf(os.Stderr, "error writing report: %v\n", fmtErr)
		return 2
	}

	outPath := strings.TrimSpace(*outputFile)
	if outPath != "" {
		if dir := filepath.Dir(outPath); dir != "" && dir != "." {
			if mkErr := os.MkdirAll(dir, 0o755); mkErr != nil {
				fmt.Fprintf(os.Stderr, "error creating output directory %s: %v\n", dir, mkErr)
				return 2
			}
		}
		if wrErr := os.WriteFile(outPath, buf.Bytes(), 0o644); wrErr != nil {
			fmt.Fprintf(os.Stderr, "error writing report file %s: %v\n", outPath, wrErr)
			return 2
		}
	} else {
		if _, wrErr := os.Stdout.Write(buf.Bytes()); wrErr != nil {
			fmt.Fprintf(os.Stderr, "error writing report: %v\n", wrErr)
			return 2
		}
	}

	if !rep.Passed {
		return 1
	}
	return 0
}

func parseHeaders(raw []string) (map[string]string, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	out := make(map[string]string, len(raw))
	for _, h := range raw {
		k, v, ok := strings.Cut(h, ":")
		if !ok || strings.TrimSpace(k) == "" {
			return nil, fmt.Errorf("invalid --header %q (expected \"Key: Value\")", h)
		}
		out[strings.TrimSpace(k)] = strings.TrimSpace(v)
	}
	return out, nil
}

func parseCSV(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
