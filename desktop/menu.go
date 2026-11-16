package main

import (
	"github.com/egoist/mygo"
)

// menu is the application menu: refresh and export in File, the editing
// roles in Edit, and the view switches in View. It is rebuilt when a
// checked state changes.
func (a *app) menu() *mygo.Menu {
	item := func(label, accel string, fn func()) *mygo.MenuItem {
		return &mygo.MenuItem{Label: label, Accelerator: accel, Click: func(*mygo.MenuItem, *mygo.Window) { fn() }}
	}
	auto := func(label, key string) *mygo.MenuItem {
		return &mygo.MenuItem{
			Label:   label,
			Type:    mygo.MenuItemCheckbox,
			Checked: a.st.autoRefresh == key,
			Click: func(*mygo.MenuItem, *mygo.Window) {
				a.st.autoRefresh = key
				a.onAutoRefreshChange()
				mygo.App.SetMenu(a.menu())
			},
		}
	}
	source := func(label, key string) *mygo.MenuItem {
		return &mygo.MenuItem{
			Label:   label,
			Type:    mygo.MenuItemRadio,
			Checked: a.st.source == key,
			Click: func(*mygo.MenuItem, *mygo.Window) {
				a.st.source = key
				a.onSourceChange()
				mygo.App.SetMenu(a.menu())
			},
		}
	}
	tab := func(label, accel string, index int) *mygo.MenuItem {
		return item(label, accel, func() {
			a.st.tab = index
			a.onTabChange()
		})
	}
	return mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu},
		{Role: mygo.RoleFileMenu, Submenu: []*mygo.MenuItem{
			item("刷新", "CmdOrCtrl+R", func() { a.reload(true) }),
			{Type: mygo.MenuItemSeparator},
			item("导出 JSON…", "CmdOrCtrl+Shift+E", func() { a.export("json") }),
			item("导出 CSV…", "CmdOrCtrl+Shift+C", func() { a.export("csv") }),
			{Type: mygo.MenuItemSeparator},
			{Role: mygo.RoleQuit},
		}},
		{Role: mygo.RoleEditMenu},
		{Role: mygo.RoleViewMenu, Submenu: []*mygo.MenuItem{
			tab("总览", "CmdOrCtrl+1", tabOverview),
			tab("会话明细", "CmdOrCtrl+2", tabSessions),
			tab("请求明细", "CmdOrCtrl+3", tabRequests),
			tab("会话管理", "CmdOrCtrl+4", tabManage),
			{Type: mygo.MenuItemSeparator},
			auto("自动刷新: Off", "off"),
			auto("自动刷新: 5s", "5s"),
			auto("自动刷新: 30s", "30s"),
			auto("自动刷新: 5min", "5min"),
			{Type: mygo.MenuItemSeparator},
			source("数据源: Pi", "pi"),
			source("数据源: Codex", "codex"),
		}},
	})
}
