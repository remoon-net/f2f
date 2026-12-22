package node

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase"

	"remoon.net/we-local/sdk"

	"remoon.net/we/internal/pair"
	"remoon.net/we/internal/store"
)

type pairTestInstance struct {
	app    *pocketbase.PocketBase
	store  *store.Store
	node   *sdk.Node
	coord  *Coordinator
	pair   *pair.Service
	mux    http.Handler
	token  string
	marker string
}

func newPairTestInstance(t *testing.T, marker string, linker *mockLinker, ep string) *pairTestInstance {
	t.Helper()
	app, st, mux, token := newStoreTestEnv(t)

	caddy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if h, _, err := net.SplitHostPort(r.Host); err == nil {
			host = h
		}
		_, _ = io.WriteString(w, marker+"|"+host+"|"+r.URL.RequestURI())
	}))
	t.Cleanup(caddy.Close)

	node, err := sdk.NewNode(testSDKConfig{})
	if err != nil {
		t.Fatalf("sdk.NewNode: %v", err)
	}
	t.Cleanup(func() { _ = node.Close() })

	coord := newCoordinator(node, st, NewServiceForwarder(caddy.Listener.Addr().String()))
	pairSvc := pair.NewService(st, node, coord)
	pairSvc.RegisterPocketBaseHooks(app)
	st.OnEvent(coord.HandleEvent)
	if err := coord.Sync(); err != nil {
		t.Fatalf("initial Sync: %v", err)
	}
	if err := pairSvc.Register(); err != nil {
		t.Fatalf("pair.Register: %v", err)
	}

	if linker != nil {
		status, raw := doAPI(t, mux, token, http.MethodPost, "/api/collections/linkers/records", map[string]any{
			"name":   ep,
			"linker": linker.wsURL + "/api/salt/link/" + ep + "/token-" + ep,
			"whip":   linker.wsURL + "/api/salt/whip/" + ep,
		})
		if status != http.StatusOK {
			t.Fatalf("create linker status = %d, body = %s", status, raw)
		}
	}
	return &pairTestInstance{
		app:    app,
		store:  st,
		node:   node,
		coord:  coord,
		pair:   pairSvc,
		mux:    mux,
		token:  token,
		marker: marker,
	}
}

func (inst *pairTestInstance) setDisplayName(t *testing.T, name string) {
	t.Helper()
	rec, err := inst.app.FindFirstRecordByData("settings", "key", "name")
	if err != nil {
		t.Fatalf("find name setting: %v", err)
	}
	rec.Set("value", name)
	if err := inst.app.Save(rec); err != nil {
		t.Fatalf("save name setting: %v", err)
	}
}

func (inst *pairTestInstance) friends(t *testing.T) []store.Friend {
	t.Helper()
	friends, err := inst.store.ListFriends()
	if err != nil {
		t.Fatalf("ListFriends: %v", err)
	}
	return friends
}

func waitFriend(t *testing.T, inst *pairTestInstance, check func([]store.Friend) bool, timeout time.Duration) []store.Friend {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		friends := inst.friends(t)
		if check(friends) {
			return friends
		}
		if time.Now().After(deadline) {
			t.Fatalf("friends condition not met, last = %+v", friends)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func pollNodeGet(t *testing.T, node *sdk.Node, host, path string, wantStatus int, timeout time.Duration) string {
	t.Helper()
	deadline := time.Now().Add(timeout)
	var lastStatus int
	var lastBody string
	var lastErr error
	for time.Now().Before(deadline) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+host+path, nil)
		if err != nil {
			cancel()
			t.Fatal(err)
		}
		resp, err := node.Do(req)
		if err != nil {
			cancel()
			lastErr = err
			time.Sleep(30 * time.Millisecond)
			continue
		}
		body, readErr := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		cancel()
		if readErr != nil {
			lastErr = readErr
			time.Sleep(30 * time.Millisecond)
			continue
		}
		lastStatus, lastBody = resp.StatusCode, string(body)
		if resp.StatusCode == wantStatus {
			return lastBody
		}
		time.Sleep(30 * time.Millisecond)
	}
	t.Fatalf("GET %s%s = %d %q (err=%v), want %d", host, path, lastStatus, lastBody, lastErr, wantStatus)
	return ""
}

