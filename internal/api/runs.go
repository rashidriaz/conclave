package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
)

// run is a runs row (see internal/db/migrations/0001_initial_schema.sql).
// TicketID, StartedAt and FinishedAt are nullable in the schema.
type run struct {
	ID         string     `json:"id"`
	TicketID   *string    `json:"ticket_id"`
	Kind       string     `json:"kind"`
	Status     string     `json:"status"`
	StartedAt  *time.Time `json:"started_at"`
	FinishedAt *time.Time `json:"finished_at"`
	CreatedAt  time.Time  `json:"created_at"`
}

const runColumns = "id, ticket_id, kind, status, started_at, finished_at, created_at"

func scanRun(row pgx.Row) (run, error) {
	var r run
	err := row.Scan(&r.ID, &r.TicketID, &r.Kind, &r.Status, &r.StartedAt, &r.FinishedAt, &r.CreatedAt)
	return r, err
}

func (s *Server) listRuns(w http.ResponseWriter, r *http.Request) {
	ticketID := r.URL.Query().Get("ticket_id")
	if ticketID == "" {
		writeError(w, http.StatusBadRequest, "ticket_id query parameter is required")
		return
	}

	rows, err := s.pool.Query(r.Context(),
		`SELECT `+runColumns+` FROM runs WHERE ticket_id = $1 ORDER BY created_at`, ticketID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "list runs: "+err.Error())
		return
	}
	defer rows.Close()

	runs := []run{}
	for rows.Next() {
		ru, err := scanRun(rows)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "scan run: "+err.Error())
			return
		}
		runs = append(runs, ru)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "list runs: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, runs)
}

type createRunRequest struct {
	TicketID *string `json:"ticket_id"`
	Kind     string  `json:"kind"`
}

func (s *Server) createRun(w http.ResponseWriter, r *http.Request) {
	var req createRunRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Kind == "" {
		writeError(w, http.StatusBadRequest, "kind is required")
		return
	}

	ru, err := scanRun(s.pool.QueryRow(r.Context(),
		`INSERT INTO runs (ticket_id, kind) VALUES ($1, $2) RETURNING `+runColumns,
		req.TicketID, req.Kind))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "create run: "+err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, ru)
}

func (s *Server) getRun(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	ru, err := scanRun(s.pool.QueryRow(r.Context(),
		`SELECT `+runColumns+` FROM runs WHERE id = $1`, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "run not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "get run: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, ru)
}

type updateRunRequest struct {
	Status *string `json:"status"`
}

// terminalRunStatuses are the statuses after which a run is done and gets
// a finished_at timestamp.
var terminalRunStatuses = map[string]bool{"completed": true, "failed": true, "cancelled": true}

func (s *Server) updateRun(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var req updateRunRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Status == nil {
		writeError(w, http.StatusBadRequest, "status is required")
		return
	}

	// started_at is set the first time a run moves to "running"; finished_at
	// is set the first time it reaches a terminal status. Both use
	// COALESCE so a later update to the same status doesn't reset the
	// timestamp already recorded.
	setStartedAt := *req.Status == "running"
	setFinishedAt := terminalRunStatuses[*req.Status]

	ru, err := scanRun(s.pool.QueryRow(r.Context(), fmt.Sprintf(
		`UPDATE runs SET
		   status      = $2,
		   started_at  = CASE WHEN %t THEN COALESCE(started_at, now()) ELSE started_at END,
		   finished_at = CASE WHEN %t THEN COALESCE(finished_at, now()) ELSE finished_at END
		 WHERE id = $1
		 RETURNING `+runColumns, setStartedAt, setFinishedAt),
		id, *req.Status))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "run not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "update run: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, ru)
}

// streamRunEvents streams runID's events as Server-Sent Events. It does not
// validate that the run exists: a client may subscribe before the run
// row's status settles, and an unknown runID simply never receives data.
func (s *Server) streamRunEvents(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming unsupported")
		return
	}

	ch, unsubscribe := s.hub.Subscribe(id)
	defer unsubscribe()

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()

	for {
		select {
		case data, ok := <-ch:
			if !ok {
				return
			}
			fmt.Fprintf(w, "data: %s\n\n", data)
			flusher.Flush()
		case <-r.Context().Done():
			return
		}
	}
}
