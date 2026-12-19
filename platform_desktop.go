//go:build !android

package main

import (
	_ "embed"
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"remoon.net/well-net/internal/mobileui"
	"remoon.net/well-net/internal/store"
)

//go:embed assets/tray.png
var trayIcon []byte

var tray *mygo.Tray

func pocketBaseDataDir() (string, error) { return "", nil }

func setupPlatformUI(st *store.Store, settings *appSettings) {
	model := mobileui.NewModel(func() ([]mobileui.Entry, error) {
		return loadMobileEntries(st, settings.Port())
	}, mobileui.Settings{
		GetPort: settings.Port,
		SetPort: settings.SetPort,
	})
	mygo.App.WhenReady(func() {
		settingsWin := mygo.NewWindow(mygo.WindowOptions{
			Title:   "well-net 设置",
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
		menu := mygo.NewMenu([]*mygo.MenuItem{
			{Label: "打开管理页", Click: func(*mygo.MenuItem, *mygo.Window) { openAdmin() }},
			{Label: "设置", Click: func(*mygo.MenuItem, *mygo.Window) {
				model.OpenSettings()
				settingsWin.Update(model.Refresh)
				settingsWin.Show()
				settingsWin.Focus()
			}},
			mygo.Separator(),
			{Role: mygo.RoleQuit},
		})
		t, err := mygo.NewTray(mygo.TrayOptions{
			Icon:    trayIcon,
			ToolTip: "well-net",
			Menu:    menu,
		})
		if err != nil {
			log.Printf("托盘初始化失败: %v", err)
			return
		}
		tray = t
	})
}
