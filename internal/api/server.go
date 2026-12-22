// Package api serves Conclave's internal HTTP+SSE API: CRUD for tickets,
// sub-tasks and runs, plus a live SSE stream of each run's events. It runs
// as its own loopback HTTP server rather than through Wails' asset handler
// (decision 0003), so the identical binary can later be network-hosted by
// binding a non-loopback address instead.
package api

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Server is Conclave's internal HTTP+SSE API.
type Server struct {
	pool     *pgxpool.Pool
	hub      *Hub
	listener net.Listener
	httpSrv  *http.Server

	// shutdown is closed by Start once its ctx is done, so a long-lived
	// handler like streamRunEvents can exit promptly instead of relying on
	// http.Server.Shutdown, which waits for active requests rather than
	// cancelling them - an open SSE stream would otherwise survive the
	// graceful-shutdown timeout and keep its subscription alive.
	shutdown chan struct{}
}

// New binds Server to an OS-assigned loopback port. Call Start to begin
// serving and Addr to learn the port it bound.
func New(pool *pgxpool.Pool) (*Server, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("bind loopback listener: %w", err)
	}

	s := &Server{pool: pool, hub: NewHub(), listener: listener, shutdown: make(chan struct{})}
	s.httpSrv = &http.Server{Handler: s.routes()}
	return s, nil
}

// Addr returns the address this server is bound to, e.g. "127.0.0.1:54321".
func (s *Server) Addr() string {
	return s.listener.Addr().String()
}

// Start serves requests until ctx is cancelled, then shuts down gracefully.
func (s *Server) Start(ctx context.Context) error {
	errCh := make(chan error, 1)
	go func() { errCh <- s.httpSrv.Serve(s.listener) }()

	select {
	case <-ctx.Done():
		close(s.shutdown)
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return s.httpSrv.Shutdown(shutdownCtx)
	case err := <-errCh:
		if err == http.ErrServerClosed {
			return nil
		}
		return fmt.Errorf("serve: %w", err)
	}
}

// PublishRunEvent broadcasts data to every client currently streaming
// runID's events over GET /runs/{id}/events. Wiring an orchestrator
// Process's output to this is a later phase; until then nothing calls it.
func (s *Server) PublishRunEvent(runID string, data []byte) {
	s.hub.Publish(runID, data)
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /tickets", s.listTickets)
	mux.HandleFunc("POST /tickets", s.createTicket)
	mux.HandleFunc("GET /tickets/{id}", s.getTicket)
	mux.HandleFunc("PATCH /tickets/{id}", s.updateTicket)
	mux.HandleFunc("DELETE /tickets/{id}", s.deleteTicket)

	mux.HandleFunc("GET /subtasks", s.listSubTasks)
	mux.HandleFunc("POST /subtasks", s.createSubTask)
	mux.HandleFunc("GET /subtasks/{id}", s.getSubTask)
	mux.HandleFunc("PATCH /subtasks/{id}", s.updateSubTask)
	mux.HandleFunc("DELETE /subtasks/{id}", s.deleteSubTask)

	mux.HandleFunc("GET /runs", s.listRuns)
	mux.HandleFunc("POST /runs", s.createRun)
	mux.HandleFunc("GET /runs/{id}", s.getRun)
	mux.HandleFunc("PATCH /runs/{id}", s.updateRun)
	mux.HandleFunc("DELETE /runs/{id}", s.deleteRun)
	mux.HandleFunc("GET /runs/{id}/events", s.streamRunEvents)

	return mux
}
