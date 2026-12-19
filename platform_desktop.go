//go:build !android

package main

import (
	_ "embed"
	"log"

	"github.com/egoist/mygo"

	"remoon.net/well-net/internal/store"
)

//go:embed assets/tray.png
var trayIcon []byte

var tray *mygo.Tray

func pocketBaseDataDir() (string, error) { return "", nil }

func setupPlatformUI(_ *store.Store) {
	mygo.App.WhenReady(func() {
		t, err := mygo.NewTray(mygo.TrayOptions{
			Icon:           trayIcon,
			IconIsTemplate: true,
			ToolTip:        "well-net",
		})
		if err != nil {
			log.Printf("托盘初始化失败: %v", err)
			return
		}
		tray = t
		t.OnClick(func() {
			go func() {
				if err := mygo.Shell.OpenExternal(adminURL); err != nil {
					log.Printf("打开管理页失败: %v", err)
				}
			}()
		})
	})
}
