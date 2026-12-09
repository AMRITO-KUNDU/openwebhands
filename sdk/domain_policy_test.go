package openwebhands_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"openwebhands/sdk"
	"strings"
	"testing"
)

func TestDomainPolicyBlocksAndAllows(t *testing.T) {
	client, page := live(t)
	ctx := context.Background()
	contexts, err := client.Browser().Context()
	if err != nil {
		t.Fatalf("context: %v", err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("allowed"))
	}))
	defer server.Close()
	// The same server, reached by a different hostname, so one can be blocked
	// while the other is not.
	viaLocalhost := strings.Replace(server.URL, "127.0.0.1", "localhost", 1)

	if err := contexts.SetDomainPolicy(ctx, &openwebhands.DomainPolicy{BlockedDomains: []string{"localhost"}}); err != nil {
		t.Fatalf("set policy: %v", err)
	}
	_, err = page.Goto(ctx, viaLocalhost, nil)
	if err == nil || !strings.Contains(err.Error(), "blocked") {
		t.Fatalf("goto a blocked host: err = %v; want a blocked-domain error", err)
	}
	if _, err := page.Goto(ctx, server.URL, nil); err != nil {
		t.Fatalf("goto an unblocked host: %v", err)
	}

	// An allow-list permits only what is on it.
	if err := contexts.SetDomainPolicy(ctx, &openwebhands.DomainPolicy{AllowedDomains: []string{"127.0.0.1"}}); err != nil {
		t.Fatalf("set allow-list: %v", err)
	}
	if _, err := page.Goto(ctx, server.URL, nil); err != nil {
		t.Fatalf("goto an allowed host: %v", err)
	}
	_, err = page.Goto(ctx, viaLocalhost, nil)
	if err == nil || !strings.Contains(err.Error(), "allowed") {
		t.Fatalf("goto a host outside the allow-list: err = %v", err)
	}

	policy, err := contexts.GetDomainPolicy(ctx)
	if err != nil || policy == nil || len(policy.AllowedDomains) != 1 {
		t.Fatalf("get policy = %+v, err = %v", policy, err)
	}

	// Clearing it lets everything through again.
	if err := contexts.SetDomainPolicy(ctx, nil); err != nil {
		t.Fatalf("clear policy: %v", err)
	}
	if _, err := page.Goto(ctx, viaLocalhost, nil); err != nil {
		t.Fatalf("goto after clearing the policy: %v", err)
	}
}

func TestDomainPolicyMatchesSubdomains(t *testing.T) {
	policy := &openwebhands.DomainPolicy{AllowedDomains: []string{"example.com"}}
	for _, url := range []string{"https://example.com/", "https://www.example.com/a", "http://api.example.com"} {
		if err := policy.Permits(url); err != nil {
			t.Errorf("%s should be permitted: %v", url, err)
		}
	}
	for _, url := range []string{"https://notexample.com/", "https://example.com.evil.test/"} {
		if err := policy.Permits(url); err == nil {
			t.Errorf("%s should be blocked", url)
		}
	}
	// Pages with no host are not what a domain policy is about.
	if err := policy.Permits("about:blank"); err != nil {
		t.Errorf("about:blank should pass: %v", err)
	}
}
