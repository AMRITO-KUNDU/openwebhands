package kernel

import (
	"sync"
	"agentbrowser/contracts"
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
	defer b.mu.RUnlock()
	for _, h := range b.handlers[topic] {
		go h(event)
	}
}

func (b *Bus) Subscribe(topic string, handler func(contracts.Event)) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.handlers[topic] = append(b.handlers[topic], handler)
}
