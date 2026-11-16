package server

import (
	"time"

	"github.com/heihei0299/token-analyzer/internal/sessiondata"
)

func (s *Server) refreshSource(source string) error {
	return s.coord.Source(source)
}

// RefreshNow 执行统一同步（Pi + Codex 分源覆盖 ?source= 的各种切换），
// 记录结果供 meta 对外暴露。失败保留上一成功 snapshot，只记错不抛快照。
func (s *Server) RefreshNow() error {
	return s.coord.All()
}

func (s *Server) lastRefresh() (time.Time, map[string]error) {
	return s.coord.Status()
}

// StartWatch 以指纹轮询驱动 change → refresh → query：目录有变才同步，
// 否则所有 GET 都只读快照。返回 stop，调用方（serve）在退出时调用。
func (s *Server) StartWatch(interval time.Duration) (stop func()) {
	return s.coord.Watch(interval)
}

// exposeRefreshError 把与本次查询源相关的同步失败经 meta 警告暴露
// （快照本身不受影响；pi 查询不被 codex 失败污染）。
func (s *Server) exposeRefreshError(res *sessiondata.QueryResult, source string) {
	s.coord.Warnings(res, source)
}
