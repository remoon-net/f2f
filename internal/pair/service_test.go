package pair

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"remoon.net/we-local/sdk"

	"remoon.net/we/internal/store"
)

type fakeStore struct {
	settings store.Settings
	friends  []store.Friend
	linkers  []store.Linker
	profiles []store.PolicyProfile
	nextID   int
}

func (s *fakeStore) GetSettings() (store.Settings, error) { return s.settings, nil }

func (s *fakeStore) ListFriends() ([]store.Friend, error) {
	return append([]store.Friend(nil), s.friends...), nil
}

func (s *fakeStore) ListLinkers() ([]store.Linker, error) {
	return append([]store.Linker(nil), s.linkers...), nil
}

func (s *fakeStore) ListProfiles() ([]store.PolicyProfile, error) {
	return append([]store.PolicyProfile(nil), s.profiles...), nil
}

func (s *fakeStore) FindFriend(id string) (*store.Friend, error) {
	for i := range s.friends {
		if s.friends[i].ID == id {
			f := s.friends[i]
			return &f, nil
		}
	}
	return nil, fmt.Errorf("friend %q not found", id)
}

func (s *fakeStore) CreatePairingFriend(in store.PairingFriendInput) (*store.Friend, error) {
	s.nextID++
	f := store.Friend{
		ID:              fmt.Sprintf("f%d", s.nextID),
		Alias:           in.Alias,
		DisplayName:     in.DisplayName,
		IdentityPrivate: in.IdentityPrivate,
		IdentityPublic:  in.IdentityPublic,
		PeerPublic:      in.PeerPublic,
		PSK:             in.PSK,
		PairingCode:     in.PairingCode,
		Profile:         in.Profile,
		WhipURLs:        append([]string(nil), in.WhipURLs...),
		OnDemand:        in.OnDemand == nil || *in.OnDemand,
		Enabled:         in.Enabled,
	}
	s.friends = append(s.friends, f)
	return &f, nil
}

func (s *fakeStore) CompletePairingFriend(id string, in store.PairingFriendInput) (*store.Friend, error) {
	for i := range s.friends {
		if s.friends[i].ID != id {
			continue
		}
		if in.Alias != "" {
			s.friends[i].Alias = in.Alias
		}
		s.friends[i].DisplayName = in.DisplayName
		s.friends[i].PeerPublic = in.PeerPublic
		s.friends[i].PSK = in.PSK
		s.friends[i].PairingCode = ""
		if in.WhipURLs != nil {
			s.friends[i].WhipURLs = append([]string(nil), in.WhipURLs...)
		}
		s.friends[i].Enabled = true
		f := s.friends[i]
		return &f, nil
	}
	return nil, fmt.Errorf("friend %q not found", id)
}

func (s *fakeStore) OnAction(string, string, func(string) error) {}

func (s *fakeStore) DeleteFriend(id string) error {
	for i := range s.friends {
		if s.friends[i].ID == id {
			s.friends = append(s.friends[:i], s.friends[i+1:]...)
			return nil
		}
	}
	return nil
}

type fakeNode struct {
	peers    map[string]sdk.PeerConfig
	removed  []string
	onPaired func(name string, peerPublic []byte)
	do       func(*http.Request) (*http.Response, error)
}

func (n *fakeNode) AddPeer(p sdk.PeerConfig) error {
	if _, ok := n.peers[p.Name]; ok {
		return fmt.Errorf("peer %q already exists", p.Name)
	}
	n.peers[p.Name] = p
	return nil
}

func (n *fakeNode) RemovePeer(name string) error {
	n.removed = append(n.removed, name)
	delete(n.peers, name)
	return nil
}

func (n *fakeNode) Do(req *http.Request) (*http.Response, error) {
	if n.do != nil {
		return n.do(req)
	}
	return nil, errors.New("not implemented")
}

func (n *fakeNode) SetOnPaired(fn func(name string, peerPublic []byte)) { n.onPaired = fn }

type fakeRouter struct {
	services map[string]http.Handler
}

