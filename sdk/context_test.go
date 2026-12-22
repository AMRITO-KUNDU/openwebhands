package openwebhands_test

import (
	"context"
	"github.com/AMRITO-KUNDU/openwebhands/sdk"
	"testing"
)

func TestCookies(t *testing.T) {
	client, _ := live(t)
	ctx := context.Background()
	bctx, err := client.Browser().Context()
	if err != nil {
		t.Fatalf("context: %v", err)
	}

	if err := bctx.ClearCookies(ctx); err != nil {
		t.Fatalf("clear: %v", err)
	}
	if err := bctx.AddCookies(ctx, []openwebhands.Cookie{
		{Name: "session", Value: "abc", Domain: "127.0.0.1", Path: "/"},
	}); err != nil {
		t.Fatalf("add: %v", err)
	}
	cookies, err := bctx.Cookies(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	var found bool
	for _, c := range cookies {
		if c.Name == "session" && c.Value == "abc" {
			found = true
		}
	}
	if !found {
		t.Fatalf("the cookie is not there: %+v", cookies)
	}
	if err := bctx.ClearCookies(ctx); err != nil {
		t.Fatalf("clear again: %v", err)
	}
	after, err := bctx.Cookies(ctx)
	if err != nil {
		t.Fatalf("list after clear: %v", err)
	}
	for _, c := range after {
		if c.Name == "session" {
			t.Fatalf("the cookie survived a clear: %+v", c)
		}
	}
}
