package api

import "testing"

func TestHubPublishesOnlyToSubscribersOfItsRun(t *testing.T) {
	h := NewHub()

	chA, unsubA := h.Subscribe("run-a")
	defer unsubA()
	chB, unsubB := h.Subscribe("run-b")
	defer unsubB()

	h.Publish("run-a", []byte("hello"))

	select {
	case got := <-chA:
		if string(got) != "hello" {
			t.Fatalf("run-a got %q, want %q", got, "hello")
		}
	default:
		t.Fatal("run-a's subscriber received nothing")
	}

	select {
	case got := <-chB:
		t.Fatalf("run-b's subscriber should not have received anything, got %q", got)
	default:
	}
}

// TestHubPublishToUnsubscribedRunIsANoop confirms Publish to a run with no
// subscriber neither panics nor blocks.
func TestHubPublishToUnsubscribedRunIsANoop(t *testing.T) {
	h := NewHub()
	h.Publish("ghost", []byte("data"))
}

func TestHubUnsubscribeStopsFurtherDelivery(t *testing.T) {
	h := NewHub()
	ch, unsubscribe := h.Subscribe("run-a")
	unsubscribe()

	h.Publish("run-a", []byte("after unsubscribe"))

	if _, ok := <-ch; ok {
		t.Fatal("expected channel to be closed after unsubscribe")
	}
}

// TestHubPublishCountsDropsInsteadOfSilentlyDiscarding confirms a full
// subscriber buffer still protects the publisher (Publish never blocks) but
// the skip is no longer invisible - Dropped reflects exactly how many
// events a stalled client missed.
func TestHubPublishCountsDropsInsteadOfSilentlyDiscarding(t *testing.T) {
	h := NewHub()
	ch, unsubscribe := h.Subscribe("run-a")
	defer unsubscribe()

	const bufferSize = 16
	for i := 0; i < bufferSize; i++ {
		h.Publish("run-a", []byte("filler"))
	}
	if got := h.Dropped("run-a"); got != 0 {
		t.Fatalf("Dropped before overflow = %d, want 0", got)
	}

	h.Publish("run-a", []byte("overflow-1"))
	h.Publish("run-a", []byte("overflow-2"))

	if got := h.Dropped("run-a"); got != 2 {
		t.Fatalf("Dropped after overflow = %d, want 2", got)
	}

	// The publisher never blocked (the loop above and these two calls all
	// returned), and the subscriber's buffered events are still intact.
	for i := 0; i < bufferSize; i++ {
		if _, ok := <-ch; !ok {
			t.Fatalf("channel closed early at buffered event %d", i)
		}
	}
}
