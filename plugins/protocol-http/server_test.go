package httpapi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The transport is proved twice: once without a browser, for the parts that are
// just routing and JSON, and once with one, behind OPENWEBHANDS_LIVE=1, for the
// part that is the product.

func serve(t *testing.T) *httptest.Server {
	t.Helper()
	server := New(Options{Headless: true, AllowCode: true, ExecutablePath: os.Getenv("OPENWEBHANDS_EXECUTABLE_PATH"), Args: strings.Fields(os.Getenv("OPENWEBHANDS_ARGS")), Logf: func(string, ...any) {}})
	front := httptest.NewServer(server.Handler())
	t.Cleanup(func() {
		front.Close()
		_ = server.closeAll()
	})
	return front
}

func get(t *testing.T, url string) (int, []byte) {
	t.Helper()
	response, err := http.Get(url)
	if err != nil {
		t.Fatalf("get %s: %v", url, err)
	}
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read %s: %v", url, err)
	}
	return response.StatusCode, body
}

func post(t *testing.T, url, body string) (int, []byte) {
	t.Helper()
	response, err := http.Post(url, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("post %s: %v", url, err)
	}
	defer func() { _ = response.Body.Close() }()
	payload, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read %s: %v", url, err)
	}
	return response.StatusCode, payload
}

func TestIndexNamesEveryEndpoint(t *testing.T) {
	front := serve(t)
	status, body := get(t, front.URL+"/")
	if status != http.StatusOK {
		t.Fatalf("status = %d; want 200 (%s)", status, body)
	}
	var index struct {
		Product   string `json:"product"`
		Endpoints []struct {
			Method string `json:"method"`
			Path   string `json:"path"`
		} `json:"endpoints"`
	}
	if err := json.Unmarshal(body, &index); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if index.Product != "openwebhands" {
		t.Fatalf("product = %q", index.Product)
	}
	// The index is the documentation a caller finds by accident. A route that
	// exists and is not listed here is a route nobody will call.
	routes := map[string]bool{}
	for _, endpoint := range index.Endpoints {
		routes[endpoint.Method+" "+endpoint.Path] = true
	}
	for _, want := range []string{
		"GET /health", "GET /v1/sessions", "POST /v1/sessions",
		"POST /v1/goto", "GET /v1/snapshot", "POST /v1/run", "POST /v1/extract",
		"GET /v1/screenshot", "GET /v1/pdf", "POST /v1/close",
	} {
		if !routes[want] {
			t.Errorf("index does not list %q", want)
		}
	}
}

func TestHealthReportsVersionWithoutABrowser(t *testing.T) {
	front := serve(t)
	status, body := get(t, front.URL+"/health")
	if status != http.StatusOK {
		t.Fatalf("status = %d; want 200", status)
	}
	var health struct {
		Status   string `json:"status"`
		Version  string `json:"version"`
		Sessions int    `json:"sessions"`
	}
	if err := json.Unmarshal(body, &health); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if health.Status != "ok" {
		t.Fatalf("status = %q", health.Status)
	}
	if health.Version == "" {
		t.Fatal("version is empty")
	}
	if health.Sessions != 0 {
		t.Fatalf("sessions = %d; want 0 before anything is asked for", health.Sessions)
	}
}

func TestUnknownRouteIs404(t *testing.T) {
	front := serve(t)
	if status, _ := get(t, front.URL+"/v1/nothing"); status != http.StatusNotFound {
		t.Fatalf("status = %d; want 404", status)
	}
}

func TestGotoWithoutURLIs400(t *testing.T) {
	front := serve(t)
	status, body := post(t, front.URL+"/v1/goto", `{"session":"x"}`)
	if status != http.StatusBadRequest {
		t.Fatalf("status = %d; want 400 (%s)", status, body)
	}
	var failure struct {
		Error string `json:"error"`
		Code  int    `json:"code"`
	}
	if err := json.Unmarshal(body, &failure); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !strings.Contains(failure.Error, "url is required") {
		t.Fatalf("error = %q", failure.Error)
	}
	if failure.Code != http.StatusBadRequest {
		t.Fatalf("code = %d; want 400", failure.Code)
	}
}

func TestRunWithNoShapeIs400(t *testing.T) {
	front := serve(t)
	// Nothing to do is a caller's mistake, and it must be reported before a
	// browser is launched for it.
	status, body := post(t, front.URL+"/v1/run", `{}`)
	if status != http.StatusBadRequest {
		t.Fatalf("status = %d; want 400 (%s)", status, body)
	}
}