func TestPairingFlowAndTunnelInterop(t *testing.T) {
	linker := newMockLinker(t)
	a := newPairTestInstance(t, "A", linker, "ep-a")
	b := newPairTestInstance(t, "B", linker, "ep-b")
	a.setDisplayName(t, "Alice")
	b.setDisplayName(t, "Bob")
	linker.waitLink(t, "ep-a", 5*time.Second)
	linker.waitLink(t, "ep-b", 5*time.Second)

	status, raw := doAPI(t, a.mux, a.token, http.MethodPost, "/api/collections/services/records", map[string]any{
		"name":     "blog",
		"upstream": "127.0.0.1:18080",
	})
	if status != http.StatusOK {
		t.Fatalf("create A service status = %d, body = %s", status, raw)
	}
	allowProfileServices(t, a.store.App(), defaultProfileID(t, a.store.App()), "@", "blog")

	inv, err := a.pair.CreateInvite(pair.InviteOptions{Alias: "bob", DisplayName: "Bob"})
	if err != nil {
		t.Fatalf("CreateInvite: %v", err)
	}
	if inv.InviteID == "" || inv.Code == "" || inv.Link == "" || !inv.ExpiresAt.After(time.Now()) {
		t.Fatalf("unexpected invite: %+v", inv)
	}
	if !strings.HasPrefix(inv.Link, "we-local://pair?d=") {
		t.Fatalf("invite link = %q", inv.Link)
	}
	if strings.Contains(inv.Link, inv.Code) {
		t.Fatalf("invite link leaks confirmation code: %q", inv.Link)
	}

	joinResp, err := b.pair.Join(context.Background(), pair.JoinRequest{
		Link:        inv.Link,
		Code:        inv.Code,
		Alias:       "my-alice",
		DisplayName: "My Alice",
	})
	if err != nil {
		t.Fatalf("Join: %v", err)
	}
	if joinResp.Friend.Alias != "my-alice" || joinResp.Friend.DisplayName != "My Alice" ||
		!joinResp.Friend.HasPSK || joinResp.Friend.Enabled != true {
		t.Fatalf("join response friend = %+v", joinResp.Friend)
	}
	if _, err := hex.DecodeString(joinResp.Friend.IdentityPublic); err != nil {
		t.Fatalf("identity_public = %q", joinResp.Friend.IdentityPublic)
	}

	bFriends := b.friends(t)
	if len(bFriends) != 1 {
		t.Fatalf("B friends = %+v", bFriends)
	}
	bf := bFriends[0]
	if bf.Alias != "my-alice" || bf.DisplayName != "My Alice" || bf.PairingCode != "" ||
		bf.PSK == "" || bf.PeerPublic == "" || !bf.Enabled {
		t.Fatalf("B friend = %+v", bf)
	}
	aWhip := linker.wsURL + "/api/salt/whip/ep-a"
	bWhip := linker.wsURL + "/api/salt/whip/ep-b"
	if len(bf.WhipURLs) != 1 || bf.WhipURLs[0] != aWhip {
		t.Fatalf("B whip_urls = %v, want [%s]", bf.WhipURLs, aWhip)
	}

	aFriends := waitFriend(t, a, func(friends []store.Friend) bool {
		return len(friends) == 1 && friends[0].Alias == "bob"
	}, 3*time.Second)
	af := aFriends[0]
	if af.DisplayName != "Bob" || af.PairingCode != "" || af.PSK == "" || !af.Enabled {
		t.Fatalf("A friend = %+v", af)
	}
	if af.PSK != bf.PSK {
		t.Fatalf("PSK mismatch: A=%s B=%s", af.PSK, bf.PSK)
	}
	if af.PeerPublic != bf.IdentityPublic || bf.PeerPublic != af.IdentityPublic {
		t.Fatalf("peer public mismatch: A=%+v B=%+v", af, bf)
	}
	if len(af.WhipURLs) != 1 || af.WhipURLs[0] != bWhip {
		t.Fatalf("A whip_urls = %v, want [%s]", af.WhipURLs, bWhip)
	}
	for _, f := range []store.Friend{af, bf} {
		if f.IdentityPrivate == "" {
			t.Fatalf("friend %q missing identity_private", f.Alias)
		}
	}

	if body := pollNodeGet(t, b.node, "home.my-alice.we.localhost", "/", http.StatusOK, 10*time.Second); body != "A|we.localhost|/" {
		t.Errorf("B->A home body = %q", body)
	}
	if body := pollNodeGet(t, b.node, "blog.my-alice.we.localhost", "/posts?x=1", http.StatusOK, 10*time.Second); body != "A|blog.we-net.localhost|/posts?x=1" {
		t.Errorf("B->A blog body = %q", body)
	}
	if body := pollNodeGet(t, a.node, "home.bob.we.localhost", "/hello", http.StatusOK, 10*time.Second); body != "B|we.localhost|/hello" {
		t.Errorf("A->B home body = %q", body)
	}
}

