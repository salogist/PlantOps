package events

import (
	"sync"
	"time"
)

type Event struct {
	Type       string    `json:"type"`
	FacilityID string    `json:"facility_id"`
	EntityID   string    `json:"entity_id"`
	Timestamp  time.Time `json:"timestamp"`
}

// Broker is a thread-safe facility-scoped pub/sub hub for Server-Sent Events (SSE).
type Broker struct {
	mu          sync.RWMutex
	subscribers map[string]map[chan Event]struct{}
}

func NewBroker() *Broker {
	return &Broker{
		subscribers: make(map[string]map[chan Event]struct{}),
	}
}

func (b *Broker) Subscribe(facilityID string) (<-chan Event, func()) {
	ch := make(chan Event, 16)
	b.mu.Lock()
	if _, ok := b.subscribers[facilityID]; !ok {
		b.subscribers[facilityID] = make(map[chan Event]struct{})
	}
	b.subscribers[facilityID][ch] = struct{}{}
	b.mu.Unlock()

	cancel := func() {
		b.mu.Lock()
		if subs, ok := b.subscribers[facilityID]; ok {
			delete(subs, ch)
			if len(subs) == 0 {
				delete(b.subscribers, facilityID)
			}
		}
		b.mu.Unlock()
		close(ch)
	}

	return ch, cancel
}

func (b *Broker) Publish(facilityID string, ev Event) {
	if b == nil {
		return
	}
	if ev.Timestamp.IsZero() {
		ev.Timestamp = time.Now().UTC()
	}
	ev.FacilityID = facilityID

	b.mu.RLock()
	subs := b.subscribers[facilityID]
	for ch := range subs {
		select {
		case ch <- ev:
		default:
			// Drop if subscriber buffer is full to avoid blocking writers
		}
	}
	b.mu.RUnlock()
}
