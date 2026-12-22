package cerrors

import (
	"encoding/json"
	"errors"
	"net/http"
)

// httpStatus maps each Code to its HTTP status. A code not listed here
// (there is none today, but a future Code could be added without a
// mapping) falls back to 500 in WriteHTTP, same as CodeInternal.
var httpStatus = map[Code]int{
	CodeNotFound:     http.StatusNotFound,
	CodeInvalidInput: http.StatusBadRequest,
	CodeConflict:     http.StatusConflict,
	CodeUnauthorized: http.StatusUnauthorized,
	CodeForbidden:    http.StatusForbidden,
}

// Response is the JSON body WriteHTTP sends.
type Response struct {
	Code    Code   `json:"code"`
	Message string `json:"message"`
}

// WriteHTTP maps err to an HTTP response. A *BusinessError (including one
// wrapped deeper in err's chain) becomes its own code, status, and
// message. Any other error - an unexpected internal failure, not a known
// business condition - becomes a generic 500 with CodeInternal and a
// fixed message, never leaking internal error detail to the client.
func WriteHTTP(w http.ResponseWriter, err error) {
	code := CodeInternal
	status := http.StatusInternalServerError
	message := "internal error"

	var be *BusinessError
	if errors.As(err, &be) {
		code = be.Code
		message = be.Message
		if s, ok := httpStatus[code]; ok {
			status = s
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(Response{Code: code, Message: message})
}
