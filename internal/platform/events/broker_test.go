package events

import (
	"testing"
	"time"
)

func TestBrokerPublishSubscribe(t *testing.T) {
	b := NewBroker()
	ch1, cancel1 := b.Subscribe("fac-1")
	ch2, cancel2 := b.Subscribe("fac-2")
	defer cancel2()

	b.Publish("fac-1", Event{Type: "downtime.reported", EntityID: "ev-1"})

	select {
	case ev := <-ch1:
		if ev.Type != "downtime.reported" || ev.FacilityID != "fac-1" {
			t.Fatalf("unexpected event: %+v", ev)
		}
	case <-time.After(200 * time.Millisecond):
		t.Fatalf("timed out waiting for fac-1 event")
	}

	select {
	case ev := <-ch2:
		t.Fatalf("fac-2 should not receive fac-1 events, got %+v", ev)
	case <-time.After(30 * time.Millisecond):
	}

	cancel1()
}
