package main

import (
	"fmt"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const scopeNote = "口径说明：统计含 Pi 四载体（assistant / toolResult / compaction / branch_summary，含 assistant+usage）；" +
	"总输入 = input + cacheRead；总 token = input + cacheRead + output。Pi 压缩/内部请求与其他客户端请求不计入，与 pi-switch 网关有结构性差异（预期）。"

func (a *app) view(c *ui.Context) {
	if a.st == nil {
		return
	}
	t := c.Theme()
	a.shortcuts(c)
	ui.Column(c).Fill().Children(func() {
		a.header(c, t)
		a.toolbar(c, t)
		ui.Row(c).Padding(14, 2, 14, 0).Children(func() {
			if ui.Tabs(c, &a.st.tab, tabLabels...).Changed() {
				a.onTabChange()
			}
		})
		a.statusBar(c, t)
		if a.st.banner != "" {
			ui.Row(c).Padding(14, 0, 14, 4).Children(func() { a.errorBanner(c, t) })
		}
		if a.st.notice != "" {
			ui.Row(c).Padding(14, 0, 14, 4).Children(func() { a.noticeBar(c, t) })
		}
		switch a.st.tab {
		case tabOverview:
			a.overviewPage(c, t)
		case tabSessions:
			a.sessionsPage(c, t)
		case tabRequests:
			a.requestsPage(c, t)
		case tabManage:
			a.managePage(c, t)
		}
	})
	a.detailModal(c, t)
	a.renameModal(c, t)
}

func (a *app) header(c *ui.Context, t *ui.Theme) {
	ui.Row(c).Padding(14, 12, 14, 2).Gap(10).AlignItems(ui.Center).Children(func() {
		ui.Text(c, "Token Analyzer").FontSize(20).Bold()
		ui.Text(c, "ledger").FontSize(10).TextColor(t.TextMuted).Padding(2, 8).Background(t.Surface).Radius(99)
		ui.Spacer(c)
		pill(c, t, "dir", shortPath(a.set.Dir), a.set.Dir)
		pill(c, t, "db", shortPath(a.b.LedgerPath()), a.b.LedgerPath())
		count := fmtCount(a.st.sessionCount)
		if a.st.hasTimeFilter() && a.st.filteredCount > 0 {
			count = fmt.Sprintf("%s / %s", fmtCount(a.st.filteredCount), count)
		}
		pill(c, t, "会话数", count, "筛选后 / 全部会话")
		pill(c, t, "范围", a.st.rangeText, a.st.rangeText)
	})
}

func (a *app) toolbar(c *ui.Context, t *ui.Theme) {
	ui.Row(c).Padding(14, 6, 14, 4).Gap(8).AlignItems(ui.Center).Children(func() {
		if ui.Segmented(c, &a.st.preset, presetLabels...).Changed() {
			a.onPresetChange()
		}
		if presetKeys[a.st.preset] == "custom" {
			if ui.DateInput(c, &a.st.since).Width(150).Changed() {
				a.onRangeChange()
			}
			if ui.TimeInput(c, &a.st.since).Width(96).Changed() {
				a.onRangeChange()
			}
			ui.Text(c, "—").TextColor(t.TextMuted)
			if ui.DateInput(c, &a.st.until).Width(150).Changed() {
				a.onRangeChange()
			}
			if ui.TimeInput(c, &a.st.until).Width(96).Changed() {
				a.onRangeChange()
			}
		}
		ui.Spacer(c)
		ui.Text(c, "数据源").FontSize(11).TextColor(t.TextMuted)
		source := sourceLabels[sourceIndex(a.st.source)]
		if ui.Select(c, &source, sourceLabels).Width(110).Changed() {
			for i, label := range sourceLabels {
				if label == source {
					a.st.source = sourceKeys[i]
				}
			}
			a.onSourceChange()
		}
		auto := autoRefreshLabels[autoRefreshIndex(a.st.autoRefresh)]
		if ui.Select(c, &auto, autoRefreshLabels).Width(150).Changed() {
			for i, label := range autoRefreshLabels {
				if label == auto {
					a.st.autoRefresh = autoRefreshKeys[i]
				}
			}
			a.onAutoRefreshChange()
			mygo.App.SetMenu(a.menu())
		}
		if a.st.loading {
			ui.Spinner(c)
		}
		if ui.Button(c, "刷新").Clicked() {
			a.reload(true)
		}
	})
}

func (a *app) statusBar(c *ui.Context, t *ui.Theme) {
	ui.Row(c).Padding(14, 0, 14, 6).Gap(10).AlignItems(ui.Center).Children(func() {
		updated := "尚未加载"
		if !a.st.statusAt.IsZero() {
			updated = "已更新 " + fmtClock(a.st.statusAt)
		}
		ui.Textf(c, "%s · %s · 会话数 %s", updated, a.st.rangeText, fmtCount(a.st.sessionCount)).FontSize(11).TextColor(t.TextMuted)
		if a.st.hasTimeFilter() && a.st.filteredCount > 0 {
			ui.Textf(c, "筛选后 %s", fmtCount(a.st.filteredCount)).FontSize(11).TextColor(t.TextMuted)
		}
		ui.Spacer(c)
		if len(a.st.warnings) > 0 {
			ui.Collapsible(c, fmt.Sprintf("同步警告 (%d)", len(a.st.warnings)), &a.warnOpen, func() {
				ui.Column(c).Gap(2).Children(func() {
					for _, warning := range a.st.warnings {
						ui.Text(c, warning).FontSize(10).TextColor(t.Warning)
					}
				})
			})
		}
	})
}

func (a *app) shortcuts(c *ui.Context) {
	c.OnShortcut(ui.Cmd, ui.KeyR, func() { a.reload(true) })
	c.OnShortcut(ui.Cmd|ui.Shift, ui.KeyE, func() { a.export("json") })
	c.OnShortcut(ui.Cmd|ui.Shift, ui.KeyC, func() { a.export("csv") })
}
