package api

import "sync"

// Hub fans out a run's events to every client currently streaming it over
// SSE. Events published before a client subscribes are not replayed.
type Hub struct {
	mu   sync.Mutex
	subs map[string]map[chan []byte]struct{}
}

// NewHub returns an empty Hub.
func NewHub() *Hub {
	return &Hub{subs: make(map[string]map[chan []byte]struct{})}
}

// Subscribe registers a new listener for runID's events. The caller must
// call the returned unsubscribe func exactly once, typically via defer,
// when it stops reading ch.
func (h *Hub) Subscribe(runID string) (ch <-chan []byte, unsubscribe func()) {
	c := make(chan []byte, 16)

	h.mu.Lock()
	if h.subs[runID] == nil {
		h.subs[runID] = make(map[chan []byte]struct{})
	}
	h.subs[runID][c] = struct{}{}
	h.mu.Unlock()

	return c, func() {
		h.mu.Lock()
		delete(h.subs[runID], c)
		if len(h.subs[runID]) == 0 {
			delete(h.subs, runID)
		}
		h.mu.Unlock()
		close(c)
	}
}

// Publish sends data to every current subscriber of runID. A subscriber
// whose buffer is full is skipped rather than blocking the publisher. data
// is copied before fan-out, so the caller is free to reuse or mutate its
// backing array once Publish returns.
func (h *Hub) Publish(runID string, data []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.subs[runID]) == 0 {
		return
	}
	owned := append([]byte(nil), data...)
	for c := range h.subs[runID] {
		select {
		case c <- owned:
		default:
		}
	}
}
