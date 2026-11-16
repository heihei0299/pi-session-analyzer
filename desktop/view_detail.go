package main

import (
	"github.com/egoist/mygo/ui"

	"github.com/heihei0299/token-analyzer/internal/domain"
)

var detailRequestColumns = []ui.TableColumn{
	{Title: "时间", ID: "timestamp", Width: 170},
	{Title: "模型", ID: "model", Width: 100},
	{Title: "输入", ID: "input", Width: 70, Align: ui.End},
	{Title: "输出", ID: "output", Width: 70, Align: ui.End},
	{Title: "缓存率", ID: "cacheRate", Width: 76, Align: ui.End},
	{Title: "总token", ID: "totalTokens", Width: 90, Align: ui.End},
	{Title: "花费", ID: "cost", Width: 110, Align: ui.End},
}

func (a *app) detailModal(c *ui.Context, t *ui.Theme) {
	if !a.st.showDetail {
		return
	}
	ui.Modal(c, &a.st.showDetail, func() {
		ui.Column(c).Width(900).Height(580).Padding(16).Gap(8).Children(func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				if ui.EditableText(c, &a.st.renameValue).FontSize(18).Bold().Tooltip("回车保存，Esc 撤销").Changed() {
					if a.st.detail != nil {
						a.renameSession(a.st.detail.Session.SessionId, a.st.renameValue)
					}
				}
				if a.st.renaming {
					ui.Spinner(c)
				}
				ui.Spacer(c)
				if ui.Button(c, "关闭").Clicked() {
					a.st.showDetail = false
				}
			})
			if a.st.renameErr != "" {
				ui.Text(c, a.st.renameErr).FontSize(11).TextColor(t.Danger)
			}
			if a.st.detailErr != "" {
				ui.Text(c, a.st.detailErr).FontSize(12).TextColor(t.Danger)
				return
			}
			if a.st.detail == nil {
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					ui.Spinner(c)
					ui.Text(c, "加载中…").FontSize(11).TextColor(t.TextMuted)
				})
				return
			}
			d := a.st.detail
			ui.Textf(c, "会话 %s · %s · %s", d.Session.SessionId, fmtTimestamp(d.Session.Timestamp), d.Session.Cwd).FontSize(11).TextColor(t.TextMuted).SingleLine()
			ui.Row(c).Gap(24).Children(func() {
				mini := func(label, value string) {
					ui.Column(c).Gap(1).Children(func() {
						ui.Text(c, label).FontSize(10).TextColor(t.TextMuted)
						ui.Text(c, value).FontSize(15).Bold()
					})
				}
				mini("请求数", fmtCount(d.Totals.Main.Requests))
				mini("总 token", fmtCompact(d.Totals.Main.TotalTokens))
				mini("输入 · 总输入", fmtCompact(d.Totals.Main.Input+d.Totals.Main.CacheRead))
				mini("输出", fmtCompact(d.Totals.Main.Output))
				mini("缓存率", fmtRate(d.Totals.Main.CacheRate))
				cost, _ := costText(d.Totals.Main.Cost, d.Totals.Main.CostStatus)
				mini("花费", cost)
			})
			ui.Divider(c)
			ui.Textf(c, "子代理会话（%d）", len(d.Children)).FontSize(12).Bold()
			if len(d.Children) == 0 {
				ui.Text(c, "无子代理").FontSize(11).TextColor(t.TextMuted)
			} else {
				ui.Scroll(c).Height(80).Children(func() {
					ui.Column(c).Gap(2).Children(func() {
						for _, child := range d.Children {
							ui.Textf(c, "%s · %s · %s tokens", child.DisplayName, fmtTimestamp(child.Timestamp), fmtCompact(child.TotalTokens)).FontSize(11).SingleLine()
						}
					})
				})
			}
			ui.Textf(c, "请求（%d）", len(d.Requests)).FontSize(12).Bold()
			if len(d.Requests) == 0 {
				ui.Text(c, "无请求记录").FontSize(11).TextColor(t.TextMuted)
				return
			}
			rows := d.Requests
			if len(rows) > 20 {
				rows = rows[:20]
			}
			ui.Table(c, &a.detailReqTbl, detailRequestColumns, len(rows), func(row, col int) {
				detailRequestCell(c, rows[row], col)
			}).Height(210)
			if len(d.Requests) > 20 {
				ui.Textf(c, "仅显示前 20 条，共 %d 条", len(d.Requests)).FontSize(10).TextColor(t.TextMuted)
			}
		})
	})
}

func detailRequestCell(c *ui.Context, row domain.RequestRow, col int) {
	cost, costTip := costCellText(row.Cost, row.CostStatus)
	switch col {
	case 0:
		ui.Text(c, fmtTimestamp(row.Timestamp)).SingleLine()
	case 1:
		ui.Text(c, row.Model).SingleLine()
	case 2:
		ui.Text(c, fmtCompact(row.Input)).SingleLine()
	case 3:
		ui.Text(c, fmtCompact(row.Output)).SingleLine()
	case 4:
		ui.Text(c, fmtRate(row.CacheRate)).SingleLine()
	case 5:
		ui.Text(c, fmtCompact(row.TotalTokens)).SingleLine()
	case 6:
		ui.Text(c, cost).SingleLine().Tooltip(costTip)
	}
}

func (a *app) renameModal(c *ui.Context, t *ui.Theme) {
	if !a.st.renameOpen {
		return
	}
	ui.Modal(c, &a.st.renameOpen, func() {
		ui.Column(c).Width(460).Padding(16).Gap(10).Children(func() {
			ui.Text(c, "重命名会话").FontSize(15).Bold()
			ui.Textf(c, "会话 %s", a.st.renameID).FontSize(10).TextColor(t.TextMuted).SingleLine()
			ui.TextInput(c, &a.st.renameValue).AutoFocus().Width(420)
			if a.st.renameErr != "" {
				ui.Text(c, a.st.renameErr).FontSize(11).TextColor(t.Danger)
			}
			ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
				if ui.Button(c, "取消").Clicked() {
					a.st.renameOpen = false
				}
				if ui.PrimaryButton(c, "保存").Disabled(a.st.renaming).Clicked() {
					a.renameSession(a.st.renameID, a.st.renameValue)
				}
			})
		})
	})
}
