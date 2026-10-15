// Package auth provides authentication helpers. TOTP (RFC 6238) is implemented
// with the standard library only, so 2FA codes can be generated locally without
// an external dependency.
package auth

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"strings"
	"time"
)

// AuthAction implements the auth helper surface.
type AuthAction struct{}

// TOTP returns the current 6-digit code for a base32 secret (RFC 6238,
// SHA-1, 30-second step) — the same code an authenticator app would show.
func (a *AuthAction) TOTP(secret string) (string, error) {
	s := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(secret), " ", ""))
	if s == "" {
		return "", fmt.Errorf("empty TOTP secret")
	}
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(s)
	if err != nil {
		key, err = base32.StdEncoding.DecodeString(s)
		if err != nil {
			return "", fmt.Errorf("decoding base32 secret: %w", err)
		}
	}

	counter := uint64(time.Now().Unix() / 30)
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], counter)

	mac := hmac.New(sha1.New, key)
	mac.Write(buf[:])
	sum := mac.Sum(nil)

	off := sum[len(sum)-1] & 0x0f
	code := (uint32(sum[off]&0x7f) << 24) |
		(uint32(sum[off+1]) << 16) |
		(uint32(sum[off+2]) << 8) |
		uint32(sum[off+3])
	code %= 1000000

	return fmt.Sprintf("%06d", code), nil
}
