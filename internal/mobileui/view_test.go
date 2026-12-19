package mobileui

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"remoon.net/well-net/internal/store"
)

// waitText frames the tester until text shows, or fails the test.
func waitText(t *testing.T, tt *ui.Tester, text string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for {
		tt.Frame()
		if tt.HasText(text) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("text %q never showed; texts = %q", text, tt.Texts())
		}
		time.Sleep(2 * time.Millisecond)
	}
}

func TestViewShowsEntriesAndOpensURL(t *testing.T) {
	friends := []store.Friend{
		{Alias: "alice", DisplayName: "Alice", PSK: "aa", Enabled: true},
		{Alias: "pair-0123456789abcdef", Enabled: true},
	}
	services := []store.Service{
		{Name: "@", Enabled: true},
		{Name: "blog", Title: "博客", Enabled: true},
	}
	model := NewModel(func() ([]Entry, error) {
		return BuildEntries(friends, services), nil
	})
	tt := ui.NewTester(View(model), 360, 640)
	defer tt.Close()

	waitText(t, tt, "管理页")
	for _, want := range []string{"我的主页", "Alice", "alice.well.localhost", "博客", "blog.well-net.localhost"} {
		if !tt.HasText(want) {
			t.Errorf("missing text %q; texts = %q", want, tt.Texts())
		}
	}
	if tt.HasText("pair-0123456789abcdef") {
		t.Errorf("pending pairing placeholder should be hidden; texts = %q", tt.Texts())
	}

	if err := tt.Click("Alice"); err != nil {
		t.Fatalf("click Alice: %v", err)
	}
	if err := tt.Click("博客"); err != nil {
		t.Fatalf("click 博客: %v", err)
	}
	wantOpened := []string{"http://alice.well.localhost:7799", "http://blog.well-net.localhost:7799"}
	if got := tt.OpenedURLs(); !slices.Equal(got, wantOpened) {
		t.Errorf("opened = %q, want %q", got, wantOpened)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestViewEmptyState(t *testing.T) {
	model := NewModel(func() ([]Entry, error) {
		return BuildEntries(nil, nil), nil
	})
	tt := ui.NewTester(View(model), 360, 640)
	defer tt.Close()

	waitText(t, tt, "好友")
	if !tt.HasExactText("暂无") {
		t.Errorf("empty sections should say 暂无; texts = %q", tt.Texts())
	}
}

func TestViewErrorAndRetry(t *testing.T) {
	fail := true
	model := NewModel(func() ([]Entry, error) {
		if fail {
			return nil, errors.New("store unavailable")
		}
		return BuildEntries(nil, nil), nil
	})
	tt := ui.NewTester(View(model), 360, 640)
	defer tt.Close()

	waitText(t, tt, "加载入口失败")
	if !tt.HasText("store unavailable") {
		t.Errorf("missing error message; texts = %q", tt.Texts())
	}
	fail = false
	if err := tt.Click("重试"); err != nil {
		t.Fatalf("click 重试: %v", err)
	}
	waitText(t, tt, "管理页")
}

func TestViewRefreshReloads(t *testing.T) {
	var friends []store.Friend
	model := NewModel(func() ([]Entry, error) {
		return BuildEntries(friends, nil), nil
	})
	tt := ui.NewTester(View(model), 360, 640)
	defer tt.Close()

	waitText(t, tt, "管理页")
	friends = []store.Friend{{Alias: "bob", DisplayName: "Bob", PSK: "aa", Enabled: true}}
	if err := tt.Click("刷新"); err != nil {
		t.Fatalf("click 刷新: %v", err)
	}
	waitText(t, tt, "Bob")
}
