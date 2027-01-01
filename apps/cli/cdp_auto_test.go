package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestChromeDebugRecord(t *testing.T) {
	path := filepath.Join(t.TempDir(), "DevToolsActivePort")
	for _, tc := range []struct {
		value string
		port  int
		valid bool
	}{
		{"9222\n/devtools/browser/abc-123\n", 9222, true},
		{"9222\r\n/devtools/browser/abc-123\r\n", 0, true},
		{"9222\n/devtools/browser/abc-123", 9223, false},
		{"65536\n/devtools/browser/abc", 0, false},
		{"9222\nws://example.com/devtools/browser/abc", 0, false},
		{"9222\n/devtools/browser/abc?secret=value", 0, false},
		{"9222\n/devtools/browser/abc\nextra", 0, false},
	} {
		if err := os.WriteFile(path, []byte(tc.value), 0600); err != nil {
			t.Fatal(err)
		}
		got, err := readChromeDebugRecord(path, tc.port)
		if (err == nil) != tc.valid {
			t.Fatalf("record %q port=%d: got %q err=%v", tc.value, tc.port, got, err)
		}
		if tc.valid && got != "ws://127.0.0.1:9222/devtools/browser/abc-123" {
			t.Fatal(got)
		}
	}
}
