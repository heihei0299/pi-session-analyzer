package main

import (
	"errors"
	"testing"
	"time"

	"github.com/heihei0299/token-analyzer/internal/domain"
	"github.com/heihei0299/token-analyzer/internal/sessiondata"
)

func newTestController(t *testing.T, fb *fakeBackend) (*controller, chan viewData) {
	t.Helper()
	updates := make(chan viewData, 8)
	c := newController(fb, func(fn func()) { fn() }, func(d viewData) {
		select {
		case updates <- d:
		default:
		}
	})
	t.Cleanup(c.Stop)
	return c, updates
}

func waitUpdate(t *testing.T, updates chan viewData) viewData {
	t.Helper()
	select {
	case d := <-updates:
		return d
	case <-time.After(5 * time.Second):
		t.Fatal("the controller published no view")
		return viewData{}
	}
}

func overviewRequest() queryRequest {
	return queryRequest{
		filter:    sessiondata.Filter{Source: "pi"},
		tab:       tabOverview,
		group:     sessiondata.View{Kind: sessiondata.ViewGroups, By: domain.GroupByModel},
		sessions:  listCursor{page: 1, size: 20, sortKey: "timestamp", sortDir: "desc"},
		requests:  listCursor{page: 1, size: 20, sortKey: "timestamp", sortDir: "desc"},
		wantCount: true,
	}
}

func TestControllerLoadsOverviewAfterRefreshing(t *testing.T) {
	fb := &fakeBackend{
		totals:   sampleTotals(),
		meta:     &sessiondata.QueryMeta{SessionCount: 3},
		groups:   []domain.GroupRow{{Totals: *sampleTotals(), Model: "m1"}},
		sessions: sampleSessions(),
	}
	c, updates := newTestController(t, fb)
	c.Submit(overviewRequest(), true)

	d := waitUpdate(t, updates)
	if d.totals == nil || d.totals.Requests != 12 {
		t.Fatalf("totals = %+v", d.totals)
	}
	if len(d.groups) != 1 || d.groups[0].Model != "m1" {
		t.Fatalf("groups = %+v", d.groups)
	}
	if d.filteredCount != 3 {
		t.Fatalf("filtered count = %d, want 3", d.filteredCount)
	}
	if d.err != nil {
		t.Fatalf("unexpected error: %v", d.err)
	}

	fb.mu.Lock()
	refreshes := append([]string(nil), fb.refreshes...)
	views := append([]sessiondata.View(nil), fb.views...)
	fb.mu.Unlock()
	if len(refreshes) != 1 || refreshes[0] != "pi" {
		t.Fatalf("refresh calls = %v", refreshes)
	}
	for _, kind := range []sessiondata.ViewKind{sessiondata.ViewMeta, sessiondata.ViewTotals, sessiondata.ViewGroups, sessiondata.ViewSessions} {
		found := false
		for _, view := range views {
			if view.Kind == kind {
				found = true
			}
		}
		if !found {
			t.Fatalf("view %s was never queried: %+v", kind, views)
		}
	}
}

func TestControllerRefreshesAllForAllSource(t *testing.T) {
	fb := &fakeBackend{totals: sampleTotals(), meta: &sessiondata.QueryMeta{}}
	c, updates := newTestController(t, fb)
	req := overviewRequest()
	req.filter.Source = "all"
	c.Submit(req, true)
	waitUpdate(t, updates)

	fb.mu.Lock()
	defer fb.mu.Unlock()
	if len(fb.refreshes) != 1 || fb.refreshes[0] != "all" {
		t.Fatalf("refresh calls = %v", fb.refreshes)
	}
}

func TestControllerRequestsOnlyForPi(t *testing.T) {
	fb := &fakeBackend{meta: &sessiondata.QueryMeta{}, requests: sampleRequests()}
	c, updates := newTestController(t, fb)
	req := queryRequest{
		filter:   sessiondata.Filter{Source: "codex"},
		tab:      tabRequests,
		requests: listCursor{page: 1, size: 20},
	}
	c.Submit(req, false)
	d := waitUpdate(t, updates)
	if len(d.requests) != 0 || d.err != nil {
		t.Fatalf("codex requests view = %+v", d)
	}
	fb.mu.Lock()
	defer fb.mu.Unlock()
	for _, view := range fb.views {
		if view.Kind == sessiondata.ViewRequests {
			t.Fatal("requests must not be queried for Codex")
		}
	}
}

func TestControllerPublishesQueryErrors(t *testing.T) {
	fb := &fakeBackend{queryErr: errFake}
	c, updates := newTestController(t, fb)
	c.Submit(overviewRequest(), false)
	d := waitUpdate(t, updates)
	if !errors.Is(d.err, errFake) {
		t.Fatalf("error = %v", d.err)
	}
}

func TestControllerDetailAndRenameCallbacks(t *testing.T) {
	detail := &sessiondata.SessionDetailResult{Session: sampleSessions()[0]}
	fb := &fakeBackend{detail: detail, renameFile: "新名字_uuid-1.jsonl"}
	c, _ := newTestController(t, fb)

	details := make(chan *sessiondata.SessionDetailResult, 1)
	c.LoadDetail("uuid-1", func(d *sessiondata.SessionDetailResult, err error) {
		if err != nil {
			t.Errorf("detail: %v", err)
		}
		details <- d
	})
	select {
	case got := <-details:
		if got == nil || got.Session.SessionId != "uuid-1" {
			t.Fatalf("detail = %+v", got)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("detail callback never ran")
	}

	names := make(chan string, 1)
	c.Rename("uuid-1", "新名字", func(file string, err error) {
		if err != nil {
			t.Errorf("rename: %v", err)
		}
		names <- file
	})
	select {
	case file := <-names:
		if file != "新名字_uuid-1.jsonl" {
			t.Fatalf("file name = %q", file)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("rename callback never ran")
	}
}

func TestControllerWatchCanBeRestarted(t *testing.T) {
	fb := &fakeBackend{}
	c, _ := newTestController(t, fb)
	c.StartWatch(time.Second)
	c.StartWatch(time.Second)
	c.stopWatch()
	fb.mu.Lock()
	defer fb.mu.Unlock()
	if fb.watchCalls != 2 {
		t.Fatalf("watch calls = %d", fb.watchCalls)
	}
}
