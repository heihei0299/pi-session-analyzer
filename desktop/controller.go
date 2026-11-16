package main

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/heihei0299/token-analyzer/internal/domain"
	"github.com/heihei0299/token-analyzer/internal/sessiondata"
)

// viewData is one loaded view: what the ledger said when the last query ran.
// It is replaced as a whole, never mutated in place.
type viewData struct {
	totals   *domain.Totals
	meta     *sessiondata.QueryMeta
	groups   []domain.GroupRow
	periods  []domain.PeriodRow
	sessions []domain.SessionRow
	// sessionsTotal is the ledger's count for the current filter, not the
	// number of rows loaded.
	sessionsTotal int
	requests      []domain.RequestRow
	requestsTotal int
	manage        []domain.SessionRow
	filteredCount int
	warnings      []string
	err           error
	updatedAt     time.Time
}

// fingerprint is a cheap identity of the loaded data, used by the automatic
// refresh to skip redrawing an unchanged view.
func (d viewData) fingerprint() string {
	var b strings.Builder
	if d.totals != nil {
		fmt.Fprintf(&b, "T|%d|%.0f|%.0f|%.0f|%.0f|%.0f|%.6f|%s;", d.totals.Requests, d.totals.Input, d.totals.Output, d.totals.CacheRead, d.totals.CacheWrite, d.totals.Reasoning, d.totals.Cost, d.totals.CostStatus)
	}
	if d.meta != nil {
		fmt.Fprintf(&b, "M|%d;", d.meta.SessionCount)
	}
	fmt.Fprintf(&b, "S|%d|%d;", d.sessionsTotal, len(d.sessions))
	for _, r := range d.sessions {
		b.WriteString(r.SessionId)
		b.WriteByte(':')
		b.WriteString(r.Timestamp)
		b.WriteByte(';')
	}
	fmt.Fprintf(&b, "R|%d|%d;", d.requestsTotal, len(d.requests))
	for _, r := range d.requests {
		b.WriteString(r.SessionId)
		b.WriteByte(':')
		b.WriteString(r.Timestamp)
		b.WriteByte(';')
	}
	fmt.Fprintf(&b, "G|%d|%d;P|%d;M|%d;F|%d;", len(d.groups), len(d.manage), len(d.periods), len(d.manage), d.filteredCount)
	for _, g := range d.groups {
		fmt.Fprintf(&b, "%s/%s/%d/%.0f;", g.Model, g.Cwd, g.Requests, g.TotalTokens)
	}
	for _, p := range d.periods {
		fmt.Fprintf(&b, "%s/%d/%.0f;", p.Period, p.Requests, p.TotalTokens)
	}
	for _, r := range d.manage {
		b.WriteString(r.SessionId)
		b.WriteString(r.DisplayName)
		b.WriteByte(';')
	}
	if d.err != nil {
		b.WriteString(d.err.Error())
	}
	return b.String()
}

// queryRequest is the view the app wants loaded.
type queryRequest struct {
	filter    sessiondata.Filter
	tab       int
	group     sessiondata.View
	sessions  listCursor
	requests  listCursor
	wantCount bool
}

type job struct {
	req     queryRequest
	refresh bool
}

// controller serialises ledger work on one goroutine: refreshes, queries and
// the watcher never interleave, and results reach the UI thread through
// apply.
type controller struct {
	b        backend
	apply    func(func())
	onUpdate func(viewData)

	jobs     chan job
	stopCh   chan struct{}
	stopOnce sync.Once

	mu   sync.RWMutex
	data viewData

	watchMu   sync.Mutex
	watchStop func()
}

func newController(b backend, apply func(func()), onUpdate func(viewData)) *controller {
	c := &controller{
		b:        b,
		apply:    apply,
		onUpdate: onUpdate,
		jobs:     make(chan job, 1),
		stopCh:   make(chan struct{}),
	}
	go c.loop()
	return c
}

// Submit queues a load. A load still waiting is replaced, so fast clicks
// never queue a backlog: the newest view wins.
func (c *controller) Submit(req queryRequest, refresh bool) {
	j := job{req: req, refresh: refresh}
	select {
	case c.jobs <- j:
		return
	default:
	}
	select {
	case <-c.jobs:
	default:
	}
	select {
	case c.jobs <- j:
	default:
	}
}

func (c *controller) loop() {
	for {
		select {
		case <-c.stopCh:
			return
		case first := <-c.jobs:
			c.run(c.latest(first))
		}
	}
}

func (c *controller) latest(first job) job {
	for {
		select {
		case next := <-c.jobs:
			first = next
		default:
			return first
		}
	}
}

