package mobileui

import (
	"context"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"remoon.net/we/internal/userprefs"
)

// Loader reads the current entry list from the local store.
type Loader func() ([]Entry, error)

// Settings reads and saves user-level app settings. Nil callbacks hide the
// settings entry.
type Settings struct {
	GetPort        func() int
	SetPort        func(port int) error
	ServiceRunning func() bool
	StartService   func() error
	StopService    func() error
	GetAutoStart   func() bool
	SetAutoStart   func(auto bool) error
	// KeepAliveIgnored reports whether the system exempts the app from
	// battery optimizations; nil hides the keep-alive guide.
	KeepAliveIgnored func() bool
	// OpenBatterySettings opens the battery optimization page for the app,
	// reporting false when it cannot.
	OpenBatterySettings func() bool
	// OpenAutoStartSettings opens the vendor's auto-start page, reporting
	// false when the system has none.
	OpenAutoStartSettings func() bool
}

// Model is the state the mobile home view reads. Its tick signal is bumped
// to ask the view to reload the entries.
type Model struct {
	load          Loader
	tick          *ui.Signal[int]
	settings      Settings
	page          *ui.Signal[int]
	port          *ui.Signal[string]
	serviceOn     *ui.Signal[bool]
	autoStart     *ui.Signal[bool]
	notice        *ui.Signal[string]
	noticeErr     *ui.Signal[bool]
	keepIgnored   *ui.Signal[bool]
	keepNotice    *ui.Signal[string]
	keepNoticeErr *ui.Signal[bool]
}

// NewModel makes a Model backed by load.
func NewModel(load Loader, settings Settings) *Model {
	return &Model{
		load:          load,
		tick:          ui.NewSignal(0),
		settings:      settings,
		page:          ui.NewSignal(0),
		port:          ui.NewSignal(""),
		serviceOn:     ui.NewSignal(false),
		autoStart:     ui.NewSignal(true),
		notice:        ui.NewSignal(""),
		noticeErr:     ui.NewSignal(false),
		keepIgnored:   ui.NewSignal(false),
		keepNotice:    ui.NewSignal(""),
		keepNoticeErr: ui.NewSignal(false),
	}
}

// Refresh asks the view to reload the entries from the store.
func (m *Model) Refresh() {
	if m.settings.KeepAliveIgnored != nil {
		m.keepIgnored.Set(m.settings.KeepAliveIgnored())
		m.keepNotice.Set("")
	}
	m.tick.Update(func(n int) int { return n + 1 })
}

// OpenSettings switches the view to its settings page.
func (m *Model) OpenSettings() {
	m.openSettings()
}

var (
	pageStyle = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background))
	headStyle = s.Of(s.Width(s.Fill), s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(12), s.Padding(16, 16, 8, 16))
	bodyStyle = s.Of(s.Width(s.Fill), s.Padding(16), s.Gap(16))
	secStyle  = s.Of(s.Width(s.Fill), s.Gap(8))
	secTitle  = s.Of(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted))
	itemStyle = s.Of(
		s.Width(s.Fill), s.Gap(2), s.Padding(12, 14), s.Radius(8),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
	)
	itemTitle = s.Of(s.FontSize(16), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
	itemSub   = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	emptyText = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	pageTitle = s.Of(s.FontSize(22), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
	noticeOK  = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	noticeBad = s.Of(s.FontSize(13), s.TextColor(s.Palette.Danger))
	cardStyle = s.Of(
		s.Width(s.Fill), s.Gap(8), s.Padding(12, 14), s.Radius(8),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	)
	btnRow = s.Of(s.Width(s.Fill), s.Direction(s.Horizontal), s.Gap(8))
)

// View returns the view function showing the entry list for m.
func View(m *Model) func() {
	return func() {
		view(m)
	}
}

func view(m *Model) {
	ui.Show(func() bool { return m.page.Get() == 0 }, func() {
		listView(m)
	}, func() {
		settingsView(m)
	})
}

func listView(m *Model) {
	entries := ui.NewAsync(m.tick.Get, func(_ context.Context, _ int) ([]Entry, error) {
		return m.load()
	})
	ui.Column().Style(pageStyle).Children(func() {
		ui.Row().Style(headStyle).Children(func() {
			ui.Text("we-local").Style(pageTitle).Role(ui.RoleHeading)
			ui.Spacer()
			if m.settings.GetPort != nil && m.settings.SetPort != nil {
				ui.Button("设置").OnClick(m.openSettings)
			}
			ui.Button("刷新").OnClick(func() { ui.Refresh(entries) })
		})
		ui.Errored(func(err error, reset func()) {
			ui.Column().Style(bodyStyle).Children(func() {
				ui.Text("加载入口失败").Style(itemTitle)
				ui.Text(err.Error()).Style(s.FontSize(13), s.TextColor(s.Palette.Danger))
				ui.Button("重试").OnClick(reset)
			})
		}, func() {
			ui.Loading(func() {
				ui.Row().Style(s.Of(s.Width(s.Fill), s.Padding(16), s.Gap(8), s.Align(s.Center))).Children(func() {
					ui.Spinner()
					ui.Text("正在加载…").Style(emptyText)
				})
			}, func() {
				ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1)).Children(func() {
					ui.Column().Style(bodyStyle).Children(func() {
						section("本机", func() []Entry { return FilterKind(entries.Get(), KindAdmin) }, true)
						if m.keepAliveAvailable() {
							keepAliveSection(m)
						}
						section("我的主页", func() []Entry { return FilterKind(entries.Get(), KindHome) }, true)
						section("好友", func() []Entry { return FilterKind(entries.Get(), KindFriend) }, false)
						section("我的服务", func() []Entry { return FilterKind(entries.Get(), KindService) }, false)
					})
				})
			})
		})
	})
}

