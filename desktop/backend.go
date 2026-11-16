package main

import (
	"time"

	"github.com/heihei0299/token-analyzer/internal/db"
	"github.com/heihei0299/token-analyzer/internal/query"
	"github.com/heihei0299/token-analyzer/internal/refreshwatch"
	"github.com/heihei0299/token-analyzer/internal/rename"
	"github.com/heihei0299/token-analyzer/internal/sessiondata"
)

// backend is everything the desktop app asks of the ledger. The real
// implementation wraps the same packages the CLI and the serve command use;
// tests replace it with a fake.
type backend interface {
	Query(filter sessiondata.Filter, view sessiondata.View) (*sessiondata.QueryResult, error)
	Detail(sessionID string) (*sessiondata.SessionDetailResult, error)
	Rename(sessionID, name string) (string, error)
	Refresh(source string) error
	RefreshAll() error
	Watch(interval time.Duration) (stop func())
	Status() (time.Time, map[string]error)
	LedgerPath() string
}

// engineBackend is the ledger as the app sees it: read-only queries over
// the committed snapshot, and refreshes through the shared coordinator.
type engineBackend struct {
	cfg   query.Config
	coord *refreshwatch.Coordinator
}

func newEngineBackend(cfg query.Config) *engineBackend {
	return &engineBackend{
		cfg:   cfg,
		coord: refreshwatch.New(refreshwatch.Config{Query: cfg}),
	}
}

func (b *engineBackend) Query(filter sessiondata.Filter, view sessiondata.View) (*sessiondata.QueryResult, error) {
	res, err := query.Query(b.cfg, filter, view)
	if err != nil {
		return nil, err
	}
	b.coord.Warnings(res, effectiveSource(b.cfg.Source, filter.Source))
	return res, nil
}

func (b *engineBackend) Detail(sessionID string) (*sessiondata.SessionDetailResult, error) {
	cfg := b.cfg
	cfg.Source = "pi"
	return query.QueryDetail(cfg, sessionID)
}

func (b *engineBackend) Rename(sessionID, name string) (string, error) {
	return rename.Session(rename.Config{PiDir: b.cfg.PiDir, DBPath: b.cfg.DBPath}, sessionID, name)
}

func (b *engineBackend) Refresh(source string) error {
	return b.coord.Source(source)
}

func (b *engineBackend) RefreshAll() error {
	return b.coord.All()
}

func (b *engineBackend) Watch(interval time.Duration) (stop func()) {
	return b.coord.Watch(interval)
}

func (b *engineBackend) Status() (time.Time, map[string]error) {
	return b.coord.Status()
}

func (b *engineBackend) LedgerPath() string {
	return db.ResolveDbPathFromEnv(b.cfg.DBPath)
}

// effectiveSource resolves which source a query belongs to, as the server
// does: the filter wins over the configured source, and both default to Pi.
func effectiveSource(configured, filtered string) string {
	if filtered != "" {
		return filtered
	}
	if configured != "" {
		return configured
	}
	return "pi"
}
