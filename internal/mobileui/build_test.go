package mobileui

import (
	"slices"
	"testing"

	"remoon.net/well-net/internal/store"
)

func TestBuildEntries(t *testing.T) {
	friends := []store.Friend{
		{Alias: "alice", DisplayName: "Alice", PSK: "aa", Enabled: true},
		{Alias: "bob", Enabled: true},
		{Alias: "carol", DisplayName: "Carol", PSK: "bb", Enabled: false},
		{Alias: "pair-0123456789abcdef", Enabled: true},
		{Alias: "pair-0123456789abcdef", PSK: "cc", DisplayName: "Dave", Enabled: true},
	}
	services := []store.Service{
		{Name: "@", Title: "主页代理", Upstream: "127.0.0.1:8080", Enabled: true},
		{Name: "blog", Title: "博客", Upstream: "127.0.0.1:8081", Enabled: true},
		{Name: "note", Upstream: "127.0.0.1:8082", Enabled: true},
		{Name: "off", Title: "停用", Upstream: "127.0.0.1:8083", Enabled: false},
	}

	entries := BuildEntries(friends, services)
	var got []string
	for _, e := range entries {
		got = append(got, string(e.Kind)+"|"+e.Key+"|"+e.Title+"|"+e.Subtitle+"|"+e.URL)
	}
	want := []string{
		"admin|admin|管理页|well-net.localhost|http://well-net.localhost:7799",
		"home|home|我的主页|well.localhost|http://well.localhost:7799",
		"friend|friend:alice|Alice|alice.well.localhost|http://alice.well.localhost:7799",
		"friend|friend:bob|bob|bob.well.localhost|http://bob.well.localhost:7799",
		"friend|friend:pair-0123456789abcdef|Dave|pair-0123456789abcdef.well.localhost|http://pair-0123456789abcdef.well.localhost:7799",
		"service|service:blog|博客|blog.well-net.localhost|http://blog.well-net.localhost:7799",
		"service|service:note|note|note.well-net.localhost|http://note.well-net.localhost:7799",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("entries =\n%q\nwant\n%q", got, want)
	}
}

func TestIsPendingPairingFriend(t *testing.T) {
	cases := []struct {
		name string
		f    store.Friend
		want bool
	}{
		{"pending placeholder", store.Friend{Alias: "pair-0123456789abcdef"}, true},
		{"paired placeholder alias", store.Friend{Alias: "pair-0123456789abcdef", PSK: "aa"}, false},
		{"manual friend without psk", store.Friend{Alias: "alice"}, false},
		{"non-pairing alias", store.Friend{Alias: "pair-nothex"}, false},
	}
	for _, tc := range cases {
		if got := IsPendingPairingFriend(tc.f); got != tc.want {
			t.Errorf("%s: IsPendingPairingFriend = %v, want %v", tc.name, got, tc.want)
		}
	}
}
