package node

import (
	"net"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"remoon.net/we/internal/store"
)

func TestPeerIPsByFriendUniqueAndStable(t *testing.T) {
	friends := []store.Friend{
		testFriend("f-a", "alice"),
		testFriend("f-b", "bob"),
		testFriend("f-c", "carol"),
	}
	got := peerIPsByFriend(friends)
	reordered := peerIPsByFriend([]store.Friend{friends[2], friends[0], friends[1]})
	if !reflect.DeepEqual(got, reordered) {
		t.Fatalf("peer IPs depend on input order: %v vs %v", got, reordered)
	}
	seen := make(map[string]string, len(got))
	for id, ip := range got {
		parsed := net.ParseIP(ip)
		if parsed == nil || parsed.To4() == nil || parsed.To4()[0] != 127 {
			t.Errorf("friend %s ip = %q, want loopback IPv4", id, ip)
		}
		if ip == "127.0.0.1" || ip == "127.0.0.2" {
			t.Errorf("friend %s ip = %q, reserved", id, ip)
		}
		if other, dup := seen[ip]; dup {
			t.Errorf("friends %s and %s share ip %s", other, id, ip)
		}
		seen[ip] = id
	}
}

func TestCoordinatorServiceAccessControl(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ok:" + r.Host))
	}))
	t.Cleanup(upstream.Close)

	alice := testFriend("f-alice", "alice")
	bob := testFriend("f-bob", "bob")
	bob.Profile = "p-blog"
	carol := testFriend("f-carol", "carol")
	carol.Profile = "p-empty"
	fs := &fakeStore{
		friends: []store.Friend{alice, bob, carol},
		profiles: []store.PolicyProfile{
			{ID: "p-default", Name: "默认", DirectPolicy: store.DirectPolicyAuto, AllowedServices: []string{"@"}, IsDefault: true},
			{ID: "p-blog", Name: "博客", DirectPolicy: store.DirectPolicyAuto, AllowedServices: []string{"blog"}},
			{ID: "p-empty", Name: "空", DirectPolicy: store.DirectPolicyAuto},
		},
		services: []store.Service{
			{Name: "@", Enabled: true},
			{Name: "blog", Enabled: true},
			{Name: "docs", Enabled: true},
		},
	}
	fn := &fakeNode{}
	c := newCoordinator(fn, fs, NewServiceForwarder(upstream.Listener.Addr().String()))
	if err := c.Sync(); err != nil {
		t.Fatalf("Sync: %v", err)
	}
	sets := fn.serviceSnapshot()
	if len(sets) != 1 {
		t.Fatalf("service sets = %d, want 1", len(sets))
	}
	handlers := sets[0]
	ips := peerIPsByFriend(fs.friends)

	request := func(service, friendID string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "http://"+service+"."+friendID+".we.localhost/", nil)
		req.RemoteAddr = ips[friendID] + ":0"
		rec := httptest.NewRecorder()
		handlers[service].ServeHTTP(rec, req)
		return rec
	}
	expectStatus := func(service, friendID string, want int) {
		t.Helper()
		rec := request(service, friendID)
		if rec.Code != want {
			t.Errorf("%s via %s = %d %q, want %d", service, friendID, rec.Code, rec.Body.String(), want)
		}
		if want == http.StatusForbidden && !strings.Contains(rec.Body.String(), "service_forbidden") {
			t.Errorf("%s via %s forbidden body = %q", service, friendID, rec.Body.String())
		}
	}

	expectStatus("home", "f-alice", http.StatusOK)
	expectStatus("blog", "f-alice", http.StatusForbidden)
	expectStatus("docs", "f-alice", http.StatusForbidden)

	expectStatus("home", "f-bob", http.StatusForbidden)
	expectStatus("blog", "f-bob", http.StatusOK)
	expectStatus("docs", "f-bob", http.StatusForbidden)

	expectStatus("home", "f-carol", http.StatusForbidden)
	expectStatus("blog", "f-carol", http.StatusForbidden)

	unknown := httptest.NewRequest(http.MethodGet, "http://blog.alice.we.localhost/", nil)
	unknown.RemoteAddr = "127.0.0.99:0"
	rec := httptest.NewRecorder()
	handlers["blog"].ServeHTTP(rec, unknown)
	if rec.Code != http.StatusForbidden {
		t.Errorf("unknown peer status = %d, want 403", rec.Code)
	}

	fs.friends[0].Profile = "p-blog"
	if err := c.Sync(); err != nil {
		t.Fatalf("Sync after friend profile change: %v", err)
	}
	if len(fn.serviceSnapshot()) != 1 {
		t.Fatalf("profile change should not re-register service handlers")
	}
	expectStatus("home", "f-alice", http.StatusForbidden)
	expectStatus("blog", "f-alice", http.StatusOK)

	fs.profiles[1].AllowedServices = nil
	if err := c.Sync(); err != nil {
		t.Fatalf("Sync after profile allowed_services change: %v", err)
	}
	expectStatus("blog", "f-alice", http.StatusForbidden)
	expectStatus("home", "f-alice", http.StatusForbidden)
}

