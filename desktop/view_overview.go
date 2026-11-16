package main

import (
	"github.com/egoist/mygo/ui"

	"github.com/heihei0299/token-analyzer/internal/domain"
)

func (a *app) overviewPage(c *ui.Context, t *ui.Theme) {
	ui.Scroll(c).Grow(1).Padding(14).Gap(12).Children(func() {
		a.cards(c, t)
		a.tape(c, t)
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			if ui.Segmented(c, &a.st.groupBy, groupLabels...).Changed() {
				a.onGroupChange()
			}
			ui.Spacer(c)
			if a.st.exporting {
				ui.Spinner(c)
			}
			if ui.Button(c, "导出 JSON").Disabled(a.st.exporting).Clicked() {
				a.export("json")
			}
			if ui.Button(c, "导出 CSV").Disabled(a.st.exporting).Clicked() {
				a.export("csv")
			}
		})
		a.groupTable(c, t)
		ui.Text(c, scopeNote).FontSize(10).TextColor(t.TextMuted)
	})
}

func (a *app) cards(c *ui.Context, t *ui.Theme) {
	var totals domain.Totals
	if a.st.data.totals != nil {
		totals = *a.st.data.totals
	}
	cost, partial := costText(totals.Cost, totals.CostStatus)
	costSub := "Σ cost.total"
	switch {
	case partial:
		costSub = "部分可用（含 unpriced 源）"
	case totals.CostStatus == "unpriced":
		costSub = "未定价"
	}
	input := totals.Input + totals.CacheRead
	ui.Row(c).Gap(8).Children(func() {
		statCard(c, t, "总 token", fmtCompact(totals.TotalTokens), "input + cacheRead + output（网关口径）", fmtFloat(totals.TotalTokens)+" tokens")
		statCard(c, t, "请求数", fmtCompact(float64(totals.Requests)), "assistant+usage", fmtCount(totals.Requests)+" 请求")
		statCard(c, t, "输入 · 总输入", fmtCompact(input), "input + cacheRead", "input "+fmtFloat(totals.Input)+" + cacheRead "+fmtFloat(totals.CacheRead))
		statCard(c, t, "输出", fmtCompact(totals.Output), "含推理", "output "+fmtFloat(totals.Output)+"（reasoning "+fmtFloat(totals.Reasoning)+"）")
	})
	ui.Row(c).Gap(8).Children(func() {
		statCard(c, t, "缓存", fmtCompact(totals.CacheRead+totals.CacheWrite), "cacheRead + cacheWrite", "cacheRead "+fmtFloat(totals.CacheRead)+" + cacheWrite "+fmtFloat(totals.CacheWrite))
		statCard(c, t, "推理", fmtCompact(totals.Reasoning), "output 子集", fmtFloat(totals.Reasoning)+" reasoning tokens")
		statCard(c, t, "缓存率", fmtRate(totals.CacheRate), "cacheRead / 总输入", "cacheRead "+fmtFloat(totals.CacheRead)+" / 总输入 "+fmtFloat(input))
		statCard(c, t, "花费", cost, costSub, "Σ cost.total = "+fmtFloat(totals.Cost))
	})
}

func (a *app) groupTable(c *ui.Context, t *ui.Theme) {
	_, period := a.st.group()
	rows := len(a.st.data.groups)
	if period {
		rows = len(a.st.data.periods)
	}
	if rows == 0 {
		ui.Column(c).Height(100).Center().Children(func() {
			ui.Text(c, "当前筛选范围内暂无分组数据").FontSize(11).TextColor(t.TextMuted)
		})
		return
	}
	columns := []ui.TableColumn{
		{Title: "分组键", ID: "key", Width: 260},
		{Title: "请求数", ID: "requests", Width: 80, Align: ui.End},
		{Title: "总输入", ID: "input", Width: 110, Align: ui.End},
		{Title: "输出", ID: "output", Width: 110, Align: ui.End},
		{Title: "缓存率", ID: "cacheRate", Width: 90, Align: ui.End},
		{Title: "总token", ID: "totalTokens", Width: 120, Align: ui.End},
		{Title: "花费", ID: "cost", Width: 190, Align: ui.End},
	}
	ui.Table(c, &a.overviewTbl, columns, rows, func(row, col int) {
		var totals domain.Totals
		key := ""
		if period {
			entry := a.st.data.periods[row]
			totals = entry.Totals
			key = entry.Period
		} else {
			entry := a.st.data.groups[row]
			totals = entry.Totals
			switch {
			case entry.Model != "" && entry.Cwd != "":
				key = entry.Model + " · " + entry.Cwd
			case entry.Model != "":
				key = entry.Model
			default:
				key = entry.Cwd
			}
		}
		cost, costTip := costCellText(totals.Cost, totals.CostStatus)
		switch col {
		case 0:
			ui.Text(c, key).SingleLine()
		case 1:
			ui.Textf(c, "%d", totals.Requests).SingleLine()
		case 2:
			ui.Text(c, fmtCompact(totals.Input+totals.CacheRead)).SingleLine()
		case 3:
			ui.Text(c, fmtCompact(totals.Output)).SingleLine()
		case 4:
			ui.Text(c, fmtRate(totals.CacheRate)).SingleLine()
		case 5:
			ui.Text(c, fmtCompact(totals.TotalTokens)).SingleLine()
		case 6:
			ui.Text(c, cost).SingleLine().Tooltip(costTip)
		}
	}).Height(300)
}
