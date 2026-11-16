// Package rename renames Pi session files on disk.
//
// It owns the whole workflow a rename needs to stay safe: resolving the
// configured session root, checking the ledger is pinned to that root,
// locating the session by its header id, refusing symlinked or escaping
// paths, refusing to race an active session, keeping the UUID suffix, and
// verifying the ledger snapshot afterwards. The HTTP server and the desktop
// app share it, so both mutate sessions the same way.
package rename

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/heihei0299/token-analyzer/internal/db"
	"github.com/heihei0299/token-analyzer/internal/pi"
	sourcequery "github.com/heihei0299/token-analyzer/internal/query"
	"github.com/heihei0299/token-analyzer/internal/refresh"
)

// ActiveThreshold is how recently a session file must have been written
// for a rename to count as racing an active session.
const ActiveThreshold = 5 * time.Minute

// The reasons a rename can be refused. Callers map them to their own
// errors (an HTTP status, a dialog message), while the message carries the
// detail the user reads.
var (
	ErrInvalidName        = errors.New("rename: invalid name")
	ErrInvalidRoot        = errors.New("rename: invalid session root")
	ErrSessionNotFound    = errors.New("rename: session not found")
	ErrSessionActive      = errors.New("rename: session is active")
	ErrTargetExists       = errors.New("rename: target file exists")
	ErrUUIDMismatch       = errors.New("rename: session UUID mismatch")
	ErrRefreshAfterRename = errors.New("rename: refresh after rename failed")
)

// Error is a refusal of one of the reasons above, with the message shown
// to the user and no artificial prefix.
type Error struct {
	Kind error
	Msg  string
}

func (e *Error) Error() string { return e.Msg }
func (e *Error) Unwrap() error { return e.Kind }

func refuse(kind error, format string, args ...any) error {
	return &Error{Kind: kind, Msg: fmt.Sprintf(format, args...)}
}

// Config is what a rename needs: the configured Pi directory and the
// ledger that pins it.
type Config struct {
	PiDir  string
	DBPath string
}

// Session renames the session with the given header id to name and
// returns the new file name. The UUID suffix and the directory are kept.
//
// A failure before the filesystem rename leaves every file untouched. A
// failure after it is reported as ErrRefreshAfterRename: the file is
// renamed, but the ledger or its snapshot could not be verified.
func Session(cfg Config, sessionID, name string) (fileName string, err error) {
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return "", refuse(ErrInvalidName, "缺少 sessionId")
	}
	sanitized := sanitizeFilename(name)
	if sanitized == "" {
		return "", refuse(ErrInvalidName, "显示名非法（去除非法字符后为空）")
	}

	resolved, err := pi.ResolvePiSessionRoot(
		os.Getenv("PI_CODING_AGENT_SESSION_DIR"),
		cfg.PiDir,
		pi.GetPiNativeSessionDir(),
	)
	if err != nil {
		return "", &Error{Kind: ErrInvalidRoot, Msg: err.Error()}
	}
	if resolved.Root != "" {
		resolved.Root, err = db.CanonicalSourceRoot(resolved.Root)
		if err != nil {
			return "", err
		}
	}
	ledger, err := db.OpenReadOnly(db.ResolveDbPathFromEnv(cfg.DBPath))
	if err != nil {
		return "", err
	}
	defer ledger.Close()
	if err := db.CheckPinnedSourceRoot(ledger, "pi", resolved.Root); err != nil {
		return "", err
	}
	matchedFile, err := pi.FindSessionFileByHeaderID(resolved.Root, resolved.Layout, sessionID)
	if err != nil {
		return "", refuse(ErrSessionNotFound, "会话不存在: %s", sessionID)
	}

	base := strings.TrimSuffix(filepath.Base(matchedFile), ".jsonl")
	idx := strings.LastIndex(base, "_")
	if idx <= 0 || idx == len(base)-1 {
		return "", refuse(ErrUUIDMismatch, "无法识别会话 UUID（文件名缺少 _<UUID> 尾缀）")
	}
	tail := base[idx+1:]
	if tail != sessionID {
		return "", refuse(ErrUUIDMismatch, "会话 UUID 与 header id 不一致")
	}

	if err := pi.VerifyPinnedSessionFile(resolved.Root, matchedFile); err != nil {
		return "", err
	}
	fi, err := os.Stat(matchedFile)
	if err != nil {
		return "", err
	}
	if time.Since(fi.ModTime()) <= ActiveThreshold {
		return "", refuse(ErrSessionActive, "会话活跃中，稍后再试")
	}

	target := filepath.Join(filepath.Dir(matchedFile), fmt.Sprintf("%s_%s.jsonl", sanitized, tail))
	if err := pi.VerifyPinnedTarget(resolved.Root, target); err != nil {
		return "", err
	}
	if target != matchedFile {
		if _, err := os.Stat(target); err == nil {
			return "", refuse(ErrTargetExists, "同名文件已存在")
		}
		if err := pi.VerifyPinnedSessionFile(resolved.Root, matchedFile); err != nil {
			return "", err
		}
		if err := os.Rename(matchedFile, target); err != nil {
			return "", err
		}
		if err := refresh.Refresh(refresh.Config{PiDir: cfg.PiDir, DBPath: cfg.DBPath, Source: "pi"}); err != nil {
			return "", refuse(ErrRefreshAfterRename, "文件已改名但 snapshot refresh failed: %v", err)
		}
		if _, err := sourcequery.QueryDetail(sourcequery.Config{PiDir: cfg.PiDir, DBPath: cfg.DBPath, Source: "pi"}, sessionID); err != nil {
			return "", refuse(ErrRefreshAfterRename, "文件已改名但 snapshot refresh failed: snapshot verification: %v", err)
		}
	}

	return filepath.Base(target), nil
}

// sanitizeFilename removes the control characters and the separators a
// session file name cannot hold.
func sanitizeFilename(name string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if r < 0x20 || strings.ContainsRune(`/\\:*?"<>|`, r) {
			return -1
		}
		return r
	}, name))
}
