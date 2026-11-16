package main

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/heihei0299/token-analyzer/internal/domain"
	"github.com/heihei0299/token-analyzer/internal/sessiondata"
	"github.com/heihei0299/token-analyzer/internal/timerange"
)

// Tabs, in the order the tab bar shows them.
const (
	tabOverview = iota
	tabSessions
	tabRequests
	tabManage
)

var (
	tabLabels = []string{"总览", "会话明细", "请求明细", "会话管理"}

	presetLabels = []string{"今天", "7天", "30天", "全部", "自定义"}
	presetKeys   = []string{"today", "7d", "30d", "all", "custom"}

	autoRefreshLabels    = []string{"自动刷新: Off", "自动刷新: 5s", "自动刷新: 30s", "自动刷新: 5min"}
	autoRefreshKeys      = []string{"off", "5s", "30s", "5min"}
	autoRefreshDurations = []time.Duration{0, 5 * time.Second, 30 * time.Second, 5 * time.Minute}

	sourceLabels = []string{"Pi", "Codex"}
	sourceKeys   = []string{"pi", "codex"}

	groupLabels = []string{"按模型", "按项目", "按日期"}
	// The third entry is the period view, whose GroupBy is unused.
	groupKeys = []domain.GroupBy{domain.GroupByModel, domain.GroupByCwd, ""}

	pageSizes      = []int{20, 50, 100}
	pageSizeLabels = []string{"20", "50", "100"}
)

// listCursor is the page and order of one detail table, in the ledger's
// terms so it maps onto sessiondata.View directly.
type listCursor struct {
	page, size       int
	sortKey, sortDir string
}

func newSessionCursor(size int, order sortOrder) listCursor {
	return listCursor{page: 1, size: size, sortKey: order.Key, sortDir: order.Dir}
}

func newRequestCursor(size int, order sortOrder) listCursor {
	return listCursor{page: 1, size: size, sortKey: order.Key, sortDir: order.Dir}
}

func (c listCursor) view(kind sessiondata.ViewKind) sessiondata.View {
	return sessiondata.View{
		Kind:    kind,
		Page:    c.page,
		Size:    c.size,
		SortKey: c.sortKey,
		SortDir: c.sortDir,
	}
}

func (c listCursor) pages(total int) int {
	if c.size <= 0 {
		return 1
	}
	n := (total + c.size - 1) / c.size
	if n < 1 {
		return 1
	}
	return n
}

// uiState is everything the view reads. Only the UI thread writes it.
type uiState struct {
	tab          int
	preset       int
	since, until time.Time
	source       string
	autoRefresh  string
	groupBy      int

	sessions       listCursor
	requests       listCursor
	searchSessions string
	searchManage   string

	data viewData

	loading       bool
	banner        string
	dataErr       string
	notice        string
	exporting     bool
	statusAt      time.Time
	sessionCount  int
	filteredCount int
	rangeText     string
	warnings      []string

	showDetail bool
	detail     *sessiondata.SessionDetailResult
	detailErr  string
	detailID   string

	renameOpen  bool
	renameID    string
	renameValue string
	renameErr   string
	renaming    bool

	groupOpen map[string]bool
}

func newUIState(s settings) *uiState {
	st := &uiState{
		tab:         s.Tab,
		preset:      presetIndexOf(s.Preset),
		source:      sourceKeys[sourceIndex(s.Source)],
		autoRefresh: autoRefreshKeys[autoRefreshIndex(s.AutoRefresh)],
		groupBy:     groupIndex(s.GroupBy),
		sessions:    newSessionCursor(s.SessionsSize, s.SessionsSort),
		requests:    newRequestCursor(s.RequestsSize, s.RequestsSort),
		groupOpen:   map[string]bool{},
	}
	st.applyPreset(st.preset, time.Now())
	if s.Preset == "custom" {
		if t, err := time.ParseInLocation("2006-01-02T15:04", s.Since, time.Local); err == nil {
			st.since = t
		}
		if t, err := time.ParseInLocation("2006-01-02T15:04", s.Until, time.Local); err == nil {
			st.until = t
		}
	}
	return st
}

// applyPreset moves the range to the preset's, keeping the custom bounds
// when the preset is the custom one.
func (s *uiState) applyPreset(preset int, now time.Time) {
	if preset < 0 || preset >= len(presetKeys) {
		preset = 0
	}
	s.preset = preset
	switch presetKeys[preset] {
	case "all":
		s.since, s.until = time.Time{}, time.Time{}
	case "custom":
		if s.since.IsZero() {
			s.since = startOfDay(now)
		}
		if s.until.IsZero() {
			s.until = endOfDay(now)
		}
	case "today":
		s.since, s.until = startOfDay(now), endOfDay(now)
	case "7d":
		s.since, s.until = startOfDay(now.AddDate(0, 0, -6)), endOfDay(now)
	case "30d":
		s.since, s.until = startOfDay(now.AddDate(0, 0, -29)), endOfDay(now)
	}
	s.rangeText = s.rangeDescription()
}

func startOfDay(t time.Time) time.Time {
	y, m, d := t.Local().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.Local)
}

func endOfDay(t time.Time) time.Time {
	y, m, d := t.Local().Date()
	return time.Date(y, m, d, 23, 59, 59, 0, time.Local)
}

