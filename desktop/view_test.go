package main

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/heihei0299/token-analyzer/internal/domain"
	"github.com/heihei0299/token-analyzer/internal/sessiondata"
)

func sampleTotals() *domain.Totals {
	return &domain.Totals{
		Requests: 12, Input: 400, Output: 200, CacheRead: 500, CacheWrite: 10,
		Reasoning: 20, TotalTokens: 1100, Cost: 0.5, CacheRate: 500.0 / 900.0,
	}
}

func sampleSessions() []domain.SessionRow {
	return []domain.SessionRow{
		{Totals: domain.Totals{Requests: 2, TotalTokens: 100, CacheRate: 0.5}, SessionId: "uuid-1", DisplayName: "会话 Alpha", Timestamp: "2026-08-01T10:00:00Z", Cwd: "/work/a", CwdNorm: "/work/a", Model: "m1"},
		{Totals: domain.Totals{Requests: 3, TotalTokens: 200, CacheRate: 0.25}, SessionId: "uuid-2", DisplayName: "会话 Beta", Timestamp: "2026-08-02T10:00:00Z", Cwd: "/work/a", CwdNorm: "/work/a", Model: "m2"},
		{Totals: domain.Totals{Requests: 1, TotalTokens: 300, CacheRate: 0.1}, SessionId: "uuid-3", DisplayName: "子任务", Timestamp: "2026-08-03T10:00:00Z", Cwd: "/work/b", CwdNorm: "/work/b", Model: "m1", IsTask: true},
	}
}

func sampleRequests() []domain.RequestRow {
	return []domain.RequestRow{
		{Totals: domain.Totals{Input: 10, Output: 5, TotalTokens: 15}, SessionId: "uuid-1", DisplayName: "会话 Alpha", Timestamp: "2026-08-01T10:05:00Z", Model: "m1"},
	}
}

func sampleData() viewData {
	return viewData{
		totals:        sampleTotals(),
		meta:          &sessiondata.QueryMeta{Dir: "/work", SessionCount: 3},
		groups:        []domain.GroupRow{{Totals: *sampleTotals(), Model: "m1"}, {Totals: domain.Totals{Requests: 1, TotalTokens: 10}, Cwd: "/work/b"}},
		periods:       []domain.PeriodRow{{Totals: *sampleTotals(), Period: "2026-08-01"}},
		sessions:      sampleSessions(),
		sessionsTotal: 3,
		requests:      sampleRequests(),
		requestsTotal: 1,
		manage:        sampleSessions(),
	}
}

func newTestApp(t *testing.T, data viewData) *app {
	t.Helper()
	a := &app{
		done:        make(chan struct{}),
		groupOpen:   map[string]*bool{},
		sessionsSel: -1,
		requestsSel: -1,
		manageSel:   -1,
	}
	a.set = defaultSettings()
	a.set.Dir = "/work/pi"
	a.b = &fakeBackend{totals: data.totals, meta: data.meta, groups: data.groups, periods: data.periods, sessions: data.sessions, requests: data.requests}
	a.st = newUIState(a.set)
	a.st.data = data
	a.st.sessionCount = 3
	a.st.rangeText = "全部时间"
	a.settingsPath = t.TempDir() + "/settings.json"
	return a
}

func TestViewShowsOverview(t *testing.T) {
	a := newTestApp(t, sampleData())
	tt := ui.NewTester(a.view, 1180, 760)
	tt.Frame()
	for _, want := range []string{"Token Analyzer", "总 token", "Token tape — 构成", "按模型", "导出 JSON", "花费"} {
		if !tt.HasText(want) {
			t.Fatalf("overview is missing %q; texts: %q", want, tt.Texts())
		}
	}
	if !tt.HasText("会话 Alpha") && !tt.HasText("1,100") {
		t.Logf("overview texts: %q", tt.Texts())
	}
}

