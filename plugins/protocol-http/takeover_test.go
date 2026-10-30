package mcphttp

import (
	"net/http"
	"strings"
	"testing"

	"openwebhands/contracts"
)

func takeoverRequest(t *testing.T, base, method, path, token, body string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(method, base+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func TestTakeoverControlIsTenantScopedAndPausesAtIdleBoundary(t *testing.T) {
	const (
		tenantA = "takeover-team-a"
		tenantB = "takeover-team-b"
	)
	ownerA := contracts.TenantWorkspaceKey(tenantA)
	ownerB := contracts.TenantWorkspaceKey(tenantB)
	t.Cleanup(func() {
		_ = contracts.ResumeBrowser(ownerA)
		_ = contracts.ResumeBrowser(ownerB)
	})
	_, base := startTestServer(t, Config{Tokens: map[string]string{"token-a": tenantA, "token-b": tenantB}})

	// Browser-control mutations do not accept bearer credentials in query strings.
	resp := takeoverRequest(t, base, http.MethodPost, "/takeover/start?token=token-a", "", `{}`)
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("query-token start status = %d, want 401", resp.StatusCode)
	}
	if contracts.BrowserPaused(ownerA) {
		t.Fatal("unauthorized query-token request paused tenant A")
	}

	// An active agent operation blocks a new takeover rather than racing it.
	release, err := contracts.BeginBrowserAction(ownerA)
	if err != nil {
		t.Fatal(err)
	}
	resp = takeoverRequest(t, base, http.MethodPost, "/takeover/start", "token-a", `{}`)
	resp.Body.Close()
	if resp.StatusCode != http.StatusConflict || contracts.BrowserPaused(ownerA) {
		t.Fatalf("pause during active call: status=%d paused=%v, want 409/false", resp.StatusCode, contracts.BrowserPaused(ownerA))
	}
	release()

	resp = takeoverRequest(t, base, http.MethodPost, "/takeover/start", "token-a", `{}`)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !contracts.BrowserPaused(ownerA) {
		t.Fatalf("tenant A start: status=%d paused=%v", resp.StatusCode, contracts.BrowserPaused(ownerA))
	}
	if contracts.BrowserPaused(ownerB) {
		t.Fatal("tenant A pause affected tenant B")
	}

	// A different tenant may resume itself, but cannot release tenant A's lease.
	resp = takeoverRequest(t, base, http.MethodPost, "/takeover/end", "token-b", `{}`)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !contracts.BrowserPaused(ownerA) {
		t.Fatalf("tenant B resume changed tenant A: status=%d pausedA=%v", resp.StatusCode, contracts.BrowserPaused(ownerA))
	}

	// A tenant without the pause lease cannot send human actions.
	resp = takeoverRequest(t, base, http.MethodPost, "/takeover/action", "token-b", `{"action":"click","target":"1"}`)
	resp.Body.Close()
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("unpaused tenant action status = %d, want 409", resp.StatusCode)
	}

	resp = takeoverRequest(t, base, http.MethodPost, "/takeover/end", "token-a", `{}`)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || contracts.BrowserPaused(ownerA) {
		t.Fatalf("tenant A end: status=%d paused=%v", resp.StatusCode, contracts.BrowserPaused(ownerA))
	}
}

func TestTakeoverPageUsesTenantAuthentication(t *testing.T) {
	_, base := startTestServer(t, Config{Tokens: map[string]string{"token-a": "takeover-page-a"}})
	resp, err := http.Get(base + "/takeover?token=token-a")
	if err != nil {
		t.Fatal(err)
	}
	body := make([]byte, 4096)
	n, _ := resp.Body.Read(body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body[:n]), "Human browser takeover") {
		t.Fatalf("authenticated takeover page status/body = %d/%q", resp.StatusCode, string(body[:n]))
	}
	resp, err = http.Get(base + "/takeover")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauthenticated takeover page status = %d, want 401", resp.StatusCode)
	}
}