func TestPairingJoinWithoutOwnWhipURLs(t *testing.T) {
	linker := newMockLinker(t)
	a := newPairTestInstance(t, "A", linker, "ep-a")
	b := newPairTestInstance(t, "B", nil, "")
	a.setDisplayName(t, "Alice")
	b.setDisplayName(t, "Bob")
	linker.waitLink(t, "ep-a", 5*time.Second)

	inv, err := a.pair.CreateInvite(pair.InviteOptions{Alias: "bob", DisplayName: "Bob"})
	if err != nil {
		t.Fatalf("CreateInvite: %v", err)
	}
	if _, err := b.pair.Join(context.Background(), pair.JoinRequest{
		Link:        inv.Link,
		Code:        inv.Code,
		Alias:       "my-alice",
		DisplayName: "My Alice",
	}); err != nil {
		t.Fatalf("Join without local whip urls: %v", err)
	}

	aFriends := waitFriend(t, a, func(friends []store.Friend) bool {
		return len(friends) == 1 && friends[0].Alias == "bob"
	}, 3*time.Second)
	if len(aFriends[0].WhipURLs) != 0 {
		t.Fatalf("A friend whip_urls = %v, want empty", aFriends[0].WhipURLs)
	}
	if body := pollNodeGet(t, b.node, "home.my-alice.we.localhost", "/", http.StatusOK, 10*time.Second); body != "A|we.localhost|/" {
		t.Errorf("B->A home body = %q", body)
	}
	if body := pollNodeGet(t, a.node, "home.bob.we.localhost", "/hello", http.StatusOK, 10*time.Second); body != "B|we.localhost|/hello" {
		t.Errorf("A->B home body = %q", body)
	}
}

func TestPairingFailureCases(t *testing.T) {
	linker := newMockLinker(t)
	a := newPairTestInstance(t, "A", linker, "ep-a")
	b := newPairTestInstance(t, "B", linker, "ep-b")
	a.setDisplayName(t, "Alice")
	b.setDisplayName(t, "Bob")
	linker.waitLink(t, "ep-a", 5*time.Second)
	linker.waitLink(t, "ep-b", 5*time.Second)

	// wrong code consumes attempts and eventually invalidates the invite
	inv, err := a.pair.CreateInvite(pair.InviteOptions{Alias: "bob", DisplayName: "Bob"})
	if err != nil {
		t.Fatalf("CreateInvite: %v", err)
	}
	wrong := "000000"
	if inv.Code == wrong {
		wrong = "111111"
	}
	var lastErr error
	for i := 0; i < 3; i++ {
		_, lastErr = b.pair.Join(context.Background(), pair.JoinRequest{Link: inv.Link, Code: wrong, Alias: "alice"})
		if lastErr == nil {
			t.Fatalf("wrong code attempt %d succeeded", i+1)
		}
	}
	var remote *pair.RemoteError
	if !errors.As(lastErr, &remote) || remote.Status != http.StatusTooManyRequests {
		t.Fatalf("third wrong code err = %v, want RemoteError 429", lastErr)
	}
	waitFriend(t, a, func(friends []store.Friend) bool { return len(friends) == 1 }, 3*time.Second)
	if got := a.friends(t); got[0].Alias != "bob" || got[0].PairingCode == "" {
		t.Fatalf("A pending friend after failed join = %+v", got)
	}
	if got := b.friends(t); len(got) != 0 {
		t.Fatalf("B friends after failed join = %+v", got)
	}

	// correct code works once, then reuse fails
	inv2, err := a.pair.CreateInvite(pair.InviteOptions{Alias: "carol", DisplayName: "Carol"})
	if err != nil {
		t.Fatalf("CreateInvite 2: %v", err)
	}
	if _, err := b.pair.Join(context.Background(), pair.JoinRequest{
		Link:        inv2.Link,
		Code:        inv2.Code,
		Alias:       "carol",
		DisplayName: "Carol",
	}); err != nil {
		t.Fatalf("Join inv2: %v", err)
	}
	_, lastErr = b.pair.Join(context.Background(), pair.JoinRequest{
		Link:        inv2.Link,
		Code:        inv2.Code,
		Alias:       "carol-2",
		DisplayName: "Carol",
	})
	if lastErr == nil {
		t.Fatal("reuse invite succeeded")
	}
	var reuseRemote *pair.RemoteError
	if !errors.As(lastErr, &reuseRemote) && !errors.Is(lastErr, pair.ErrTunnel) {
		t.Fatalf("reuse invite err = %v, want remote error or tunnel error", lastErr)
	}
	if got := b.friends(t); len(got) != 1 {
		t.Fatalf("B friends after reuse = %+v", got)
	}

	// invalid link fails locally
	if _, err := b.pair.Join(context.Background(), pair.JoinRequest{Link: "http://bad", Code: "123456", Alias: "alice"}); !errors.Is(err, pair.ErrInvalidLink) {
		t.Fatalf("invalid link err = %v, want ErrInvalidLink", err)
	}
}

