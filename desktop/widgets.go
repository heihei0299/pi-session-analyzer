package main

import (
	"fmt"
	"strconv"

	"github.com/egoist/mygo/ui"
)

// pill is a small labelled value in the header, as the web panel's meta
// strip shows.
func pill(c *ui.Context, t *ui.Theme, label, value, tip string) {
	ui.Row(c).Gap(4).Padding(3, 8).Background(t.Surface).Radius(99).AlignItems(ui.Center).Tooltip(tip).Children(func() {
		ui.Text(c, label).FontSize(10).TextColor(t.TextMuted)
		ui.Text(c, value).FontSize(11).SingleLine()
	})
}

// statCard is one figure of the overview.
func statCard(c *ui.Context, t *ui.Theme, label, value, sub, tip string) {
	ui.Column(c).Grow(1).Padding(10).Gap(2).Background(t.Surface).Radius(8).Children(func() {
		ui.Text(c, label).FontSize(11).TextColor(t.TextMuted).SingleLine()
		ui.Text(c, value).FontSize(18).Bold().SingleLine().Tooltip(tip)
		ui.Text(c, sub).FontSize(10).TextColor(t.TextMuted).SingleLine()
	})
}

// tape is the proportional input/cache/output bar, with the same minimum
// segment width and hover detail the web panel gives it.
func (a *app) tape(c *ui.Context, t *ui.Theme) {
	var in, cache, out float64
	if a.st.data.totals != nil {
		in = a.st.data.totals.Input
		cache = a.st.data.totals.CacheRead
		out = a.st.data.totals.Output
	}
	total := in + cache + out
	ui.Column(c).Gap(6).Padding(12).Background(t.Surface).Radius(8).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "Token tape — 构成").FontSize(12).Bold()
			ui.Spacer(c)
			ui.Text(c, "输入 / 缓存 / 输出").FontSize(10).TextColor(t.TextMuted)
		})
		ui.Box(c).Height(26).Radius(5).Draw(func(p *ui.Painter, r ui.Rect) {
			if total <= 0 {
				p.Fill(r, t.SurfacePressed, 5)
				return
			}
			shares := []float64{in / total, cache / total, out / total}
			// The web panel gives every segment at least 6%; scaling the
			// shares keeps the bar inside its box.
			sum := 0.0
			for i, share := range shares {
				if share < 0.06 {
					shares[i] = 0.06
				}
				sum += shares[i]
			}
			colors := []ui.Color{t.Accent, t.Success, t.Warning}
			x := r.X
			for i, share := range shares {
				w := r.W * float32(share/sum)
				p.Fill(ui.Rect{X: x, Y: r.Y, W: w, H: r.H}, colors[i], 5)
				x += w
			}
		})
		ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
			legend := func(color ui.Color, label, value string) {
				ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
					ui.Box(c).Size(8, 8).Radius(4).Background(color)
					ui.Text(c, label).FontSize(10).TextColor(t.TextMuted)
					ui.Text(c, value).FontSize(10)
				})
			}
			legend(t.Accent, "输入 input", fmtCompact(in))
			legend(t.Success, "缓存 cacheRead", fmtCompact(cache))
			legend(t.Warning, "输出 output", fmtCompact(out))
			ui.Spacer(c)
			if total <= 0 {
				ui.Text(c, "当前筛选范围内暂无 Token 消耗数据").FontSize(10).TextColor(t.TextMuted)
			} else {
				ui.Text(c, fmt.Sprintf("%s · %s · %s", fmtCompact(in), fmtCompact(cache), fmtCompact(out))).FontSize(10).TextColor(t.TextMuted)
			}
		})
	})
}

// pager is the shared footer of the two detail tables.
func (a *app) pager(c *ui.Context, t *ui.Theme, cursor *listCursor, total int, onChange func()) {
	pages := cursor.pages(total)
	size := strconv.Itoa(cursor.size)
	ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Text(c, "每页").FontSize(11).TextColor(t.TextMuted)
		if ui.Select(c, &size, pageSizeLabels).Width(84).Changed() {
			if n, err := strconv.Atoi(size); err == nil {
				cursor.size = n
				cursor.page = 1
				onChange()
			}
		}
		ui.Textf(c, "第 %d / %d 页 · 共 %s 行", cursor.page, pages, fmtCount(total)).FontSize(11).TextColor(t.TextMuted)
		ui.Spacer(c)
		if ui.Button(c, "上一页").Disabled(cursor.page <= 1).Clicked() {
			cursor.page--
			onChange()
		}
		if ui.Button(c, "下一页").Disabled(cursor.page >= pages).Clicked() {
			cursor.page++
			onChange()
		}
	})
}

func (a *app) errorBanner(c *ui.Context, t *ui.Theme) {
	ui.Row(c).Padding(10, 8).Gap(8).AlignItems(ui.Center).Background(t.Danger.Alpha(0.12)).Radius(6).Children(func() {
		ui.Text(c, a.st.banner).FontSize(12).TextColor(t.Danger)
		ui.Spacer(c)
		if ui.Button(c, "关闭").Clicked() {
			a.st.banner = ""
			a.st.dataErr = ""
		}
	})
}

func (a *app) noticeBar(c *ui.Context, t *ui.Theme) {
	ui.Row(c).Padding(10, 8).Gap(8).AlignItems(ui.Center).Background(t.Success.Alpha(0.12)).Radius(6).Children(func() {
		ui.Text(c, a.st.notice).FontSize(12).TextColor(t.Success).SingleLine()
		ui.Spacer(c)
		if ui.Button(c, "关闭").Clicked() {
			a.st.notice = ""
		}
	})
}

func emptyState(c *ui.Context, t *ui.Theme, message string) {
	ui.Column(c).Fill().Center().Children(func() {
		ui.Text(c, message).FontSize(12).TextColor(t.TextMuted)
	})
}
