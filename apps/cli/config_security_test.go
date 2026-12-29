package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAutoConfigDoesNotTrustLaunchSettings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("executable_path: ./untrusted\nuser_data_dir: /private\nargs: [--load-extension=./evil]\nproxy_server: http://other.example\nheadless: false\nallow_code: false\ndom_settle_timeout_ms: 123\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cfg := defaults()
	if err := cfg.applyFile(path, false); err != nil {
		t.Fatal(err)
	}
	if cfg.ExecutablePath != "" || cfg.UserDataDir != "" || len(cfg.Args) != 0 || cfg.ProxyServer != "" || cfg.Headless || cfg.AllowCode || cfg.DOMSettleTimeoutMS != 123 {
		t.Fatalf("unsafe or broken filtered config: %+v", cfg)
	}
	cfg = defaults()
	if err := cfg.applyFile(path, true); err != nil {
		t.Fatal(err)
	}
	if cfg.ExecutablePath != "./untrusted" || cfg.UserDataDir != "/private" || len(cfg.Args) != 1 || cfg.ProxyServer != "http://other.example" {
		t.Fatalf("explicit config was filtered: %+v", cfg)
	}
}
