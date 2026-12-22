// Package orchestrator supervises claude/codex CLI subprocesses: spawning
// them with per-account config-dir isolation, and streaming their
// stdout/stderr back to the caller line by line.
package orchestrator

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"sync"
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
		stdoutPipe.Close()
		return nil, fmt.Errorf("attach stderr pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start %s: %w", command, err)
	}

	stdout := make(chan string)
	stderr := make(chan string)
	done := make(chan error, 1)

	// cmd.Wait closes the pipes once the process exits, so it must not run
	// until both readers are done consuming them (os/exec's StdoutPipe/
	// StderrPipe contract) - hence the WaitGroup rather than just letting
	// Wait race the two streamLines goroutines.
	var readers sync.WaitGroup
	readers.Add(2)
	var stdoutErr, stderrErr error
	go func() {
		defer readers.Done()
		stdoutErr = streamLines(ctx, stdoutPipe, stdout)
	}()
	go func() {
		defer readers.Done()
		stderrErr = streamLines(ctx, stderrPipe, stderr)
	}()

	go func() {
		readers.Wait()
		waitErr := cmd.Wait()
		done <- errors.Join(waitErr, stdoutErr, stderrErr)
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

// streamLines reads pipe line by line onto out, closing out once the pipe
// is exhausted. Each send respects ctx so an abandoned caller (one that
// stops reading Stdout/Stderr) can't block this goroutine, and in turn
// cmd.Wait, forever. A scan error (e.g. a line over the buffer limit) is
// returned so the caller can see it via Process.Done.
func streamLines(ctx context.Context, pipe io.Reader, out chan<- string) error {
	defer close(out)
	scanner := bufio.NewScanner(pipe)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		select {
		case out <- scanner.Text():
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return scanner.Err()
}
