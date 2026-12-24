// Package cerrors defines Conclave's named business error types and the
// single layer that maps them to HTTP responses, so a known business
// condition never surfaces as a generic 500.
package cerrors

import "fmt"

// Code names a business condition a caller can act on - stable across
// releases, unlike a free-text message.
type Code string

const (
	CodeNotFound     Code = "not_found"
	CodeInvalidInput Code = "invalid_input"
	CodeConflict     Code = "conflict"
	CodeUnauthorized Code = "unauthorized"
	CodeForbidden    Code = "forbidden"
	// CodeInternal is never constructed directly via a helper below - it's
	// WriteHTTP's fallback for an error that isn't a *BusinessError at all,
	// i.e. a genuinely unexpected failure rather than a known condition.
	CodeInternal Code = "internal"
)

// BusinessError is a named, user-facing business condition - as opposed
// to an unexpected internal failure. Every service-layer error that
// should map to something other than a generic 500 should be one of
// these, constructed via NotFound/InvalidInput/Conflict/Unauthorized/
// Forbidden/Wrap below rather than errors.New.
type BusinessError struct {
	Code    Code
	Message string
	Err     error // wrapped cause, optional
}

func (e *BusinessError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

// Unwrap lets errors.Is/As see through to the wrapped cause, if any.
func (e *BusinessError) Unwrap() error { return e.Err }

func NotFound(message string) *BusinessError     { return &BusinessError{Code: CodeNotFound, Message: message} }
func InvalidInput(message string) *BusinessError { return &BusinessError{Code: CodeInvalidInput, Message: message} }
func Conflict(message string) *BusinessError     { return &BusinessError{Code: CodeConflict, Message: message} }
func Unauthorized(message string) *BusinessError { return &BusinessError{Code: CodeUnauthorized, Message: message} }
func Forbidden(message string) *BusinessError     { return &BusinessError{Code: CodeForbidden, Message: message} }

// Wrap attaches a business code and message to an existing error from a
// lower layer (e.g. a specific constraint-violation error from the DB
// layer, surfaced as a Conflict here).
func Wrap(code Code, message string, err error) *BusinessError {
	return &BusinessError{Code: code, Message: message, Err: err}
}
