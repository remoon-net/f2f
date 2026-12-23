//go:build android

package main

import (
	"log"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"remoon.net/we/internal/mobileui"
	"remoon.net/we/internal/store"
	"remoon.net/we/internal/userprefs"
	"remoon.net/we/modules/androidbg"
)

func pocketBaseDataDir() (string, error) {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "pb_data"), nil
}

func setupPlatformUI(st *store.Store, settings *appSettings, service *localService) {
	model := mobileui.NewModel(func() ([]mobileui.Entry, error) {
		return loadMobileEntries(st, settings.Port())
	}, mobileui.Settings{
		GetPort:        settings.Port,
		SetPort:        settings.SetPort,
		ServiceRunning: service.Running,
		StartService:   service.Start,
		StopService:    service.Stop,
		GetAutoStart:   userprefs.AutoStart,
		SetAutoStart:   userprefs.SetAutoStart,
		KeepAliveIgnored: func() bool {
			k, err := keeperForSettings()
			if err != nil {
				return false
			}
			return k.IgnoringBatteryOptimizations()
		},
		OpenBatterySettings: func() bool {
			k, err := keeperForSettings()
			if err != nil {
				return false
			}
			return k.OpenBatterySettings()
		},
		OpenAutoStartSettings: func() bool {
			k, err := keeperForSettings()
			if err != nil {
				return false
			}
			return k.OpenAutoStartSettings()
		},
	})
	mygo.App.WhenReady(func() {
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:   "we-local",
			Width:   400,
			Height:  720,
			Content: ui.View(mobileui.View(model)),
		})
		refresh := func() { win.Update(model.Refresh) }
		st.OnEvent(func(store.Event) error {
			refresh()
			return nil
		})
		mygo.App.OnActivate(func(bool) { refresh() })
		mygo.Power.OnResume(refresh)
		// Must start while the app is in front: Android refuses a
		// foreground service started from the background.
		startBackgroundKeeper()
		model.Refresh()
	})
}

// TODO: 开机自启设置（BOOT_COMPLETED 接收器 + 启动前台服务），
// 设置页暂以「TODO：待实现」占位。

var backgroundKeeper androidbg.Keeper

func keeperForSettings() (androidbg.Keeper, error) {
	if backgroundKeeper != nil {
		return backgroundKeeper, nil
	}
	return androidbg.NewKeeper()
}

func startBackgroundKeeper() {
	k, err := androidbg.NewKeeper()
	if err != nil {
		log.Printf("启动 Android 前台服务失败: %v", err)
		return
	}
	if err := k.Start("we-local", "正在后台运行，保持本地服务与隧道可访问"); err != nil {
		log.Printf("启动 Android 前台服务失败: %v", err)
		return
	}
	backgroundKeeper = k
}
