// Package captcha answers the human-verification challenge a page puts in front
// of a session, through a solver account the caller supplies (the 2Captcha API
// shape).
//
// A challenge is not always a wall. Often it is the one thing between an agent
// and a page it is entitled to read, and a person would clear it in ten seconds.
// Where the caller has an account, this clears it in about that; where they do
// not, the challenge is still detected and reported, and browser_await_human
// hands it to a person. Neither path pretends to be a person to a site that has
// asked for one — the account is the caller's, and the answer is theirs to give.
package captcha

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	backoff "github.com/cenkalti/backoff/v7"
	"openwebhands/contracts"
)

// errNotReady is the solver's "still working" answer. It means ask again, which
// is what the backoff loop treats any plain error as.
var errNotReady = errors.New("solver did not answer in time")

// Solver implements contracts.Captcha against a 2Captcha-compatible endpoint.
type Solver struct {
	apiKey string
	base   string
	client *http.Client
}

var _ contracts.Captcha = (*Solver)(nil)

// New reads the solver account from the environment. No key means the solver is
// unconfigured: detection still works, solving reports that it cannot.
func New() *Solver {
	key := strings.TrimSpace(os.Getenv("OPENWEBHANDS_CAPTCHA_KEY"))
	if key == "" {
		key = strings.TrimSpace(os.Getenv("CAPTCHA_KEY"))
	}
	base := strings.TrimSpace(os.Getenv("OPENWEBHANDS_CAPTCHA_URL"))
	if base == "" {
		base = "https://2captcha.com"
	}
	return &Solver{
		apiKey: key,
		base:   strings.TrimRight(base, "/"),
		client: &http.Client{Timeout: 30 * time.Second},
	}
}

func (s *Solver) Configured() bool { return s.apiKey != "" }

// detectJS reports the challenge on the page: its kind and, where it can be read,
// its sitekey. It looks at the widget elements first and falls back to the
// iframe the widget renders, whose src carries the sitekey as a query parameter —
// which is how a reCAPTCHA that grecaptcha built itself (and left no .g-recaptcha
// div behind) is still found.
const detectJS = `() => {
  const out = { kind: '', sitekey: '', url: location.href };
  const ifr = [...document.querySelectorAll('iframe')].map(f => f.src || '');
  const fromSrc = (frag, param) => {
    for (const s of ifr) {
      if (!s.includes(frag)) continue;
      try { const k = new URL(s).searchParams.get(param); if (k) return k; } catch (e) {}
    }
    return '';
  };
  let e;
  if ((e = document.querySelector('.g-recaptcha[data-sitekey],[data-sitekey][class*="recaptcha"]'))) {
    out.kind = 'recaptcha'; out.sitekey = e.getAttribute('data-sitekey') || '';
  } else if ((e = document.querySelector('.h-captcha[data-sitekey]'))) {
    out.kind = 'hcaptcha'; out.sitekey = e.getAttribute('data-sitekey') || '';
  } else if ((e = document.querySelector('.cf-turnstile[data-sitekey]'))) {
    out.kind = 'turnstile'; out.sitekey = e.getAttribute('data-sitekey') || '';
  }
  if (!out.sitekey && ifr.some(s => s.includes('recaptcha'))) { out.kind = 'recaptcha'; out.sitekey = fromSrc('recaptcha', 'k'); }
  if (!out.sitekey && ifr.some(s => s.includes('hcaptcha.com'))) { out.kind = 'hcaptcha'; out.sitekey = fromSrc('hcaptcha.com', 'sitekey'); }
  if (!out.sitekey && ifr.some(s => s.includes('challenges.cloudflare.com'))) { out.kind = 'turnstile'; out.sitekey = fromSrc('challenges.cloudflare.com', 'k'); }
  if (!out.kind && (document.querySelector('#challenge-running,#challenge-stage') || /just a moment|attention required|checking your browser/i.test(document.title))) {
    out.kind = 'cloudflare';
  }
  return JSON.stringify(out);
}`

type challenge struct {
	Kind    string `json:"kind"`
	Sitekey string `json:"sitekey"`
	URL     string `json:"url"`
}

func (s *Solver) detect(ctx context.Context, tab contracts.Tab) (challenge, error) {
	out, err := tab.Eval(ctx, detectJS)
	if err != nil {
		return challenge{}, err
	}
	var c challenge
	if err := json.Unmarshal([]byte(out), &c); err != nil {
		return challenge{}, nil // an unrecognised page is simply not a challenge
	}
	return c, nil
}

func (s *Solver) Kind(ctx context.Context, tab contracts.Tab) (string, error) {
	c, err := s.detect(ctx, tab)
	if err != nil {
		return "", err
	}
	return c.Kind, nil
}

