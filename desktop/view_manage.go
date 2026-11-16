package main

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

var manageColumns = []ui.TableColumn{
	{Title: "会话名称", ID: "displayName", Width: 300, MinWidth: 160},
	{Title: "时间", ID: "timestamp", Width: 170},
	{Title: "模型", ID: "model", Width: 130},
	{Title: "请求数", ID: "requests", Width: 80, Align: ui.End},
	{Title: "总token", ID: "totalTokens", Width: 110, Align: ui.End},
	{Title: "操作", ID: "actions", Width: 96},
}

func (a *app) managePage(c *ui.Context, t *ui.Theme) {
	entries := a.st.manageEntries()
	ui.Column(c).Grow(1).Padding(14, 8, 14, 10).Gap(8).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.SearchField(c, &a.st.searchManage).Width(320).Label("搜索会话管理").Placeholder("搜索会话名称 / ID / 项目路径 / 模型…")
			if strings.TrimSpace(a.st.searchManage) != "" {
				if ui.Button(c, "清除").Clicked() {
					a.st.searchManage = ""
				}
			}
			ui.Spacer(c)
			ui.Textf(c, "%s 个会话 · %d 个分组", fmtCount(len(a.st.data.manage)), countGroups(entries)).FontSize(11).TextColor(t.TextMuted)
		})
		if len(entries) == 0 {
			emptyState(c, t, "没有匹配的会话")
			return
		}
		a.manageTbl.Header = func(i int) bool { return entries[i].header }
		a.manageTbl.Key = func(i int) any {
			if entries[i].header {
				return "header:" + entries[i].section
			}
			return entries[i].section + "/" + entries[i].row.SessionId
		}
		a.manageTbl.Label = func(i int) string {
			if entries[i].header {
				return entries[i].label
			}
			return entries[i].row.DisplayName
		}
		a.manageTbl.Selected = &a.manageSel
		table := ui.Table(c, &a.manageTbl, manageColumns, len(entries), func(row, col int) {
			entry := entries[row]
			if entry.header {
				if col == 0 {
					ui.Text(c, entry.label).FontSize(11).Bold().TextColor(t.TextMuted).Background(t.Surface).SingleLine()
				}
				return
			}
			session := entry.row
			switch col {
			case 0:
				ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
					ui.Text(c, session.DisplayName).SingleLine()
					if session.IsTask {
						ui.Badge(c, "子代理")
					}
				})
			case 1:
				ui.Text(c, fmtTimestamp(session.Timestamp)).SingleLine()
			case 2:
				ui.Text(c, session.Model).SingleLine()
			case 3:
				ui.Textf(c, "%d", session.Requests).SingleLine()
			case 4:
				ui.Text(c, fmtCompact(session.TotalTokens)).SingleLine()
			case 5:
				if ui.Button(c, "重命名").Width(76).Clicked() {
					a.openRename(session.SessionId, session.DisplayName)
				}
			}
		}).Grow(1)
		if table.Submitted() && a.manageSel >= 0 && a.manageSel < len(entries) && !entries[a.manageSel].header {
			a.openDetail(entries[a.manageSel].row.SessionId)
		}
	})
}

func countGroups(entries []manageEntry) int {
	n := 0
	for _, entry := range entries {
		if entry.header {
			n++
		}
	}
	return n
}
