package pair

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
)

const maxAliasLen = 32

// PlaceholderAlias is the friend alias used on the inviting side while pairing.
func PlaceholderAlias(inviteID string) string {
	return "pair-" + inviteID
}

// GeneratePSKHex returns a random 32-byte relationship PSK as hex.
func GeneratePSKHex() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("pair: random psk: %w", err)
	}
	return hex.EncodeToString(b), nil
}

// DeriveAlias builds a local alias matching ^[a-z0-9-]{1,32}$ from a display
// name. When taken reports a collision a numeric suffix is appended.
func DeriveAlias(displayName string, taken func(string) bool) string {
	base := normalizeAlias(displayName)
	if base == "" {
		base = DefaultAlias
	}
	if taken == nil || !taken(base) {
		return base
	}
	for i := 2; i < 10000; i++ {
		suffix := "-" + strconv.Itoa(i)
		prefix := base
		if len(prefix)+len(suffix) > maxAliasLen {
			prefix = prefix[:maxAliasLen-len(suffix)]
		}
		prefix = strings.TrimRight(prefix, "-")
		candidate := prefix + suffix
		if !taken(candidate) {
			return candidate
		}
	}
	tok, err := randomHex(4)
	if err != nil {
		return base
	}
	prefix := base
	if len(prefix)+len(tok)+1 > maxAliasLen {
		prefix = prefix[:maxAliasLen-len(tok)-1]
	}
	return strings.TrimRight(prefix, "-") + "-" + tok
}

func normalizeAlias(raw string) string {
	var b strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(strings.TrimSpace(raw)) {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			b.WriteRune(r)
			lastDash = false
		default:
			if !lastDash && b.Len() > 0 {
				b.WriteByte('-')
				lastDash = true
			}
		}
		if b.Len() >= maxAliasLen {
			break
		}
	}
	out := strings.Trim(b.String(), "-")
	if len(out) > maxAliasLen {
		out = strings.Trim(out[:maxAliasLen], "-")
	}
	return out
}
