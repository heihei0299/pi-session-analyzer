package main

import (
	"errors"
	"sync"
	"time"

	"github.com/heihei0299/token-analyzer/internal/domain"
	"github.com/heihei0299/token-analyzer/internal/sessiondata"
)

// fakeBackend answers with fixed data and records what was asked. Tests
// own its fields.
type fakeBackend struct {
	mu sync.Mutex

	totals   *domain.Totals
	meta     *sessiondata.QueryMeta
	groups   []domain.GroupRow
	periods  []domain.PeriodRow
	sessions []domain.SessionRow
	requests []domain.RequestRow
	detail   *sessiondata.SessionDetailResult

	queryErr   error
	detailErr  error
	renameErr  error
	renameFile string

	views      []sessiondata.View
	refreshes  []string
	renameCall [2]string
	watchCalls int
}

func (f *fakeBackend) Query(filter sessiondata.Filter, view sessiondata.View) (*sessiondata.QueryResult, error) {
	f.mu.Lock()
	f.views = append(f.views, view)
	f.mu.Unlock()
	if f.queryErr != nil {
		return nil, f.queryErr
	}
	res := &sessiondata.QueryResult{Window: string(view.Kind)}
	switch view.Kind {
	case sessiondata.ViewMeta:
		res.Meta = f.meta
	case sessiondata.ViewTotals:
		res.Totals = f.totals
	case sessiondata.ViewGroups:
		res.Rows = f.groups
	case sessiondata.ViewPeriod:
		res.Rows = f.periods
	case sessiondata.ViewSessions:
		res.Rows = f.sessions
		res.Total = len(f.sessions)
	case sessiondata.ViewRequests:
		res.Rows = f.requests
		res.Total = len(f.requests)
	}
	return res, nil
}

func (f *fakeBackend) Detail(sessionID string) (*sessiondata.SessionDetailResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.detailErr != nil {
		return nil, f.detailErr
	}
	return f.detail, nil
}

func (f *fakeBackend) Rename(sessionID, name string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.renameCall = [2]string{sessionID, name}
	if f.renameErr != nil {
		return "", f.renameErr
	}
	return f.renameFile, nil
}

func (f *fakeBackend) Refresh(source string) error {
	f.mu.Lock()
	f.refreshes = append(f.refreshes, source)
	f.mu.Unlock()
	return nil
}

func (f *fakeBackend) RefreshAll() error {
	f.mu.Lock()
	f.refreshes = append(f.refreshes, "all")
	f.mu.Unlock()
	return nil
}

func (f *fakeBackend) Watch(interval time.Duration) func() {
	f.mu.Lock()
	f.watchCalls++
	f.mu.Unlock()
	return func() {}
}

func (f *fakeBackend) Status() (time.Time, map[string]error) {
	return time.Now(), nil
}

func (f *fakeBackend) LedgerPath() string { return "/tmp/ledger.db" }

var errFake = errors.New("fake failure")
