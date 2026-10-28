package kernel

import (
	"testing"
	"time"

	"openwebhands/contracts"
)

func TestUnsubscribeStopsFutureEvents(t *testing.T) {
	bus := NewBus()
	got := make(chan struct{}, 2)
	unsubscribe := bus.Subscribe("test", func(contracts.Event) { got <- struct{}{} })
	bus.Publish("test", contracts.Event{Topic: "test"})
	select {
	case <-got:
	case <-time.After(time.Second):
		t.Fatal("subscribed handler did not receive event")
	}
	unsubscribe()
	unsubscribe()
	bus.Publish("test", contracts.Event{Topic: "test"})
	select {
	case <-got:
		t.Fatal("unsubscribed handler received a later event")
	case <-time.After(30 * time.Millisecond):
	}
}
