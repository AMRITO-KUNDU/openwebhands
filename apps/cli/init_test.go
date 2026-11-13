package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestInitStoresPrivateHTTPToken(t *testing.T) {
	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	tmp := t.TempDir()
	if err := os.Chdir(tmp); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldDir) })

	runInit(nil)
	path := filepath.Join(tmp, "config.yaml")
	first, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	const prefix = "http_token: \""
	text := string(first)
	start := strings.Index(text, prefix)
	if start < 0 {
		t.Fatalf("config does not contain http_token: %s", text)
	}
	value := strings.SplitN(text[start+len(prefix):], `"`, 2)[0]
	if len(value) != 64 {
		t.Fatalf("stored token length = %d, want 64 hex characters", len(value))
	}
	for _, ch := range value {
		if !strings.ContainsRune("0123456789abcdef", ch) {
			t.Fatalf("stored token contains non-hex character %q", ch)
		}
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("config mode = %o, want 600", info.Mode().Perm())
	}

	runInit(nil)
	second, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(second) != string(first) {
		t.Fatal("init without --force changed the existing token/config")
	}
}
