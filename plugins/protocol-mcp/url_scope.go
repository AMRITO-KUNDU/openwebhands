package mcp

import (
	"fmt"
	"net/url"
	"strings"
)

func validateTenantNavigationURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || !u.IsAbs() {
		return fmt.Errorf("tenant navigation requires an absolute HTTP(S) URL")
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https":
		if u.Hostname() == "" {
			return fmt.Errorf("tenant navigation URL must include a host")
		}
		if u.User != nil {
			return fmt.Errorf("tenant navigation URL must not contain embedded credentials")
		}
		return nil
	case "about":
		if strings.EqualFold(raw, "about:blank") {
			return nil
		}
	}
	return fmt.Errorf("tenant navigation only permits HTTP(S) URLs and about:blank")
}
