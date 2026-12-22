package cerrors

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWriteHTTPMapsBusinessErrorToItsOwnStatus(t *testing.T) {
	cases := []struct {
		err    *BusinessError
		status int
	}{
		{NotFound("ticket not found"), http.StatusNotFound},
		{InvalidInput("bad title"), http.StatusBadRequest},
		{Conflict("ticket already closed"), http.StatusConflict},
		{Unauthorized("no session"), http.StatusUnauthorized},
		{Forbidden("not your ticket"), http.StatusForbidden},
	}

	for _, c := range cases {
		rec := httptest.NewRecorder()
		WriteHTTP(rec, c.err)

		if rec.Code != c.status {
			t.Fatalf("%s: status = %d, want %d", c.err.Code, rec.Code, c.status)
		}
		var resp Response
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatalf("%s: decode body: %v", c.err.Code, err)
		}
		if resp.Code != c.err.Code || resp.Message != c.err.Message {
			t.Fatalf("%s: body = %+v, want code=%s message=%s", c.err.Code, resp, c.err.Code, c.err.Message)
		}
	}
}

func TestWriteHTTPFallsBackTo500ForUnknownError(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteHTTP(rec, errors.New("some unexpected failure"))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	var resp Response
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if resp.Code != CodeInternal {
		t.Fatalf("code = %s, want %s", resp.Code, CodeInternal)
	}
	if resp.Message == "some unexpected failure" {
		t.Fatal("internal error detail must not leak to the client")
	}
}

func TestWriteHTTPSeesThroughWrappedBusinessError(t *testing.T) {
	cause := errors.New("db: unique_violation")
	wrapped := fmt.Errorf("creating ticket: %w", Wrap(CodeConflict, "ticket id already exists", cause))

	rec := httptest.NewRecorder()
	WriteHTTP(rec, wrapped)

	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409", rec.Code)
	}
	var resp Response
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if resp.Code != CodeConflict || resp.Message != "ticket id already exists" {
		t.Fatalf("body = %+v, want code=conflict message=\"ticket id already exists\"", resp)
	}
}

func TestBusinessErrorUnwrapsToItsCause(t *testing.T) {
	cause := errors.New("underlying")
	be := Wrap(CodeConflict, "wrapped", cause)
	if !errors.Is(be, cause) {
		t.Fatal("errors.Is should see through BusinessError to its wrapped cause")
	}
}
