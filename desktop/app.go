package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/heihei0299/token-analyzer/internal/query"
	"github.com/heihei0299/token-analyzer/internal/sessiondata"
)

// appFlags are the command line options the desktop app accepts, the same
// names the CLI and the serve command use.
type appFlags struct {
	Dir      string
	CodexDir string
	DBPath   string
	Source   string
}

func parseAppFlags(args []string) (appFlags, error) {
	var f appFlags
	fs := flag.NewFlagSet("token-analyzer", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	fs.StringVar(&f.Dir, "dir", "", "Pi 数据目录")
	fs.StringVar(&f.CodexDir, "codex-dir", "", "Codex 数据目录")
	fs.StringVar(&f.DBPath, "db", "", "normalized ledger 路径")
	fs.StringVar(&f.Source, "source", "", "数据源 pi|codex")
	if err := fs.Parse(args); err != nil {
		return f, err
	}
	if fs.NArg() > 0 {
		return f, fmt.Errorf("未知参数: %s", strings.Join(fs.Args(), " "))
	}
	if f.Source != "" && f.Source != "pi" && f.Source != "codex" {
		return f, fmt.Errorf("未知数据源: %s（支持 pi|codex）", f.Source)
	}
	return f, nil
}

// app is the desktop window: the UI state, the ledger controller and the
// settings it persists.
type app struct {
	flags appFlags

	win *mygo.Window
	ctl *controller
	b   backend
	st  *uiState
	set settings

	settingsPath string

	sessionsTbl  ui.ListState
	requestsTbl  ui.ListState
	overviewTbl  ui.ListState
	manageTbl    ui.ListState
	detailReqTbl ui.ListState

	sessionSort ui.SortOrder
	requestSort ui.SortOrder

	sessionsSel int
	requestsSel int
	manageSel   int
	warnOpen    bool

	groupOpen map[string]*bool

	lastStamp string
	lastLoad  time.Time

	done      chan struct{}
	closeOnce sync.Once
}

func newApp(flags appFlags) *app {
	return &app{
		flags:       flags,
		done:        make(chan struct{}),
		groupOpen:   map[string]*bool{},
		sessionsSel: -1,
		requestsSel: -1,
		manageSel:   -1,
	}
}

// start builds the window and starts the controller once MyGo is ready.
func (a *app) start() {
	if dir, err := mygo.App.Path(mygo.PathUserData); err == nil {
		a.settingsPath = settingsFilePath(dir)
	}
	a.set = defaultSettings()
	if a.settingsPath != "" {
		a.set = loadSettings(a.settingsPath)
	}
	if a.flags.Dir != "" {
		a.set.Dir = a.flags.Dir
	}
	if a.flags.CodexDir != "" {
		a.set.CodexDir = a.flags.CodexDir
	}
	if a.flags.DBPath != "" {
		a.set.DBPath = a.flags.DBPath
	}
	if a.flags.Source != "" {
		a.set.Source = a.flags.Source
	}
	if strings.TrimSpace(a.set.Dir) == "" {
		a.set.Dir = defaultPiDir()
	}

	cfg := query.Config{PiDir: a.set.Dir, CodexDir: a.set.CodexDir, DBPath: a.set.DBPath, Source: a.set.Source}
	a.b = newEngineBackend(cfg)
	a.st = newUIState(a.set)
	a.sessionSort = ui.SortOrder{Column: a.st.sessions.sortKey, Descending: a.st.sessions.sortDir != "asc"}
	a.requestSort = ui.SortOrder{Column: a.st.requests.sortKey, Descending: a.st.requests.sortDir != "asc"}
	a.sessionsTbl.Sort = &a.sessionSort
	a.requestsTbl.Sort = &a.requestSort

	a.win = mygo.NewWindow(mygo.WindowOptions{
		Title:     "Token Analyzer",
		Width:     1180,
		Height:    760,
		MinWidth:  960,
		MinHeight: 600,
		StateKey:  "main",
		Content:   ui.View(a.view),
	})
	mygo.App.SetMenu(a.menu())

	a.ctl = newController(a.b, func(fn func()) { a.win.Update(fn) }, a.onData)
	a.ctl.StartWatch(2 * time.Second)
	a.reload(true)
	go a.pollLoop()
}

// refreshUI asks the window for a frame when there is one: tests render the
// view without a window.
func (a *app) refreshUI() {
	if a.win != nil {
		a.win.Invalidate()
	}
}

func (a *app) stop() {
	a.closeOnce.Do(func() {
		close(a.done)
		if a.ctl != nil {
			a.ctl.Stop()
		}
		a.persist()
	})
}

// request is the load the current tab needs.
func (a *app) request() (queryRequest, error) {
	filter, err := a.st.filter()
	if err != nil {
		return queryRequest{}, err
	}
	group, _ := a.st.group()
	return queryRequest{
		filter:    filter,
		tab:       a.st.tab,
		group:     group,
		sessions:  a.st.sessions,
		requests:  a.st.requests,
		wantCount: a.st.hasTimeFilter() && a.st.tab == tabOverview,
	}, nil
}

// reload asks the controller for the current view, optionally refreshing the
// ledger first.
func (a *app) reload(refresh bool) {
	req, err := a.request()
	if err != nil {
		a.st.banner = err.Error()
		a.st.dataErr = ""
		a.st.loading = false
		a.refreshUI()
		return
	}
	a.st.loading = true
	a.lastLoad = time.Now()
	if a.ctl == nil {
		a.st.loading = false
		return
	}
	a.ctl.Submit(req, refresh)
	a.refreshUI()
}

// onData runs on the UI thread with a freshly loaded view.
func (a *app) onData(d viewData) {
	a.st.data = d
	a.st.loading = false
	a.st.statusAt = d.updatedAt
	if d.meta != nil {
		a.st.sessionCount = d.meta.SessionCount
	}
	a.st.filteredCount = d.filteredCount
	a.st.warnings = append([]string(nil), d.warnings...)
	if d.err != nil {
		a.st.banner = d.err.Error()
		a.st.dataErr = a.st.banner
	} else if a.st.dataErr != "" {
		a.st.banner = ""
		a.st.dataErr = ""
	}
	if a.ctl != nil {
		a.lastStamp = a.ctl.LedgerStamp()
	}
	a.refreshUI()
}

func (a *app) pollLoop() {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-a.done:
			return
		case <-ticker.C:
			a.win.Update(a.pollOnce)
		}
	}
}

