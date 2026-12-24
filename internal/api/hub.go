package api

import "sync"

// Hub fans out a run's events to every client currently streaming it over
// SSE. Events published before a client subscribes are not replayed.
type Hub struct {
	mu      sync.Mutex
	subs    map[string]map[chan []byte]struct{}
	dropped map[string]int64
}

// NewHub returns an empty Hub.
func NewHub() *Hub {
	return &Hub{subs: make(map[string]map[chan []byte]struct{}), dropped: make(map[string]int64)}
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
// whose buffer is full is skipped rather than blocking the publisher - a
// slow/stalled SSE client must never stall event production for everyone
// else - but every skip is counted so the drop is observable instead of
// silent; read it back with Dropped. data is copied before fan-out, so the
// caller is free to reuse or mutate its backing array once Publish returns.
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
			h.dropped[runID]++
		}
	}
}

// Dropped returns how many events have been skipped for runID because a
// subscriber's buffer was full at publish time. Zero for a run that was
// never published to, or never dropped anything.
func (h *Hub) Dropped(runID string) int64 {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.dropped[runID]
}
