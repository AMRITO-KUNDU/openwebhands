package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"runtime"
	"sync/atomic"
	"syscall"
	"time"

	httpapi "github.com/AMRITO-KUNDU/openwebhands/plugins/protocol-http"
)

const daemonProtocol = 1

type daemonState struct {
	Addr     string `json:"addr"`
	Token    string `json:"token"`
	Protocol int    `json:"protocol"`
}

var sessionName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$`)

// Each CLI session has its own daemon and private state. An untrusted webpage
// cannot supply the bearer token, even when it can reach loopback.
func sessionDir(name string) (string, error) {
	if !sessionName.MatchString(name) {
		return "", fmt.Errorf("invalid session name: use letters, numbers, underscores or hyphens")
	}
	root := os.Getenv("OPENWEBHANDS_STATE_DIR")
	if root == "" {
		cache, err := os.UserCacheDir()
		if err != nil {
			return "", err
		}
		root = filepath.Join(cache, "openwebhands", "cli")
	}
	dir, err := filepath.Abs(filepath.Join(root, name))
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return "", err
	}
	if !info.IsDir() || (runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0) {
		return "", fmt.Errorf("session directory must be private: %s", dir)
	}
	return dir, nil
}

func readDaemon(dir string) (daemonState, error) {
	var state daemonState
	path := filepath.Join(dir, "state.json")
	info, err := os.Lstat(path)
	if err != nil {
		return state, err
	}
	if !info.Mode().IsRegular() || (runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0) {
		return state, fmt.Errorf("daemon state file is not private")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return state, err
	}
	if err := json.Unmarshal(data, &state); err != nil {
		return state, err
	}
	host, port, err := net.SplitHostPort(state.Addr)
	if err != nil || host != "127.0.0.1" || port == "" || len(state.Token) != 64 || state.Protocol != daemonProtocol {
		return state, fmt.Errorf("invalid or incompatible daemon state; close the old session before upgrading")
	}
	return state, nil
}

func (s daemonState) call(ctx context.Context, method, path string, body any) ([]byte, error) {
	var input io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		input = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, "http://"+s.Addr+path, input)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+s.Token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	client := &http.Client{Transport: &http.Transport{Proxy: nil, DialContext: (&net.Dialer{Timeout: 2 * time.Second}).DialContext}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	defer client.CloseIdleConnections()
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, (64<<20)+1))
	if err != nil {
		return nil, err
	}
	if len(data) > 64<<20 {
		return nil, fmt.Errorf("daemon response exceeds 64 MiB")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var msg struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(data, &msg) == nil && msg.Error != "" {
			return nil, errors.New(msg.Error)
		}
		return nil, fmt.Errorf("daemon returned %s", resp.Status)
	}
	return data, nil
}

func healthy(state daemonState) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	_, err := state.call(ctx, "GET", "/_cli/health", nil)
	return err == nil
}

func existingDaemon(dir string) (daemonState, bool, error) {
	state, err := readDaemon(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return daemonState{}, false, nil
		}
		return daemonState{}, false, err
	}
	return state, healthy(state), nil
}

// O_EXCL serializes simultaneous cold starts. A stale lock is reported rather
// than deleting it while another process could still be creating a browser.
func ensureDaemon(dir string, config string, headed bool, cdpEndpoint string) (daemonState, error) {
	if state, ok, err := existingDaemon(dir); err != nil {
		return state, err
	} else if ok {
		return state, nil
	}
	lockPath := filepath.Join(dir, "startup.lock")
	deadline := time.Now().Add(20 * time.Second)
	for {
		lock, err := os.OpenFile(lockPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err == nil {
			_ = lock.Close()
			defer os.Remove(lockPath)
			break
		}
		if !os.IsExist(err) {
			return daemonState{}, err
		}
		if state, ok, err := existingDaemon(dir); err != nil {
			return state, err
		} else if ok {
			return state, nil
		}
		if time.Now().After(deadline) {
			return daemonState{}, fmt.Errorf("session startup is locked; if no daemon is running, remove %s", lockPath)
		}
		time.Sleep(100 * time.Millisecond)
	}
	if state, ok, err := existingDaemon(dir); err != nil {
		return state, err
	} else if ok {
		return state, nil
	}
	// The child inherits the invocation's working directory and configuration.
	executable, err := os.Executable()
	if err != nil {
		return daemonState{}, err
	}
	args := []string{"_cli-daemon", dir, config}
	if headed {
		args = append(args, "headed")
	}
	cmd := exec.Command(executable, args...)
	cmd.Env = append(os.Environ(), "OWH_PRIVATE_CLI_CDP="+cdpEndpoint)
	detachCommand(cmd)
	logFile, err := os.OpenFile(filepath.Join(dir, "daemon.log"), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		return daemonState{}, err
	}
	defer logFile.Close()
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	if err := cmd.Start(); err != nil {
		return daemonState{}, err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	for time.Now().Before(deadline) {
		if state, ok, err := existingDaemon(dir); err == nil && ok {
			return state, nil
		}
		select {
		case err := <-done:
			return daemonState{}, fmt.Errorf("daemon exited before ready (%v); see %s", err, filepath.Join(dir, "daemon.log"))
		default:
		}
		time.Sleep(80 * time.Millisecond)
	}
	_ = cmd.Process.Kill()
	return daemonState{}, fmt.Errorf("daemon did not become ready; see %s", filepath.Join(dir, "daemon.log"))
}

func serveAgentDaemon(args []string) error {
	if len(args) < 2 || len(args) > 3 {
		return fmt.Errorf("internal daemon requires a session directory and config")
	}
	dir, config := args[0], args[1]
	cfg, err := loadConfig(config)
	if err != nil {
		return err
	}
	if len(args) == 3 && args[2] == "headed" {
		cfg.Headless = false
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer listener.Close()
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return err
	}
	state := daemonState{Addr: listener.Addr().String(), Token: hex.EncodeToString(raw), Protocol: daemonProtocol}
	api := httpapi.New(httpapi.Options{CLIExtras: true, CLIOnlyCDP: os.Getenv("OWH_PRIVATE_CLI_CDP"), Headless: cfg.Headless, UserDataDir: cfg.UserDataDir, ExecutablePath: cfg.ExecutablePath, Args: cfg.Args, AllowCode: cfg.AllowCode, ProxyServer: cfg.ProxyServer, DOMSettleTimeoutMS: cfg.DOMSettleTimeoutMS})
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /_cli/health", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
	mux.HandleFunc("POST /_cli/close", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent); cancel() })
	mux.Handle("/", api.Handler())
	var active atomic.Int64
	var last atomic.Int64
	last.Store(time.Now().UnixNano())
	auth := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+state.Token)) != 1 {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		active.Add(1)
		defer active.Add(-1)
		defer func() { last.Store(time.Now().UnixNano()) }()
		mux.ServeHTTP(w, r)
	})
	server := &http.Server{Handler: auth, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second}
	// Atomic publication, after binding the actual ephemeral port.
	data, err := json.Marshal(state)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "state-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	path := filepath.Join(dir, "state.json")
	// Windows cannot replace a destination with Rename on some filesystems.
	// The startup lock prevents another client from starting a competing daemon.
	_ = os.Remove(path)
	if err := os.Rename(tmpPath, path); err != nil {
		return err
	}
	defer func() {
		if current, e := readDaemon(dir); e == nil && current.Token == state.Token {
			_ = os.Remove(path)
		}
	}()
	go func() {
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if active.Load() == 0 && time.Since(time.Unix(0, last.Load())) >= time.Hour {
					cancel()
					return
				}
			}
		}
	}()
	go func() {
		<-ctx.Done()
		shutdown, stop := context.WithTimeout(context.Background(), 15*time.Second)
		defer stop()
		_ = server.Shutdown(shutdown)
	}()
	err = server.Serve(listener)
	shutdown, stop := context.WithTimeout(context.Background(), 20*time.Second)
	defer stop()
	_ = server.Shutdown(shutdown)
	// Close the browser and flush profiles before deleting the published state.
	closeErr := api.Close(shutdown)
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return closeErr
}
