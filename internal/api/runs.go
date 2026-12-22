package api

import (
	"bytes"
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

// listRuns lists runs for a ticket, or every run when ticket_id is omitted
// - runs.ticket_id is nullable (ON DELETE SET NULL), so a run can outlive
// its ticket and would otherwise become unreachable from any list.
func (s *Server) listRuns(w http.ResponseWriter, r *http.Request) {
	ticketID := r.URL.Query().Get("ticket_id")

	var rows pgx.Rows
	var err error
	if ticketID != "" {
		rows, err = s.pool.Query(r.Context(),
			`SELECT `+runColumns+` FROM runs WHERE ticket_id = $1 ORDER BY created_at`, ticketID)
	} else {
		rows, err = s.pool.Query(r.Context(),
			`SELECT `+runColumns+` FROM runs ORDER BY created_at`)
	}
	if err != nil {
		writeDBError(w, "list runs", err)
		return
	}
	defer rows.Close()

	runs := []run{}
	for rows.Next() {
		ru, err := scanRun(rows)
		if err != nil {
			writeDBError(w, "scan run", err)
			return
		}
		runs = append(runs, ru)
	}
	if err := rows.Err(); err != nil {
		writeDBError(w, "list runs", err)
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
		writeDBError(w, "create run", err)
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
		writeDBError(w, "get run", err)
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

// updateRun sets a run's status. started_at is set the first time a run
// moves to "running"; finished_at is set the first time it reaches a
// terminal status. Both use COALESCE so a later update to the same status
// doesn't reset the timestamp already recorded.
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
		writeDBError(w, "update run", err)
		return
	}

	writeJSON(w, http.StatusOK, ru)
}

func (s *Server) deleteRun(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	tag, err := s.pool.Exec(r.Context(), `DELETE FROM runs WHERE id = $1`, id)
	if err != nil {
		writeDBError(w, "delete run", err)
		return
	}
	if tag.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "run not found")
		return
	}

	w.WriteHeader(http.StatusNoContent)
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
			if err := writeSSEEvent(w, data); err != nil {
				return
			}
			flusher.Flush()
		case <-r.Context().Done():
			return
		case <-s.shutdown:
			return
		}
	}
}

// writeSSEEvent writes data as one SSE event. Per the event-stream format,
// each line of a multi-line payload needs its own "data:" prefix, or every
// line after the first is silently dropped by the client.
func writeSSEEvent(w http.ResponseWriter, data []byte) error {
	for _, line := range bytes.Split(data, []byte("\n")) {
		if _, err := fmt.Fprintf(w, "data: %s\n", line); err != nil {
			return err
		}
	}
	_, err := fmt.Fprint(w, "\n")
	return err
}
