package openwebhands

// Where the browser is allowed to go. A policy is checked before a navigation
// leaves and again after it, because a redirect lands somewhere nobody named.

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync"
)

type DomainPolicy struct {
	AllowedDomains []string `json:"allowed_domains,omitempty"`
	BlockedDomains []string `json:"blocked_domains,omitempty"`
}

// Provider reports where the browser runs.

func (p *DomainPolicy) Permits(rawURL string) error {
	if p == nil {
		return nil
	}
	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Host == "" {
		// about:blank, data: and file: have no host and are not what a domain
		// policy is about.
		return nil
	}
	host := strings.ToLower(parsed.Hostname())
	for _, blocked := range p.BlockedDomains {
		if hostMatches(host, blocked) {
			return fmt.Errorf("domain policy: %s is blocked", host)
		}
	}
	if len(p.AllowedDomains) == 0 {
		return nil
	}
	for _, allowed := range p.AllowedDomains {
		if hostMatches(host, allowed) {
			return nil
		}
	}
	return fmt.Errorf("domain policy: %s is not in the allowed domains", host)
}

// hostMatches reports whether host is the domain or sits under it.

func hostMatches(host, domain string) bool {
	domain = strings.ToLower(strings.TrimSpace(domain))
	domain = strings.TrimPrefix(domain, ".")
	if domain == "" {
		return false
	}
	return host == domain || strings.HasSuffix(host, "."+domain)
}

// checkDomain applies the policy to a URL before a navigation.

func (b *Browser) checkDomain(rawURL string) error {
	if b == nil {
		return nil
	}
	b.policy.mu.RLock()
	policy := b.policy.policy
	b.policy.mu.RUnlock()
	return policy.Permits(rawURL)
}

// ---- clipboard -------------------------------------------------------------

// BrowserClipboard is the context clipboard.

type policyHolder struct {
	mu     sync.RWMutex
	policy *DomainPolicy
}

// SetDomainPolicy restricts where this browser may navigate.

func (c *BrowserContext) SetDomainPolicy(ctx context.Context, policy *DomainPolicy) error {
	if c == nil || c.browser == nil {
		return errors.New("set domain policy: no browser")
	}
	var copyOf *DomainPolicy
	if policy != nil {
		copied := DomainPolicy{
			AllowedDomains: append([]string(nil), policy.AllowedDomains...),
			BlockedDomains: append([]string(nil), policy.BlockedDomains...),
		}
		copyOf = &copied
	}
	c.browser.policy.mu.Lock()
	c.browser.policy.policy = copyOf
	c.browser.policy.mu.Unlock()
	return nil
}

// GetDomainPolicy returns the policy in force, or nil when there is none.

func (c *BrowserContext) GetDomainPolicy(ctx context.Context) (*DomainPolicy, error) {
	if c == nil || c.browser == nil {
		return nil, errors.New("get domain policy: no browser")
	}
	c.browser.policy.mu.RLock()
	defer c.browser.policy.mu.RUnlock()
	if c.browser.policy.policy == nil {
		return nil, nil
	}
	copied := DomainPolicy{
		AllowedDomains: append([]string(nil), c.browser.policy.policy.AllowedDomains...),
		BlockedDomains: append([]string(nil), c.browser.policy.policy.BlockedDomains...),
	}
	return &copied, nil
}

// Permits reports whether a URL may be visited under this policy.
