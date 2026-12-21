// Package orchestrator supervises claude/codex CLI subprocesses: spawning
// them with per-account config-dir isolation, and streaming their
// stdout/stderr back to the caller line by line.
package orchestrator

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os/exec"
)

// ConfigDirEnvVar names the environment variable a CLI reads its config
// directory from, for per-account isolation.
type ConfigDirEnvVar string

const (
	ClaudeConfigDirEnvVar ConfigDirEnvVar = "CLAUDE_CONFIG_DIR"
	CodexConfigDirEnvVar  ConfigDirEnvVar = "CODEX_HOME"
)

// Process is one running CLI subprocess, with its output streamed over
// channels and its final error delivered on Done once it exits.
type Process struct {
	Stdout <-chan string
	Stderr <-chan string
	Done   <-chan error

	cmd *exec.Cmd
}

// Spawn starts command with args, setting configDirEnvVar=configDir in its
// environment so concurrent runs for different accounts never share CLI
// state. Stdout and Stderr are streamed line by line; both channels close
// and Done receives the process's exit error (nil on success) once it
// finishes.
func Spawn(ctx context.Context, command string, args []string, configDirEnvVar ConfigDirEnvVar, configDir string) (*Process, error) {
	cmd := exec.CommandContext(ctx, command, args...)
	cmd.Env = append(cmd.Environ(), fmt.Sprintf("%s=%s", configDirEnvVar, configDir))

	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("attach stdout pipe: %w", err)
	}
	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		return nil, fmt.Errorf("attach stderr pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start %s: %w", command, err)
	}

	stdout := make(chan string)
	stderr := make(chan string)
	done := make(chan error, 1)

	go streamLines(stdoutPipe, stdout)
	go streamLines(stderrPipe, stderr)

	go func() {
		done <- cmd.Wait()
		close(done)
	}()

	return &Process{Stdout: stdout, Stderr: stderr, Done: done, cmd: cmd}, nil
}

// PID returns the subprocess's process ID.
func (p *Process) PID() int {
	if p.cmd.Process == nil {
		return 0
	}
	return p.cmd.Process.Pid
}

func streamLines(pipe io.Reader, out chan<- string) {
	defer close(out)
	scanner := bufio.NewScanner(pipe)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		out <- scanner.Text()
	}
}
