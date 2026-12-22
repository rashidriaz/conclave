package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
)

// subTask is a sub_tasks row (see internal/db/migrations/0001_initial_schema.sql).
type subTask struct {
	ID        string    `json:"id"`
	TicketID  string    `json:"ticket_id"`
	Title     string    `json:"title"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *Server) listSubTasks(w http.ResponseWriter, r *http.Request) {
	ticketID := r.URL.Query().Get("ticket_id")
	if ticketID == "" {
		writeError(w, http.StatusBadRequest, "ticket_id query parameter is required")
		return
	}

	rows, err := s.pool.Query(r.Context(),
		`SELECT id, ticket_id, title, status, created_at FROM sub_tasks
		 WHERE ticket_id = $1 ORDER BY created_at`, ticketID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "list sub-tasks: "+err.Error())
		return
	}
	defer rows.Close()

	subTasks := []subTask{}
	for rows.Next() {
		var st subTask
		if err := rows.Scan(&st.ID, &st.TicketID, &st.Title, &st.Status, &st.CreatedAt); err != nil {
			writeError(w, http.StatusInternalServerError, "scan sub-task: "+err.Error())
			return
		}
		subTasks = append(subTasks, st)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "list sub-tasks: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, subTasks)
}

type createSubTaskRequest struct {
	TicketID string `json:"ticket_id"`
	Title    string `json:"title"`
}

func (s *Server) createSubTask(w http.ResponseWriter, r *http.Request) {
	var req createSubTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.TicketID == "" || req.Title == "" {
		writeError(w, http.StatusBadRequest, "ticket_id and title are required")
		return
	}

	var st subTask
	err := s.pool.QueryRow(r.Context(),
		`INSERT INTO sub_tasks (ticket_id, title) VALUES ($1, $2)
		 RETURNING id, ticket_id, title, status, created_at`,
		req.TicketID, req.Title,
	).Scan(&st.ID, &st.TicketID, &st.Title, &st.Status, &st.CreatedAt)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "create sub-task: "+err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, st)
}

func (s *Server) getSubTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var st subTask
	err := s.pool.QueryRow(r.Context(),
		`SELECT id, ticket_id, title, status, created_at FROM sub_tasks WHERE id = $1`, id,
	).Scan(&st.ID, &st.TicketID, &st.Title, &st.Status, &st.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "sub-task not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "get sub-task: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, st)
}

type updateSubTaskRequest struct {
	Status *string `json:"status"`
	Title  *string `json:"title"`
}

func (s *Server) updateSubTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var req updateSubTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Status == nil && req.Title == nil {
		writeError(w, http.StatusBadRequest, "at least one of status or title is required")
		return
	}

	var st subTask
	err := s.pool.QueryRow(r.Context(),
		`UPDATE sub_tasks SET
		   status = COALESCE($2, status),
		   title  = COALESCE($3, title)
		 WHERE id = $1
		 RETURNING id, ticket_id, title, status, created_at`,
		id, req.Status, req.Title,
	).Scan(&st.ID, &st.TicketID, &st.Title, &st.Status, &st.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "sub-task not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "update sub-task: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, st)
}

func (s *Server) deleteSubTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	tag, err := s.pool.Exec(r.Context(), `DELETE FROM sub_tasks WHERE id = $1`, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "delete sub-task: "+err.Error())
		return
	}
	if tag.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "sub-task not found")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
