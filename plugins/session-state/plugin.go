// Package session persists a browser session (cookies + localStorage) to disk so
// an agent can resume an authenticated state instead of logging in again.
package session

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"openwebhands/contracts"
	"openwebhands/kernel"
)

// SessionState implements kernel.Plugin and contracts.SessionStore.
type SessionState struct {
	browser contracts.Browser
	tab     contracts.Tab
}

func (s *SessionState) Name() string { return "session-state" }

func (s *SessionState) Manifest() contracts.Manifest {
	return contracts.Manifest{
		Name:     "session-state",
		Version:  "0.1.0",
		Language: "go",
		Entry:    ".",
		Provides: []string{"session"},
	}
}

func (s *SessionState) Init(ctx context.Context, deps kernel.Dependencies) error {
	s.browser = deps.Browser
	s.tab = deps.Tab
	return nil
}

func (s *SessionState) Start(ctx context.Context) error { return nil }
func (s *SessionState) Stop(ctx context.Context) error  { return nil }

// Save captures cookies + localStorage and writes them to path.
func (s *SessionState) Save(ctx context.Context, path string) (contracts.StorageState, error) {
	if s.browser == nil {
		return contracts.StorageState{}, fmt.Errorf("session-state: browser not available")
	}
	state := contracts.StorageState{SavedAt: time.Now()}

	cookies, err := s.browser.GetCookies(ctx)
	if err != nil {
		return state, fmt.Errorf("reading cookies: %w", err)
	}
	state.Cookies = cookies

	if s.tab != nil {
		state.URL, _ = s.tab.URL(ctx)
		if ls, err := s.tab.Eval(ctx, "() => JSON.stringify(window.localStorage || {})"); err == nil && ls != "" {
			var m map[string]string
			if json.Unmarshal([]byte(ls), &m) == nil {
				state.LocalStorage = m
			}
		}
	}

	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return state, err
	}
	if dir := filepath.Dir(path); dir != "" {
		_ = os.MkdirAll(dir, 0o755)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return state, err
	}
	return state, nil
}

// Load reads a session from path and applies it to the browser.
func (s *SessionState) Load(ctx context.Context, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var state contracts.StorageState
	if err := json.Unmarshal(data, &state); err != nil {
		return fmt.Errorf("parsing %s: %w", path, err)
	}
	if s.browser == nil {
		return fmt.Errorf("session-state: browser not available")
	}
	if len(state.Cookies) > 0 {
		if err := s.browser.SetCookies(ctx, state.Cookies); err != nil {
			return fmt.Errorf("applying cookies: %w", err)
		}
	}
	if s.tab != nil && len(state.LocalStorage) > 0 {
		blob, _ := json.Marshal(state.LocalStorage)
		js := fmt.Sprintf("() => { const d = %s; for (const k in d) { window.localStorage.setItem(k, d[k]); } return Object.keys(d).length; }", string(blob))
		if _, err := s.tab.Eval(ctx, js); err != nil {
			return fmt.Errorf("applying localStorage: %w", err)
		}
	}
	return nil
}
