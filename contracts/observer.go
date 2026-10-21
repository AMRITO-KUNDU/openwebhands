package contracts

import "time"

type EventBus interface {
	Publish(topic string, event Event)
	Subscribe(topic string, handler func(Event))
}

type Event struct {
	Topic     string
	Timestamp time.Time
	Source    string
	Payload   map[string]any
}
