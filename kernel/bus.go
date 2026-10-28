package kernel

import (
	"log"
	"sync"

	"openwebhands/contracts"
)

type subscription struct {
	id      uint64
	handler func(contracts.Event)
}

type Bus struct {
	mu       sync.RWMutex
	nextID   uint64
	handlers map[string][]subscription
}

func NewBus() *Bus {
	return &Bus{handlers: make(map[string][]subscription)}
}

func (b *Bus) Publish(topic string, event contracts.Event) {
	b.mu.RLock()
	handlers := append([]subscription(nil), b.handlers[topic]...)
	b.mu.RUnlock()
	for _, sub := range handlers {
		go func(h func(contracts.Event)) {
			// Observation is best-effort; the action it observes is not. A subscriber
			// that panics must not take the process down with it.
			defer func() {
				if r := recover(); r != nil {
					log.Printf("event bus: handler for %q panicked: %v", topic, r)
				}
			}()
			h(event)
		}(sub.handler)
	}
}

// Subscribe registers handler and returns an idempotent function that removes it.
func (b *Bus) Subscribe(topic string, handler func(contracts.Event)) func() {
	b.mu.Lock()
	b.nextID++
	id := b.nextID
	b.handlers[topic] = append(b.handlers[topic], subscription{id: id, handler: handler})
	b.mu.Unlock()

	var once sync.Once
	return func() {
		once.Do(func() {
			b.mu.Lock()
			defer b.mu.Unlock()
			subs := b.handlers[topic]
			for i := range subs {
				if subs[i].id == id {
					b.handlers[topic] = append(subs[:i], subs[i+1:]...)
					if len(b.handlers[topic]) == 0 {
						delete(b.handlers, topic)
					}
					return
				}
			}
		})
	}
}
