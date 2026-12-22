//go:build !android

package main

import (
	_ "embed"
	"log"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"remoon.net/we/internal/mobileui"
	"remoon.net/we/internal/store"
	"remoon.net/we/internal/userprefs"
)

//go:embed assets/tray.png
var trayIcon []byte

var tray *mygo.Tray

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
		settingsWin := mygo.NewWindow(mygo.WindowOptions{
			Title:   "we-local 设置",
			Width:   400,
			Height:  640,
			Hidden:  true,
			Content: ui.View(mobileui.View(model)),
		})
		settingsWin.OnClose(func(e *mygo.CloseEvent) {
			if e.Quitting {
				return
			}
			e.PreventDefault()
			settingsWin.Hide()
		})
		st.OnEvent(func(store.Event) error {
			settingsWin.Update(model.Refresh)
			return nil
		})

		openAdmin := func() {
			go func() {
				if err := mygo.Shell.OpenExternal(adminURL(settings.Port())); err != nil {
					log.Printf("打开管理页失败: %v", err)
				}
			}()
		}
		var adminItem, serviceItem *mygo.MenuItem
		syncMenu := func() {
			running := service.Running()
			adminItem.SetEnabled(running)
			if running {
				serviceItem.SetLabel("关闭服务")
			} else {
				serviceItem.SetLabel("启动服务")
			}
		}
		adminItem = &mygo.MenuItem{Label: "打开管理页", Click: func(*mygo.MenuItem, *mygo.Window) { openAdmin() }}
		serviceItem = &mygo.MenuItem{Label: "启动服务", Click: func(*mygo.MenuItem, *mygo.Window) {
			if service.Running() {
				if err := service.Stop(); err != nil {
					log.Printf("关闭服务失败: %v", err)
				}
			} else if err := service.Start(); err != nil {
				log.Printf("启动服务失败: %v", err)
			}
			syncMenu()
		}}
		menu := mygo.NewMenu([]*mygo.MenuItem{
			adminItem,
			mygo.Separator(),
			{Label: "设置", Click: func(*mygo.MenuItem, *mygo.Window) {
				model.OpenSettings()
				settingsWin.Update(model.Refresh)
				settingsWin.Show()
				settingsWin.Focus()
			}},
			mygo.Separator(),
			serviceItem,
			mygo.Separator(),
			{Role: mygo.RoleQuit},
		})
		t, err := mygo.NewTray(mygo.TrayOptions{
			Icon:    trayIcon,
			ToolTip: "we-local",
			Menu:    menu,
		})
		if err != nil {
			log.Printf("托盘初始化失败: %v", err)
			return
		}
		tray = t
		service.SetOnChange(func() { mygo.RunOnMain(syncMenu) })
		syncMenu()
	})
}
