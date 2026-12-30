package protocol

import (
	"context"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestParseCommand(t *testing.T) {
	if _, err := ParseCommand("echo hi", []string{"echo", "hi"}); err == nil {
		t.Error("expected error when both --cmd and positional args are provided")
	}
	if _, err := ParseCommand("", nil); err == nil {
		t.Error("expected error for empty command")
	}
	if _, err := ParseCommand(`node "unterminated`, nil); err == nil {
		t.Error("expected error for unterminated quote")
	}

	args, err := ParseCommand(`node "path with spaces/server.js" --flag='a b'`, nil)
	if err != nil {
		t.Fatalf("ParseCommand failed: %v", err)
	}
	if len(args) != 3 || args[0] != "node" || args[1] != "path with spaces/server.js" || args[2] != "--flag=a b" {
		t.Fatalf("unexpected parsed args: %+v", args)
	}

	pos, err := ParseCommand("", []string{"python3", "server.py"})
	if err != nil || len(pos) != 2 {
		t.Fatalf("expected positional args, got %+v err=%v", pos, err)
	}
}

func TestStdioClientLifecycleAndErrors(t *testing.T) {
	name := "mcp-mock"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	mockBin := filepath.Join(t.TempDir(), name)
	cmd := exec.Command("go", "build", "-o", mockBin, "../../testdata/mockserver")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("failed to build mockserver: %v\n%s", err, string(out))
	}

	t.Run("good lifecycle", func(t *testing.T) {
		c, err := Start(context.Background(), []string{mockBin, "--mode=good"})
		if err != nil {
			t.Fatalf("Start failed: %v", err)
		}
		if c.Transport() != "stdio" {
			t.Errorf("expected transport stdio, got %q", c.Transport())
		}
		if !c.Alive() {
			t.Error("expected client to be alive")
		}
		if _, rpcErr, _, err := c.Call(context.Background(), "initialize", map[string]any{}); err != nil || rpcErr != nil {
			t.Fatalf("initialize failed: err=%v rpcErr=%v", err, rpcErr)
		}
		if err := c.Notify("notifications/initialized", map[string]any{}); err != nil {
			t.Fatalf("Notify failed: %v", err)
		}
		clean, _ := c.Close(2 * time.Second)
		if !clean {
			t.Error("expected clean exit")
		}
	})

	t.Run("polluted stdout captured", func(t *testing.T) {
		c, err := Start(context.Background(), []string{mockBin, "--mode=buggy"})
		if err != nil {
			t.Fatalf("Start failed: %v", err)
		}
		_, _, _, _ = c.Call(context.Background(), "initialize", map[string]any{})
		_, _ = c.Close(2 * time.Second)
		if len(c.PollutedStdout()) == 0 {
			t.Error("expected polluted stdout lines")
		}
	})

	t.Run("call timeout returns context error", func(t *testing.T) {
		c, err := Start(context.Background(), []string{mockBin, "--mode=good"})
		if err != nil {
			t.Fatalf("Start failed: %v", err)
		}
		defer func() { _, _ = c.Close(time.Second) }()

		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if _, _, _, err := c.Call(ctx, "initialize", map[string]any{}); err == nil {
			t.Error("expected error on canceled context")
		}
	})

	t.Run("hang process is killed on Close", func(t *testing.T) {
		c, err := Start(context.Background(), []string{mockBin, "--mode=hang"})
		if err != nil {
			t.Fatalf("Start failed: %v", err)
		}
		if _, _, _, err := c.Call(context.Background(), "initialize", map[string]any{}); err != nil {
			t.Fatalf("initialize failed: %v", err)
		}
		clean, _ := c.Close(200 * time.Millisecond)
		if clean {
			t.Error("expected unclean exit when server ignores stdin EOF")
		}
	})

	t.Run("crash captures stderr", func(t *testing.T) {
		c, err := Start(context.Background(), []string{mockBin, "--mode=crash"})
		if err != nil {
			t.Fatalf("Start failed: %v", err)
		}
		_, _, _, err = c.Call(context.Background(), "initialize", map[string]any{})
		if err == nil {
			t.Fatal("expected error calling crashed server")
		}
		_, _ = c.Close(time.Second)
		if !strings.Contains(c.Stderr(), "Fatal: missing required database configuration") {
			t.Errorf("expected stderr message, got %q", c.Stderr())
		}
	})
}
