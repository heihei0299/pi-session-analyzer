// Package refreshwatch drives ledger synchronisation for the local UI:
// it refreshes the configured sources, remembers how each source last went,
// watches the session directories for changes with a fingerprint poll, and
// exposes sync failures as query warnings.
//
// It owns no HTTP state, so the serve command and the desktop app share the
// same semantics.
package refreshwatch

import (
	"errors"
	"fmt"
	"sync"
	"time"

	sourcequery "github.com/heihei0299/token-analyzer/internal/query"
	"github.com/heihei0299/token-analyzer/internal/refresh"
	"github.com/heihei0299/token-analyzer/internal/sessiondata"
)

// Config configures a Coordinator.
type Config struct {
	// Query is the ledger configuration the refreshes write through.
	Query sourcequery.Config
	// Now fixes the retention reference time of a refresh. The zero value
	// means the real time; tests pin it.
	Now time.Time
}

// Coordinator refreshes sources one at a time and records the outcome of
// each. A failed refresh keeps the previously committed snapshot: callers
// only see the error, never a half-written ledger.
type Coordinator struct {
	cfg Config

	mu            sync.RWMutex
	lastRefreshAt time.Time
	lastErr       map[string]error
}

// New returns a Coordinator for cfg.
func New(cfg Config) *Coordinator {
	return &Coordinator{cfg: cfg}
}

// Source refreshes one source and records its outcome.
func (c *Coordinator) Source(source string) error {
	q := c.cfg.Query
	err := refresh.Refresh(refresh.Config{
		PiDir:    q.PiDir,
		CodexDir: q.CodexDir,
		DBPath:   q.DBPath,
		Source:   source,
		Now:      c.cfg.Now,
	})
	c.mu.Lock()
	if c.lastErr == nil {
		c.lastErr = make(map[string]error)
	}
	c.lastErr[source] = err
	c.lastRefreshAt = time.Now()
	c.mu.Unlock()
	return err
}

// All refreshes both sources, joining their errors. Each source is
// refreshed and recorded even when the other fails.
func (c *Coordinator) All() error {
	piErr := c.Source("pi")
	codexErr := c.Source("codex")
	return errors.Join(piErr, codexErr)
}

// Status returns when the last refresh finished and how each source went.
// The map is a copy, safe to read while a refresh runs.
func (c *Coordinator) Status() (time.Time, map[string]error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	var errs map[string]error
	if c.lastErr != nil {
		errs = make(map[string]error, len(c.lastErr))
		for source, err := range c.lastErr {
			errs[source] = err
		}
	}
	return c.lastRefreshAt, errs
}

// Watch polls the session directories the configured source reads and
// refreshes a source when its fingerprint changes. Unchanged directories
// cost a fingerprint read and no refresh, so every query keeps reading a
// committed snapshot.
//
// The returned stop function stops the poller and waits for it; it is safe
// to call more than once.
func (c *Coordinator) Watch(interval time.Duration) (stop func()) {
	if interval <= 0 {
		interval = 2 * time.Second
	}
	done := make(chan struct{})
	watchPi := c.cfg.Query.Source == "pi" || c.cfg.Query.Source == "all"
	watchCodex := c.cfg.Query.Source == "codex" || c.cfg.Query.Source == "all"
	piAcknowledged := ""
	codexAcknowledged := ""
	if watchPi {
		piAcknowledged, _ = refresh.PiFingerprint(c.cfg.Query.PiDir)
	}
	if watchCodex {
		codexAcknowledged, _ = refresh.CodexFingerprint(c.cfg.Query.CodexDir)
	}
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				if watchPi {
					current, err := refresh.PiFingerprint(c.cfg.Query.PiDir)
					if err == nil && current != piAcknowledged {
						if err := c.Source("pi"); err == nil {
							piAcknowledged = current
						}
					}
				}
				if watchCodex {
					current, err := refresh.CodexFingerprint(c.cfg.Query.CodexDir)
					if err == nil && current != codexAcknowledged {
						if err := c.Source("codex"); err == nil {
							codexAcknowledged = current
						}
					}
				}
			}
		}
	}()
	var once sync.Once
	return func() {
		once.Do(func() {
			close(done)
			wg.Wait()
		})
	}
}

// Warnings appends the sync failures that concern source to the result's
// meta warnings. The snapshot itself is unaffected, and a Pi query is not
// polluted by a Codex failure.
func (c *Coordinator) Warnings(res *sessiondata.QueryResult, source string) {
	if res == nil {
		return
	}
	if source == "" {
		source = "pi"
	}
	_, errs := c.Status()
	var failed []string
	if (source == "pi" || source == "all") && errs["pi"] != nil {
		failed = append(failed, fmt.Sprintf("Pi 同步失败（已保留上次成功快照）: %v", errs["pi"]))
	}
	if (source == "codex" || source == "all") && errs["codex"] != nil {
		failed = append(failed, fmt.Sprintf("Codex 同步失败（已保留上次成功快照）: %v", errs["codex"]))
	}
	if len(failed) == 0 {
		return
	}
	if res.Meta == nil {
		res.Meta = &sessiondata.QueryMeta{Sources: sourcequery.SupportedSources(), Warnings: failed}
		return
	}
	res.Meta.Warnings = append(res.Meta.Warnings, failed...)
}