func (m *Model) keepAliveAvailable() bool {
	return m.settings.KeepAliveIgnored != nil
}

func (m *Model) openBatterySettings() {
	if m.settings.OpenBatterySettings == nil {
		return
	}
	if m.settings.OpenBatterySettings() {
		m.setKeepNotice("请把省电策略设为「无限制」", false)
	} else {
		m.setKeepNotice("无法打开省电设置，请到系统设置允许后台运行", true)
	}
}

func (m *Model) openAutoStartSettings() {
	if m.settings.OpenAutoStartSettings == nil {
		return
	}
	if m.settings.OpenAutoStartSettings() {
		m.setKeepNotice("请在自启动管理里允许本应用", false)
	} else {
		m.setKeepNotice("系统没有自启动管理页，请在应用信息里允许后台运行", true)
	}
}

func (m *Model) setKeepNotice(text string, isErr bool) {
	m.keepNotice.Set(text)
	m.keepNoticeErr.Set(isErr)
}

// keepAliveSection guides the user through the system settings that keep the
// local service reachable while the app is in the background: vendor
// auto-start and ignoring battery optimizations (MIUI/HyperOS freezes
// background processes even with a foreground service).
func keepAliveSection(m *Model) {
	ui.Column().Style(secStyle).Children(func() {
		ui.Text("后台保活").Style(secTitle).Role(ui.RoleHeading)
		ui.Column().Style(cardStyle).Children(func() {
			ui.Show(m.keepIgnored.Get, func() {
				ui.Text("已忽略电池优化").Style(noticeOK)
			}, func() {
				ui.Text("未忽略电池优化，系统可能冻结后台").Style(noticeBad)
			})
			ui.Text("小米/红米手机还需在「自启动管理」允许本应用，否则切到浏览器几分钟后服务会被冻结。").Style(emptyText)
			ui.Row().Style(btnRow).Children(func() {
				if m.settings.OpenAutoStartSettings != nil {
					ui.Button("自启动管理").OnClick(m.openAutoStartSettings)
				}
				if m.settings.OpenBatterySettings != nil {
					ui.Button("省电策略").OnClick(m.openBatterySettings)
				}
			})
			ui.Show(func() bool { return m.keepNotice.Get() != "" }, func() {
				ui.Show(m.keepNoticeErr.Get, func() {
					ui.Text(m.keepNotice).Style(noticeBad)
				}, func() {
					ui.Text(m.keepNotice).Style(noticeOK)
				})
			})
		})
	})
}

func section(title string, items func() []Entry, alwaysShow bool) {
	empty := func() bool { return len(items()) == 0 }
	if !alwaysShow {
		ui.Show(func() bool { return !empty() }, func() {
			sectionBody(title, items)
		}, func() {
			ui.Column().Style(secStyle).Children(func() {
				ui.Text(title).Style(secTitle)
				ui.Text("暂无").Style(emptyText)
			})
		})
		return
	}
	sectionBody(title, items)
}

func sectionBody(title string, items func() []Entry) {
	ui.Column().Style(secStyle).Children(func() {
		ui.Text(title).Style(secTitle).Role(ui.RoleHeading)
		ui.For(items, func(e Entry) string { return e.Key }, itemRow)
	})
}

func itemRow(e Entry) {
	url := e.URL
	ui.Column().Style(itemStyle).Focusable().Role(ui.RoleLink).Label(e.Title).OnClick(func() {
		ui.Current().OpenURL(url)
	}).Children(func() {
		ui.Text(e.Title).Style(itemTitle)
		ui.Text(e.Subtitle).Style(itemSub)
	})
}

