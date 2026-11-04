package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadConfigRejectsMalformedYAML(t *testing.T) {
	path := filepath.Join(t.TempDir(), "broken.yaml")
	if err := os.WriteFile(path, []byte("mode: [launch\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadConfig(path); err == nil || !strings.Contains(err.Error(), "parse YAML") {
		t.Fatalf("loadConfig error = %v, want a YAML parse error", err)
	}
}

func TestLoadConfigMissingDefaultUsesDefaultsAndEnvironment(t *testing.T) {
	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	tmp := t.TempDir()
	if err := os.Chdir(tmp); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldDir) })
	t.Setenv("OPENWEBHANDS_MAX_CONCURRENT", "7")

	cfg, err := loadConfig("")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Mode != "launch" {
		t.Fatalf("Mode = %q, want launch", cfg.Mode)
	}
	if cfg.MaxConcurrent != 7 {
		t.Fatalf("MaxConcurrent = %d, want environment override 7", cfg.MaxConcurrent)
	}
}

func TestLoadConfigRejectsMissingExplicitFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.yaml")
	if _, err := loadConfig(path); err == nil {
		t.Fatal("loadConfig accepted a missing explicitly selected config")
	}
}

func TestLoadConfigRejectsInvalidIntegerEnvironment(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("mode: launch\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("OPENWEBHANDS_MAX_CONCURRENT", "20workers")
	if _, err := loadConfig(path); err == nil || !strings.Contains(err.Error(), "MAX_CONCURRENT") {
		t.Fatalf("loadConfig error = %v, want MAX_CONCURRENT parse error", err)
	}
}

func TestLoadConfigRejectsInvalidBooleanEnvironment(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("mode: launch\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HEADLESS", "sometimes")
	if _, err := loadConfig(path); err == nil || !strings.Contains(err.Error(), "HEADLESS") {
		t.Fatalf("loadConfig error = %v, want HEADLESS parse error", err)
	}
}

func TestValidateConfigRejectsUnsupportedModeAndIncompleteTLS(t *testing.T) {
	cfg := defaults()
	cfg.Mode = "sometimes"
	if err := validateConfig(cfg); err == nil || !strings.Contains(err.Error(), "use launch or attach") {
		t.Fatalf("invalid mode error = %v", err)
	}

	cfg = defaults()
	cfg.TLSCert = "server.crt"
	if err := validateConfig(cfg); err == nil || !strings.Contains(err.Error(), "both TLS_CERT and TLS_KEY") {
		t.Fatalf("incomplete TLS error = %v", err)
	}
}
