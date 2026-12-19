package pair

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"sync"
	"time"
)

const (
	InviteTTL   = 5 * time.Minute
	MaxAttempts = 3
	CodeLength  = 6
	LinkVersion = 1

	DefaultAlias = "friend"
)

var (
	ErrInviteNotFound     = errors.New("pair: invite not found")
	ErrInviteExpired      = errors.New("pair: invite expired")
	ErrInvalidCode        = errors.New("pair: invalid pairing code")
	ErrTooManyAttempts    = errors.New("pair: too many attempts")
	ErrInvalidLink        = errors.New("pair: invalid invite link")
	ErrUnsupportedVersion = errors.New("pair: unsupported link version")
)

type Invite struct {
	ID         string
	Secret     string
	Code       string
	ExpiresAt  time.Time
	Attempts   int
	PeerPublic []byte
}

func (i Invite) Expired(now time.Time) bool { return !now.Before(i.ExpiresAt) }

func (i *Invite) snapshot() Invite {
	c := *i
	c.PeerPublic = append([]byte(nil), i.PeerPublic...)
	return c
}

// Manager keeps pairing invites in memory. Invites are single-use, expire after
// InviteTTL and allow at most MaxAttempts code checks.
type Manager struct {
	mu      sync.Mutex
	now     func() time.Time
	invites map[string]*Invite
}

func NewManager() *Manager {
	return &Manager{
		now:     time.Now,
		invites: make(map[string]*Invite),
	}
}

// Create generates a new invite with a random id, handshake secret and 6-digit
// confirmation code.
func (m *Manager) Create() (Invite, error) {
	id, err := randomHex(8)
	if err != nil {
		return Invite{}, err
	}
	secret, err := randomToken(32)
	if err != nil {
		return Invite{}, err
	}
	code, err := randomCode()
	if err != nil {
		return Invite{}, err
	}
	inv := &Invite{
		ID:        id,
		Secret:    secret,
		Code:      code,
		ExpiresAt: m.now().Add(InviteTTL),
	}
	m.mu.Lock()
	m.invites[id] = inv
	m.mu.Unlock()
	return inv.snapshot(), nil
}

func (m *Manager) Get(id string) (Invite, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	inv, ok := m.invites[id]
	if !ok {
		return Invite{}, ErrInviteNotFound
	}
	if inv.Expired(m.now()) {
		delete(m.invites, id)
		return Invite{}, ErrInviteExpired
	}
	return inv.snapshot(), nil
}

// VerifyCode checks the 6-digit code for invite id. Wrong codes consume an
// attempt; reaching MaxAttempts removes the invite.
func (m *Manager) VerifyCode(id, code string) (Invite, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	inv, ok := m.invites[id]
	if !ok {
		return Invite{}, ErrInviteNotFound
	}
	if inv.Expired(m.now()) {
		delete(m.invites, id)
		return Invite{}, ErrInviteExpired
	}
	if subtle.ConstantTimeCompare([]byte(inv.Code), []byte(code)) != 1 {
		inv.Attempts++
		if inv.Attempts >= MaxAttempts {
			delete(m.invites, id)
			return Invite{}, ErrTooManyAttempts
		}
		return Invite{}, ErrInvalidCode
	}
	return inv.snapshot(), nil
}

// SetPeerPublic records the peer static key observed during the pairing
// handshake.
func (m *Manager) SetPeerPublic(id string, peerPublic []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	inv, ok := m.invites[id]
	if !ok {
		return ErrInviteNotFound
	}
	if inv.Expired(m.now()) {
		delete(m.invites, id)
		return ErrInviteExpired
	}
	inv.PeerPublic = append([]byte(nil), peerPublic...)
	return nil
}

func (m *Manager) Delete(id string) {
	m.mu.Lock()
	delete(m.invites, id)
	m.mu.Unlock()
}

// Cleanup removes expired invites and returns how many were removed.
func (m *Manager) Cleanup() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := m.now()
	removed := 0
	for id, inv := range m.invites {
		if inv.Expired(now) {
			delete(m.invites, id)
			removed++
		}
	}
	return removed
}

func (m *Manager) Len() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.invites)
}

func randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("pair: random hex: %w", err)
	}
	return hex.EncodeToString(b), nil
}

func randomToken(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("pair: random token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func randomCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", fmt.Errorf("pair: random code: %w", err)
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}