func (r *fakeRouter) SetInternalService(name string, handler http.Handler) error {
	if r.services == nil {
		r.services = make(map[string]http.Handler)
	}
	r.services[name] = handler
	return nil
}

func newTestService(linkers ...store.Linker) (*Service, *fakeStore, *fakeNode, *fakeRouter) {
	st := &fakeStore{
		settings: store.Settings{Name: "Alice"},
		linkers:  linkers,
	}
	node := &fakeNode{peers: make(map[string]sdk.PeerConfig)}
	router := &fakeRouter{}
	return NewService(st, node, router), st, node, router
}

func TestCreateInviteRequiresWhipURL(t *testing.T) {
	svc, _, _, _ := newTestService()
	if _, err := svc.CreateInvite(InviteOptions{Alias: "bob"}); !errors.Is(err, ErrNoWhipURLs) {
		t.Fatalf("CreateInvite without linker err = %v, want ErrNoWhipURLs", err)
	}
	svc, _, _, _ = newTestService(
		store.Linker{ID: "l1", Linker: "ws://link/1", Disabled: true, Whip: "wss://whip/1"},
		store.Linker{ID: "l2", Linker: "ws://link/2", Whip: ""},
	)
	if _, err := svc.CreateInvite(InviteOptions{Alias: "bob"}); !errors.Is(err, ErrNoWhipURLs) {
		t.Fatalf("CreateInvite with disabled linkers err = %v, want ErrNoWhipURLs", err)
	}
}

func TestCreateInviteAndRegisterInternalService(t *testing.T) {
	svc, st, _, router := newTestService(
		store.Linker{ID: "l1", Linker: "ws://link/1", Whip: "wss://whip/1"},
		store.Linker{ID: "l2", Linker: "ws://link/2", Whip: "wss://whip/2"},
	)
	if err := svc.Register(); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if router.services[PairServiceName] == nil {
		t.Fatal("internal _pair handler not registered")
	}

	resp, err := svc.CreateInvite(InviteOptions{Alias: "bob"})
	if err != nil {
		t.Fatalf("CreateInvite: %v", err)
	}
	if resp.InviteID == "" || resp.Code == "" || !strings.HasPrefix(resp.Link, "we-local://pair?d=") {
		t.Fatalf("invite response = %+v", resp)
	}
	if !resp.ExpiresAt.After(time.Now()) {
		t.Fatalf("expires_at = %v", resp.ExpiresAt)
	}
	link, err := ParseLink(resp.Link)
	if err != nil {
		t.Fatalf("parse link: %v", err)
	}
	if link.ID != resp.InviteID || link.Name != "Alice" || len(link.WhipURLs) != 2 {
		t.Fatalf("link payload = %+v", link)
	}
	if len(st.friends) != 1 {
		t.Fatalf("pending friends = %+v", st.friends)
	}
	f := st.friends[0]
	if f.Alias != "bob" || f.PairingCode != link.Secret || f.PeerPublic != "" {
		t.Fatalf("pending friend = %+v", f)
	}
}

func joinInternalRequest(t *testing.T, req joinWireRequest) *http.Request {
	t.Helper()
	body, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	reqCtx, cancel := context.WithCancel(context.Background())
	cancel()
	httpReq := httptest.NewRequest(http.MethodPost, "/pair/join", bytes.NewReader(body))
	return httpReq.WithContext(reqCtx)
}

