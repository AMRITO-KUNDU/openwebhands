package kernel

import (
	"log"
	"sync"

	"openwebhands/contracts"
)

type Bus struct {
	mu       sync.RWMutex
	handlers map[string][]func(contracts.Event)
}

func NewBus() *Bus {
	return &Bus{handlers: make(map[string][]func(contracts.Event))}
}

func (b *Bus) Publish(topic string, event contracts.Event) {
	b.mu.RLock()
	handlers := b.handlers[topic]
	b.mu.RUnlock()
	for _, h := range handlers {
		go func(h func(contracts.Event)) {
			// Observation is best-effort; the action it observes is not. A subscriber
			// that panics must not take the process down with it.
			defer func() {
				if r := recover(); r != nil {
					log.Printf("event bus: handler for %q panicked: %v", topic, r)
				}
			}()
			h(event)
		}(h)
	}
}

func (b *Bus) Subscribe(topic string, handler func(contracts.Event)) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.handlers[topic] = append(b.handlers[topic], handler)
}
