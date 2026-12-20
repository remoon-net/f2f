package pair

import (
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

const (
	LinkScheme = "we-local"
	LinkHost   = "pair"
)

// LinkPayload is the invite link payload. The 6-digit confirmation code is not
// part of the link.
type LinkPayload struct {
	Version   int      `json:"v"`
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	PublicKey string   `json:"public_key"`
	WhipURLs  []string `json:"whip_urls"`
	Secret    string   `json:"secret"`
}

func FormatLink(p LinkPayload) (string, error) {
	if p.Version == 0 {
		p.Version = LinkVersion
	}
	if p.Version != LinkVersion {
		return "", fmt.Errorf("%w: %d", ErrUnsupportedVersion, p.Version)
	}
	if err := validateLinkPayload(p); err != nil {
		return "", err
	}
	raw, err := json.Marshal(p)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrInvalidLink, err)
	}
	return LinkScheme + "://" + LinkHost + "?d=" + base64.RawURLEncoding.EncodeToString(raw), nil
}

func ParseLink(link string) (LinkPayload, error) {
	u, err := url.Parse(strings.TrimSpace(link))
	if err != nil || u.Scheme != LinkScheme || u.Host != LinkHost {
		return LinkPayload{}, ErrInvalidLink
	}
	encoded := u.Query().Get("d")
	if encoded == "" {
		return LinkPayload{}, fmt.Errorf("%w: missing payload", ErrInvalidLink)
	}
	raw, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return LinkPayload{}, fmt.Errorf("%w: bad payload encoding", ErrInvalidLink)
	}
	var p LinkPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return LinkPayload{}, fmt.Errorf("%w: bad payload", ErrInvalidLink)
	}
	if p.Version != LinkVersion {
		return LinkPayload{}, fmt.Errorf("%w: %d", ErrUnsupportedVersion, p.Version)
	}
	if err := validateLinkPayload(p); err != nil {
		return LinkPayload{}, err
	}
	return p, nil
}

func validateLinkPayload(p LinkPayload) error {
	if p.ID == "" {
		return fmt.Errorf("%w: missing id", ErrInvalidLink)
	}
	if p.Secret == "" {
		return fmt.Errorf("%w: missing secret", ErrInvalidLink)
	}
	pub, err := hex.DecodeString(p.PublicKey)
	if err != nil || len(pub) != 32 {
		return fmt.Errorf("%w: invalid public key", ErrInvalidLink)
	}
	return nil
}