func TestPairInviteViaFriendsCollectionAPI(t *testing.T) {
	linker := newMockLinker(t)
	a := newPairTestInstance(t, "A", linker, "ep-a")
	a.setDisplayName(t, "Alice")

	status, raw := doAPI(t, a.mux, a.token, http.MethodPost, "/api/collections/friends/records", map[string]any{
		"alias":        "bob",
		"display_name": "Bob",
		"do_action":    "pair",
	})
	if status != http.StatusOK {
		t.Fatalf("create pending friend status = %d, body = %s", status, raw)
	}
	var created map[string]any
	if err := json.Unmarshal(raw, &created); err != nil {
		t.Fatalf("decode created friend: %v; body = %s", err, raw)
	}
	friendID, _ := created["id"].(string)
	link, _ := created["invite_link"].(string)
	code, _ := created["invite_code"].(string)
	expires, _ := created["invite_expires_at"].(string)
	if friendID == "" || !strings.HasPrefix(link, "we-local://pair?d=") ||
		len(code) != 6 || expires == "" || created["do_action"] != "" ||
		created["pairing_code"] == "" || created["peer_public"] != "" {
		t.Fatalf("created pending friend = %v", created)
	}

	filter := url.QueryEscape(`pairing_code != "" && peer_public = "" && has_psk = false`)
	status, raw = doAPI(t, a.mux, a.token, http.MethodGet, "/api/collections/friends/records?perPage=200&filter="+filter, nil)
	if status != http.StatusOK {
		t.Fatalf("list pending friends status = %d, body = %s", status, raw)
	}
	var list struct {
		TotalItems int              `json:"totalItems"`
		Items      []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatalf("decode pending friends: %v; body = %s", err, raw)
	}
	if list.TotalItems != 1 || len(list.Items) != 1 || list.Items[0]["id"] != friendID ||
		list.Items[0]["invite_code"] != code || list.Items[0]["invite_link"] != link ||
		list.Items[0]["invite_expires_at"] != expires {
		t.Fatalf("pending friends list = %+v", list)
	}

	status, raw = doAPI(t, a.mux, a.token, http.MethodPatch, "/api/collections/friends/records/"+friendID, map[string]any{
		"do_action": "regenerate_code",
	})
	if status != http.StatusOK {
		t.Fatalf("regenerate code status = %d, body = %s", status, raw)
	}
	var updated map[string]any
	if err := json.Unmarshal(raw, &updated); err != nil {
		t.Fatalf("decode updated friend: %v; body = %s", err, raw)
	}
	newCode, _ := updated["invite_code"].(string)
	if newCode == "" || newCode == code || updated["invite_link"] != link || updated["do_action"] != "" {
		t.Fatalf("updated pending friend = %v (old code %q)", updated, code)
	}
}