func TestCoordinatorMissingProfileFallsBackToDefault(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(upstream.Close)

	friend := testFriend("f-alice", "alice")
	friend.Profile = "missing-profile"
	fs := &fakeStore{
		friends: []store.Friend{friend},
		profiles: []store.PolicyProfile{{
			ID: "p-default", Name: "默认", DirectPolicy: store.DirectPolicyAuto,
			AllowedServices: []string{"@"}, IsDefault: true,
		}},
		services: []store.Service{{Name: "@", Enabled: true}, {Name: "blog", Enabled: true}},
	}
	fn := &fakeNode{}
	c := newCoordinator(fn, fs, NewServiceForwarder(upstream.Listener.Addr().String()))
	if err := c.Sync(); err != nil {
		t.Fatalf("Sync: %v", err)
	}
	handlers := fn.serviceSnapshot()[0]
	ip := peerIPsByFriend(fs.friends)["f-alice"]

	req := httptest.NewRequest(http.MethodGet, "http://home.alice.we.localhost/", nil)
	req.RemoteAddr = ip + ":0"
	rec := httptest.NewRecorder()
	handlers["home"].ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("home status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "http://blog.alice.we.localhost/", nil)
	req.RemoteAddr = ip + ":0"
	rec = httptest.NewRecorder()
	handlers["blog"].ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("blog status = %d, want 403; body=%s", rec.Code, rec.Body.String())
	}
}

func TestCoordinatorServesDiscoveryByPeerIP(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("forwarded"))
	}))
	t.Cleanup(upstream.Close)

	alice := testFriend("f-alice", "alice")
	alice.Profile = "p-blog"
	bob := testFriend("f-bob", "bob")
	fs := &fakeStore{
		friends: []store.Friend{alice, bob},
		profiles: []store.PolicyProfile{
			{ID: "p-default", Name: "默认", IsDefault: true, AllowedServices: []string{"@"}},
			{ID: "p-blog", Name: "博客", AllowedServices: []string{"@", "blog"}},
		},
		services: []store.Service{{Name: "@", Enabled: true}, {Name: "blog", Enabled: true}},
	}
	fn := &fakeNode{}
	c := newCoordinator(fn, fs, NewServiceForwarder(upstream.Listener.Addr().String()))
	var gotProfile, gotPath string
	c.SetDiscoveryHandler(func(profileID string, w http.ResponseWriter, r *http.Request) {
		gotProfile = profileID
		gotPath = r.URL.Path
		_, _ = w.Write([]byte("discovery:" + profileID))
	})
	if err := c.Sync(); err != nil {
		t.Fatalf("Sync: %v", err)
	}
	handlers := fn.serviceSnapshot()[0]
	ips := peerIPsByFriend(fs.friends)

	request := func(friendID, path string) string {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "http://we.localhost"+path, nil)
		req.RemoteAddr = ips[friendID] + ":0"
		rec := httptest.NewRecorder()
		handlers["home"].ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d, body = %s", path, rec.Code, rec.Body.String())
		}
		return rec.Body.String()
	}
	if got := request("f-alice", "/.well-known/we-local.json"); got != "discovery:p-blog" {
		t.Fatalf("alice discovery = %q, want profile p-blog", got)
	}
	if gotPath != "/.well-known/we-local.json" {
		t.Fatalf("discovery path = %q", gotPath)
	}
	if got := request("f-bob", "/.well-known/we-local.json"); got != "discovery:p-default" || gotProfile != "p-default" {
		t.Fatalf("bob discovery = %q profile = %q, want p-default", got, gotProfile)
	}
	if got := request("f-alice", "/"); got != "forwarded" {
		t.Fatalf("homepage request = %q, want forwarded", got)
	}
}
