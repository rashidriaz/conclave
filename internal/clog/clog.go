// Package clog is Conclave's structured logger: a thin wrapper over the
// standard library's log/slog that forces JSON output, attaches a service
// name and correlation ID to every record, and enforces this repo's level
// discipline -
//
//	Error   needs human action, or work was lost
//	Warning degraded but self-healing (a retry succeeded, a fallback fired)
//	Info    a meaningful state transition (a run started, a migration applied)
//	Debug   dev diagnostics, never left on by default in production
//
// Error additionally always carries a structured error value and a stack
// trace captured at the call site, never just a formatted string.
package clog

import (
	"io"
	"log/slog"
	"runtime/debug"
)

// Logger is Conclave's structured logger.
type Logger struct {
	slog *slog.Logger
}

// New creates a Logger that writes JSON records to w, tagging every one
// with "service": service.
func New(w io.Writer, service string) *Logger {
	h := slog.NewJSONHandler(w, nil)
	return &Logger{slog: slog.New(h).With("service", service)}
}

// WithCorrelationID returns a Logger that attaches "correlation_id": id to
// every record it writes. Derive one per request/run and pass the result
// down, instead of looking up a correlation ID ad hoc at each log site.
func (l *Logger) WithCorrelationID(id string) *Logger {
	return &Logger{slog: l.slog.With("correlation_id", id)}
}

// Debug logs dev diagnostics.
func (l *Logger) Debug(msg string, args ...any) { l.slog.Debug(msg, args...) }

// Info logs a meaningful state transition.
func (l *Logger) Info(msg string, args ...any) { l.slog.Info(msg, args...) }

// Warn logs a degraded-but-self-healing condition.
func (l *Logger) Warn(msg string, args ...any) { l.slog.Warn(msg, args...) }

// Error logs a condition that needs human action or lost work. err is
// required: it is logged as a structured "error" field, together with a
// "stack" field captured at this call site - never just a bare string.
func (l *Logger) Error(msg string, err error, args ...any) {
	allArgs := make([]any, 0, len(args)+4)
	allArgs = append(allArgs, "error", err.Error(), "stack", string(debug.Stack()))
	allArgs = append(allArgs, args...)
	l.slog.Error(msg, allArgs...)
}