func TestClosingASessionThatDoesNotExistIs404(t *testing.T) {
	front := serve(t)
	status, body := post(t, front.URL+"/v1/close", `{"session":"never-started"}`)
	if status != http.StatusNotFound {
		t.Fatalf("status = %d; want 404 (%s)", status, body)
	}
}

func TestDeleteUnknownSessionIs404(t *testing.T) {
	front := serve(t)
	request, err := http.NewRequest(http.MethodDelete, front.URL+"/v1/sessions/ghost", nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d; want 404", response.StatusCode)
	}
}

func TestOptionValuesAcceptsOneOrMany(t *testing.T) {
	if got := optionValues(json.RawMessage(`"Starter"`)); len(got) != 1 || got[0] != "Starter" {
		t.Fatalf("one = %v", got)
	}
	if got := optionValues(json.RawMessage(`["A","B"]`)); len(got) != 2 {
		t.Fatalf("many = %v", got)
	}
	if got := optionValues(nil); got != nil {
		t.Fatalf("empty = %v", got)
	}
}

func TestIsTrue(t *testing.T) {
	for _, raw := range []string{"1", "true", "TRUE", "yes", "on"} {
		if !isTrue(raw) {
			t.Errorf("isTrue(%q) = false", raw)
		}
	}
	for _, raw := range []string{"", "0", "false", "no"} {
		if isTrue(raw) {
			t.Errorf("isTrue(%q) = true", raw)
		}
	}
}

// TestLiveEndToEnd drives the real thing: a browser, a page, a snapshot, an
// action by id, an action by sentence, and an extraction.
//
// It is behind a flag because it needs Chrome, and a test that fails on a machine
// without one teaches a contributor to ignore failures.
func TestLiveEndToEnd(t *testing.T) {
	if os.Getenv("OPENWEBHANDS_LIVE") == "" {
		t.Skip("set OPENWEBHANDS_LIVE=1 to run the browser test")
	}
	fixture, err := filepath.Abs(filepath.Join("..", "..", "fixtures", "login.html"))
	if err != nil {
		t.Fatalf("fixture: %v", err)
	}
	if _, err := os.Stat(fixture); err != nil {
		t.Fatalf("fixture: %v", err)
	}

	front := serve(t)
	url := "file://" + fixture

	// 1. Navigate. No session was created by anyone: the default one is launched
	// by this call, which is the whole point of the transport.
	status, body := post(t, front.URL+"/v1/goto", `{"url":"`+url+`"}`)
	if status != http.StatusOK {
		t.Fatalf("goto: %d %s", status, body)
	}
	var navigated struct {
		URL   string `json:"url"`
		Title string `json:"title"`
	}
	if err := json.Unmarshal(body, &navigated); err != nil {
		t.Fatalf("decode goto: %v", err)
	}
	if navigated.Title != "openwebhands test login" {
		t.Fatalf("title = %q", navigated.Title)
	}

	// 2. Read the page. The tree must carry the ids an action is taken by.
	status, body = get(t, front.URL+"/v1/snapshot?ids=1")
	if status != http.StatusOK {
		t.Fatalf("snapshot: %d %s", status, body)
	}
	var snapshot struct {
		Tree string            `json:"tree"`
		IDs  map[string]string `json:"ids"`
	}
	if err := json.Unmarshal(body, &snapshot); err != nil {
		t.Fatalf("decode snapshot: %v", err)
	}
	if !strings.Contains(snapshot.Tree, "Sign in") {
		t.Fatalf("tree does not mention the button:\n%s", snapshot.Tree)
	}
	if len(snapshot.IDs) == 0 {
		t.Fatal("snapshot returned no ids")
	}

	// 3. Act by sentence. This is the call that needs no snapshot and no id.
	status, body = post(t, front.URL+"/v1/run", `{"instruction":"fill the email with test@example.com"}`)
	if status != http.StatusOK {
		t.Fatalf("run instruction: %d %s", status, body)
	}
	status, body = post(t, front.URL+"/v1/evaluate", `{"expression":"document.getElementById('username').value"}`)
	if status != http.StatusOK {
		t.Fatalf("evaluate: %d %s", status, body)
	}
	if strings.TrimSpace(string(body)) != `"test@example.com"` {
		t.Fatalf("field holds %s; want test@example.com", body)
	}

	// 4. Act by id, from the snapshot taken in step 2 — the way the tree is meant
	// to be read: find the line, take the id it carries, act on that id.
	buttonID := idOnLineContaining(snapshot.Tree, "button: Sign in")
	if buttonID == "" {
		t.Fatalf("no id on the Sign in line of:\n%s", snapshot.Tree)
	}
	if _, ok := snapshot.IDs[buttonID]; !ok {
		t.Fatalf("id %q is in the tree but not in the id map", buttonID)
	}
	status, body = post(t, front.URL+"/v1/run", `{"op":"click","id":"`+buttonID+`"}`)
	if status != http.StatusOK {
		t.Fatalf("run by id: %d %s", status, body)
	}

	// 5. Extract typed data from the page.
	status, body = post(t, front.URL+"/v1/extract", `{"fields":["Email","Password"]}`)
	if status != http.StatusOK && status != http.StatusUnprocessableEntity {
		t.Fatalf("extract: %d %s", status, body)
	}

	// 6. Close, and confirm the session is gone rather than merely idle.
	status, body = post(t, front.URL+"/v1/close", `{"session":"default"}`)
	if status != http.StatusOK {
		t.Fatalf("close: %d %s", status, body)
	}
	status, body = get(t, front.URL+"/v1/sessions")
	if status != http.StatusOK || !strings.Contains(string(body), `"sessions": []`) {
		t.Fatalf("sessions after close: %d %s", status, body)
	}
}

