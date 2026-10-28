package limits

import "testing"

func TestRateLimitIsPerTenant(t *testing.T) {
	limits := New(1, 0)
	if err := limits.Allow("team-a"); err != nil {
		t.Fatal(err)
	}
	if err := limits.Allow("team-a"); err == nil {
		t.Fatal("second request for team-a unexpectedly passed the one-request burst")
	}
	if err := limits.Allow("team-b"); err != nil {
		t.Fatalf("team-b inherited team-a's rate limit: %v", err)
	}
}

func TestConcurrentLimitReleasesCapacity(t *testing.T) {
	limits := New(0, 1)
	if err := limits.Allow("team-a"); err != nil {
		t.Fatal(err)
	}
	if err := limits.Allow("team-a"); err == nil {
		t.Fatal("second concurrent request unexpectedly passed the limit")
	}
	limits.Release("team-a")
	if err := limits.Allow("team-a"); err != nil {
		t.Fatalf("released request slot was not reusable: %v", err)
	}
}
