package main

import (
	"testing"
	"time"

	"github.com/heihei0299/token-analyzer/internal/domain"
	"github.com/heihei0299/token-analyzer/internal/sessiondata"
)

func newStateAt(t *testing.T, now time.Time) *uiState {
	t.Helper()
	st := newUIState(defaultSettings())
	st.applyPreset(0, now)
	return st
}

func TestPresetRanges(t *testing.T) {
	now := time.Date(2026, 8, 10, 15, 4, 5, 0, time.Local)
	st := newStateAt(t, now)

	st.applyPreset(0, now)
	if since, until := st.rangeParams(); since != "2026-08-10" || until != "2026-08-10" {
		t.Fatalf("today = %q..%q", since, until)
	}
	st.applyPreset(1, now)
	if since, until := st.rangeParams(); since != "2026-08-04" || until != "2026-08-10" {
		t.Fatalf("7d = %q..%q", since, until)
	}
	st.applyPreset(2, now)
	if since, until := st.rangeParams(); since != "2026-07-12" || until != "2026-08-10" {
		t.Fatalf("30d = %q..%q", since, until)
	}
	st.applyPreset(3, now)
	if since, until := st.rangeParams(); since != "" || until != "" {
		t.Fatalf("all = %q..%q", since, until)
	}
	st.applyPreset(4, now)
	st.since = time.Date(2026, 8, 1, 9, 30, 0, 0, time.Local)
	st.until = time.Date(2026, 8, 2, 18, 45, 0, 0, time.Local)
	if since, until := st.rangeParams(); since != "2026-08-01T09:30" || until != "2026-08-02T18:45" {
		t.Fatalf("custom = %q..%q", since, until)
	}
	if st.rangeDescription() != "2026-08-01 09:30 — 2026-08-02 18:45" {
		t.Fatalf("custom description = %q", st.rangeDescription())
	}
}

func TestFilterBuildsTimeRange(t *testing.T) {
	now := time.Date(2026, 8, 10, 15, 4, 5, 0, time.Local)
	st := newStateAt(t, now)
	st.source = "codex"
	filter, err := st.filter()
	if err != nil {
		t.Fatal(err)
	}
	if filter.Source != "codex" {
		t.Fatalf("source = %q", filter.Source)
	}
	if filter.TimeRange == nil {
		t.Fatal("a preset range must become a ledger time range")
	}
	st.applyPreset(3, now)
	filter, err = st.filter()
	if err != nil {
		t.Fatal(err)
	}
	if filter.TimeRange != nil {
		t.Fatal("all time must not filter")
	}
}

func TestListCursorViewAndPages(t *testing.T) {
	cursor := listCursor{page: 2, size: 20, sortKey: "cost", sortDir: "asc"}
	view := cursor.view(sessiondata.ViewSessions)
	if view.Kind != sessiondata.ViewSessions || view.Page != 2 || view.Size != 20 || view.SortKey != "cost" || view.SortDir != "asc" {
		t.Fatalf("view = %+v", view)
	}
	if got := cursor.pages(41); got != 3 {
		t.Fatalf("pages = %d", got)
	}
	if got := (listCursor{page: 1, size: 20}).pages(0); got != 1 {
		t.Fatalf("empty pages = %d", got)
	}
}

func TestGroupView(t *testing.T) {
	st := newStateAt(t, time.Now())
	st.groupBy = 0
	if view, period := st.group(); period || view.By != domain.GroupByModel {
		t.Fatalf("model group = %+v period=%v", view, period)
	}
	st.groupBy = 1
	if view, period := st.group(); period || view.By != domain.GroupByCwd {
		t.Fatalf("cwd group = %+v period=%v", view, period)
	}
	st.groupBy = 2
	if view, period := st.group(); !period || view.Period != domain.PeriodDay {
		t.Fatalf("date group = %+v period=%v", view, period)
	}
}

func TestManageEntriesGroupAndSearch(t *testing.T) {
	st := newStateAt(t, time.Now())
	st.data.manage = sampleSessions()
	entries := st.manageEntries()
	var headers []string
	for _, entry := range entries {
		if entry.header {
			headers = append(headers, entry.label)
		}
	}
	want := []string{"最近会话（3）", "项目 /work/a（2）", "项目 /work/b（1）"}
	if len(headers) != len(want) {
		t.Fatalf("headers = %v", headers)
	}
	for i := range want {
		if headers[i] != want[i] {
			t.Fatalf("headers = %v", headers)
		}
	}
	st.searchManage = "子任务"
	filtered := st.manageEntries()
	rows := 0
	for _, entry := range filtered {
		if !entry.header {
			rows++
			if entry.row.SessionId != "uuid-3" {
				t.Fatalf("search kept %q", entry.row.SessionId)
			}
		}
	}
	if rows != 2 {
		t.Fatalf("filtered rows = %d, entries = %+v", rows, filtered)
	}
}

func TestVisibleSessionsSearch(t *testing.T) {
	st := newStateAt(t, time.Now())
	st.data.sessions = sampleSessions()
	st.searchSessions = "gamma"
	if got := len(st.visibleSessions()); got != 0 {
		t.Fatalf("unexpected matches: %d", got)
	}
	st.searchSessions = "WORK/B"
	if got := len(st.visibleSessions()); got != 1 {
		t.Fatalf("cwd matches = %d", got)
	}
}
