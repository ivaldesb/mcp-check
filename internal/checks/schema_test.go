package checks

import (
	"strings"
	"testing"

	"github.com/ivaldesb/mcp-check/internal/protocol"
)

func TestCheckSchemas(t *testing.T) {
	tools := []protocol.Tool{
		{
			Name:        "bad name!",
			Description: "short",
			InputSchema: map[string]any{
				"type":  "object",
				"oneOf": []any{map[string]any{"required": []string{"x"}}},
				"properties": map[string]any{
					"x": map[string]any{
						"type": "invalid_type",
					},
				},
				"required": []any{"missing_prop"},
			},
		},
		{
			Name:        "bad name!",
			Description: "Duplicate tool with valid length description.",
			InputSchema: nil,
		},
	}

	findings := CheckSchemas(tools, 0)
	got := map[string]bool{}
	for _, f := range findings {
		got[f.RuleID] = true
	}

	for _, want := range []string{"MCP010", "MCP011", "MCP012", "MCP013"} {
		if !got[want] {
			t.Errorf("expected rule %s in findings, got %+v", want, findings)
		}
	}
}

func TestCheckSchemasRealWorldAndDeterministic(t *testing.T) {
	tools := []protocol.Tool{
		{
			Name:        "search",
			Description: "Search items using flexible JSON Schema types.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"zeta": map[string]any{
						"type": []any{"string", "null"},
					},
					"alpha": map[string]any{
						"enum": []any{"fast", "deep"},
					},
				},
			},
		},
	}

	findings := CheckSchemas(tools, 0)
	if len(findings) != 2 {
		t.Fatalf("expected only 2 MCP012 findings (no MCP011 false positives), got %+v", findings)
	}
	if findings[0].RuleID != "MCP012" || !strings.Contains(findings[0].Message, `"alpha"`) {
		t.Errorf("expected alphabetical first finding for alpha, got %+v", findings[0])
	}
	if findings[1].RuleID != "MCP012" || !strings.Contains(findings[1].Message, `"zeta"`) {
		t.Errorf("expected alphabetical second finding for zeta, got %+v", findings[1])
	}
}

func TestCheckSchemasArrayItems(t *testing.T) {
	tools := []protocol.Tool{
		{
			Name:        "tag_items",
			Description: "Assign tags to an item using array parameters.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"bad_tags": map[string]any{
						"type":        "array",
						"description": "Missing items schema.",
					},
					"good_tags": map[string]any{
						"type":        "array",
						"description": "Valid items schema.",
						"items":       map[string]any{"type": "string"},
					},
				},
			},
		},
	}

	findings := CheckSchemas(tools, 0)
	if len(findings) != 1 {
		t.Fatalf("expected 1 MCP016 finding, got %+v", findings)
	}
	if findings[0].RuleID != "MCP016" || !strings.Contains(findings[0].Message, `"bad_tags"`) {
		t.Errorf("unexpected finding: %+v", findings[0])
	}
}

func TestCheckSchemasOversizedDescription(t *testing.T) {
	tools := []protocol.Tool{
		{
			Name:        "verbose",
			Description: strings.Repeat("a", 501),
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{}},
		},
		{
			Name:        "concise",
			Description: strings.Repeat("a", 500),
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{}},
		},
	}

	findings := CheckSchemas(tools, 0)
	var got []Finding
	for _, f := range findings {
		if f.RuleID == "MCP018" {
			got = append(got, f)
		}
	}
	if len(got) != 1 || got[0].Tool != "verbose" {
		t.Fatalf("expected one MCP018 finding for verbose at the default limit, got %+v", got)
	}
	if got[0].Severity != SeverityLow {
		t.Errorf("severity = %q, want %q", got[0].Severity, SeverityLow)
	}

	lower := CheckSchemas(tools, 100)
	count := 0
	for _, f := range lower {
		if f.RuleID == "MCP018" {
			count++
		}
	}
	if count != 2 {
		t.Fatalf("expected 2 MCP018 findings at limit 100, got %d", count)
	}
}
