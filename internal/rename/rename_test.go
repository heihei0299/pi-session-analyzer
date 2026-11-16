package rename

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/heihei0299/token-analyzer/internal/db"
	sourcequery "github.com/heihei0299/token-analyzer/internal/query"
	"github.com/heihei0299/token-analyzer/internal/refresh"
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

// writeSession creates a session file that is old enough to rename.
func writeSession(t *testing.T, root, name, id string) string {
	t.Helper()
	path := filepath.Join(root, "project", name)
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

// syncedLedger binds the ledger to root by running the same refresh the app
// runs before a session list is shown.
func syncedLedger(t *testing.T, root string) string {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "ledger.db")
	if err := refresh.Refresh(refresh.Config{PiDir: root, DBPath: dbPath, Source: "pi"}); err != nil {
		t.Fatalf("initial refresh: %v", err)
	}
	return dbPath
}

func TestSessionRejectsInvalidNames(t *testing.T) {
	isolate(t)
	root := t.TempDir()
	writeSession(t, root, "PiSession_uuid1.jsonl", "uuid1")
	dbPath := syncedLedger(t, root)
	cfg := Config{PiDir: root, DBPath: dbPath}

	if _, err := Session(cfg, "uuid1", "  "); !errors.Is(err, ErrInvalidName) {
		t.Fatalf("a blank name must be refused, got %v", err)
	}
	if _, err := Session(cfg, "uuid1", "///"); !errors.Is(err, ErrInvalidName) {
		t.Fatalf("a name of separators only must be refused, got %v", err)
	}
	if _, err := Session(cfg, "  ", "NewName"); !errors.Is(err, ErrInvalidName) {
		t.Fatalf("a blank session id must be refused, got %v", err)
	}
}

func TestSessionRejectsUnknownSession(t *testing.T) {
	isolate(t)
	root := t.TempDir()
	writeSession(t, root, "PiSession_uuid1.jsonl", "uuid1")
	dbPath := syncedLedger(t, root)

	if _, err := Session(Config{PiDir: root, DBPath: dbPath}, "missing", "NewName"); !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("unknown session: %v", err)
	}
}

func TestSessionRejectsUUIDMismatch(t *testing.T) {
	isolate(t)
	root := t.TempDir()
	writeSession(t, root, "PiSession_other.jsonl", "uuid1")
	dbPath := syncedLedger(t, root)

	if _, err := Session(Config{PiDir: root, DBPath: dbPath}, "uuid1", "NewName"); !errors.Is(err, ErrUUIDMismatch) {
		t.Fatalf("a file whose suffix is not the header id must be refused: %v", err)
	}
}

func TestSessionRejectsActiveSession(t *testing.T) {
	isolate(t)
	root := t.TempDir()
	path := writeSession(t, root, "PiSession_uuid1.jsonl", "uuid1")
	dbPath := syncedLedger(t, root)
	now := time.Now()
	if err := os.Chtimes(path, now, now); err != nil {
		t.Fatal(err)
	}

	if _, err := Session(Config{PiDir: root, DBPath: dbPath}, "uuid1", "NewName"); !errors.Is(err, ErrSessionActive) {
		t.Fatalf("a recently written session must be refused: %v", err)
	}
}

func TestSessionRejectsExistingTarget(t *testing.T) {
	isolate(t)
	root := t.TempDir()
	writeSession(t, root, "PiSession_uuid1.jsonl", "uuid1")
	dbPath := syncedLedger(t, root)
	target := filepath.Join(root, "project", "NewName_uuid1.jsonl")
	if err := os.WriteFile(target, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := Session(Config{PiDir: root, DBPath: dbPath}, "uuid1", "NewName"); !errors.Is(err, ErrTargetExists) {
		t.Fatalf("an existing target must be refused: %v", err)
	}
}

func TestSessionRenamesAndRefreshesTheLedger(t *testing.T) {
	isolate(t)
	root := t.TempDir()
	oldPath := writeSession(t, root, "PiSession_uuid1.jsonl", "uuid1")
	dbPath := syncedLedger(t, root)

	fileName, err := Session(Config{PiDir: root, DBPath: dbPath}, "uuid1", "New Name")
	if err != nil {
		t.Fatalf("rename: %v", err)
	}
	if fileName != "New Name_uuid1.jsonl" {
		t.Fatalf("file name = %q", fileName)
	}
	newPath := filepath.Join(root, "project", fileName)
	if _, err := os.Stat(newPath); err != nil {
		t.Fatalf("renamed file: %v", err)
	}
	if _, err := os.Stat(oldPath); !os.IsNotExist(err) {
		t.Fatalf("old file must be gone, err=%v", err)
	}

	detail, err := sourcequery.QueryDetail(sourcequery.Config{PiDir: root, DBPath: dbPath, Source: "pi"}, "uuid1")
	if err != nil {
		t.Fatalf("the ledger must expose the renamed session: %v", err)
	}
	if got := detail.Session.DisplayName; got != "New Name" {
		t.Fatalf("display name = %q, want %q", got, "New Name")
	}
}

func TestSessionRejectsMismatchedRoot(t *testing.T) {
	isolate(t)
	bound := t.TempDir()
	requested := t.TempDir()
	oldPath := writeSession(t, requested, "PiSession_uuid1.jsonl", "uuid1")
	dbPath := syncedLedger(t, bound)

	_, err := Session(Config{PiDir: requested, DBPath: dbPath}, "uuid1", "NewName")
	if !errors.Is(err, db.ErrSourceRootMismatch) {
		t.Fatalf("a ledger bound elsewhere must refuse the rename: %v", err)
	}
	if _, err := os.Stat(oldPath); err != nil {
		t.Fatalf("the original file must stay: %v", err)
	}
}

func TestSessionRefusesSymlinkedSessionFile(t *testing.T) {
	isolate(t)
	root := t.TempDir()
	outside := t.TempDir()
	dbPath := syncedLedger(t, root)

	outsideFile := filepath.Join(outside, "evil.jsonl")
	if err := os.WriteFile(outsideFile, []byte(sessionContent("evil-id")), 0o644); err != nil {
		t.Fatal(err)
	}
	stale := time.Now().Add(-time.Hour)
	if err := os.Chtimes(outsideFile, stale, stale); err != nil {
		t.Fatal(err)
	}
	project := filepath.Join(root, "project")
	if err := os.MkdirAll(project, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outsideFile, filepath.Join(project, "PiSession_evil-id.jsonl")); err != nil {
		t.Skipf("symlink is not supported: %v", err)
	}

	if _, err := Session(Config{PiDir: root, DBPath: dbPath}, "evil-id", "NewName"); err == nil {
		t.Fatal("a symlinked session file must not be renamed")
	}
	if _, err := os.Stat(outsideFile); err != nil {
		t.Fatalf("the file outside the root must stay: %v", err)
	}
	if _, err := os.Stat(filepath.Join(outside, "NewName_evil-id.jsonl")); !os.IsNotExist(err) {
		t.Fatalf("the outside directory must not gain a file, err=%v", err)
	}
}
