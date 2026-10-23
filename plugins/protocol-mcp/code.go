package mcp

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"openwebhands/contracts"
)

// A page that stops for a one-time code is asking for something that is not on
// the page. There are exactly three places the code can be, and they are tried in
// the order of who can reach it without disturbing anyone:
//
//  1. an authenticator secret the operator configured — the code is computed, so
//     nothing is fetched and no person is involved at all;
//  2. an inbox the operator configured — an emailed code is read, and the newest
//     matching one is used;
//  3. a person — an SMS or a WhatsApp message cannot be read by anyone else, and
//     pretending otherwise would be a lie.
//
// browser-use reaches the same place with a Gmail tool, and asks a model to pick
// the code out of the message. This reads it with a pattern instead: a code is a
// short run of digits beside the word for it, and a model is not needed to see
// that — which makes this path deterministic, free, and fast enough to retry.

var (
	// A code beside the word for it, allowing a little prose in between
	// ("your verification code is 482913", "OTP: 482913").
	codeNearWord = regexp.MustCompile(`(?i)(?:code|otp|passcode|verification|one[- ]time|pin)[^0-9]{0,24}(\d{4,8})`)
	// Anything that looks like a code when the page does not say the word.
	codeAnywhere = regexp.MustCompile(`\b\d{4,8}\b`)
)

// extractCode returns the most likely one-time code in a message body.
func extractCode(body string) string {
	if m := codeNearWord.FindStringSubmatch(body); len(m) == 2 {
		return m[1]
	}
	return codeAnywhere.FindString(body)
}

// codeSource returns the first configured place a code can come from, or an
// error naming what to configure so the next one is automatic.
func (p *MCPProtocol) codeSource(ctx context.Context, force string) (code, source string, err error) {
	if force == "" || strings.EqualFold(force, "authenticator") {
		if s := strings.TrimSpace(contracts.Env("TOTP_SECRET")); s != "" {
			c, terr := p.wsFor(ctx).Dispatcher().TOTP(s)
			if terr != nil {
				return "", "", fmt.Errorf("the authenticator secret did not work: %w", terr)
			}
			return c, "an authenticator secret", nil
		}
		if strings.EqualFold(force, "authenticator") {
			return "", "", fmt.Errorf("no authenticator secret is set (OPENWEBHANDS_TOTP_SECRET)")
		}
	}
	if force == "" || strings.EqualFold(force, "inbox") {
		if c, ok := p.inboxCode(ctx); ok {
			return c, "an inbox", nil
		}
		if strings.EqualFold(force, "inbox") {
			return "", "", fmt.Errorf("no code was found in the inbox")
		}
	}
	return "", "", fmt.Errorf("no code source is configured")
}

// inboxCode reads the newest message available and returns the code in it.
//
// Two shapes are accepted, because the two ways an operator can wire this up are
// an endpoint and a directory: a URL that returns message text or JSON, and a
// directory whose newest file is the newest message. A mail filter or a small
// forwarder can drop into either.
func (p *MCPProtocol) inboxCode(ctx context.Context) (string, bool) {
	if u := strings.TrimSpace(contracts.Env("INBOX_URL")); u != "" {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err == nil {
			client := &http.Client{Timeout: 10 * time.Second}
			if resp, derr := client.Do(req); derr == nil {
				body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
				_ = resp.Body.Close()
				if c := extractCode(string(body)); c != "" {
					return c, true
				}
			}
		}
	}
	if d := strings.TrimSpace(contracts.Env("INBOX_DIR")); d != "" {
		entries, err := os.ReadDir(d)
		if err == nil {
			type f struct {
				name string
				mod  time.Time
			}
			var files []f
			for _, e := range entries {
				if e.IsDir() {
					continue
				}
				if info, ierr := e.Info(); ierr == nil {
					files = append(files, f{e.Name(), info.ModTime()})
				}
			}
			// Newest first: an old code is not a code, it is a rejected attempt.
			sort.Slice(files, func(i, j int) bool { return files[i].mod.After(files[j].mod) })
			for _, file := range files {
				b, rerr := os.ReadFile(filepath.Join(d, file.name))
				if rerr != nil {
					continue
				}
				if c := extractCode(string(b)); c != "" {
					return c, true
				}
			}
		}
	}
	return "", false
}

// codeSourcesAvailable names what is configured, for a message that tells the
// caller what it could have done instead of what it did.
func codeSourcesAvailable() string {
	var have []string
	if strings.TrimSpace(contracts.Env("TOTP_SECRET")) != "" {
		have = append(have, "an authenticator secret")
	}
	if strings.TrimSpace(contracts.Env("INBOX_URL")) != "" || strings.TrimSpace(contracts.Env("INBOX_DIR")) != "" {
		have = append(have, "an inbox")
	}
	if len(have) == 0 {
		return ""
	}
	return strings.Join(have, " and ")
}
