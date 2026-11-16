package refreshwatch

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/heihei0299/token-analyzer/internal/query"
	"github.com/heihei0299/token-analyzer/internal/sessiondata"
)

func isolate(t *testing.T) {
	t.Helper()
	t.Setenv("TOKEN_ANALYZER_DB", "")
	t.Setenv("PI_CODING_AGENT_SESSION_DIR", "")
	t.Setenv("HOME", t.TempDir())
}

func sessionContent(id string) string {
	return fmt.Sprintf(`{"type":"session","id":"%s","timestamp":"2026-08-01T10:00:00Z","cwd":"/pi/project"}
{"type":"message","id":"request-1","timestamp":"2026-08-01T10:05:00Z","message":{"role":"assistant","model":"m1","usage":{"input":10,"output":5},"stopReason":"stop"}}
`, id)
}

func writeSession(t *testing.T, root, rel, id string) string {
	t.Helper()
	path := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(sessionContent(id)), 0o644); err != nil {
		t.Fatal(err)
	}
	stale := time.Now().Add(-time.Hour)
	if err := os.Chtimes(path, stale, stale); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestStatusRecordsEachSourceSeparately(t *testing.T) {
	isolate(t)
	piDir := filepath.Join(t.TempDir(), "missing-pi")
	codexDir := t.TempDir()
	dbPath := filepath.Join(t.TempDir(), "ledger.db")
	c := New(Config{Query: query.Config{PiDir: piDir, CodexDir: codexDir, DBPath: dbPath, Source: "all"}})

	if err := c.Source("pi"); err == nil {
		t.Fatal("a refresh of a missing Pi root must fail")
	}
	if err := c.Source("codex"); err != nil {
		t.Fatalf("an empty Codex home refreshes cleanly: %v", err)
	}

	at, errs := c.Status()
	if at.IsZero() {
		t.Fatal("Status must report when the last refresh finished")
	}
	if errs["pi"] == nil {
		t.Fatal("the Pi failure must be recorded")
	}
	if errs["codex"] != nil {
		t.Fatalf("the Codex refresh succeeded, recorded %v", errs["codex"])
	}
}

func TestWarningsOnlyExposeTheQueriedSource(t *testing.T) {
	isolate(t)
	piDir := filepath.Join(t.TempDir(), "missing-pi")
	dbPath := filepath.Join(t.TempDir(), "ledger.db")
	c := New(Config{Query: query.Config{PiDir: piDir, DBPath: dbPath, Source: "pi"}})
	if err := c.Source("pi"); err == nil {
		t.Fatal("a refresh of a missing Pi root must fail")
	}

	piResult := &sessiondata.QueryResult{}
	c.Warnings(piResult, "pi")
	if piResult.Meta == nil || len(piResult.Meta.Warnings) != 1 {
		t.Fatalf("a Pi query must see the Pi warning: %+v", piResult.Meta)
	}
	if !strings.Contains(piResult.Meta.Warnings[0], "Pi 同步失败") {
		t.Fatalf("warning text: %q", piResult.Meta.Warnings[0])
	}
	if len(piResult.Meta.Sources) == 0 {
		t.Fatal("warnings created without meta must still declare the supported sources")
	}

	codexResult := &sessiondata.QueryResult{}
	c.Warnings(codexResult, "codex")
	if codexResult.Meta != nil && len(codexResult.Meta.Warnings) != 0 {
		t.Fatalf("a Codex query must not see the Pi failure: %+v", codexResult.Meta)
	}
}

func TestAllRefreshesBothSourcesAndJoinsErrors(t *testing.T) {
	isolate(t)
	piDir := filepath.Join(t.TempDir(), "missing-pi")
	dbPath := filepath.Join(t.TempDir(), "ledger.db")
	c := New(Config{Query: query.Config{PiDir: piDir, DBPath: dbPath, Source: "all"}})

	if err := c.All(); err == nil {
		t.Fatal("All must report the Pi failure")
	}
	_, errs := c.Status()
	if errs["pi"] == nil {
		t.Fatal("the Pi failure must be recorded")
	}
	if _, ok := errs["codex"]; !ok {
		t.Fatal("All must refresh Codex too, even after Pi fails")
	}
}

func TestWatchRefreshesOnlyAfterTheSourceChanges(t *testing.T) {
	isolate(t)
	piDir := t.TempDir()
	dbPath := filepath.Join(t.TempDir(), "ledger.db")
	c := New(Config{Query: query.Config{PiDir: piDir, DBPath: dbPath, Source: "pi"}})
	stop := c.Watch(5 * time.Millisecond)
	defer stop()

	time.Sleep(50 * time.Millisecond)
	if _, err := os.Stat(dbPath); !os.IsNotExist(err) {
		t.Fatalf("the watch must not refresh an unchanged directory, stat err=%v", err)
	}

	writeSession(t, piDir, filepath.Join("project", "PiSession_uuid1.jsonl"), "uuid1")
	deadline := time.Now().Add(5 * time.Second)
	for {
		if _, err := os.Stat(dbPath); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the watch did not refresh after the session directory changed")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestWatchStopIsIdempotent(t *testing.T) {
	isolate(t)
	piDir := t.TempDir()
	dbPath := filepath.Join(t.TempDir(), "ledger.db")
	c := New(Config{Query: query.Config{PiDir: piDir, DBPath: dbPath, Source: "pi"}})
	stop := c.Watch(5 * time.Millisecond)
	stop()
	stop()
}
