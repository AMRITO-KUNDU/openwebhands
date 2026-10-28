package mcp

import "testing"

func TestValidateTenantNavigationURL(t *testing.T) {
	for _, raw := range []string{
		"https://example.com/path",
		"HTTP://example.com",
		"about:blank",
	} {
		if err := validateTenantNavigationURL(raw); err != nil {
			t.Errorf("URL %q rejected: %v", raw, err)
		}
	}
	for _, raw := range []string{
		"file:///etc/passwd",
		"javascript:alert(1)",
		"data:text/html,<script>alert(1)</script>",
		"chrome://settings",
		"devtools://devtools",
		"ftp://example.com/file",
		"//example.com/path",
		"example.com/path",
		"http:///missing-host",
		"https://user:password@example.com/",
	} {
		if err := validateTenantNavigationURL(raw); err == nil {
			t.Errorf("URL %q unexpectedly accepted", raw)
		}
	}
}