func TestInternalJoinSuccessAndReuse(t *testing.T) {
	svc, st, _, _ := newTestService(store.Linker{ID: "l1", Linker: "ws://link/1", Whip: "wss://whip/1"})
	inv, err := svc.CreateInvite(InviteOptions{Alias: "bob", DisplayName: "Bob"})
	if err != nil {
		t.Fatalf("CreateInvite: %v", err)
	}
	bPub := strings.Repeat("ab", 32)
	if err := st.fromManager(svc, inv.InviteID, bPub); err != nil {
		t.Fatal(err)
	}

	rec := httptest.NewRecorder()
	svc.handleInternalJoin(rec, joinInternalRequest(t, joinWireRequest{
		InviteID:    inv.InviteID,
		Code:        inv.Code,
		PublicKey:   bPub,
		DisplayName: "Bob",
		WhipURLs:    []string{"wss://whip/b"},
	}))
	if rec.Code != http.StatusOK {
		t.Fatalf("join status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var wire joinWireResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &wire); err != nil {
		t.Fatal(err)
	}
	if psk, err := hex.DecodeString(wire.PSK); err != nil || len(psk) != 32 {
		t.Fatalf("response psk = %q, err=%v", wire.PSK, err)
	}
	if len(st.friends) != 1 {
		t.Fatalf("friends = %+v", st.friends)
	}
	f := st.friends[0]
	if f.Alias != "bob" || f.DisplayName != "Bob" || f.PeerPublic != bPub ||
		f.PSK != wire.PSK || f.PairingCode != "" ||
		!reflect.DeepEqual(f.WhipURLs, []string{"wss://whip/b"}) {
		t.Fatalf("completed friend = %+v", f)
	}

	rec = httptest.NewRecorder()
	svc.handleInternalJoin(rec, joinInternalRequest(t, joinWireRequest{
		InviteID:  inv.InviteID,
		Code:      inv.Code,
		PublicKey: bPub,
		WhipURLs:  []string{"wss://whip/b"},
	}))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("reuse status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload["status"] != float64(http.StatusNotFound) || payload["message"] == "" {
		t.Fatalf("reuse error payload = %v", payload)
	}
}

func TestInternalJoinAllowsEmptyWhipURLs(t *testing.T) {
	svc, st, _, _ := newTestService(store.Linker{ID: "l1", Linker: "ws://link/1", Whip: "wss://whip/1"})
	inv, err := svc.CreateInvite(InviteOptions{Alias: "bob"})
	if err != nil {
		t.Fatalf("CreateInvite: %v", err)
	}
	bPub := strings.Repeat("ab", 32)
	if err := st.fromManager(svc, inv.InviteID, bPub); err != nil {
		t.Fatal(err)
	}

	rec := httptest.NewRecorder()
	svc.handleInternalJoin(rec, joinInternalRequest(t, joinWireRequest{
		InviteID:    inv.InviteID,
		Code:        inv.Code,
		PublicKey:   bPub,
		DisplayName: "Bob",
	}))
	if rec.Code != http.StatusOK {
		t.Fatalf("join status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if len(st.friends) != 1 || len(st.friends[0].WhipURLs) != 0 {
		t.Fatalf("completed friend = %+v, want empty whip_urls", st.friends)
	}
}

func TestJoinWithoutLocalWhipURLs(t *testing.T) {
	svc, _, node, _ := newTestService()
	link, err := FormatLink(LinkPayload{
		Version:   LinkVersion,
		ID:        "1234567890abcdef",
		Name:      "Alice",
		PublicKey: strings.Repeat("ab", 32),
		WhipURLs:  []string{"wss://whip/a"},
		Secret:    "secret",
	})
	if err != nil {
		t.Fatalf("FormatLink: %v", err)
	}
	var wire joinWireRequest
	node.do = func(req *http.Request) (*http.Response, error) {
		body, readErr := io.ReadAll(req.Body)
		if readErr != nil {
			return nil, readErr
		}
		if err := json.Unmarshal(body, &wire); err != nil {
			return nil, err
		}
		return &http.Response{
			StatusCode: http.StatusBadRequest,
			Body:       io.NopCloser(strings.NewReader(`{"status":400,"message":"配对码错误"}`)),
			Header:     http.Header{},
		}, nil
	}
	_, err = svc.Join(context.Background(), JoinRequest{Link: link, Code: "123456", Alias: "alice"})
	var remote *RemoteError
	if !errors.As(err, &remote) || remote.Status != http.StatusBadRequest {
		t.Fatalf("Join err = %v, want RemoteError 400", err)
	}
	if len(wire.WhipURLs) != 0 {
		t.Fatalf("join wire whip_urls = %v, want empty", wire.WhipURLs)
	}
}

func TestInternalJoinExpiredCleanup(t *testing.T) {
	svc, st, _, _ := newTestService(store.Linker{ID: "l1", Linker: "ws://link/1", Whip: "wss://whip/1"})
	now := time.Date(2026, 12, 19, 0, 0, 0, 0, time.UTC)
	svc.manager.now = func() time.Time { return now }
	inv, err := svc.CreateInvite(InviteOptions{Alias: "bob"})
	if err != nil {
		t.Fatal(err)
	}
	if len(st.friends) != 1 {
		t.Fatalf("friends after invite = %+v", st.friends)
	}
	now = now.Add(InviteTTL + time.Second)

	rec := httptest.NewRecorder()
	svc.handleInternalJoin(rec, joinInternalRequest(t, joinWireRequest{
		InviteID:  inv.InviteID,
		Code:      inv.Code,
		PublicKey: strings.Repeat("ab", 32),
		WhipURLs:  []string{"wss://whip/b"},
	}))
	if rec.Code != http.StatusGone {
		t.Fatalf("expired status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if len(st.friends) != 1 {
		t.Fatalf("pending friend should be retained after expiry: %+v", st.friends)
	}
}

func TestInternalJoinWrongCodeAttempts(t *testing.T) {
	svc, st, _, _ := newTestService(store.Linker{ID: "l1", Linker: "ws://link/1", Whip: "wss://whip/1"})
	inv, err := svc.CreateInvite(InviteOptions{Alias: "bob"})
	if err != nil {
		t.Fatal(err)
	}
	bPub := strings.Repeat("ab", 32)
	if err := st.fromManager(svc, inv.InviteID, bPub); err != nil {
		t.Fatal(err)
	}
	wrong := "000000"
	if inv.Code == wrong {
		wrong = "111111"
	}
	for attempt := 1; attempt <= MaxAttempts; attempt++ {
		rec := httptest.NewRecorder()
		svc.handleInternalJoin(rec, joinInternalRequest(t, joinWireRequest{
			InviteID:  inv.InviteID,
			Code:      wrong,
			PublicKey: bPub,
			WhipURLs:  []string{"wss://whip/b"},
		}))
		want := http.StatusBadRequest
		if attempt == MaxAttempts {
			want = http.StatusTooManyRequests
		}
		if rec.Code != want {
			t.Fatalf("attempt %d status = %d, want %d; body = %s", attempt, rec.Code, want, rec.Body.String())
		}
		var payload struct {
			Data map[string]any `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
			t.Fatal(err)
		}
		if attempt < MaxAttempts {
			if payload.Data["attempts_remaining"] != float64(MaxAttempts-attempt) {
				t.Fatalf("attempt %d data = %v", attempt, payload.Data)
			}
		}
	}
	if len(st.friends) != 1 {
		t.Fatalf("pending friend should be retained after max attempts: %+v", st.friends)
	}
}

func TestInternalJoinMissingHandshakeAndKeyMismatch(t *testing.T) {
	svc, st, _, _ := newTestService(store.Linker{ID: "l1", Linker: "ws://link/1", Whip: "wss://whip/1"})
	inv, err := svc.CreateInvite(InviteOptions{Alias: "bob"})
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	svc.handleInternalJoin(rec, joinInternalRequest(t, joinWireRequest{
		InviteID:  inv.InviteID,
		Code:      inv.Code,
		PublicKey: strings.Repeat("ab", 32),
		WhipURLs:  []string{"wss://whip/b"},
	}))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("missing handshake status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if len(st.friends) != 1 {
		t.Fatalf("pending friend should be retained after missing handshake: %+v", st.friends)
	}

	inv2, err := svc.CreateInvite(InviteOptions{Alias: "carol"})
	if err != nil {
		t.Fatal(err)
	}
	bPub := strings.Repeat("cd", 32)
	if err := st.fromManager(svc, inv2.InviteID, bPub); err != nil {
		t.Fatal(err)
	}
	rec = httptest.NewRecorder()
	svc.handleInternalJoin(rec, joinInternalRequest(t, joinWireRequest{
		InviteID:  inv2.InviteID,
		Code:      inv2.Code,
		PublicKey: strings.Repeat("ef", 32),
		WhipURLs:  []string{"wss://whip/b"},
	}))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("key mismatch status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if len(st.friends) != 2 {
		t.Fatalf("pending friend should be retained after mismatch: %+v", st.friends)
	}
}

func TestServeJoinErrorMapping(t *testing.T) {
	svc, _, node, _ := newTestService(store.Linker{ID: "l1", Linker: "ws://link/1", Whip: "wss://whip/1"})
	svc.manager.now = func() time.Time { return time.Now() }
	inv, err := svc.CreateInvite(InviteOptions{Alias: "bob"})
	if err != nil {
		t.Fatal(err)
	}

	node.do = func(req *http.Request) (*http.Response, error) {
		body := `{"status":400,"message":"配对码错误","data":{"attempts_remaining":2}}`
		return &http.Response{
			StatusCode: http.StatusBadRequest,
			Body:       io.NopCloser(strings.NewReader(body)),
			Header:     http.Header{},
		}, nil
	}
	reqBody, _ := json.Marshal(JoinRequest{Link: inv.Link, Code: "123456", Alias: "alice"})
	req := httptest.NewRequest(http.MethodPost, "/api/welocal/pair/join", bytes.NewReader(reqBody))
	rec := httptest.NewRecorder()
	svc.ServeJoin(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("ServeJoin remote error status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var payload struct {
		Message string         `json:"message"`
		Data    map[string]any `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Message != "配对码错误" || payload.Data["attempts_remaining"] != float64(2) {
		t.Fatalf("ServeJoin error payload = %+v", payload)
	}
}

func TestJoinStoresConfiguredAliasAndDisplayName(t *testing.T) {
	svc, st, node, _ := newTestService(store.Linker{ID: "l1", Linker: "ws://link/1", Whip: "wss://whip/1"})
	st.settings.Name = "Local Me"
	st.profiles = append(st.profiles, store.PolicyProfile{ID: "p1", Name: "Custom", DirectPolicy: store.DirectPolicyRelayOnly})
	link, err := FormatLink(LinkPayload{
		Version:   LinkVersion,
		ID:        "1234567890abcdef",
		Name:      "Remote Alice",
		PublicKey: strings.Repeat("ab", 32),
		WhipURLs:  []string{"wss://whip/a"},
		Secret:    "secret",
	})
	if err != nil {
		t.Fatalf("FormatLink: %v", err)
	}
	var wire joinWireRequest
	node.do = func(req *http.Request) (*http.Response, error) {
		body, readErr := io.ReadAll(req.Body)
		if readErr != nil {
			return nil, readErr
		}
		if err := json.Unmarshal(body, &wire); err != nil {
			return nil, err
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(`{"psk":"` + strings.Repeat("cd", 32) + `"}`)),
			Header:     http.Header{},
		}, nil
	}
	onDemand := false
	resp, err := svc.Join(context.Background(), JoinRequest{
		Link:         link,
		Code:         "123456",
		Alias:        "my-alice",
		DisplayName:  "My Alice",
		Profile:      "p1",
		PeerWhipURLs: []string{"wss://whip/custom"},
		OnDemand:     &onDemand,
	})
	if err != nil {
		t.Fatalf("Join: %v", err)
	}
	if resp.Friend.Alias != "my-alice" || resp.Friend.DisplayName != "My Alice" {
		t.Fatalf("join response friend = %+v", resp.Friend)
	}
	if len(st.friends) != 1 || st.friends[0].Alias != "my-alice" || st.friends[0].DisplayName != "My Alice" || st.friends[0].Profile != "p1" ||
		!reflect.DeepEqual(st.friends[0].WhipURLs, []string{"wss://whip/custom"}) || st.friends[0].OnDemand {
		t.Fatalf("local friends = %+v", st.friends)
	}
	if wire.DisplayName != "Local Me" {
		t.Fatalf("join wire display_name = %q, want local settings name", wire.DisplayName)
	}
}

func TestJoinValidatesAliasAndDisplayName(t *testing.T) {
	svc, st, node, _ := newTestService(store.Linker{ID: "l1", Linker: "ws://link/1", Whip: "wss://whip/1"})
	st.friends = append(st.friends, store.Friend{ID: "f0", Alias: "taken"})
	link, err := FormatLink(LinkPayload{
		Version:   LinkVersion,
		ID:        "1234567890abcdef",
		Name:      "Alice",
		PublicKey: strings.Repeat("ab", 32),
		WhipURLs:  []string{"wss://whip/a"},
		Secret:    "secret",
	})
	if err != nil {
		t.Fatalf("FormatLink: %v", err)
	}
	cases := []struct {
		name string
		req  JoinRequest
		want error
	}{
		{name: "missing alias", req: JoinRequest{Link: link, Code: "123456"}, want: ErrInvalidAlias},
		{name: "invalid alias", req: JoinRequest{Link: link, Code: "123456", Alias: "Bad Alias"}, want: ErrInvalidAlias},
		{name: "taken alias", req: JoinRequest{Link: link, Code: "123456", Alias: "taken"}, want: ErrAliasTaken},
		{name: "long display name", req: JoinRequest{Link: link, Code: "123456", Alias: "alice", DisplayName: strings.Repeat("a", 101)}, want: ErrInvalidName},
		{name: "unknown profile", req: JoinRequest{Link: link, Code: "123456", Alias: "alice", Profile: "missing"}, want: ErrProfileNotFound},
	}
	for _, tc := range cases {
		if _, err := svc.Join(context.Background(), tc.req); !errors.Is(err, tc.want) {
			t.Fatalf("%s err = %v, want %v", tc.name, err, tc.want)
		}
	}
	if len(node.peers) != 0 {
		t.Fatalf("validation should not add peers: %+v", node.peers)
	}

	reqBody, _ := json.Marshal(JoinRequest{Link: link, Code: "123456", Alias: "Bad Alias"})
	rec := httptest.NewRecorder()
	svc.ServeJoin(rec, httptest.NewRequest(http.MethodPost, "/api/welocal/pair/join", bytes.NewReader(reqBody)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("ServeJoin invalid alias status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var payload struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Data["alias"] == nil {
		t.Fatalf("ServeJoin invalid alias data = %+v", payload.Data)
	}
}

// fromManager sets the handshake peer key on an active invite, simulating the
// sdk OnPaired callback before the join request is handled.
func (s *fakeStore) fromManager(svc *Service, inviteID, pubHex string) error {
	pub, err := hex.DecodeString(pubHex)
	if err != nil {
		return err
	}
	inv, err := svc.manager.Get(inviteID)
	if err != nil {
		return err
	}
	if !svc.manager.SetPeerPublicByAlias(inv.Alias, pub) {
		return fmt.Errorf("invite %q not found by alias", inviteID)
	}
	return nil
}

func TestCreateInviteWithOptionsAndListInvites(t *testing.T) {
	svc, st, _, _ := newTestService(store.Linker{ID: "l1", Linker: "ws://link/1", Whip: "wss://whip/1"})
	st.profiles = []store.PolicyProfile{{ID: "p1", Name: "工作"}}

	resp, err := svc.CreateInvite(InviteOptions{
		Alias:       "bob",
		DisplayName: "Bob",
		Profile:     "p1",
	})
	if err != nil {
		t.Fatalf("CreateInviteWithOptions: %v", err)
	}
	if resp.Alias != "bob" || resp.DisplayName != "Bob" || resp.Profile != "p1" {
		t.Fatalf("invite response = %+v", resp)
	}
	if len(st.friends) != 1 || st.friends[0].Alias != "bob" || st.friends[0].DisplayName != "Bob" ||
		st.friends[0].Profile != "p1" {
		t.Fatalf("pending friend = %+v", st.friends)
	}

	list, err := svc.ListInvites()
	if err != nil {
		t.Fatalf("ListInvites: %v", err)
	}
	if len(list.Items) != 1 || list.Items[0].InviteID != resp.InviteID ||
		list.Items[0].Alias != "bob" || list.Items[0].DisplayName != "Bob" ||
		list.Items[0].Profile != "p1" || list.Items[0].Link != resp.Link {
		t.Fatalf("invite list = %+v", list)
	}

}

func TestCreateInviteValidation(t *testing.T) {
	svc, st, _, _ := newTestService(store.Linker{ID: "l1", Linker: "ws://link/1", Whip: "wss://whip/1"})
	st.profiles = []store.PolicyProfile{{ID: "p1", Name: "工作"}}
	if _, err := svc.CreateInvite(InviteOptions{Alias: "Bad Alias"}); !errors.Is(err, ErrInvalidAlias) {
		t.Fatalf("invalid alias err = %v, want ErrInvalidAlias", err)
	}
	if _, err := svc.CreateInvite(InviteOptions{Alias: "bob", Profile: "missing"}); !errors.Is(err, ErrProfileNotFound) {
		t.Fatalf("missing profile err = %v, want ErrProfileNotFound", err)
	}
	if _, err := svc.CreateInvite(InviteOptions{Alias: "bob"}); err != nil {
		t.Fatalf("first create: %v", err)
	}
	if _, err := svc.CreateInvite(InviteOptions{Alias: "bob"}); !errors.Is(err, ErrAliasTaken) {
		t.Fatalf("duplicate alias err = %v, want ErrAliasTaken", err)
	}

	if _, err := svc.CreateInvite(InviteOptions{}); !errors.Is(err, ErrInvalidAlias) {
		t.Fatalf("empty alias err = %v, want ErrInvalidAlias", err)
	}
}

func TestInternalJoinKeepsConfiguredAliasAndDisplayName(t *testing.T) {
	svc, st, _, _ := newTestService(store.Linker{ID: "l1", Linker: "ws://link/1", Whip: "wss://whip/1"})
	st.profiles = []store.PolicyProfile{{ID: "p1", Name: "工作"}}
	inv, err := svc.CreateInvite(InviteOptions{Alias: "bob", DisplayName: "Bob", Profile: "p1"})
	if err != nil {
		t.Fatal(err)
	}
	bPub := strings.Repeat("ab", 32)
	pubBytes, _ := hex.DecodeString(bPub)
	if !svc.manager.SetPeerPublicByAlias("bob", pubBytes) {
		t.Fatal("SetPeerPublicByAlias failed")
	}

	rec := httptest.NewRecorder()
	svc.handleInternalJoin(rec, joinInternalRequest(t, joinWireRequest{
		InviteID:    inv.InviteID,
		Code:        inv.Code,
		PublicKey:   bPub,
		DisplayName: "Remote Name",
		WhipURLs:    []string{"wss://whip/b"},
	}))
	if rec.Code != http.StatusOK {
		t.Fatalf("join status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if len(st.friends) != 1 {
		t.Fatalf("friends = %+v", st.friends)
	}
	f := st.friends[0]
	if f.Alias != "bob" || f.DisplayName != "Bob" || f.Profile != "p1" || f.PairingCode != "" || f.PeerPublic != bPub {
		t.Fatalf("completed friend = %+v", f)
	}
}

func TestInternalJoinKeepsUnsetDisplayName(t *testing.T) {
	svc, st, _, _ := newTestService(store.Linker{ID: "l1", Linker: "ws://link/1", Whip: "wss://whip/1"})
	inv, err := svc.CreateInvite(InviteOptions{Alias: "bob"})
	if err != nil {
		t.Fatal(err)
	}
	bPub := strings.Repeat("ab", 32)
	pubBytes, _ := hex.DecodeString(bPub)
	if !svc.manager.SetPeerPublicByAlias("bob", pubBytes) {
		t.Fatal("SetPeerPublicByAlias failed")
	}

	rec := httptest.NewRecorder()
	svc.handleInternalJoin(rec, joinInternalRequest(t, joinWireRequest{
		InviteID:    inv.InviteID,
		Code:        inv.Code,
		PublicKey:   bPub,
		DisplayName: "Remote Name",
		WhipURLs:    []string{"wss://whip/b"},
	}))
	if rec.Code != http.StatusOK {
		t.Fatalf("join status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if len(st.friends) != 1 {
		t.Fatalf("friends = %+v", st.friends)
	}
	f := st.friends[0]
	if f.Alias != "bob" || f.DisplayName != "" {
		t.Fatalf("completed friend = %+v, want alias bob and empty display_name", f)
	}
}

func TestListInvitesRebuildsPendingAndRegenerateCode(t *testing.T) {
	svc, st, _, _ := newTestService(store.Linker{ID: "l1", Linker: "ws://link/1", Whip: "wss://whip/1"})
	inv, err := svc.CreateInvite(InviteOptions{Alias: "bob", DisplayName: "Bob"})
	if err != nil {
		t.Fatal(err)
	}

	// Simulate a restart: in-memory invite state is lost while the pending
	// friend record remains in the store.
	restarted := NewService(st, &fakeNode{peers: make(map[string]sdk.PeerConfig)}, &fakeRouter{})
	list, err := restarted.ListInvites()
	if err != nil {
		t.Fatalf("ListInvites: %v", err)
	}
	if len(list.Items) != 1 {
		t.Fatalf("rebuilt invites = %+v", list.Items)
	}
	rebuilt := list.Items[0]
	if rebuilt.InviteID != inv.InviteID || rebuilt.Alias != "bob" || rebuilt.DisplayName != "Bob" ||
		rebuilt.Link != inv.Link || rebuilt.Code != "" || !rebuilt.ExpiresAt.IsZero() || rebuilt.Profile != "" {
		t.Fatalf("rebuilt invite = %+v, original = %+v", rebuilt, inv)
	}

	regenerated, err := restarted.RegenerateInviteCode(inv.InviteID)
	if err != nil {
		t.Fatalf("RegenerateInviteCode: %v", err)
	}
	if regenerated.Code == rebuilt.Code || regenerated.Link != rebuilt.Link ||
		regenerated.Alias != "bob" || !regenerated.ExpiresAt.After(time.Now()) {
		t.Fatalf("regenerated invite = %+v, old = %+v", regenerated, rebuilt)
	}

	// The regenerated code is in memory only: another restart starts empty again.
	restartedAgain := NewService(st, &fakeNode{peers: make(map[string]sdk.PeerConfig)}, &fakeRouter{})
	list, err = restartedAgain.ListInvites()
	if err != nil {
		t.Fatalf("ListInvites after second restart: %v", err)
	}
	if len(list.Items) != 1 || list.Items[0].Code != "" {
		t.Fatalf("invites after second restart = %+v", list.Items)
	}

	bPub := strings.Repeat("ab", 32)
	pubBytes, _ := hex.DecodeString(bPub)
	if !restarted.manager.SetPeerPublicByAlias("bob", pubBytes) {
		t.Fatal("SetPeerPublicByAlias failed")
	}
	rec := httptest.NewRecorder()
	restarted.handleInternalJoin(rec, joinInternalRequest(t, joinWireRequest{
		InviteID:  inv.InviteID,
		Code:      rebuilt.Code,
		PublicKey: bPub,
		WhipURLs:  []string{"wss://whip/b"},
	}))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("old code status = %d, body = %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	restarted.handleInternalJoin(rec, joinInternalRequest(t, joinWireRequest{
		InviteID:  inv.InviteID,
		Code:      regenerated.Code,
		PublicKey: bPub,
		WhipURLs:  []string{"wss://whip/b"},
	}))
	if rec.Code != http.StatusOK {
		t.Fatalf("new code status = %d, body = %s", rec.Code, rec.Body.String())
	}
}
