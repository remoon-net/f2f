package mobileui

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"remoon.net/we/internal/store"
	"remoon.net/we/internal/userprefs"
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
		{Alias: "pair-0123456789abcdef", PairingCode: "secret", Enabled: true},
	}
	services := []store.Service{
		{Name: "@", Enabled: true},
		{Name: "blog", Title: "博客", Enabled: true},
	}
	model := NewModel(func() ([]Entry, error) {
		return BuildEntries(friends, services, 7799, ""), nil
	}, Settings{})
	tt := ui.NewTester(View(model), 360, 640)
	defer tt.Close()

	waitText(t, tt, "管理页")
	for _, want := range []string{"我的主页", "Alice", "alice.we.localhost", "博客", "blog.we-net.localhost"} {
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
	wantOpened := []string{"http://alice.we.localhost:7799", "http://blog.we-net.localhost:7799"}
	if got := tt.OpenedURLs(); !slices.Equal(got, wantOpened) {
		t.Errorf("opened = %q, want %q", got, wantOpened)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestViewEmptyState(t *testing.T) {
	model := NewModel(func() ([]Entry, error) {
		return BuildEntries(nil, nil, 7799, ""), nil
	}, Settings{})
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
		return BuildEntries(nil, nil, 7799, ""), nil
	}, Settings{})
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

func TestViewSettingsSavesPort(t *testing.T) {
	port := 7799
	saved := 0
	model := NewModel(func() ([]Entry, error) {
		return BuildEntries(nil, nil, port, ""), nil
	}, Settings{
		GetPort: func() int { return port },
		SetPort: func(p int) error {
			if err := userprefs.ValidatePort(p); err != nil {
				return err
			}
			port = p
			saved++
			return nil
		},
	})
	tt := ui.NewTester(View(model), 360, 640)
	defer tt.Close()

	waitText(t, tt, "管理页")
	if err := tt.Click("设置"); err != nil {
		t.Fatalf("click 设置: %v", err)
	}
	waitText(t, tt, "服务端口")

	model.port.Set("70000")
	if err := tt.Click("保存端口"); err != nil {
		t.Fatalf("click 保存端口: %v", err)
	}
	waitText(t, tt, "端口必须在 1-65535 之间")
	if saved != 0 {
		t.Fatalf("invalid port saved %d times", saved)
	}

	model.port.Set("18080")
	if err := tt.Click("保存端口"); err != nil {
		t.Fatalf("click 保存端口: %v", err)
	}
	waitText(t, tt, "端口已保存: 18080")
	if saved != 1 || port != 18080 {
		t.Fatalf("saved=%d port=%d, want 1 and 18080", saved, port)
	}

	if err := tt.Click("返回"); err != nil {
		t.Fatalf("click 返回: %v", err)
	}
	waitText(t, tt, "管理页")
	if err := tt.Click("管理页"); err != nil {
		t.Fatalf("click 管理页: %v", err)
	}
	wantOpened := []string{"http://we-net.localhost:18080"}
	if got := tt.OpenedURLs(); !slices.Equal(got, wantOpened) {
		t.Errorf("opened = %q, want %q", got, wantOpened)
	}

	model.OpenSettings()
	waitText(t, tt, "服务端口")
}

func TestViewSettingsTogglesService(t *testing.T) {
	running := false
	model := NewModel(func() ([]Entry, error) {
		return BuildEntries(nil, nil, 7799, ""), nil
	}, Settings{
		GetPort:        func() int { return 7799 },
		SetPort:        func(int) error { return nil },
		ServiceRunning: func() bool { return running },
		StartService: func() error {
			running = true
			return nil
		},
		StopService: func() error {
			running = false
			return nil
		},
	})
	tt := ui.NewTester(View(model), 360, 640)
	defer tt.Close()

	model.OpenSettings()
	waitText(t, tt, "本机服务")
	if !tt.HasText("已停止") || !tt.HasText("启动服务") {
		t.Fatalf("stopped state texts = %q", tt.Texts())
	}
	if err := tt.Click("启动服务"); err != nil {
		t.Fatalf("click 启动服务: %v", err)
	}
	waitText(t, tt, "服务已启动")
	if !running || !tt.HasText("运行中") || !tt.HasText("关闭服务") {
		t.Fatalf("started state running=%v texts=%q", running, tt.Texts())
	}
	if err := tt.Click("关闭服务"); err != nil {
		t.Fatalf("click 关闭服务: %v", err)
	}
	waitText(t, tt, "服务已关闭")
	if running || !tt.HasText("已停止") || !tt.HasText("启动服务") {
		t.Fatalf("stopped state running=%v texts=%q", running, tt.Texts())
	}
}

func TestViewSettingsAutoStartCheckbox(t *testing.T) {
	autoStart := true
	model := NewModel(func() ([]Entry, error) {
		return BuildEntries(nil, nil, 7799, ""), nil
	}, Settings{
		GetPort:      func() int { return 7799 },
		SetPort:      func(int) error { return nil },
		GetAutoStart: func() bool { return autoStart },
		SetAutoStart: func(v bool) error {
			autoStart = v
			return nil
		},
	})
	tt := ui.NewTester(View(model), 360, 640)
	defer tt.Close()

	model.OpenSettings()
	waitText(t, tt, "随应用启动")
	if !tt.Checked("随应用启动") {
		t.Fatal("随应用启动 should default to checked")
	}
	if err := tt.Click("随应用启动"); err != nil {
		t.Fatalf("click 随应用启动: %v", err)
	}
	waitText(t, tt, "已关闭随应用启动")
	if autoStart || tt.Checked("随应用启动") {
		t.Fatalf("autoStart=%v checked=%v, want false", autoStart, tt.Checked("随应用启动"))
	}
	if err := tt.Click("随应用启动"); err != nil {
		t.Fatalf("click 随应用启动 again: %v", err)
	}
	waitText(t, tt, "已开启随应用启动")
	if !autoStart || !tt.Checked("随应用启动") {
		t.Fatalf("autoStart=%v checked=%v, want true", autoStart, tt.Checked("随应用启动"))
	}
}

func TestViewKeepAliveGuide(t *testing.T) {
	ignored := false
	batteryOpened, autoStartOpened := 0, 0
	model := NewModel(func() ([]Entry, error) {
		return BuildEntries(nil, nil, 7799, ""), nil
	}, Settings{
		KeepAliveIgnored: func() bool { return ignored },
		OpenBatterySettings: func() bool {
			batteryOpened++
			return true
		},
		OpenAutoStartSettings: func() bool {
			autoStartOpened++
			return true
		},
	})
	tt := ui.NewTester(View(model), 360, 640)
	defer tt.Close()

	waitText(t, tt, "后台保活")
	if !tt.HasText("未忽略电池优化，系统可能冻结后台") {
		t.Fatalf("missing warning; texts = %q", tt.Texts())
	}
	if err := tt.Click("自启动管理"); err != nil {
		t.Fatalf("click 自启动管理: %v", err)
	}
	waitText(t, tt, "请在自启动管理里允许本应用")
	if autoStartOpened != 1 {
		t.Fatalf("autoStartOpened = %d, want 1", autoStartOpened)
	}
	if err := tt.Click("省电策略"); err != nil {
		t.Fatalf("click 省电策略: %v", err)
	}
	waitText(t, tt, "请把省电策略设为「无限制」")
	if batteryOpened != 1 {
		t.Fatalf("batteryOpened = %d, want 1", batteryOpened)
	}
	ignored = true
	model.Refresh()
	waitText(t, tt, "已忽略电池优化")
}

func TestViewRefreshReloads(t *testing.T) {
	var friends []store.Friend
	model := NewModel(func() ([]Entry, error) {
		return BuildEntries(friends, nil, 7799, ""), nil
	}, Settings{})
	tt := ui.NewTester(View(model), 360, 640)
	defer tt.Close()

	waitText(t, tt, "管理页")
	friends = []store.Friend{{Alias: "bob", DisplayName: "Bob", PSK: "aa", Enabled: true}}
	if err := tt.Click("刷新"); err != nil {
		t.Fatalf("click 刷新: %v", err)
	}
	waitText(t, tt, "Bob")
}