// pollOnce notices ledger changes (a watcher refresh) and the automatic
// refresh interval. It never polls while a dialog is open, as the web panel
// pauses its own poll.
func (a *app) pollOnce() {
	if a.st == nil || a.st.showDetail || a.st.renameOpen || a.st.loading {
		return
	}
	stamp := a.ctl.LedgerStamp()
	if a.lastStamp == "" {
		a.lastStamp = stamp
	}
	if stamp != a.lastStamp {
		a.lastStamp = stamp
		a.reload(false)
		return
	}
	every := autoRefreshDurations[autoRefreshIndex(a.st.autoRefresh)]
	if every > 0 && time.Since(a.lastLoad) >= every {
		a.reload(false)
	}
}

// The actions the view and the menu call.

func (a *app) onPresetChange() {
	a.st.applyPreset(a.st.preset, time.Now())
	a.persist()
	a.reload(false)
}

func (a *app) onRangeChange() {
	a.st.rangeText = a.st.rangeDescription()
	a.persist()
	a.reload(false)
}

func (a *app) onTabChange() {
	a.persist()
	a.reload(false)
}

func (a *app) onSourceChange() {
	a.persist()
	a.reload(false)
}

func (a *app) onAutoRefreshChange() {
	a.persist()
}

func (a *app) onGroupChange() {
	a.persist()
	a.reload(false)
}

