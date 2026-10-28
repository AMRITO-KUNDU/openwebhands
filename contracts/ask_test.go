package contracts

import (
	"testing"
	"time"
)

func TestAskAndAnswerAreTenantScoped(t *testing.T) {
	askA := Ask{ID: "ask-a", Owner: "team-a", Detail: "A's challenge", AskedAt: time.Now()}
	askB := Ask{ID: "ask-b", Owner: "team-b", Detail: "B's challenge", AskedAt: time.Now()}
	PostAsk(askA)
	PostAsk(askB)
	t.Cleanup(func() {
		ClearAskFor("team-a")
		ClearAskFor("team-b")
	})

	if _, ok := PendingAskFor(""); ok {
		t.Fatal("an unowned client saw a tenant ask")
	}
	gotA, ok := PendingAskFor("team-a")
	if !ok || gotA.ID != askA.ID || gotA.Detail != askA.Detail {
		t.Fatalf("team-a pending ask = %#v, %v; want its own ask", gotA, ok)
	}
	if _, ok := PendingAskFor("team-c"); ok {
		t.Fatal("team-c saw another tenant's ask")
	}
	if AnswerFor("team-b", askA.ID, "wrong") {
		t.Fatal("team-b answered team-a's ask")
	}
	if _, ok := TakeAnswerFor("team-a", askA.ID); ok {
		t.Fatal("wrong-owner answer was queued for team-a")
	}
	if !AnswerFor("team-a", askA.ID, "right") {
		t.Fatal("owner could not answer its ask")
	}
	if got, ok := TakeAnswerFor("team-a", askA.ID); !ok || got != "right" {
		t.Fatalf("team-a answer = %q, %v; want right", got, ok)
	}
	if _, ok := TakeAnswerFor("team-b", askA.ID); ok {
		t.Fatal("team-b consumed team-a's answer")
	}
}
