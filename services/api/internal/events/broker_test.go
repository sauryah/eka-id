package events_test

import (
	"strings"
	"testing"
	"time"

	"github.com/sauryah/eka-id/services/api/internal/events"
)

func TestEventBroker_PubSubAndUnsubscribe(t *testing.T) {
	broker := events.GetBroker()
	topic := "test-topic-unique-1"
	ch := broker.Subscribe(topic)

	broker.Publish(topic, events.Event{
		Type:     events.EventConsentRequested,
		TargetID: topic,
		Payload:  map[string]interface{}{"hello": "world"},
	})

	select {
	case ev := <-ch:
		if ev.Type != events.EventConsentRequested {
			t.Fatalf("unexpected event type: %s", ev.Type)
		}
		sse := string(ev.ToSSE())
		if !strings.Contains(sse, "event: CONSENT_REQUEST_CREATED") || !strings.Contains(sse, "data: ") {
			t.Fatalf("unexpected SSE serialization: %s", sse)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for published event")
	}

	broker.Unsubscribe(topic, ch)
	// Channel should be closed after unsubscribe
	if _, open := <-ch; open {
		t.Fatal("expected channel to be closed after Unsubscribe")
	}
}
