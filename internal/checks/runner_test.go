package checks

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func buildMockServer(t *testing.T) string {
	t.Helper()
	name := "mcp-mock"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	binPath := filepath.Join(t.TempDir(), name)
	cmd := exec.Command("go", "build", "-o", binPath, "../../testdata/mockserver")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("failed to build mockserver: %v\n%s", err, string(out))
	}
	return binPath
}

func TestRunnerE2E(t *testing.T) {
	mockBin := buildMockServer(t)

	t.Run("good server passes without fuzz", func(t *testing.T) {
		rep, err := Run(context.Background(), Options{
			Command: []string{mockBin, "--mode=good"},
			Timeout: 5 * time.Second,
			Fuzz:    false,
		})
		if err != nil {
			t.Fatalf("Run failed: %v", err)
		}
		if !rep.Passed {
			t.Fatalf("expected good server to pass, findings: %+v", rep.Findings)
		}
		if rep.ToolCount != 2 {
			t.Errorf("expected 2 tools, got %d", rep.ToolCount)
		}
		if rep.ResourceCount != 1 {
			t.Errorf("expected 1 resource, got %d", rep.ResourceCount)
		}
		if rep.PromptCount != 1 {
			t.Errorf("expected 1 prompt, got %d", rep.PromptCount)
		}
	})

	t.Run("good server passes with fuzz", func(t *testing.T) {
		rep, err := Run(context.Background(), Options{
			Command: []string{mockBin, "--mode=good"},
			Timeout: 5 * time.Second,
			Fuzz:    true,
		})
		if err != nil {
			t.Fatalf("Run failed: %v", err)
		}
		if !rep.Passed {
			t.Fatalf("expected good server with fuzz to pass, findings: %+v", rep.Findings)
		}
	})

	t.Run("buggy server fails and triggers expected rules", func(t *testing.T) {
		rep, err := Run(context.Background(), Options{
			Command: []string{mockBin, "--mode=buggy"},
			Timeout: 5 * time.Second,
			Fuzz:    true,
		})
		if err != nil {
			t.Fatalf("Run failed: %v", err)
		}
		if rep.Passed {
			t.Fatalf("expected buggy server to fail")
		}

		got := map[string]bool{}
		for _, f := range rep.Findings {
			got[f.RuleID] = true
		}
		for _, want := range []string{"MCP002", "MCP010", "MCP011", "MCP013", "MCP014", "MCP016", "MCP017", "MCP020", "MCP030", "MCP032"} {
			if !got[want] {
				t.Errorf("expected rule %s in findings, got %+v", want, rep.Findings)
			}
		}
	})

	t.Run("streamable HTTP server passes over SSE", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodDelete {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			var req struct {
				ID     json.RawMessage `json:"id"`
				Method string          `json:"method"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			if req.Method == "notifications/initialized" {
				w.WriteHeader(http.StatusAccepted)
				return
			}

			var result any
			switch req.Method {
			case "initialize":
				result = map[string]any{
					"protocolVersion": "2024-11-05",
					"capabilities":    map[string]any{"tools": map[string]any{}, "resources": map[string]any{}, "prompts": map[string]any{}},
					"serverInfo":      map[string]any{"name": "http-mock", "version": "1.0.0"},
				}
			case "tools/list":
				result = map[string]any{
					"tools": []map[string]any{
						{
							"name":        "ping",
							"description": "Return a simple health check response.",
							"annotations": map[string]any{"readOnlyHint": true},
							"inputSchema": map[string]any{"type": "object", "properties": map[string]any{}},
						},
					},
				}
			case "resources/list":
				result = map[string]any{
					"resources": []map[string]any{
						{"uri": "http://status", "name": "status", "description": "Server status resource."},
					},
				}
			case "prompts/list":
				result = map[string]any{
					"prompts": []map[string]any{
						{"name": "hello", "description": "Greeting prompt template."},
					},
				}
			}

			b, _ := json.Marshal(result)
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprintf(w, "data: {\"jsonrpc\":\"2.0\",\"id\":%s,\"result\":%s}\n\n", string(req.ID), string(b))
		}))
		defer srv.Close()

		rep, err := Run(context.Background(), Options{
			URL:     srv.URL,
			Timeout: 5 * time.Second,
		})
		if err != nil {
			t.Fatalf("HTTP Run failed: %v", err)
		}
		if !rep.Passed {
			t.Fatalf("expected HTTP server to pass, findings: %+v", rep.Findings)
		}
		if rep.Transport != "http" || rep.ToolCount != 1 || rep.ResourceCount != 1 || rep.PromptCount != 1 {
			t.Errorf("unexpected HTTP report counts: %+v", rep)
		}
	})

	t.Run("crashing server reports stderr in MCP001", func(t *testing.T) {
		rep, err := Run(context.Background(), Options{
			Command: []string{mockBin, "--mode=crash"},
			Timeout: 5 * time.Second,
		})
		if err != nil {
			t.Fatalf("Run failed: %v", err)
		}
		if rep.Passed {
			t.Fatalf("expected crashing server to fail")
		}
		found := false
		for _, f := range rep.Findings {
			if f.RuleID == "MCP001" && strings.Contains(f.Message, "stderr: Fatal: missing required database configuration") {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("expected MCP001 with stderr detail, got %+v", rep.Findings)
		}
	})

	t.Run("hanging server triggers MCP003", func(t *testing.T) {
		rep, err := Run(context.Background(), Options{
			Command: []string{mockBin, "--mode=hang"},
			Timeout: 5 * time.Second,
		})
		if err != nil {
			t.Fatalf("Run failed: %v", err)
		}
		found := false
		for _, f := range rep.Findings {
			if f.RuleID == "MCP003" {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("expected MCP003 for hanging server, got %+v", rep.Findings)
		}
	})

	t.Run("ignore rules and fail-on threshold", func(t *testing.T) {
		rep, err := Run(context.Background(), Options{
			Command: []string{mockBin, "--mode=hang"},
			Timeout: 5 * time.Second,
			FailOn:  SeverityMedium,
		})
		if err != nil {
			t.Fatalf("Run failed: %v", err)
		}
		if rep.Passed {
			t.Fatalf("expected hanging server to fail with fail-on=medium")
		}

		repIgnored, err := Run(context.Background(), Options{
			Command:     []string{mockBin, "--mode=hang"},
			Timeout:     5 * time.Second,
			FailOn:      SeverityMedium,
			IgnoreRules: []string{"mcp003"},
		})
		if err != nil {
			t.Fatalf("Run with ignore failed: %v", err)
		}
		if !repIgnored.Passed {
			t.Fatalf("expected hanging server to pass when MCP003 ignored, got %+v", repIgnored.Findings)
		}
	})
}
