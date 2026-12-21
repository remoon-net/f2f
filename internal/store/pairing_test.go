package store

import (
	"net/http"
	"reflect"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

func TestFriendsPeerPublicOptionalAndPairingAPICreate(t *testing.T) {
	env := newTestEnv(t)
	col, err := env.app.FindCollectionByNameOrId(friendsCollection)
	if err != nil {
		t.Fatal(err)
	}
	field, ok := col.Fields.GetByName("peer_public").(*core.TextField)
	if !ok || field.Required {
		t.Fatalf("friends.peer_public = %#v, want optional text field", field)
	}

	status, raw := env.do(t, http.MethodPost, "/api/collections/friends/records", map[string]any{
		"alias":        "pending",
		"pairing_code": "invite-secret",
	})
	if status != http.StatusOK {
		t.Fatalf("create pairing friend status = %d, body = %s", status, raw)
	}
	created := decodeMap(t, raw)
	if created["peer_public"] != "" {
		t.Errorf("peer_public = %#v, want empty", created["peer_public"])
	}
	if created["pairing_code"] != "invite-secret" {
		t.Errorf("pairing_code = %#v", created["pairing_code"])
	}
	if created["has_psk"] != false {
		t.Errorf("has_psk = %#v, want false", created["has_psk"])
	}
	if priv, _ := created["identity_private"].(string); len(priv) != 64 {
		t.Errorf("superuser response identity_private = %#v, want 64 hex chars: %s", created["identity_private"], raw)
	}
}

func TestStorePairingFriendCreateAndComplete(t *testing.T) {
	env := newTestEnv(t)
	priv, pub, err := GenerateIdentityKeyPair()
	if err != nil {
		t.Fatalf("GenerateIdentityKeyPair: %v", err)
	}
	created, err := env.st.CreatePairingFriend(PairingFriendInput{
		Alias:           "pair-0123456789abcdef",
		IdentityPrivate: priv,
		IdentityPublic:  pub,
		PairingCode:     "invite-secret",
		Enabled:         true,
	})
	if err != nil {
		t.Fatalf("CreatePairingFriend: %v", err)
	}
	if created.ID == "" || created.Alias != "pair-0123456789abcdef" || created.IdentityPrivate != priv ||
		created.IdentityPublic != pub || created.PairingCode != "invite-secret" ||
		created.PeerPublic != "" || created.PSK != "" || !created.Enabled {
		t.Fatalf("created pairing friend = %+v", created)
	}

	found, err := env.st.FindFriend(created.ID)
	if err != nil {
		t.Fatalf("FindFriend: %v", err)
	}
	if found.IdentityPrivate != priv || found.IdentityPublic != pub || found.PeerPublic != "" {
		t.Fatalf("stored pairing friend = %+v", found)
	}

	peerPub := strings.Repeat("ab", 32)
	psk := strings.Repeat("cd", 32)
	completed, err := env.st.CompletePairingFriend(created.ID, PairingFriendInput{
		Alias:       "bob",
		DisplayName: "Bob",
		PeerPublic:  peerPub,
		PSK:         psk,
		WhipURLs:    []string{"wss://whip/bob"},
		Enabled:     true,
	})
	if err != nil {
		t.Fatalf("CompletePairingFriend: %v", err)
	}
	if completed.Alias != "bob" || completed.DisplayName != "Bob" ||
		completed.PeerPublic != peerPub || completed.PSK != psk ||
		completed.PairingCode != "" || !reflect.DeepEqual(completed.WhipURLs, []string{"wss://whip/bob"}) ||
		completed.IdentityPrivate != priv || completed.IdentityPublic != pub || !completed.Enabled {
		t.Fatalf("completed pairing friend = %+v", completed)
	}

	rec, err := env.app.FindRecordById(friendsCollection, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if rec.GetString("pairing_code") != "" {
		t.Errorf("stored pairing_code = %q, want empty", rec.GetString("pairing_code"))
	}
	if !rec.GetBool("has_psk") {
		t.Error("has_psk = false after pairing completion")
	}

	friends, err := env.st.ListFriends()
	if err != nil {
		t.Fatal(err)
	}
	if len(friends) != 1 || friends[0].Alias != "bob" || friends[0].PeerPublic != peerPub || friends[0].PSK != psk {
		t.Fatalf("ListFriends = %+v", friends)
	}

	if err := env.st.DeleteFriend(created.ID); err != nil {
		t.Fatalf("DeleteFriend: %v", err)
	}
	if _, err := env.st.FindFriend(created.ID); err == nil {
		t.Fatal("deleted friend still found")
	}
}

func TestCreatePairedFriendWithPSKOnly(t *testing.T) {
	env := newTestEnv(t)
	priv, pub, err := GenerateIdentityKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	peerPub := strings.Repeat("ef", 32)
	psk := strings.Repeat("12", 32)
	created, err := env.st.CreatePairingFriend(PairingFriendInput{
		Alias:           "alice",
		DisplayName:     "Alice",
		IdentityPrivate: priv,
		IdentityPublic:  pub,
		PeerPublic:      peerPub,
		PSK:             psk,
		WhipURLs:        []string{"wss://whip/alice"},
		Enabled:         true,
	})
	if err != nil {
		t.Fatalf("CreatePairingFriend: %v", err)
	}
	if created.PairingCode != "" || created.PSK != psk || created.PeerPublic != peerPub || created.Alias != "alice" {
		t.Fatalf("paired friend = %+v", created)
	}
	rec, err := env.app.FindRecordById(friendsCollection, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !rec.GetBool("has_psk") {
		t.Error("has_psk = false for psk-only paired friend")
	}
}

func TestCreatePairingFriendRequiresSecret(t *testing.T) {
	env := newTestEnv(t)
	priv, pub, err := GenerateIdentityKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.st.CreatePairingFriend(PairingFriendInput{
		Alias:           "pair-nosecret",
		IdentityPrivate: priv,
		IdentityPublic:  pub,
		Enabled:         true,
	}); err == nil {
		t.Fatal("CreatePairingFriend accepted friend without psk or pairing_code")
	}
}
