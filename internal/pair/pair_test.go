package pair

import (
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestManagerInviteLifecycle(t *testing.T) {
	m := NewManager()
	inv, err := m.Create()
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if inv.ID == "" || inv.Secret == "" {
		t.Fatalf("incomplete invite: %+v", inv)
	}
	if len(inv.Code) != CodeLength {
		t.Fatalf("code = %q, want %d digits", inv.Code, CodeLength)
	}
	for _, r := range inv.Code {
		if r < '0' || r > '9' {
			t.Fatalf("code = %q, not digits", inv.Code)
		}
	}
	if m.Len() != 1 {
		t.Fatalf("Len = %d, want 1", m.Len())
	}

	got, err := m.Get(inv.ID)
	if err != nil || got.ID != inv.ID || got.Code != inv.Code {
		t.Fatalf("Get = %+v, %v", got, err)
	}

	pub := []byte{1, 2, 3, 4}
	if err := m.SetPeerPublic(inv.ID, pub); err != nil {
		t.Fatalf("SetPeerPublic: %v", err)
	}
	got, err = m.Get(inv.ID)
	if err != nil || string(got.PeerPublic) != string(pub) {
		t.Fatalf("PeerPublic = %x, err=%v", got.PeerPublic, err)
	}

	wrong := "000000"
	if inv.Code == wrong {
		wrong = "111111"
	}
	if _, err := m.VerifyCode(inv.ID, wrong); !errors.Is(err, ErrInvalidCode) {
		t.Fatalf("first wrong code err = %v, want ErrInvalidCode", err)
	}
	if got, _ := m.Get(inv.ID); got.Attempts != 1 {
		t.Fatalf("attempts after first wrong = %d, want 1", got.Attempts)
	}
	if _, err := m.VerifyCode(inv.ID, wrong); !errors.Is(err, ErrInvalidCode) {
		t.Fatalf("second wrong code err = %v, want ErrInvalidCode", err)
	}
	if _, err := m.VerifyCode(inv.ID, wrong); !errors.Is(err, ErrTooManyAttempts) {
		t.Fatalf("third wrong code err = %v, want ErrTooManyAttempts", err)
	}
	if m.Len() != 1 {
		t.Fatalf("Len after max attempts = %d, want 1", m.Len())
	}
	if _, err := m.VerifyCode(inv.ID, inv.Code); !errors.Is(err, ErrTooManyAttempts) {
		t.Fatalf("verify after max attempts err = %v, want ErrTooManyAttempts", err)
	}
	regen, err := m.RegenerateCode(inv.ID)
	if err != nil {
		t.Fatalf("RegenerateCode: %v", err)
	}
	if regen.Code == inv.Code || regen.Attempts != 0 {
		t.Fatalf("regenerated invite = %+v, old code = %q", regen, inv.Code)
	}
	if _, err := m.VerifyCode(inv.ID, inv.Code); !errors.Is(err, ErrInvalidCode) {
		t.Fatalf("old code after regenerate err = %v, want ErrInvalidCode", err)
	}
	if _, err := m.VerifyCode(inv.ID, regen.Code); err != nil {
		t.Fatalf("new code err = %v", err)
	}
	m.Delete(inv.ID)
	if m.Len() != 0 {
		t.Fatalf("Len after delete = %d, want 0", m.Len())
	}
}

func TestManagerInviteExpiryAndRegenerate(t *testing.T) {
	m := NewManager()
	now := time.Date(2026, 12, 19, 0, 0, 0, 0, time.UTC)
	m.now = func() time.Time { return now }

	inv, err := m.Create()
	if err != nil {
		t.Fatal(err)
	}
	if inv.Expired(now) {
		t.Fatal("fresh invite reported expired")
	}
	now = now.Add(InviteTTL)
	if _, err := m.Get(inv.ID); !errors.Is(err, ErrInviteExpired) {
		t.Fatalf("Get after TTL err = %v, want ErrInviteExpired", err)
	}
	if m.Len() != 1 {
		t.Fatalf("Len after expiry = %d, want 1", m.Len())
	}
	if len(m.List()) != 1 {
		t.Fatalf("List after expiry = %d, want 1", len(m.List()))
	}
	if _, err := m.VerifyCode(inv.ID, inv.Code); !errors.Is(err, ErrInviteExpired) {
		t.Fatalf("VerifyCode after expiry err = %v, want ErrInviteExpired", err)
	}

	regen, err := m.RegenerateCode(inv.ID)
	if err != nil {
		t.Fatalf("RegenerateCode: %v", err)
	}
	if regen.Code == inv.Code || regen.Attempts != 0 || !regen.ExpiresAt.After(now) ||
		regen.Link != inv.Link || regen.Secret != inv.Secret || regen.ID != inv.ID {
		t.Fatalf("regenerated invite = %+v, old = %+v", regen, inv)
	}
	if _, err := m.VerifyCode(inv.ID, inv.Code); !errors.Is(err, ErrInvalidCode) {
		t.Fatalf("old code after regenerate err = %v, want ErrInvalidCode", err)
	}
	if _, err := m.VerifyCode(inv.ID, regen.Code); err != nil {
		t.Fatalf("new code err = %v", err)
	}
}

func TestManagerRestoreWithoutCode(t *testing.T) {
	m := NewManager()
	inv, err := m.Restore("f1", "secret", "bob")
	if err != nil {
		t.Fatalf("Restore: %v", err)
	}
	if inv.Code != "" || !inv.Expired(time.Now()) || inv.FriendID != "f1" || inv.Alias != "bob" {
		t.Fatalf("restored invite = %+v", inv)
	}
	regen, err := m.RegenerateCode("f1")
	if err != nil {
		t.Fatalf("RegenerateCode: %v", err)
	}
	if len(regen.Code) != CodeLength {
		t.Fatalf("regenerated code = %q", regen.Code)
	}
	existing, err := m.Restore("f1", "secret", "bob")
	if err != nil {
		t.Fatalf("Restore existing: %v", err)
	}
	if existing.Code != regen.Code || !existing.ExpiresAt.Equal(regen.ExpiresAt) {
		t.Fatalf("Restore replaced existing invite = %+v, want %+v", existing, regen)
	}
}

func TestLinkRoundTrip(t *testing.T) {
	pub := strings.Repeat("ab", 32)
	payload := LinkPayload{
		Version:   LinkVersion,
		ID:        "0123456789abcdef",
		Name:      "Alice",
		PublicKey: pub,
		WhipURLs:  []string{"wss://linker.example/whip/ep1", "wss://linker.example/whip/ep2"},
		Secret:    "secret-token",
	}
	link, err := FormatLink(payload)
	if err != nil {
		t.Fatalf("FormatLink: %v", err)
	}
	if !strings.HasPrefix(link, "we-local://pair?d=") {
		t.Fatalf("link = %q", link)
	}
	got, err := ParseLink(link)
	if err != nil {
		t.Fatalf("ParseLink: %v", err)
	}
	if got.Version != payload.Version || got.ID != payload.ID || got.Name != payload.Name ||
		got.PublicKey != payload.PublicKey || got.Secret != payload.Secret ||
		len(got.WhipURLs) != 2 || got.WhipURLs[0] != payload.WhipURLs[0] {
		t.Fatalf("round trip mismatch: %+v", got)
	}

	if _, err := FormatLink(LinkPayload{Version: 2, ID: "x", PublicKey: pub, Secret: "s"}); !errors.Is(err, ErrUnsupportedVersion) {
		t.Fatalf("unsupported version format err = %v", err)
	}
	if _, err := FormatLink(LinkPayload{ID: "x", PublicKey: "bad", Secret: "s"}); !errors.Is(err, ErrInvalidLink) {
		t.Fatalf("bad pubkey format err = %v", err)
	}

	if _, err := ParseLink("http://pair?d=" + base64.RawURLEncoding.EncodeToString([]byte("{}"))); !errors.Is(err, ErrInvalidLink) {
		t.Fatalf("bad scheme err = %v", err)
	}
	if _, err := ParseLink("we-local://pair"); !errors.Is(err, ErrInvalidLink) {
		t.Fatalf("missing payload err = %v", err)
	}
	if _, err := ParseLink("we-local://pair?d=!!!"); !errors.Is(err, ErrInvalidLink) {
		t.Fatalf("bad encoding err = %v", err)
	}
	badVersion := base64.RawURLEncoding.EncodeToString([]byte(`{"v":9,"id":"x","public_key":"` + pub + `","secret":"s"}`))
	if _, err := ParseLink("we-local://pair?d=" + badVersion); !errors.Is(err, ErrUnsupportedVersion) {
		t.Fatalf("bad version err = %v", err)
	}
	missingID := base64.RawURLEncoding.EncodeToString([]byte(`{"v":1,"public_key":"` + pub + `","secret":"s"}`))
	if _, err := ParseLink("we-local://pair?d=" + missingID); !errors.Is(err, ErrInvalidLink) {
		t.Fatalf("missing id err = %v", err)
	}
}

func TestDeriveAlias(t *testing.T) {
	cases := []struct {
		name     string
		display  string
		taken    map[string]bool
		expected string
	}{
		{"empty", "", nil, "friend"},
		{"simple", "Alice", nil, "alice"},
		{"symbols", "Alice Smith!", nil, "alice-smith"},
		{"non-ascii", "张三", nil, "friend"},
		{"dashes", "  --Alice__Smith--  ", nil, "alice-smith"},
		{"conflict", "Alice", map[string]bool{"alice": true}, "alice-2"},
		{"conflict twice", "Alice", map[string]bool{"alice": true, "alice-2": true}, "alice-3"},
		{"default conflict", "", map[string]bool{"friend": true}, "friend-2"},
		{"long", strings.Repeat("a", 50), nil, strings.Repeat("a", 32)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var taken func(string) bool
			if tc.taken != nil {
				taken = func(s string) bool { return tc.taken[s] }
			}
			got := DeriveAlias(tc.display, taken)
			if got != tc.expected {
				t.Fatalf("DeriveAlias(%q) = %q, want %q", tc.display, got, tc.expected)
			}
		})
	}

	long := strings.Repeat("b", 50)
	taken := map[string]bool{strings.Repeat("b", 32): true}
	got := DeriveAlias(long, func(s string) bool { return taken[s] })
	if len(got) > maxAliasLen || !strings.HasSuffix(got, "-2") {
		t.Fatalf("long conflict alias = %q", got)
	}
}

func TestGeneratePSKHex(t *testing.T) {
	a, err := GeneratePSKHex()
	if err != nil {
		t.Fatal(err)
	}
	b, err := GeneratePSKHex()
	if err != nil {
		t.Fatal(err)
	}
	if len(a) != 64 {
		t.Fatalf("psk hex len = %d, want 64", len(a))
	}
	if _, err := hex.DecodeString(a); err != nil {
		t.Fatalf("psk hex invalid: %v", err)
	}
	if a == b {
		t.Fatal("two generated PSKs are identical")
	}
}