func (c *controller) run(j job) {
	if j.refresh {
		if j.req.filter.Source == "all" {
			_ = c.b.RefreshAll()
		} else {
			_ = c.b.Refresh(j.req.filter.Source)
		}
	}

	data := viewData{updatedAt: time.Now()}
	firstErr := func(err error) {
		if err != nil && data.err == nil {
			data.err = err
		}
	}

	if meta, err := c.b.Query(j.req.filter, sessiondata.View{Kind: sessiondata.ViewMeta}); err != nil {
		firstErr(err)
	} else if meta != nil {
		data.meta = meta.Meta
		if meta.Meta != nil {
			data.warnings = append(data.warnings, meta.Meta.Warnings...)
		}
	}

	switch j.req.tab {
	case tabOverview:
		if res, err := c.b.Query(j.req.filter, sessiondata.View{Kind: sessiondata.ViewTotals}); err != nil {
			firstErr(err)
		} else if res != nil {
			data.totals = res.Totals
		}
		if res, err := c.b.Query(j.req.filter, j.req.group); err != nil {
			firstErr(err)
		} else if res != nil {
			data.groups = asGroupRows(res.Rows)
			data.periods = asPeriodRows(res.Rows)
		}
		if j.req.wantCount {
			if res, err := c.b.Query(j.req.filter, sessiondata.View{Kind: sessiondata.ViewSessions, Page: 1, Size: 1}); err == nil && res != nil {
				data.filteredCount = res.Total
			}
		}
	case tabSessions:
		if res, err := c.b.Query(j.req.filter, j.req.sessions.view(sessiondata.ViewSessions)); err != nil {
			firstErr(err)
		} else if res != nil {
			data.sessions = asSessionRows(res.Rows)
			data.sessionsTotal = res.Total
		}
	case tabRequests:
		// Requests cover Pi only, as the ledger says; other sources have
		// nothing to load and no error to show.
		if j.req.filter.Source == "pi" {
			if res, err := c.b.Query(j.req.filter, j.req.requests.view(sessiondata.ViewRequests)); err != nil {
				firstErr(err)
			} else if res != nil {
				data.requests = asRequestRows(res.Rows)
				data.requestsTotal = res.Total
			}
		}
	case tabManage:
		if res, err := c.b.Query(j.req.filter, sessiondata.View{Kind: sessiondata.ViewSessions}); err != nil {
			firstErr(err)
		} else if res != nil {
			data.manage = asSessionRows(res.Rows)
			data.sessionsTotal = res.Total
		}
	}

	data.updatedAt = time.Now()
	c.mu.Lock()
	c.data = data
	c.mu.Unlock()
	if c.onUpdate != nil {
		c.dispatch(func() { c.onUpdate(data) })
	}
}

// LoadDetail reads one session's detail away from the UI thread.
func (c *controller) LoadDetail(sessionID string, then func(*sessiondata.SessionDetailResult, error)) {
	go func() {
		detail, err := c.b.Detail(sessionID)
		c.dispatch(func() { then(detail, err) })
	}()
}

// Rename renames a session file away from the UI thread.
func (c *controller) Rename(sessionID, name string, then func(string, error)) {
	go func() {
		fileName, err := c.b.Rename(sessionID, name)
		c.dispatch(func() { then(fileName, err) })
	}()
}

func (c *controller) dispatch(fn func()) {
	if c.apply != nil {
		c.apply(fn)
		return
	}
	fn()
}

// StartWatch keeps the ledger synced with the session directories, as the
// serve command does. The view is reloaded by the app's poll, which notices
// the ledger change.
func (c *controller) StartWatch(interval time.Duration) {
	c.stopWatch()
	stop := c.b.Watch(interval)
	c.watchMu.Lock()
	c.watchStop = stop
	c.watchMu.Unlock()
}

func (c *controller) stopWatch() {
	c.watchMu.Lock()
	stop := c.watchStop
	c.watchStop = nil
	c.watchMu.Unlock()
	if stop != nil {
		stop()
	}
}

// Stop ends the worker and the watcher.
func (c *controller) Stop() {
	c.stopOnce.Do(func() {
		c.stopWatch()
		close(c.stopCh)
	})
}

// LedgerStamp changes when the ledger file does, so the app's poll can skip
// queries while nothing was written.
func (c *controller) LedgerStamp() string {
	info, err := os.Stat(c.b.LedgerPath())
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%d:%d", info.Size(), info.ModTime().UnixNano())
}

func (c *controller) Status() (time.Time, map[string]error) {
	return c.b.Status()
}

func asSessionRows(v any) []domain.SessionRow {
	if rows, ok := v.([]domain.SessionRow); ok {
		return rows
	}
	return nil
}

func asRequestRows(v any) []domain.RequestRow {
	if rows, ok := v.([]domain.RequestRow); ok {
		return rows
	}
	return nil
}

func asGroupRows(v any) []domain.GroupRow {
	if rows, ok := v.([]domain.GroupRow); ok {
		return rows
	}
	return nil
}

func asPeriodRows(v any) []domain.PeriodRow {
	if rows, ok := v.([]domain.PeriodRow); ok {
		return rows
	}
	return nil
}
