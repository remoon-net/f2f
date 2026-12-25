package store

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// PairingFriendInput describes a friend relationship created or completed by
// the pairing flow. Identity fields are explicit so callers can use the same
// keys for the pairing handshake before persisting the friend.
type PairingFriendInput struct {
	Alias           string
	DisplayName     string
	IdentityPrivate string
	IdentityPublic  string
	PeerPublic      string
	PairingCode     string
	PSK             string
	Profile         string
	WhipURLs        []string
	OnDemand        *bool
	Enabled         bool
}

func friendFromRecord(rec *core.Record) Friend {
	var whipURLs []string
	_ = rec.UnmarshalJSONField("whip_urls", &whipURLs)
	return Friend{
		ID:              rec.Id,
		Alias:           rec.GetString("alias"),
		DisplayName:     rec.GetString("display_name"),
		IdentityPrivate: rec.GetString("identity_private"),
		IdentityPublic:  rec.GetString("identity_public"),
		PeerPublic:      rec.GetString("peer_public"),
		PSK:             rec.GetString("psk"),
		PairingCode:     rec.GetString("pairing_code"),
		Profile:         rec.GetString("profile"),
		WhipURLs:        whipURLs,
		OnDemand:        rec.GetBool("on_demand"),
		Enabled:         rec.GetBool("enabled"),
	}
}

func (s *Store) FindFriend(id string) (*Friend, error) {
	rec, err := s.app.FindRecordById(friendsCollection, id)
	if err != nil {
		return nil, err
	}
	f := friendFromRecord(rec)
	return &f, nil
}

// CreatePairingFriend inserts a friend record with explicit identity keys. Used
// by the pairing flow where the identity must match the handshake keys.
func (s *Store) CreatePairingFriend(in PairingFriendInput) (*Friend, error) {
	col, err := s.app.FindCollectionByNameOrId(friendsCollection)
	if err != nil {
		return nil, err
	}
	rec := core.NewRecord(col)
	rec.Set("alias", in.Alias)
	rec.Set("display_name", in.DisplayName)
	rec.Set("identity_private", in.IdentityPrivate)
	rec.Set("identity_public", in.IdentityPublic)
	rec.Set("peer_public", in.PeerPublic)
	rec.Set("pairing_code", in.PairingCode)
	rec.Set("psk", in.PSK)
	if in.Profile != "" {
		rec.Set("profile", in.Profile)
	}
	if in.WhipURLs != nil {
		rec.Set("whip_urls", in.WhipURLs)
	}
	if in.OnDemand != nil {
		rec.Set("on_demand", *in.OnDemand)
	} else {
		rec.Set("on_demand", true)
	}
	rec.Set("enabled", in.Enabled)
	if err := s.app.Save(rec); err != nil {
		return nil, err
	}
	f := friendFromRecord(rec)
	return &f, nil
}

// CompletePairingFriend finalizes a pairing friend after the handshake: it
// writes the peer public key and PSK, applies the final alias/display metadata
// and clears the pairing code.
func (s *Store) CompletePairingFriend(id string, in PairingFriendInput) (*Friend, error) {
	rec, err := s.app.FindRecordById(friendsCollection, id)
	if err != nil {
		return nil, err
	}
	if in.Alias != "" {
		rec.Set("alias", in.Alias)
	}
	rec.Set("display_name", in.DisplayName)
	rec.Set("peer_public", in.PeerPublic)
	rec.Set("psk", in.PSK)
	rec.Set("pairing_code", "")
	if in.WhipURLs != nil {
		rec.Set("whip_urls", in.WhipURLs)
	}
	rec.Set("enabled", true)
	if err := s.app.Save(rec); err != nil {
		return nil, err
	}
	f := friendFromRecord(rec)
	return &f, nil
}

func (s *Store) DeleteFriend(id string) error {
	rec, err := s.app.FindRecordById(friendsCollection, id)
	if err != nil {
		return err
	}
	return s.app.Delete(rec)
}

func GenerateIdentityKeyPair() (privateHex, publicHex string, err error) {
	return generateIdentityKeyPair()
}
