package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func isolatedDoctorHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("APPDATA", filepath.Join(home, "AppData"))
	t.Setenv("PATH", filepath.Join(home, "bin"))
	if err := os.MkdirAll(filepath.Join(home, ".cursor"), 0o755); err != nil {
		t.Fatal(err)
	}
	return home
}

func doctorConfig(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("mode: launch\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestDoctorAsksBeforeChangingClientConfig(t *testing.T) {
	home := isolatedDoctorHome(t)
	clientConfig := filepath.Join(home, ".cursor", "mcp.json")
	var out, errOut bytes.Buffer
	err := runDoctorWithIO([]string{"--config", doctorConfig(t)}, strings.NewReader("n\n"), &out, &errOut, true)
	if err != nil {
		t.Fatalf("runDoctorWithIO() error = %v; stderr=%s", err, errOut.String())
	}
	if _, err := os.Stat(clientConfig); !os.IsNotExist(err) {
		t.Fatalf("doctor created %s after a negative answer; stat error = %v", clientConfig, err)
	}
	if !strings.Contains(out.String(), "[y/N]") || !strings.Contains(out.String(), "No changes made") {
		t.Fatalf("doctor output did not show the confirmation and leave files unchanged:\n%s", out.String())
	}
}

func TestDoctorYesApprovesListedClientConfigChange(t *testing.T) {
	home := isolatedDoctorHome(t)
	clientConfig := filepath.Join(home, ".cursor", "mcp.json")
	var out, errOut bytes.Buffer
	err := runDoctorWithIO([]string{"--config", doctorConfig(t), "--yes"}, strings.NewReader(""), &out, &errOut, false)
	if err != nil {
		t.Fatalf("runDoctorWithIO() error = %v; stderr=%s", err, errOut.String())
	}
	raw, err := os.ReadFile(clientConfig)
	if err != nil {
		t.Fatalf("doctor did not write the approved client config: %v", err)
	}
	var config struct {
		MCPServers map[string]struct {
			Command string `json:"command"`
		} `json:"mcpServers"`
	}
	if err := json.Unmarshal(raw, &config); err != nil {
		t.Fatalf("invalid JSON written by doctor: %v", err)
	}
	entry, ok := config.MCPServers["openwebhands"]
	if !ok || entry.Command == "" {
		t.Fatalf("OpenWebHands entry = %+v, want a non-empty command", entry)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(clientConfig)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o600 {
			t.Fatalf("new client config mode = %o, want 600", info.Mode().Perm())
		}
	}
}

func TestDoctorNonInteractiveDoesNotWriteWithoutYes(t *testing.T) {
	home := isolatedDoctorHome(t)
	clientConfig := filepath.Join(home, ".cursor", "mcp.json")
	var out, errOut bytes.Buffer
	err := runDoctorWithIO([]string{"--config", doctorConfig(t)}, strings.NewReader("y\n"), &out, &errOut, false)
	if err != nil {
		t.Fatalf("runDoctorWithIO() error = %v; stderr=%s", err, errOut.String())
	}
	if _, err := os.Stat(clientConfig); !os.IsNotExist(err) {
		t.Fatalf("non-interactive doctor wrote %s without --yes; stat error = %v", clientConfig, err)
	}
	if !strings.Contains(out.String(), "rerun with --yes") {
		t.Fatalf("doctor did not explain explicit non-interactive approval:\n%s", out.String())
	}
}

func TestAskYesNoAcceptsOnlyYOrN(t *testing.T) {
	var out bytes.Buffer
	approved, err := askYesNo(strings.NewReader("maybe\ny\n"), &out, "Continue?")
	if err != nil {
		t.Fatal(err)
	}
	if !approved {
		t.Fatal("askYesNo() did not accept y after rejecting an invalid answer")
	}
	if !strings.Contains(out.String(), "Please answer y or n.") {
		t.Fatalf("invalid response was not explained:\n%s", out.String())
	}
}

func TestInjectOpenWebHandsPreservesOtherEntriesAndBacksUp(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mcp.json")
	original := []byte(`{"mcpServers":{"other":{"command":"other-agent"}},"theme":"dark"}`)
	if err := os.WriteFile(path, original, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := injectOpenWebHands(path, "/opt/openwebhands", false); err != nil {
		t.Fatalf("injectOpenWebHands() error = %v", err)
	}
	updated, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var config struct {
		MCPServers map[string]json.RawMessage `json:"mcpServers"`
		Theme      string                     `json:"theme"`
	}
	if err := json.Unmarshal(updated, &config); err != nil {
		t.Fatalf("invalid JSON after update: %v", err)
	}
	if _, ok := config.MCPServers["other"]; !ok || config.Theme != "dark" {
		t.Fatalf("unrelated config was not preserved: %+v", config)
	}
	if _, ok := config.MCPServers["openwebhands"]; !ok {
		t.Fatal("OpenWebHands config entry is missing")
	}
	backups, err := filepath.Glob(path + ".bak-*")
	if err != nil {
		t.Fatal(err)
	}
	if len(backups) != 1 {
		t.Fatalf("backup count = %d, want 1", len(backups))
	}
	backup, err := os.ReadFile(backups[0])
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(backup, original) {
		t.Fatalf("backup contents = %s, want original bytes %s", backup, original)
	}
}

func TestInjectOpenWebHandsRefusesMalformedServerContainer(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mcp.json")
	if err := os.WriteFile(path, []byte(`{"mcpServers":"leave this intact"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := injectOpenWebHands(path, "/opt/openwebhands", false); err == nil || !strings.Contains(err.Error(), "mcpServers must be an object") {
		t.Fatalf("injectOpenWebHands() error = %v, want refusal to replace malformed mcpServers", err)
	}
}

func TestDoctorPrintReturnsSnippetWithoutClientScan(t *testing.T) {
	var out, errOut bytes.Buffer
	err := runDoctorWithIO([]string{"--print"}, strings.NewReader(""), &out, &errOut, false)
	if err != nil {
		t.Fatalf("runDoctorWithIO() error = %v; stderr=%s", err, errOut.String())
	}
	if !strings.Contains(out.String(), `"openwebhands"`) || strings.Contains(out.String(), "doctor\n") {
		t.Fatalf("--print did not return only a config snippet:\n%s", out.String())
	}
}

func TestInjectOpenWebHandsRepairsNullServerContainer(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mcp.json")
	if err := os.WriteFile(path, []byte(`{"mcpServers":null,"theme":"dark"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := injectOpenWebHands(path, "/opt/openwebhands", false); err != nil {
		t.Fatalf("injectOpenWebHands() error = %v", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var config struct {
		MCPServers map[string]json.RawMessage `json:"mcpServers"`
		Theme      string                     `json:"theme"`
	}
	if err := json.Unmarshal(raw, &config); err != nil {
		t.Fatalf("invalid JSON after repair: %v", err)
	}
	if _, ok := config.MCPServers["openwebhands"]; !ok || config.Theme != "dark" {
		t.Fatalf("repaired configuration = %+v, want OpenWebHands plus preserved theme", config)
	}
}

func TestDoctorUpdatesStaleLocalCommandAfterApproval(t *testing.T) {
	home := isolatedDoctorHome(t)
	clientConfig := filepath.Join(home, ".cursor", "mcp.json")
	if err := os.WriteFile(clientConfig, []byte(`{"mcpServers":{"openwebhands":{"command":"/old/openwebhands"},"other":{"command":"keep"}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	err := runDoctorWithIO([]string{"--config", doctorConfig(t)}, strings.NewReader("y\n"), &out, &errOut, true)
	if err != nil {
		t.Fatalf("runDoctorWithIO() error = %v; stderr=%s", err, errOut.String())
	}
	raw, err := os.ReadFile(clientConfig)
	if err != nil {
		t.Fatal(err)
	}
	var config struct {
		MCPServers map[string]struct {
			Command string `json:"command"`
		} `json:"mcpServers"`
	}
	if err := json.Unmarshal(raw, &config); err != nil {
		t.Fatalf("invalid JSON after doctor repair: %v", err)
	}
	entry := config.MCPServers["openwebhands"]
	if entry.Command == "/old/openwebhands" || entry.Command == "" {
		t.Fatalf("OpenWebHands command remains stale: %q", entry.Command)
	}
	if config.MCPServers["other"].Command != "keep" {
		t.Fatal("doctor changed the unrelated MCP server entry")
	}
}

func TestDoctorPreservesRemoteEndpointWithStaleCommand(t *testing.T) {
	home := isolatedDoctorHome(t)
	clientConfig := filepath.Join(home, ".cursor", "mcp.json")
	original := []byte(`{"mcpServers":{"openwebhands":{"command":"/old/openwebhands","url":"https://example.test/mcp","headers":{"Authorization":"Bearer custom"}}}}`)
	if err := os.WriteFile(clientConfig, original, 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if err := runDoctorWithIO([]string{"--config", doctorConfig(t), "--yes"}, strings.NewReader(""), &out, &errOut, false); err != nil {
		t.Fatalf("runDoctorWithIO() error = %v; stderr=%s", err, errOut.String())
	}
	updated, err := os.ReadFile(clientConfig)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(updated, original) {
		t.Fatalf("doctor changed a custom remote MCP entry:\n got %s\nwant %s", updated, original)
	}
}

func TestOpenWebHandsConfiguredValidatesEntryShape(t *testing.T) {
	cases := []struct {
		name       string
		entry      string
		configured bool
	}{
		{name: "empty local entry needs repair", entry: `{}`, configured: false},
		{name: "null local entry needs repair", entry: `null`, configured: false},
		{name: "invalid command needs repair", entry: `{"command":123}`, configured: false},
		{name: "stale executable needs refresh", entry: `{"command":"/old/openwebhands"}`, configured: false},
		{name: "current executable is configured", entry: `{"command":"/opt/openwebhands"}`, configured: true},
		{name: "custom remote endpoint is preserved", entry: `{"url":"https://example.test/mcp"}`, configured: true},
		{name: "custom remote endpoint beats stale command", entry: `{"command":"/old/openwebhands","url":"https://example.test/mcp","headers":{"Authorization":"Bearer custom"}}`, configured: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "mcp.json")
			raw := []byte(`{"mcpServers":{"openwebhands":` + tc.entry + `}}`)
			if err := os.WriteFile(path, raw, 0o600); err != nil {
				t.Fatal(err)
			}
			got, err := openWebHandsConfigured(path, "/opt/openwebhands")
			if err != nil {
				t.Fatalf("openWebHandsConfigured() error = %v", err)
			}
			if got != tc.configured {
				t.Fatalf("configured = %v, want %v", got, tc.configured)
			}
		})
	}
}
