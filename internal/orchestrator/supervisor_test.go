package orchestrator

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// TestSpawnStreamsOutputAndEnv spawns a real subprocess that echoes its
// config-dir env var and a JSON line, confirming Spawn sets the env var,
// streams stdout line by line, and that ParseEvent decodes it.
func TestSpawnStreamsOutputAndEnv(t *testing.T) {
	ctx := context.Background()
	configDir := t.TempDir()

	var command string
	var args []string
	if runtime.GOOS == "windows" {
		script := filepath.Join(t.TempDir(), "echo_test.bat")
		if err := os.WriteFile(script, []byte("@echo off\r\necho %CODEX_HOME%\r\necho {\"type\":\"result\",\"ok\":true}\r\n"), 0o755); err != nil {
			t.Fatalf("write test script: %v", err)
		}
		command = "cmd"
		args = []string{"/C", script}
	} else {
		command = "sh"
		args = []string{"-c", `echo "$CODEX_HOME" && echo '{"type":"result","ok":true}'`}
	}

	proc, err := Spawn(ctx, command, args, CodexConfigDirEnvVar, configDir)
	if err != nil {
		t.Fatalf("spawn: %v", err)
	}

	// Drain both streams concurrently: draining them sequentially can
	// deadlock a real subprocess that writes enough to the stream read
	// second to fill its OS pipe buffer before this test gets to it.
	var lines []string
	stdoutDone := make(chan struct{})
	go func() {
		defer close(stdoutDone)
		for line := range proc.Stdout {
			lines = append(lines, line)
		}
	}()
	for range proc.Stderr {
	}
	<-stdoutDone

	if err := <-proc.Done; err != nil {
		t.Fatalf("process exited with error: %v", err)
	}

	if len(lines) < 2 {
		t.Fatalf("expected at least 2 lines of output, got %d: %v", len(lines), lines)
	}
	if lines[0] != configDir {
		t.Fatalf("expected first line to be config dir %q, got %q", configDir, lines[0])
	}

	event, err := ParseEvent(lines[1])
	if err != nil {
		t.Fatalf("parse event: %v", err)
	}
	if event["type"] != "result" || event["ok"] != true {
		t.Fatalf("unexpected event: %v", event)
	}

	if _, err := ParseEvent("not json"); err == nil {
		t.Fatal("expected error parsing non-JSON line")
	}
}
