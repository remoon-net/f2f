package mobileui

import (
	"slices"
	"testing"

	"remoon.net/we/internal/store"
)

func TestBuildEntries(t *testing.T) {
	friends := []store.Friend{
		{Alias: "alice", DisplayName: "Alice", PSK: "aa", Enabled: true},
		{Alias: "bob", Enabled: true},
		{Alias: "carol", DisplayName: "Carol", PSK: "bb", Enabled: false},
		{Alias: "pair-0123456789abcdef", PairingCode: "secret", Enabled: true},
		{Alias: "pair-0123456789abcdef", PSK: "cc", PeerPublic: "pub", DisplayName: "Dave", Enabled: true},
	}
	services := []store.Service{
		{Name: "@", Title: "主页代理", Upstream: "127.0.0.1:8080", Enabled: true},
		{Name: "blog", Title: "博客", Upstream: "127.0.0.1:8081", Enabled: true},
		{Name: "note", Upstream: "127.0.0.1:8082", Enabled: true},
		{Name: "off", Title: "停用", Upstream: "127.0.0.1:8083", Enabled: false},
	}

	const adminURL = "http://we-net.localhost:7799/#token=abc"
	entries := BuildEntries(friends, services, 7799, adminURL)
	var got []string
	for _, e := range entries {
		got = append(got, string(e.Kind)+"|"+e.Key+"|"+e.Title+"|"+e.Subtitle+"|"+e.URL)
	}
	want := []string{
		"admin|admin|管理页|we-net.localhost|http://we-net.localhost:7799/#token=abc",
		"home|home|我的主页|we.localhost|http://we.localhost:7799",
		"friend|friend:alice|Alice|alice.we.localhost|http://alice.we.localhost:7799",
		"friend|friend:bob|bob|bob.we.localhost|http://bob.we.localhost:7799",
		"friend|friend:pair-0123456789abcdef|Dave|pair-0123456789abcdef.we.localhost|http://pair-0123456789abcdef.we.localhost:7799",
		"service|service:blog|博客|blog.we-net.localhost|http://blog.we-net.localhost:7799",
		"service|service:note|note|note.we-net.localhost|http://note.we-net.localhost:7799",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("entries =\n%q\nwant\n%q", got, want)
	}

	custom := BuildEntries(friends[:1], nil, 18080, "")
	if custom[0].URL != "http://we-net.localhost:18080" || custom[1].URL != "http://we.localhost:18080" || custom[2].URL != "http://alice.we.localhost:18080" {
		t.Errorf("custom port URLs = %q, %q, %q", custom[0].URL, custom[1].URL, custom[2].URL)
	}
	fallback := BuildEntries(nil, nil, 0, "")
	if fallback[0].URL != "http://we-net.localhost:7799" {
		t.Errorf("invalid port should fall back to default, got %q", fallback[0].URL)
	}
}

func TestIsPendingPairingFriend(t *testing.T) {
	cases := []struct {
		name string
		f    store.Friend
		want bool
	}{
		{"pending custom alias", store.Friend{Alias: "bob", PairingCode: "secret"}, true},
		{"pending placeholder", store.Friend{Alias: "pair-0123456789abcdef", PairingCode: "secret"}, true},
		{"paired placeholder alias", store.Friend{Alias: "pair-0123456789abcdef", PSK: "aa", PeerPublic: "pub"}, false},
		{"manual friend without psk", store.Friend{Alias: "alice"}, false},
		{"manual friend with pairing code and peer key", store.Friend{Alias: "alice", PairingCode: "secret", PeerPublic: "pub"}, false},
	}
	for _, tc := range cases {
		if got := IsPendingPairingFriend(tc.f); got != tc.want {
			t.Errorf("%s: IsPendingPairingFriend = %v, want %v", tc.name, got, tc.want)
		}
	}
}
