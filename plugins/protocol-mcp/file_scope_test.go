package mcp

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"openwebhands/contracts"
)

func TestScopedTenantPathsStayPrivateAndContained(t *testing.T) {
	t.Setenv("OPENWEBHANDS_HTTP_FILE_ROOT", t.TempDir())
	teamA := contracts.WithClientID(context.Background(), "team-a")
	teamB := contracts.WithClientID(context.Background(), "team-b")

	rootA, err := scopedTenantPath(teamA, "", scopedWriteDir)
	if err != nil {
		t.Fatal(err)
	}
	fileA, err := scopedTenantPath(teamA, "uploads/input.txt", scopedWriteFile)
	if err != nil {
		t.Fatal(err)
	}
	if !pathWithin(rootA, fileA) {
		t.Fatalf("resolved file %q is outside tenant root %q", fileA, rootA)
	}
	if err := os.WriteFile(fileA, []byte("team-a only"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := scopedTenantPath(teamB, "uploads/input.txt", scopedReadFile); err == nil {
		t.Fatal("team-b read a file belonging to team-a")
	}
	if _, err := scopedTenantPath(teamA, "../outside.txt", scopedWriteFile); err == nil {
		t.Fatal("parent traversal escaped the tenant root")
	}
	if _, err := scopedTenantPath(teamA, filepath.Join(rootA, "..", "outside.txt"), scopedWriteFile); err == nil {
		t.Fatal("absolute path outside the tenant root was accepted")
	}
	if got, err := scopedTenantPath(teamA, "uploads/input.txt", scopedReadFile); err != nil || got != fileA {
		t.Fatalf("tenant file read path = %q, %v; want %q", got, err, fileA)
	}
}

func TestScopedTenantPathRejectsSymlinkEscape(t *testing.T) {
	t.Setenv("OPENWEBHANDS_HTTP_FILE_ROOT", t.TempDir())
	ctx := contracts.WithClientID(context.Background(), "team-a")
	root, err := scopedTenantPath(ctx, "", scopedWriteDir)
	if err != nil {
		t.Fatal(err)
	}
	outside := t.TempDir()
	secret := filepath.Join(outside, "secret.txt")
	if err := os.WriteFile(secret, []byte("secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "link")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if _, err := scopedTenantPath(ctx, "link/secret.txt", scopedReadFile); err == nil {
		t.Fatal("read through a symlink outside the tenant root was accepted")
	}
	if _, err := scopedTenantPath(ctx, "link/new.txt", scopedWriteFile); err == nil {
		t.Fatal("write through a symlink outside the tenant root was accepted")
	}
}

func TestUnownedCallRetainsLocalPathBehavior(t *testing.T) {
	path := filepath.Join("somewhere", "file.txt")
	if got, err := scopedTenantPath(context.Background(), path, scopedReadFile); err != nil || got != path {
		t.Fatalf("local path = %q, %v; want unchanged %q", got, err, path)
	}
}
