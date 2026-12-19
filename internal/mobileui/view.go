package mobileui

import (
	"context"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Loader reads the current entry list from the local store.
type Loader func() ([]Entry, error)

// Model is the state the mobile home view reads. Its tick signal is bumped
// to ask the view to reload the entries.
type Model struct {
	load Loader
	tick *ui.Signal[int]
}

// NewModel makes a Model backed by load.
func NewModel(load Loader) *Model {
	return &Model{load: load, tick: ui.NewSignal(0)}
}

// Refresh asks the view to reload the entries from the store.
func (m *Model) Refresh() {
	m.tick.Update(func(n int) int { return n + 1 })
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
)

// View returns the view function showing the entry list for m.
func View(m *Model) func() {
	return func() {
		view(m)
	}
}

func view(m *Model) {
	entries := ui.NewAsync(m.tick.Get, func(_ context.Context, _ int) ([]Entry, error) {
		return m.load()
	})
	ui.Column().Style(pageStyle).Children(func() {
		ui.Row().Style(headStyle).Children(func() {
			ui.Text("well-net").Style(pageTitle).Role(ui.RoleHeading)
			ui.Spacer()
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
						section("我的主页", func() []Entry { return FilterKind(entries.Get(), KindHome) }, true)
						section("好友", func() []Entry { return FilterKind(entries.Get(), KindFriend) }, false)
						section("我的服务", func() []Entry { return FilterKind(entries.Get(), KindService) }, false)
					})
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