// idOnLineContaining returns the bracketed id of the first tree line that
// mentions text, which is how a caller reads a snapshot: find the line, take the
// id, act on it.
func idOnLineContaining(tree, text string) string {
	for _, line := range strings.Split(tree, "\n") {
		if !strings.Contains(line, text) {
			continue
		}
		open := strings.Index(line, "[")
		close := strings.Index(line, "]")
		if open >= 0 && close > open {
			return line[open+1 : close]
		}
	}
	return ""
}

func TestNetworkAuthenticationAndCodeGate(t *testing.T) {
	token := strings.Repeat("a", 64)
	server := New(Options{HTTPToken: token})
	if err := server.validateNetworkAuth(); err != nil {
		t.Fatal(err)
	}
	h := server.networkHandler()
	for _, tc := range []struct {
		method, path, auth string
		want               int
	}{
		{"GET", "/health", "", 401},
		{"GET", "/v1/snapshot", "Bearer wrong", 401},
		{"POST", "/v1/run", "", 401},
		{"GET", "/health", "Bearer " + token, 200},
		{"POST", "/v1/evaluate", "Bearer " + token, 403},
	} {
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(`{"expression":"1+1"}`))
		req.Header.Set("Authorization", tc.auth)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Errorf("%s %s: got %d want %d (%s)", tc.method, tc.path, rec.Code, tc.want, rec.Body.String())
		}
	}
	if len(server.sessions) != 0 {
		t.Fatal("unauthorized or disabled requests launched browser sessions")
	}
}

func TestNetworkAuthFailsClosed(t *testing.T) {
	for _, opts := range []Options{{}, {HTTPToken: "short"}, {HTTPToken: strings.Repeat("x", 32) + "\n"}, {HTTPToken: strings.Repeat("x", 32), InsecureLocalHTTP: true}} {
		s := New(opts)
		if err := s.Start(context.Background()); err == nil {
			t.Fatal("bad auth unexpectedly served")
		}
	}
	s := New(Options{Addr: "0.0.0.0:0", HTTPToken: strings.Repeat("x", 32)})
	if err := s.Start(context.Background()); err == nil || !strings.Contains(err.Error(), "loopback") {
		t.Fatalf("nonloopback bind: %v", err)
	}
	s = New(Options{InsecureLocalHTTP: true})
	h := s.networkHandler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/health", nil))
	if rec.Code != 200 {
		t.Fatalf("compatibility: %d", rec.Code)
	}
}

func TestStartAuthenticatesRealListener(t *testing.T) {
	token := strings.Repeat("q", 64)
	s := New(Options{Addr: "127.0.0.1:0", HTTPToken: token, Logf: func(string, ...any) {}})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- s.Start(ctx) }()
	deadline := time.Now().Add(3 * time.Second)
	for s.Addr() == "127.0.0.1:0" && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	addr := s.Addr()
	if addr == "127.0.0.1:0" {
		t.Fatal("listener did not start")
	}
	client := &http.Client{Transport: &http.Transport{Proxy: nil}, Timeout: 2 * time.Second}
	for _, tc := range []struct {
		auth string
		want int
	}{{"", 401}, {"Bearer " + token, 200}} {
		req, err := http.NewRequest("GET", "http://"+addr+"/health", nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", tc.auth)
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != tc.want {
			t.Fatalf("got %d want %d", res.StatusCode, tc.want)
		}
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("listener failed to stop")
	}
}