// rangeParams renders the range as the ledger's query strings, the way the
// web panel does: dates alone for whole days, local date and time for a
// custom range.
func (s *uiState) rangeParams() (string, string) {
	switch presetKeys[s.preset] {
	case "all":
		return "", ""
	case "custom":
		since, until := "", ""
		if !s.since.IsZero() {
			since = s.since.Local().Format("2006-01-02T15:04")
		}
		if !s.until.IsZero() {
			until = s.until.Local().Format("2006-01-02T15:04")
		}
		return since, until
	default:
		return dateStr(s.since), dateStr(s.until)
	}
}

func (s *uiState) rangeDescription() string {
	since, until := s.rangeParams()
	if since == "" && until == "" {
		return "全部时间"
	}
	text := func(v string, end bool) string {
		if v == "" {
			return "—"
		}
		if len(v) == len("2006-01-02") {
			if end {
				return v + " 23:59:59"
			}
			return v + " 00:00:00"
		}
		return strings.ReplaceAll(v, "T", " ")
	}
	return text(since, false) + " — " + text(until, true)
}

func (s *uiState) hasTimeFilter() bool {
	since, until := s.rangeParams()
	return since != "" || until != ""
}

// filter builds the ledger filter the current UI state describes.
func (s *uiState) filter() (sessiondata.Filter, error) {
	f := sessiondata.Filter{Source: s.source}
	since, until := s.rangeParams()
	if since == "" && until == "" {
		return f, nil
	}
	tr, err := timerange.MakeMessageRange(since, until)
	if err != nil {
		return f, err
	}
	f.TimeRange = tr
	return f, nil
}

// group is the view the group control selects.
func (s *uiState) group() (sessiondata.View, bool) {
	switch s.groupBy {
	case 0:
		return sessiondata.View{Kind: sessiondata.ViewGroups, By: domain.GroupByModel}, false
	case 1:
		return sessiondata.View{Kind: sessiondata.ViewGroups, By: domain.GroupByCwd}, false
	default:
		return sessiondata.View{Kind: sessiondata.ViewPeriod, Period: domain.PeriodDay}, true
	}
}

// visibleSessions filters the current page of sessions the way the web
// panel's search field does.
func (s *uiState) visibleSessions() []domain.SessionRow {
	needle := strings.ToLower(strings.TrimSpace(s.searchSessions))
	if needle == "" {
		return s.data.sessions
	}
	out := make([]domain.SessionRow, 0, len(s.data.sessions))
	for _, row := range s.data.sessions {
		if strings.Contains(strings.ToLower(row.DisplayName), needle) ||
			strings.Contains(strings.ToLower(row.SessionId), needle) ||
			strings.Contains(strings.ToLower(row.Cwd), needle) ||
			strings.Contains(strings.ToLower(row.CwdNorm), needle) ||
			strings.Contains(strings.ToLower(row.Model), needle) {
			out = append(out, row)
		}
	}
	return out
}

// manageEntry is one row of the session management page: a section header
// or a session.
type manageEntry struct {
	header  bool
	label   string
	row     domain.SessionRow
	cwd     string
	section string
}

func (s *uiState) manageEntries() []manageEntry {
	needle := strings.ToLower(strings.TrimSpace(s.searchManage))
	matches := func(row domain.SessionRow) bool {
		if needle == "" {
			return true
		}
		return strings.Contains(strings.ToLower(row.DisplayName), needle) ||
			strings.Contains(strings.ToLower(row.SessionId), needle) ||
			strings.Contains(strings.ToLower(row.Cwd), needle) ||
			strings.Contains(strings.ToLower(row.CwdNorm), needle) ||
			strings.Contains(strings.ToLower(row.Model), needle)
	}

	rows := make([]domain.SessionRow, 0, len(s.data.manage))
	for _, row := range s.data.manage {
		if matches(row) {
			rows = append(rows, row)
		}
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].Timestamp > rows[j].Timestamp })

	var out []manageEntry
	recent := rows
	if len(recent) > 10 {
		recent = recent[:10]
	}
	if len(recent) > 0 {
		out = append(out, manageEntry{header: true, label: fmt.Sprintf("最近会话（%d）", len(recent)), section: "recent"})
		for _, row := range recent {
			out = append(out, manageEntry{row: row, cwd: groupKeyOf(row), section: "recent"})
		}
	}

	groups := map[string][]domain.SessionRow{}
	var order []string
	for _, row := range rows {
		key := groupKeyOf(row)
		if _, ok := groups[key]; !ok {
			order = append(order, key)
		}
		groups[key] = append(groups[key], row)
	}
	sort.Strings(order)
	for _, key := range order {
		list := groups[key]
		out = append(out, manageEntry{header: true, label: fmt.Sprintf("项目 %s（%d）", key, len(list)), cwd: key, section: "project:" + key})
		for _, row := range list {
			out = append(out, manageEntry{row: row, cwd: key, section: "project:" + key})
		}
	}
	return out
}

func groupKeyOf(row domain.SessionRow) string {
	if strings.TrimSpace(row.CwdNorm) != "" {
		return row.CwdNorm
	}
	if strings.TrimSpace(row.Cwd) != "" {
		return row.Cwd
	}
	return "（未知）"
}

func (s *uiState) groupIsOpen(key, search string) bool {
	if strings.TrimSpace(search) != "" {
		return true
	}
	open, ok := s.groupOpen[key]
	if !ok {
		return false
	}
	return open
}