// Solve detects the challenge, asks the solver for a token, and puts the token
// where the page expects it.
func (s *Solver) Solve(ctx context.Context, tab contracts.Tab) (string, error) {
	c, err := s.detect(ctx, tab)
	if err != nil {
		return "", err
	}
	if c.Kind == "" {
		return "no challenge on this page", nil
	}
	if !s.Configured() {
		return "", fmt.Errorf("this page has a %s challenge and no solver is configured; "+
			"set OPENWEBHANDS_CAPTCHA_KEY, or use browser_await_human to hand it to a person", c.Kind)
	}
	if c.Kind == "cloudflare" {
		return "", fmt.Errorf("this is a Cloudflare interstitial, which is not solvable by a token; " +
			"use browser_await_human to let a person clear it")
	}
	if c.Sitekey == "" {
		return "", fmt.Errorf("found a %s challenge but could not read its sitekey", c.Kind)
	}

	token, err := s.request(ctx, c)
	if err != nil {
		return "", err
	}
	if err := s.inject(ctx, tab, token); err != nil {
		return "", err
	}
	return fmt.Sprintf("solved a %s challenge and injected the token", c.Kind), nil
}

// request submits the challenge to the solver and polls until it answers.
func (s *Solver) request(ctx context.Context, c challenge) (string, error) {
	method, keyParam := "userrecaptcha", "googlekey"
	switch c.Kind {
	case "hcaptcha":
		method, keyParam = "hcaptcha", "sitekey"
	case "turnstile":
		method, keyParam = "turnstile", "sitekey"
	}
	form := url.Values{
		"key": {s.apiKey}, "method": {method}, "pageurl": {c.URL}, "json": {"1"},
		keyParam: {c.Sitekey},
	}
	body, err := s.post(ctx, s.base+"/in.php", form)
	if err != nil {
		return "", err
	}
	var sub struct {
		Status  int    `json:"status"`
		Request string `json:"request"`
	}
	if err := json.Unmarshal(body, &sub); err != nil {
		return "", fmt.Errorf("solver submit: %w", err)
	}
	if sub.Status != 1 {
		return "", fmt.Errorf("solver refused the challenge: %s", sub.Request)
	}

	// Poll. A reCAPTCHA usually lands in 10-30 seconds; the bound keeps a hung
	// solver from hanging the caller.
	var token string
	op := func() (struct{}, error) {
		q := url.Values{"key": {s.apiKey}, "action": {"get"}, "id": {sub.Request}, "json": {"1"}}
		body, err := s.post(ctx, s.base+"/res.php", q)
		if err != nil {
			return struct{}{}, err
		}
		var res struct {
			Status  int    `json:"status"`
			Request string `json:"request"`
		}
		if err := json.Unmarshal(body, &res); err != nil {
			return struct{}{}, fmt.Errorf("solver poll: %w", err)
		}
		if res.Status == 1 {
			token = res.Request
			return struct{}{}, nil
		}
		if res.Request != "CAPCHA_NOT_READY" && res.Request != "CAPTCHA_NOT_READY" {
			// A real refusal: asking again will get the same answer.
			return struct{}{}, backoff.Permanent(fmt.Errorf("solver error: %s", res.Request))
		}
		return struct{}{}, errNotReady
	}
	_, err = backoff.Retry(ctx, op,
		backoff.WithBackOff(backoff.NewConstantBackOff(5*time.Second)),
		backoff.WithMaxElapsedTime(150*time.Second))
	if err != nil {
		return "", err
	}
	return token, nil
}

func (s *Solver) post(ctx context.Context, endpoint string, form url.Values) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("reaching the solver: %w", err)
	}
	defer resp.Body.Close()
	return io.ReadAll(io.LimitReader(resp.Body, 1<<20))
}

// inject puts the token into every field a page might read it from, and fires the
// widget's callback where one can be reached, because a form that is only enabled
// by that callback would otherwise stay disabled with a valid token in hand.
func (s *Solver) inject(ctx context.Context, tab contracts.Tab, token string) error {
	js := `(tok) => {
      const set = (sel) => {
        const e = document.querySelector(sel);
        if (!e) return;
        e.value = tok;
        e.dispatchEvent(new Event('input', { bubbles: true }));
        e.dispatchEvent(new Event('change', { bubbles: true }));
      };
      ['#g-recaptcha-response', '[name="g-recaptcha-response"]',
       '[name="h-captcha-response"]', '[name="cf-turnstile-response"]'].forEach(set);
      try {
        if (window.___grecaptcha_cfg) {
          const walk = (o, d) => {
            if (!o || typeof o !== 'object' || d > 4) return;
            for (const k in o) {
              const v = o[k];
              if (typeof v === 'function') { try { v(tok); } catch (e) {} }
              else if (v && typeof v === 'object') { walk(v, d + 1); }
            }
          };
          walk(window.___grecaptcha_cfg.clients, 0);
        }
      } catch (e) {}
      return 'ok';
    }`
	_, err := tab.Eval(ctx, fmt.Sprintf("(%s)(%s)", js, strconv.Quote(token)))
	return err
}
