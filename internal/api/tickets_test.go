package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"conclave/internal/db"
)

// newTestServer provisions a real embedded Postgres with just the tables
// tickets CRUD needs (projects, tickets), skipping db.Migrate's pgvector
// migration entirely - this test has nothing to do with embeddings, so it
// doesn't need a CI-built pgvector extension to run.
func newTestServer(t *testing.T) *Server {
	t.Helper()
	ctx := context.Background()

	instance, err := db.Start(t.TempDir())
	if err != nil {
		t.Fatalf("start embedded postgres: %v", err)
	}
	t.Cleanup(func() { instance.Stop() })

	pool, err := instance.Pool(ctx)
	if err != nil {
		t.Fatalf("open pool: %v", err)
	}
	t.Cleanup(pool.Close)

	if _, err := pool.Exec(ctx, `
		CREATE TABLE projects (
			id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
			name       text NOT NULL,
			created_at timestamptz NOT NULL DEFAULT now()
		);
		CREATE TABLE tickets (
			id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
			project_id uuid NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
			title      text NOT NULL,
			status     text NOT NULL DEFAULT 'open',
			created_at timestamptz NOT NULL DEFAULT now()
		);`); err != nil {
		t.Fatalf("create test schema: %v", err)
	}

	s, err := New(pool)
	if err != nil {
		t.Fatalf("new server: %v", err)
	}
	return s
}

func TestTicketCRUD(t *testing.T) {
	ctx := context.Background()
	s := newTestServer(t)

	var projectID string
	if err := s.pool.QueryRow(ctx,
		`INSERT INTO projects (name) VALUES ('test project') RETURNING id`,
	).Scan(&projectID); err != nil {
		t.Fatalf("insert project: %v", err)
	}

	// Create.
	createBody, _ := json.Marshal(createTicketRequest{ProjectID: projectID, Title: "first ticket"})
	req := httptest.NewRequest(http.MethodPost, "/tickets", bytes.NewReader(createBody))
	rec := httptest.NewRecorder()
	s.routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: expected 201, got %d: %s", rec.Code, rec.Body)
	}
	var created ticket
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode created ticket: %v", err)
	}
	if created.Status != "open" || created.Title != "first ticket" {
		t.Fatalf("unexpected created ticket: %+v", created)
	}

	// Get.
	rec = httptest.NewRecorder()
	s.routes().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/tickets/"+created.ID, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("get: expected 200, got %d: %s", rec.Code, rec.Body)
	}

	// List.
	rec = httptest.NewRecorder()
	s.routes().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/tickets?project_id="+projectID, nil))
	var listed []ticket
	if err := json.Unmarshal(rec.Body.Bytes(), &listed); err != nil {
		t.Fatalf("decode listed tickets: %v", err)
	}
	if len(listed) != 1 {
		t.Fatalf("expected 1 ticket listed, got %d", len(listed))
	}

	// Update status.
	closedStatus := "closed"
	updateBody, _ := json.Marshal(updateTicketRequest{Status: &closedStatus})
	rec = httptest.NewRecorder()
	s.routes().ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, "/tickets/"+created.ID, bytes.NewReader(updateBody)))
	var updated ticket
	if err := json.Unmarshal(rec.Body.Bytes(), &updated); err != nil {
		t.Fatalf("decode updated ticket: %v", err)
	}
	if updated.Status != "closed" {
		t.Fatalf("expected status closed, got %q", updated.Status)
	}

	// Delete.
	rec = httptest.NewRecorder()
	s.routes().ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/tickets/"+created.ID, nil))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete: expected 204, got %d: %s", rec.Code, rec.Body)
	}

	// Get after delete.
	rec = httptest.NewRecorder()
	s.routes().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/tickets/"+created.ID, nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("get after delete: expected 404, got %d", rec.Code)
	}
}
