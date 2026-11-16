package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	sourcequery "github.com/heihei0299/token-analyzer/internal/query"
	"github.com/heihei0299/token-analyzer/internal/rename"
	"github.com/heihei0299/token-analyzer/internal/sessiondata"
)

func (s *Server) effectiveSource(query url.Values) string {
	if v := strings.TrimSpace(query.Get("source")); v != "" {
		return v
	}
	if v := strings.TrimSpace(s.queryConfig.Source); v != "" {
		return v
	}
	return "pi"
}

// rejectNonPiSource 对仅覆盖 Pi 会话的能力（会话详情、重命名）给出明确 unsupported，
// 而不是回落到 Pi 目录去猜、也不会写错目录。
func (s *Server) rejectNonPiSource(w http.ResponseWriter, query url.Values, feature string) bool {
	source, err := sessiondata.NormalizeSource(s.effectiveSource(query))
	if err != nil {
		sendError(w, http.StatusBadRequest, "Bad Request", err.Error())
		return true
	}
	if source == "pi" {
		return false
	}
	sendError(w, http.StatusBadRequest, "Unsupported", fmt.Sprintf("%s 数据源不支持%s：该能力仅覆盖 Pi 会话", source, feature))
	return true
}

func (s *Server) handleApiSessionDetailPath(w http.ResponseWriter, r *http.Request) {
	if s.rejectNonPiSource(w, r.URL.Query(), "会话详情") {
		return
	}
	id := r.PathValue("id")
	if id == "" {
		sendError(w, http.StatusBadRequest, "Bad Request", "缺少 sessionId")
		return
	}
	s.queryAndSendDetail(w, id, s.effectiveSource(r.URL.Query()))
}

func (s *Server) handleApiSessionDetail(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	if s.rejectNonPiSource(w, q, "会话详情") {
		return
	}
	sessionId := q.Get("sessionId")
	if sessionId == "" {
		sessionId = q.Get("sessionID")
	}
	if sessionId == "" {
		sessionId = q.Get("id")
	}
	if sessionId == "" {
		sendError(w, http.StatusBadRequest, "Bad Request", "缺少 sessionId")
		return
	}
	s.queryAndSendDetail(w, sessionId, s.effectiveSource(q))
}

func (s *Server) queryAndSendDetail(w http.ResponseWriter, sessionID, source string) {
	cfg := s.queryConfig
	cfg.Source = source
	detail, err := sourcequery.QueryDetail(cfg, sessionID)
	if err != nil {
		if errors.Is(err, sessiondata.ErrSessionNotFound) {
			sendError(w, http.StatusNotFound, "Not Found", err.Error())
			return
		}
		sendQueryError(w, err)
		return
	}
	sendJSON(w, http.StatusOK, detail)
}

type renameRequest struct {
	SessionId string `json:"sessionId"`
	Name      string `json:"name"`
}

// handleApiSessionRename 校验请求体后交给 internal/rename 执行：
// 目录/根绑定/符号链接/活跃会话/UUID 尾缀等约束在 rename 包内实现，
// 桌面 App 走同一条路径。
func (s *Server) handleApiSessionRename(w http.ResponseWriter, r *http.Request) {
	if s.rejectNonPiSource(w, r.URL.Query(), "重命名") {
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxRenameBodyBytes+1))
	if err != nil {
		sendError(w, http.StatusBadRequest, "Bad Request", "读取请求体失败")
		return
	}
	if int64(len(body)) > maxRenameBodyBytes {
		sendError(w, http.StatusBadRequest, "Bad Request", "请求体过大")
		return
	}
	var req renameRequest
	if err := json.Unmarshal(body, &req); err != nil {
		sendError(w, http.StatusBadRequest, "Bad Request", "请求体不是合法 JSON")
		return
	}

	fileName, err := rename.Session(rename.Config{PiDir: s.queryConfig.PiDir, DBPath: s.queryConfig.DBPath}, req.SessionId, req.Name)
	if err != nil {
		s.sendRenameError(w, err)
		return
	}

	sendJSON(w, http.StatusOK, map[string]any{
		"ok":       true,
		"fileName": fileName,
	})
}

func (s *Server) sendRenameError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, rename.ErrSessionNotFound):
		sendError(w, http.StatusNotFound, "Not Found", err.Error())
	case errors.Is(err, rename.ErrSessionActive), errors.Is(err, rename.ErrTargetExists):
		sendError(w, http.StatusConflict, "Conflict", err.Error())
	case errors.Is(err, rename.ErrInvalidName), errors.Is(err, rename.ErrUUIDMismatch), errors.Is(err, rename.ErrInvalidRoot):
		sendError(w, http.StatusBadRequest, "Bad Request", err.Error())
	case errors.Is(err, rename.ErrRefreshAfterRename):
		sendError(w, http.StatusServiceUnavailable, "Service Unavailable", err.Error())
	default:
		sendQueryError(w, err)
	}
}