func TestTabsSwitchPages(t *testing.T) {
	a := newTestApp(t, sampleData())
	tt := ui.NewTester(a.view, 1180, 760)
	if err := tt.Click("会话明细"); err != nil {
		t.Fatal(err)
	}
	if a.st.tab != tabSessions {
		t.Fatalf("tab = %d, want sessions", a.st.tab)
	}
	tt.Frame()
	if !tt.HasText("会话 Alpha") {
		t.Fatalf("sessions page is missing the loaded rows: %q", tt.Texts())
	}
	if err := tt.Click("请求明细"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("1 条请求") {
		t.Fatalf("requests page is missing the count: %q", tt.Texts())
	}
	if err := tt.Click("会话管理"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("最近会话（3）") && !tt.HasText("项目 /work/a（2）") {
		t.Fatalf("manage page is missing the groups: %q", tt.Texts())
	}
}

func TestSessionsSearchFiltersThePage(t *testing.T) {
	a := newTestApp(t, sampleData())
	a.st.tab = tabSessions
	tt := ui.NewTester(a.view, 1180, 760)
	tt.Frame()
	if err := tt.Click("搜索会话"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Beta")
	if got := len(a.st.visibleSessions()); got != 1 {
		t.Fatalf("filtered rows = %d, want 1", got)
	}
	tt.Frame()
	if !tt.HasText("1 / 3 条") {
		t.Fatalf("count is missing: %q", tt.Texts())
	}
	if tt.HasText("会话 Alpha") {
		t.Fatalf("filtered out row still shown: %q", tt.Texts())
	}
}

func TestRequestsPageExplainsCodexLimit(t *testing.T) {
	a := newTestApp(t, sampleData())
	a.st.tab = tabRequests
	a.st.source = "codex"
	tt := ui.NewTester(a.view, 1180, 760)
	tt.Frame()
	if !tt.HasText("请求明细仅覆盖 Pi 会话") {
		t.Fatalf("codex requests page lacks the explanation: %q", tt.Texts())
	}
}

func TestRenameDialogOpensFromManage(t *testing.T) {
	a := newTestApp(t, sampleData())
	a.st.tab = tabManage
	tt := ui.NewTester(a.view, 1180, 760)
	tt.Frame()
	if err := tt.Click("重命名"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.st.renameOpen || a.st.renameID == "" {
		t.Fatalf("rename dialog did not open: %+v", a.st)
	}
	if !tt.HasText("重命名会话") {
		t.Fatalf("rename dialog is not rendered: %q", tt.Texts())
	}
}

func TestDetailModalRendersAndCloses(t *testing.T) {
	a := newTestApp(t, sampleData())
	a.st.showDetail = true
	a.st.detailID = "uuid-1"
	a.st.renameValue = "会话 Alpha"
	a.st.detail = &sessiondata.SessionDetailResult{
		Session:  sampleSessions()[0],
		Totals:   sessiondata.SessionDetailTotals{Main: *sampleTotals()},
		Requests: sampleRequests(),
	}
	tt := ui.NewTester(a.view, 1180, 760)
	tt.Frame()
	if !strings.Contains(strings.Join(tt.Texts(), "|"), "会话 uuid-1") {
		t.Fatalf("detail modal is missing the session: %q", tt.Texts())
	}
	if !tt.HasText("关闭") {
		t.Fatalf("detail modal lacks a close button: %q", tt.Texts())
	}
	if err := tt.Click("关闭"); err != nil {
		t.Fatal(err)
	}
	if a.st.showDetail {
		t.Fatal("close did not dismiss the detail modal")
	}
}

func TestUnpricedCostIsLabelled(t *testing.T) {
	data := sampleData()
	totals := sampleTotals()
	totals.Cost = 0
	totals.CostStatus = "unpriced"
	data.totals = totals
	a := newTestApp(t, data)
	tt := ui.NewTester(a.view, 1180, 760)
	tt.Frame()
	if !strings.Contains(strings.Join(tt.Texts(), "|"), unpricedLabel) {
		t.Fatalf("unpriced cost is not labelled: %q", tt.Texts())
	}
}

func TestSessionsPagination(t *testing.T) {
	a := newTestApp(t, sampleData())
	a.st.tab = tabSessions
	a.st.data.sessionsTotal = 41
	a.st.sessions.page = 1
	tt := ui.NewTester(a.view, 1180, 760)
	tt.Frame()
	if err := tt.Click("下一页"); err != nil {
		t.Fatal(err)
	}
	if a.st.sessions.page != 2 {
		t.Fatalf("page = %d, want 2", a.st.sessions.page)
	}
	if err := tt.Click("上一页"); err != nil {
		t.Fatal(err)
	}
	if a.st.sessions.page != 1 {
		t.Fatalf("page = %d, want 1", a.st.sessions.page)
	}
}

func TestRequestsWithRepeatedSessionsRender(t *testing.T) {
	data := sampleData()
	row := sampleRequests()[0]
	data.requests = []domain.RequestRow{row, row}
	data.requestsTotal = 2
	a := newTestApp(t, data)
	a.st.tab = tabRequests
	tt := ui.NewTester(a.view, 1180, 760)
	tt.Frame()
	if !tt.HasText("2 条请求") {
		t.Fatalf("repeated request rows broke rendering: %q", tt.Texts())
	}
}

func TestEmptySessionsPage(t *testing.T) {
	data := sampleData()
	data.sessions = nil
	data.sessionsTotal = 0
	a := newTestApp(t, data)
	a.st.tab = tabSessions
	tt := ui.NewTester(a.view, 1180, 760)
	tt.Frame()
	if !tt.HasText("当前页没有匹配的会话") {
		t.Fatalf("empty page lacks its message: %q", tt.Texts())
	}
}
