//go:build android

package main

import (
	"log"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"remoon.net/well-net/internal/mobileui"
	"remoon.net/well-net/internal/store"
	"remoon.net/well-net/internal/userprefs"
	"remoon.net/well-net/modules/androidbg"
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
	})
	mygo.App.WhenReady(func() {
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:   "well-net",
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
	})
}

// TODO: 开机自启设置（BOOT_COMPLETED 接收器 + 启动前台服务），
// 设置页暂以「TODO：待实现」占位。

var backgroundKeeper androidbg.Keeper

func startBackgroundKeeper() {
	k, err := androidbg.NewKeeper()
	if err != nil {
		log.Printf("启动 Android 前台服务失败: %v", err)
		return
	}
	if err := k.Start("well-net", "正在后台运行，保持本地服务与隧道可访问"); err != nil {
		log.Printf("启动 Android 前台服务失败: %v", err)
		return
	}
	backgroundKeeper = k
}
