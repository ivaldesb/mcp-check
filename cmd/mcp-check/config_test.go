package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadFileConfig(t *testing.T) {
	t.Run("missing default config returns nil", func(t *testing.T) {
		orig, err := os.Getwd()
		if err != nil {
			t.Fatal(err)
		}
		tmp := t.TempDir()
		if err := os.Chdir(tmp); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chdir(orig) })

		cfg, err := loadFileConfig("")
		if err != nil || cfg != nil {
			t.Fatalf("expected (nil, nil), got (%+v, %v)", cfg, err)
		}
	})

	t.Run("missing explicit config returns error", func(t *testing.T) {
		if _, err := loadFileConfig(filepath.Join(t.TempDir(), "nope.json")); err == nil {
			t.Fatal("expected error for missing explicit config")
		}
	})

	t.Run("valid config loads all fields", func(t *testing.T) {
		p := filepath.Join(t.TempDir(), ".mcpcheck.json")
		body := `{
			"protocol_version": "2025-03-26",
			"timeout": "15s",
			"max_tokens": 6000,
			"tool_max_tokens": 900,
			"tool_description_max_chars": 700,
			"format": "junit",
			"lang": "es",
			"quiet": true,
			"fail_on": "medium",
			"ignore_rules": ["MCP012", "MCP018"],
			"fuzz": true,
			"fuzz_tools": ["get_weather"],
			"fuzz_unsafe": false,
			"output": "report.xml"
		}`
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		cfg, err := loadFileConfig(p)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cfg == nil || *cfg.MaxTokens != 6000 || *cfg.Format != "junit" || *cfg.Lang != "es" || len(cfg.IgnoreRules) != 2 {
			t.Fatalf("unexpected parsed config: %+v", cfg)
		}
	})

	t.Run("unknown field rejected", func(t *testing.T) {
		p := filepath.Join(t.TempDir(), "bad.json")
		if err := os.WriteFile(p, []byte(`{"unknown_key": true}`), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := loadFileConfig(p); err == nil {
			t.Fatal("expected error for unknown config field")
		}
	})

	t.Run("invalid json rejected", func(t *testing.T) {
		p := filepath.Join(t.TempDir(), "bad.json")
		if err := os.WriteFile(p, []byte(`{invalid`), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := loadFileConfig(p); err == nil {
			t.Fatal("expected error for invalid json")
		}
	})
}

func TestRunCLIWithConfigAndOutput(t *testing.T) {
	mockBin := buildMockCLI(t)
	tmp := t.TempDir()
	outPath := filepath.Join(tmp, "sub", "report.xml")
	cfgPath := filepath.Join(tmp, ".mcpcheck.json")
	cfgBody := `{
		"format": "junit",
		"fail_on": "low",
		"tool_description_max_chars": 1000,
		"output": "` + filepath.ToSlash(outPath) + `"
	}`
	if err := os.WriteFile(cfgPath, []byte(cfgBody), 0o644); err != nil {
		t.Fatal(err)
	}

	if code := run([]string{"--config", cfgPath, "--", mockBin, "--mode=good"}); code != 0 {
		t.Fatalf("expected exit 0 with config, got %d", code)
	}
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("expected report file %s: %v", outPath, err)
	}
	if !strings.Contains(string(data), "<testsuite") {
		t.Fatalf("expected JUnit XML in output file, got: %s", string(data))
	}

	// CLI flag overrides config format.
	jsonOut := filepath.Join(tmp, "override.json")
	if code := run([]string{"--config", cfgPath, "--format", "json", "-o", jsonOut, "--", mockBin, "--mode=good"}); code != 0 {
		t.Fatalf("expected exit 0 with CLI override, got %d", code)
	}
	jdata, err := os.ReadFile(jsonOut)
	if err != nil {
		t.Fatalf("expected json output file %s: %v", jsonOut, err)
	}
	if !strings.Contains(string(jdata), `"passed": true`) {
		t.Fatalf("expected JSON output from CLI override, got: %s", string(jdata))
	}
}