func (a *app) onSessionSortChange() {
	key, dir := a.sessionSort.Column, "desc"
	if !a.sessionSort.Descending {
		dir = "asc"
	}
	if a.st.sessions.sortKey == key && a.st.sessions.sortDir == dir {
		return
	}
	a.st.sessions.sortKey, a.st.sessions.sortDir = key, dir
	a.st.sessions.page = 1
	a.persist()
	a.reload(false)
}

func (a *app) onRequestSortChange() {
	key, dir := a.requestSort.Column, "desc"
	if !a.requestSort.Descending {
		dir = "asc"
	}
	if a.st.requests.sortKey == key && a.st.requests.sortDir == dir {
		return
	}
	a.st.requests.sortKey, a.st.requests.sortDir = key, dir
	a.st.requests.page = 1
	a.persist()
	a.reload(false)
}

func (a *app) openDetail(sessionID string) {
	if sessionID == "" {
		return
	}
	if a.ctl == nil {
		return
	}
	a.st.showDetail = true
	a.st.detail = nil
	a.st.detailErr = ""
	a.st.detailID = sessionID
	a.st.renameValue = ""
	a.ctl.LoadDetail(sessionID, func(detail *sessiondata.SessionDetailResult, err error) {
		if err != nil {
			a.st.detailErr = err.Error()
			a.refreshUI()
			return
		}
		a.st.detail = detail
		if detail != nil {
			a.st.renameValue = detail.Session.DisplayName
		}
		a.refreshUI()
	})
}

func (a *app) openRename(sessionID, name string) {
	a.st.renameOpen = true
	a.st.renameID = sessionID
	a.st.renameValue = name
	a.st.renameErr = ""
}

func (a *app) renameSession(sessionID, name string) {
	if a.ctl == nil {
		return
	}
	name = strings.TrimSpace(name)
	if name == "" {
		a.st.renameErr = "显示名不能为空"
		return
	}
	a.st.renaming = true
	a.st.renameErr = ""
	a.ctl.Rename(sessionID, name, func(fileName string, err error) {
		a.st.renaming = false
		if err != nil {
			a.st.renameErr = err.Error()
			a.refreshUI()
			return
		}
		a.st.renameOpen = false
		a.st.detailID = ""
		a.st.notice = "已重命名: " + fileName
		if a.st.detail != nil && a.st.detail.Session.SessionId == sessionID {
			a.st.detail.Session.DisplayName = name
			a.st.detail.Session.FileName = fileName
		}
		a.reload(false)
	})
}

func (a *app) persist() {
	if a.st == nil {
		return
	}
	s := a.set
	s.Dir = a.set.Dir
	s.CodexDir = a.set.CodexDir
	s.DBPath = a.set.DBPath
	s.Source = a.st.source
	s.Preset = presetKeys[a.st.preset]
	s.AutoRefresh = a.st.autoRefresh
	s.GroupBy = groupKey(a.st.groupBy)
	s.Tab = a.st.tab
	s.SessionsSize = a.st.sessions.size
	s.RequestsSize = a.st.requests.size
	s.SessionsSort = sortOrder{Key: a.st.sessions.sortKey, Dir: a.st.sessions.sortDir}
	s.RequestsSort = sortOrder{Key: a.st.requests.sortKey, Dir: a.st.requests.sortDir}
	if presetKeys[a.st.preset] == "custom" {
		s.Since, s.Until = a.st.rangeParams()
	}
	a.set = s
	if a.settingsPath == "" {
		return
	}
	if err := saveSettings(a.settingsPath, s); err != nil {
		log.Printf("保存设置失败: %v", err)
	}
}

func groupKey(index int) string {
	switch index {
	case 1:
		return "cwd"
	case 2:
		return "date"
	default:
		return "model"
	}
}
