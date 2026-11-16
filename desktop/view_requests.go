package main

import (
	"github.com/egoist/mygo/ui"

	"github.com/heihei0299/token-analyzer/internal/domain"
)

var requestColumns = []ui.TableColumn{
	{Title: "会话名称", ID: "displayName", Width: 170, MinWidth: 100, Sortable: true},
	{Title: "会话ID", ID: "sessionId", Width: 120, MinWidth: 80, Sortable: true},
	{Title: "时间", ID: "timestamp", Width: 170, Sortable: true},
	{Title: "模型", ID: "model", Width: 100, Sortable: true},
	{Title: "输入", ID: "input", Width: 70, Align: ui.End, Sortable: true},
	{Title: "输出", ID: "output", Width: 70, Align: ui.End, Sortable: true},
	{Title: "缓存", ID: "cache", Width: 70, Align: ui.End, Sortable: true},
	{Title: "推理", ID: "reasoning", Width: 70, Align: ui.End, Sortable: true},
	{Title: "缓存率", ID: "cacheRate", Width: 70, Align: ui.End, Sortable: true},
	{Title: "总token", ID: "totalTokens", Width: 90, Align: ui.End, Sortable: true},
	{Title: "花费", ID: "cost", Width: 110, Align: ui.End, Sortable: true},
}

func (a *app) requestsPage(c *ui.Context, t *ui.Theme) {
	if a.st.source != "pi" {
		ui.Column(c).Grow(1).Padding(14).Children(func() {
			ui.Column(c).Fill().Center().Gap(6).Children(func() {
				ui.Text(c, "请求明细仅覆盖 Pi 会话").FontSize(13).Bold()
				ui.Textf(c, "当前数据源：%s。Codex/All 不提供请求窗口。", sourceLabels[sourceIndex(a.st.source)]).FontSize(11).TextColor(t.TextMuted)
			})
		})
		return
	}
	rows := a.st.data.requests
	ui.Column(c).Grow(1).Padding(14, 8, 14, 10).Gap(8).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Textf(c, "%s 条请求", fmtCount(a.st.data.requestsTotal)).FontSize(11).TextColor(t.TextMuted)
			ui.Spacer(c)
		})
		if len(rows) == 0 {
			emptyState(c, t, "当前页没有请求记录")
		} else {
			a.requestsTbl.Label = func(i int) string { return rows[i].DisplayName }
			a.requestsTbl.Selected = &a.requestsSel
			table := ui.Table(c, &a.requestsTbl, requestColumns, len(rows), func(row, col int) {
				requestCell(c, rows[row], col)
			}).Grow(1)
			if table.Changed() {
				a.onRequestSortChange()
			}
			if table.Submitted() && a.requestsSel >= 0 && a.requestsSel < len(rows) {
				a.openDetail(rows[a.requestsSel].SessionId)
			}
		}
		a.pager(c, t, &a.st.requests, a.st.data.requestsTotal, func() {
			a.persist()
			a.reload(false)
		})
	})
}

func requestCell(c *ui.Context, row domain.RequestRow, col int) {
	cost, costTip := costCellText(row.Cost, row.CostStatus)
	switch col {
	case 0:
		ui.Text(c, row.DisplayName).SingleLine().Tooltip(row.DisplayName)
	case 1:
		ui.Text(c, row.SessionId).SingleLine()
	case 2:
		ui.Text(c, fmtTimestamp(row.Timestamp)).SingleLine()
	case 3:
		ui.Text(c, row.Model).SingleLine()
	case 4:
		ui.Text(c, fmtCompact(row.Input)).SingleLine()
	case 5:
		ui.Text(c, fmtCompact(row.Output)).SingleLine()
	case 6:
		ui.Text(c, fmtCompact(row.CacheRead)).SingleLine()
	case 7:
		ui.Text(c, fmtCompact(row.Reasoning)).SingleLine()
	case 8:
		ui.Text(c, fmtRate(row.CacheRate)).SingleLine()
	case 9:
		ui.Text(c, fmtCompact(row.TotalTokens)).SingleLine()
	case 10:
		ui.Text(c, cost).SingleLine().Tooltip(costTip)
	}
}
