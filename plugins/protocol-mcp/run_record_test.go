package mcp

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"openwebhands/contracts"
)

func TestRunRecordRedactsValuesAndURLSecrets(t *testing.T) {
	before := contracts.PageView{
		URL:   "https://example.test/login?token=url-secret#fragment-secret",
		Title: "Sign in",
		Targets: []contracts.Element{{
			Handle: "1", Role: "textbox", Name: "Password", Value: "old-private-value", Depth: 2,
		}},
	}
	after := contracts.PageView{
		URL:   "https://example.test/home?session=another-secret",
		Title: "Home",
		Targets: []contracts.Element{{
			Handle: "1", Role: "textbox", Name: "Password", Value: "new-private-value", Depth: 2,
		}},
	}
	steps := []contracts.Step{{Action: "fill", Target: "Password", Value: "input-sentinel"}}
	results := []contracts.StepResult{{Index: 0, Action: "fill", OK: true, Detail: "input-sentinel"}}
	record := makeRunRecord(before, after, steps, results, false, false, "PASS", false, time.Unix(1, 0))
	sealed, err := sealRunRecord(record)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(sealed)
	if err != nil {
		t.Fatal(err)
	}
	body := string(encoded)
	for _, secret := range []string{"url-secret", "fragment-secret", "another-secret", "old-private-value", "new-private-value", "input-sentinel"} {
		if strings.Contains(body, secret) {
			t.Errorf("run record exposed %q: %s", secret, body)
		}
	}
	if !strings.Contains(body, "value_changed") || !strings.Contains(body, "PASS") {
		t.Fatalf("record lacks a redacted value diff or passing check: %s", body)
	}
	if !strings.Contains(body, `"url":"https://example.test/login"`) || !strings.Contains(body, `"to_url":"https://example.test/home"`) {
		t.Fatalf("record URLs were not stripped of query/fragment data: %s", body)
	}
	if sealed.Status != "PASS" || sealed.DigestSHA256 == "" {
		t.Fatalf("sealed record status/digest = %q/%q", sealed.Status, sealed.DigestSHA256)
	}
}

func TestRunRecordDigestCoversRecordContents(t *testing.T) {
	before := contracts.PageView{URL: "https://example.test/start", Title: "Start"}
	after := contracts.PageView{URL: "https://example.test/end", Title: "End"}
	record := makeRunRecord(before, after, []contracts.Step{{Action: "navigate", Value: "https://example.test/end?secret=ignored"}}, []contracts.StepResult{{Index: 0, Action: "navigate", OK: true}}, false, false, "PASS", false, time.Unix(2, 0))
	sealed, err := sealRunRecord(record)
	if err != nil {
		t.Fatal(err)
	}
	if len(sealed.DigestSHA256) != sha256.Size*2 {
		t.Fatalf("digest length = %d, want %d", len(sealed.DigestSHA256), sha256.Size*2)
	}
	want := sealed
	want.DigestSHA256 = ""
	payload, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(payload)
	if got := hex.EncodeToString(digest[:]); got != sealed.DigestSHA256 {
		t.Fatalf("digest = %s, recomputed %s", sealed.DigestSHA256, got)
	}
}

func TestRunRecordFailsWhenActionOrCheckFails(t *testing.T) {
	before := contracts.PageView{URL: "https://example.test"}
	for name, record := range map[string]runRecord{
		"action": makeRunRecord(before, before, []contracts.Step{{Action: "click"}}, []contracts.StepResult{{Index: 0, Action: "click", OK: false}}, false, false, "PASS", false, time.Unix(3, 0)),
		"check":  makeRunRecord(before, before, []contracts.Step{{Action: "click"}}, []contracts.StepResult{{Index: 0, Action: "click", OK: true}}, false, false, "FAIL", false, time.Unix(4, 0)),
		"error":  makeRunRecord(before, before, []contracts.Step{{Action: "click"}}, nil, true, false, "ERROR", true, time.Unix(5, 0)),
	} {
		if record.Status != "FAIL" {
			t.Errorf("%s failure status = %q", name, record.Status)
		}
	}
}
