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