func (m *Model) openSettings() {
	port := m.settings.GetPort()
	m.port.Set(strconv.Itoa(port))
	if m.serviceAvailable() {
		m.serviceOn.Set(m.settings.ServiceRunning())
	}
	if m.autoStartAvailable() {
		m.autoStart.Set(m.settings.GetAutoStart())
	}
	m.notice.Set("")
	m.noticeErr.Set(false)
	m.page.Set(1)
}

func (m *Model) serviceAvailable() bool {
	return m.settings.ServiceRunning != nil && m.settings.StartService != nil && m.settings.StopService != nil
}

func (m *Model) autoStartAvailable() bool {
	return m.settings.GetAutoStart != nil && m.settings.SetAutoStart != nil
}

func (m *Model) saveAutoStart() {
	if !m.autoStartAvailable() {
		return
	}
	enabled := m.autoStart.Get()
	if err := m.settings.SetAutoStart(enabled); err != nil {
		m.autoStart.Set(!enabled)
		m.setNotice("保存随应用启动失败: "+err.Error(), true)
		return
	}
	if enabled {
		m.setNotice("已开启随应用启动", false)
	} else {
		m.setNotice("已关闭随应用启动", false)
	}
}

func (m *Model) toggleService() {
	if !m.serviceAvailable() {
		return
	}
	if m.settings.ServiceRunning() {
		if err := m.settings.StopService(); err != nil {
			m.setNotice("关闭服务失败: "+err.Error(), true)
		} else {
			m.setNotice("服务已关闭", false)
		}
	} else {
		if err := m.settings.StartService(); err != nil {
			m.setNotice("启动服务失败: "+err.Error(), true)
		} else {
			m.setNotice("服务已启动", false)
		}
	}
	m.serviceOn.Set(m.settings.ServiceRunning())
}

func (m *Model) setNotice(text string, isErr bool) {
	m.notice.Set(text)
	m.noticeErr.Set(isErr)
}

func (m *Model) savePort() {
	port, err := strconv.Atoi(strings.TrimSpace(m.port.Get()))
	if err == nil {
		err = userprefs.ValidatePort(port)
	}
	if err != nil {
		m.setNotice("端口必须在 1-65535 之间", true)
		return
	}
	if err := m.settings.SetPort(port); err != nil {
		m.setNotice(err.Error(), true)
		return
	}
	m.setNotice("端口已保存: "+strconv.Itoa(port), false)
	m.Refresh()
}

func settingsView(m *Model) {
	ui.Column().Style(pageStyle).Children(func() {
		ui.Row().Style(headStyle).Children(func() {
			ui.Button("返回").OnClick(func() { m.page.Set(0) })
			ui.Text("设置").Style(pageTitle).Role(ui.RoleHeading)
		})
		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1)).Children(func() {
			ui.Column().Style(bodyStyle).Children(func() {
				if m.serviceAvailable() {
					ui.Column().Style(secStyle).Children(func() {
						ui.Text("本机服务").Style(secTitle).Role(ui.RoleHeading)
						ui.Show(func() bool { return m.serviceOn.Get() }, func() {
							ui.Text("运行中").Style(noticeOK)
						}, func() {
							ui.Text("已停止").Style(noticeBad)
						})
						ui.Button(func() string {
							if m.serviceOn.Get() {
								return "关闭服务"
							}
							return "启动服务"
						}).OnClick(m.toggleService)
					})
				}
				ui.Column().Style(secStyle).Children(func() {
					ui.Text("服务端口").Style(secTitle).Role(ui.RoleHeading)
					ui.Text("本机服务与隧道转发使用的端口，保存后立即生效。").Style(emptyText)
					ui.TextInput(m.port).Placeholder(strconv.Itoa(userprefs.DefaultPort)).
						OnSubmit(m.savePort).Label("端口").Style(s.Width(s.Fill))
					ui.Button("保存端口").OnClick(m.savePort)
				})
				if m.autoStartAvailable() {
					ui.Column().Style(secStyle).Children(func() {
						ui.Text("启动").Style(secTitle).Role(ui.RoleHeading)
						ui.Checkbox(m.autoStart, "随应用启动").OnChange(m.saveAutoStart)
						ui.Text("应用启动时自动启动本机服务").Style(emptyText)
					})
				}
				ui.Show(func() bool { return m.notice.Get() != "" }, func() {
					ui.Show(m.noticeErr.Get, func() {
						ui.Text(m.notice).Style(noticeBad)
					}, func() {
						ui.Text(m.notice).Style(noticeOK)
					})
				})
			})
		})
	})
}
