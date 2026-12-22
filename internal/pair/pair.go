package pair

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"sort"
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
	ID          string
	Secret      string
	Code        string
	Link        string
	DisplayName string
	Profile     string
	CreatedAt   time.Time
	ExpiresAt   time.Time
	Attempts    int
	PeerPublic  []byte
	FriendID    string
	Alias       string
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
	now := m.now()
	inv := &Invite{
		ID:        id,
		Secret:    secret,
		Code:      code,
		CreatedAt: now,
		ExpiresAt: now.Add(InviteTTL),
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

// SetFriend associates the invite with the host friend record and the
// placeholder alias used as the sdk peer name while pairing.
func (m *Manager) SetFriend(id, friendID, alias string) error {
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
	inv.FriendID = friendID
	inv.Alias = alias
	return nil
}

// SetDetails attaches presentation metadata to an active invite.
func (m *Manager) SetDetails(id, link, displayName, profile string) error {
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
	inv.Link = link
	inv.DisplayName = displayName
	inv.Profile = profile
	return nil
}

// List returns snapshots of all unexpired invites ordered by creation time.
func (m *Manager) List() []Invite {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := m.now()
	out := make([]Invite, 0, len(m.invites))
	for _, inv := range m.invites {
		if inv.Expired(now) {
			continue
		}
		out = append(out, inv.snapshot())
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].ID < out[j].ID
		}
		return out[i].CreatedAt.Before(out[j].CreatedAt)
	})
	return out
}

// Consume verifies the code and removes the invite atomically on success.
func (m *Manager) Consume(id, code string) (Invite, error) {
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
	delete(m.invites, id)
	return inv.snapshot(), nil
}

// SetPeerPublicByAlias records the peer static key for the invite whose
// placeholder alias matches alias.
func (m *Manager) SetPeerPublicByAlias(alias string, peerPublic []byte) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, inv := range m.invites {
		if inv.Alias == alias {
			inv.PeerPublic = append([]byte(nil), peerPublic...)
			return true
		}
	}
	return false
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

// Has reports whether an unexpired invite exists for id.
func (m *Manager) Has(id string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	inv, ok := m.invites[id]
	if !ok {
		return false
	}
	if inv.Expired(m.now()) {
		delete(m.invites, id)
		return false
	}
	return true
}

func (m *Manager) Delete(id string) {
	m.mu.Lock()
	delete(m.invites, id)
	m.mu.Unlock()
}

// Cleanup removes expired invites and returns how many were removed.
func (m *Manager) Cleanup() int {
	return len(m.CleanupExpired())
}

// CleanupExpired removes expired invites and returns their snapshots.
func (m *Manager) CleanupExpired() []Invite {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := m.now()
	var removed []Invite
	for id, inv := range m.invites {
		if inv.Expired(now) {
			removed = append(removed, inv.snapshot())
			delete(m.invites, id)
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
