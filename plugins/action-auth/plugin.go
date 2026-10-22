// Package auth provides authentication helpers. TOTP (RFC 6238) is delegated to
// github.com/pquerna/otp, so the one-time-code maths is a maintained library's
// job rather than ours.
package auth

import (
	"fmt"
	"strings"
	"time"

	"github.com/pquerna/otp/totp"
)

// AuthAction implements the auth helper surface.
type AuthAction struct{}

// TOTP returns the current 6-digit code for a base32 secret (RFC 6238, SHA-1,
// 30-second step) — the same code an authenticator app would show.
func (a *AuthAction) TOTP(secret string) (string, error) {
	// Normalise to the unpadded uppercase base32 the library decodes: strip
	// spaces, drop any padding, and accept lower case.
	s := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(secret), " ", ""))
	s = strings.TrimRight(s, "=")
	if s == "" {
		return "", fmt.Errorf("empty TOTP secret")
	}
	code, err := totp.GenerateCode(s, time.Now())
	if err != nil {
		return "", fmt.Errorf("generating TOTP: %w", err)
	}
	return code, nil
}
