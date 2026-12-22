package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
)

// ticket is a tickets row (see internal/db/migrations/0001_initial_schema.sql).
type ticket struct {
	ID        string    `json:"id"`
	ProjectID string    `json:"project_id"`
	Title     string    `json:"title"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *Server) listTickets(w http.ResponseWriter, r *http.Request) {
	projectID := r.URL.Query().Get("project_id")
	if projectID == "" {
		writeError(w, http.StatusBadRequest, "project_id query parameter is required")
		return
	}

	rows, err := s.pool.Query(r.Context(),
		`SELECT id, project_id, title, status, created_at FROM tickets
		 WHERE project_id = $1 ORDER BY created_at`, projectID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "list tickets: "+err.Error())
		return
	}
	defer rows.Close()

	tickets := []ticket{}
	for rows.Next() {
		var t ticket
		if err := rows.Scan(&t.ID, &t.ProjectID, &t.Title, &t.Status, &t.CreatedAt); err != nil {
			writeError(w, http.StatusInternalServerError, "scan ticket: "+err.Error())
			return
		}
		tickets = append(tickets, t)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "list tickets: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, tickets)
}

type createTicketRequest struct {
	ProjectID string `json:"project_id"`
	Title     string `json:"title"`
}

func (s *Server) createTicket(w http.ResponseWriter, r *http.Request) {
	var req createTicketRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.ProjectID == "" || req.Title == "" {
		writeError(w, http.StatusBadRequest, "project_id and title are required")
		return
	}

	var t ticket
	err := s.pool.QueryRow(r.Context(),
		`INSERT INTO tickets (project_id, title) VALUES ($1, $2)
		 RETURNING id, project_id, title, status, created_at`,
		req.ProjectID, req.Title,
	).Scan(&t.ID, &t.ProjectID, &t.Title, &t.Status, &t.CreatedAt)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "create ticket: "+err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, t)
}

func (s *Server) getTicket(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var t ticket
	err := s.pool.QueryRow(r.Context(),
		`SELECT id, project_id, title, status, created_at FROM tickets WHERE id = $1`, id,
	).Scan(&t.ID, &t.ProjectID, &t.Title, &t.Status, &t.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "ticket not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "get ticket: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, t)
}

type updateTicketRequest struct {
	Status *string `json:"status"`
	Title  *string `json:"title"`
}

func (s *Server) updateTicket(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var req updateTicketRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Status == nil && req.Title == nil {
		writeError(w, http.StatusBadRequest, "at least one of status or title is required")
		return
	}

	var t ticket
	err := s.pool.QueryRow(r.Context(),
		`UPDATE tickets SET
		   status = COALESCE($2, status),
		   title  = COALESCE($3, title)
		 WHERE id = $1
		 RETURNING id, project_id, title, status, created_at`,
		id, req.Status, req.Title,
	).Scan(&t.ID, &t.ProjectID, &t.Title, &t.Status, &t.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "ticket not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "update ticket: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, t)
}

func (s *Server) deleteTicket(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	tag, err := s.pool.Exec(r.Context(), `DELETE FROM tickets WHERE id = $1`, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "delete ticket: "+err.Error())
		return
	}
	if tag.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "ticket not found")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
