package mcp

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"openwebhands/contracts"
)

type scopedPathMode uint8

const (
	scopedReadFile scopedPathMode = iota
	scopedWriteFile
	scopedWriteDir
)

// scopedTenantPath confines filesystem access from authenticated HTTP tenants to
// a private tenant root. Local stdio/loopback callers retain their existing path
// behavior because they have no ClientID in context.
func scopedTenantPath(ctx context.Context, path string, mode scopedPathMode) (string, error) {
	owner := contracts.ClientID(ctx)
	if owner == "" {
		return path, nil
	}
	root, err := tenantFileRoot(owner)
	if err != nil {
		return "", err
	}
	if path == "" {
		if mode == scopedWriteDir {
			return root, nil
		}
		return "", fmt.Errorf("a file path is required")
	}

	if !filepath.IsAbs(path) {
		path = filepath.Join(root, path)
	}
	abs, err := filepath.Abs(filepath.Clean(path))
	if err != nil {
		return "", err
	}
	if !pathWithin(root, abs) {
		return "", fmt.Errorf("path must stay within this tenant's HTTP file directory")
	}

	switch mode {
	case scopedReadFile:
		real, err := filepath.EvalSymlinks(abs)
		if err != nil {
			return "", fmt.Errorf("resolve tenant file: %w", err)
		}
		if !pathWithin(root, real) {
			return "", fmt.Errorf("path resolves outside this tenant's HTTP file directory")
		}
		return real, nil
	case scopedWriteFile:
		if err := ensureTenantDirs(root, filepath.Dir(abs)); err != nil {
			return "", err
		}
		if info, err := os.Lstat(abs); err == nil {
			if info.Mode()&os.ModeSymlink != 0 {
				return "", fmt.Errorf("refusing to write through a symbolic link")
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("inspect tenant file: %w", err)
		}
		return abs, nil
	case scopedWriteDir:
		if err := ensureTenantDirs(root, abs); err != nil {
			return "", err
		}
		real, err := filepath.EvalSymlinks(abs)
		if err != nil {
			return "", fmt.Errorf("resolve tenant directory: %w", err)
		}
		if !pathWithin(root, real) {
			return "", fmt.Errorf("directory resolves outside this tenant's HTTP file directory")
		}
		return real, nil
	default:
		return "", fmt.Errorf("unsupported tenant path operation")
	}
}

func tenantFileRoot(owner string) (string, error) {
	base := strings.TrimSpace(os.Getenv("OPENWEBHANDS_HTTP_FILE_ROOT"))
	if base == "" {
		cache, err := os.UserCacheDir()
		if err != nil {
			return "", fmt.Errorf("locate tenant file root: %w", err)
		}
		base = filepath.Join(cache, "openwebhands", "http-files")
	}
	base, err := filepath.Abs(base)
	if err != nil {
		return "", fmt.Errorf("resolve tenant file root: %w", err)
	}
	if err := os.MkdirAll(base, 0o700); err != nil {
		return "", fmt.Errorf("create tenant file root: %w", err)
	}
	base, err = filepath.EvalSymlinks(base)
	if err != nil {
		return "", fmt.Errorf("resolve tenant file root: %w", err)
	}
	id := sha256.Sum256([]byte(owner))
	root := filepath.Join(base, "tenant-"+hex.EncodeToString(id[:16]))
	if err := os.Mkdir(root, 0o700); err != nil && !errors.Is(err, os.ErrExist) {
		return "", fmt.Errorf("create tenant file directory: %w", err)
	}
	info, err := os.Lstat(root)
	if err != nil {
		return "", fmt.Errorf("inspect tenant file directory: %w", err)
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return "", fmt.Errorf("tenant file directory must be a real directory, not a symbolic link")
	}
	if err := os.Chmod(root, 0o700); err != nil {
		return "", fmt.Errorf("secure tenant file directory: %w", err)
	}
	return root, nil
}

func ensureTenantDirs(root, target string) error {
	if !pathWithin(root, target) {
		return fmt.Errorf("path must stay within this tenant's HTTP file directory")
	}
	rel, err := filepath.Rel(root, target)
	if err != nil {
		return err
	}
	current := root
	if rel == "." {
		return nil
	}
	for _, part := range strings.Split(rel, string(filepath.Separator)) {
		if part == "" || part == "." {
			continue
		}
		current = filepath.Join(current, part)
		info, err := os.Lstat(current)
		if errors.Is(err, os.ErrNotExist) {
			if err := os.Mkdir(current, 0o700); err != nil && !errors.Is(err, os.ErrExist) {
				return fmt.Errorf("create tenant directory: %w", err)
			}
			info, err = os.Lstat(current)
		}
		if err != nil {
			return fmt.Errorf("inspect tenant directory: %w", err)
		}
		if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("tenant path contains a non-directory or symbolic link")
		}
	}
	return nil
}

func pathWithin(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	if err != nil || filepath.IsAbs(rel) {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
