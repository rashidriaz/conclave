package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5/pgconn"
)

// writeJSON encodes v as the JSON response body with the given status.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if v == nil {
		return
	}
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("api: encode response: %v", err)
	}
}

// writeError writes a JSON {"error": msg} body with the given status.
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// writeDBError maps a Postgres error to an appropriate HTTP status: a
// malformed UUID or a foreign-key violation is the client's fault (400),
// anything else is a server fault (500). The raw error always goes to the
// server log; only the mapped cases put any of its detail in the response,
// so an unclassified failure doesn't leak internal detail to the client.
func writeDBError(w http.ResponseWriter, op string, err error) {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "22P02": // invalid_text_representation, e.g. a malformed UUID
			writeError(w, http.StatusBadRequest, "invalid id")
			return
		case "23503": // foreign_key_violation
			writeError(w, http.StatusBadRequest, "referenced row does not exist")
			return
		}
	}
	log.Printf("api: %s: %v", op, err)
	writeError(w, http.StatusInternalServerError, op+" failed")
}
