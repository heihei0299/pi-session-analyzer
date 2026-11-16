package main

import (
	"github.com/egoist/mygo/ui"

	"github.com/heihei0299/token-analyzer/internal/domain"
)

var sessionColumns = []ui.TableColumn{
	{Title: "会话名称", ID: "displayName", Width: 160, MinWidth: 100, Sortable: true},
	{Title: "会话ID", ID: "sessionId", Width: 110, MinWidth: 80, Sortable: true},
	{Title: "时间", ID: "timestamp", Width: 170, Sortable: true},
	{Title: "cwd", ID: "cwd", Width: 120, MinWidth: 90, Sortable: true},
	{Title: "模型", ID: "model", Width: 85, Sortable: true},
	{Title: "请求数", ID: "requests", Width: 76, Align: ui.End, Sortable: true},
	{Title: "输入", ID: "input", Width: 70, Align: ui.End, Sortable: true},
	{Title: "输出", ID: "output", Width: 70, Align: ui.End, Sortable: true},
	{Title: "缓存率", ID: "cacheRate", Width: 84, Align: ui.End, Sortable: true},
	{Title: "总token", ID: "totalTokens", Width: 90, Align: ui.End, Sortable: true},
	{Title: "花费", ID: "cost", Width: 110, Align: ui.End, Sortable: true},
}

func (a *app) sessionsPage(c *ui.Context, t *ui.Theme) {
	rows := a.st.visibleSessions()
	ui.Column(c).Grow(1).Padding(14, 8, 14, 10).Gap(8).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			if ui.SearchField(c, &a.st.searchSessions).Width(320).Label("搜索会话").Placeholder("过滤当前页会话名称 / ID / cwd…").Changed() {
				// Filtering is local; nothing to reload.
			}
			if a.st.searchSessions != "" {
				if ui.Button(c, "清除").Clicked() {
					a.st.searchSessions = ""
				}
			}
			ui.Spacer(c)
			ui.Textf(c, "%s / %s 条", fmtCount(len(rows)), fmtCount(a.st.data.sessionsTotal)).FontSize(11).TextColor(t.TextMuted)
		})
		if len(rows) == 0 {
			emptyState(c, t, "当前页没有匹配的会话")
		} else {
			a.sessionsTbl.Key = func(i int) any { return rows[i].SessionId }
			a.sessionsTbl.Label = func(i int) string { return rows[i].DisplayName }
			a.sessionsTbl.Selected = &a.sessionsSel
			table := ui.Table(c, &a.sessionsTbl, sessionColumns, len(rows), func(row, col int) {
				sessionCell(c, rows[row], col)
			}).Grow(1)
			if table.Changed() {
				a.onSessionSortChange()
			}
			if table.Submitted() && a.sessionsSel >= 0 && a.sessionsSel < len(rows) {
				a.openDetail(rows[a.sessionsSel].SessionId)
			}
		}
		a.pager(c, t, &a.st.sessions, a.st.data.sessionsTotal, func() {
			a.persist()
			a.reload(false)
		})
	})
}

func sessionCell(c *ui.Context, row domain.SessionRow, col int) {
	cost, costTip := costCellText(row.Cost, row.CostStatus)
	switch col {
	case 0:
		ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
			ui.Text(c, row.DisplayName).SingleLine().Tooltip(row.DisplayName)
			if row.IsTask {
				ui.Badge(c, "子代理")
			}
		})
	case 1:
		ui.Text(c, row.SessionId).SingleLine().Tooltip(row.SessionId)
	case 2:
		ui.Text(c, fmtTimestamp(row.Timestamp)).SingleLine()
	case 3:
		ui.Text(c, row.Cwd).SingleLine().Tooltip(row.Cwd)
	case 4:
		ui.Text(c, row.Model).SingleLine()
	case 5:
		ui.Textf(c, "%d", row.Requests).SingleLine()
	case 6:
		ui.Text(c, fmtCompact(row.Input)).SingleLine()
	case 7:
		ui.Text(c, fmtCompact(row.Output)).SingleLine()
	case 8:
		ui.Text(c, fmtRate(row.CacheRate)).SingleLine()
	case 9:
		ui.Text(c, fmtCompact(row.TotalTokens)).SingleLine()
	case 10:
		ui.Text(c, cost).SingleLine().Tooltip(costTip)
	}
}
