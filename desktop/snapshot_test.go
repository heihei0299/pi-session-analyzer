package main

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/heihei0299/token-analyzer/internal/domain"
	"github.com/heihei0299/token-analyzer/internal/sessiondata"
)

// TestRenderSnapshots writes PNGs of every page when the environment asks
// for them, so a reviewer (or an agent) can look at the real layout without
// a window. It skips by default: snapshots are evidence, not goldens.
func TestRenderSnapshots(t *testing.T) {
	dir := os.Getenv("TOKEN_ANALYZER_SNAPSHOT")
	if dir == "" {
		t.Skip("set TOKEN_ANALYZER_SNAPSHOT=<dir> to write view snapshots")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	// A larger dataset so the tables show several rows and groups.
	data := sampleData()
	sessions := sampleSessions()
	for i := 0; i < 8; i++ {
		row := sampleSessions()[i%3]
		row.SessionId = row.SessionId + "-" + string(rune('a'+i))
		row.DisplayName = row.DisplayName + " " + string(rune('A'+i))
		sessions = append(sessions, row)
	}
	data.sessions = sessions
	data.manage = sessions
	data.sessionsTotal = len(sessions)

	write := func(name string, setup func(a *app)) {
		a := newTestApp(t, data)
		setup(a)
		img := ui.Render(a.view, 1180, 760, 1)
		file, err := os.Create(filepath.Join(dir, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		if err := png.Encode(file, img); err != nil {
			t.Fatal(err)
		}
	}

	write("overview", func(a *app) {})
	write("sessions", func(a *app) { a.st.tab = tabSessions })
	write("requests", func(a *app) {
		a.st.tab = tabRequests
		a.st.data.requests = []domain.RequestRow{}
	})
	write("manage", func(a *app) { a.st.tab = tabManage })
	write("detail", func(a *app) {
		a.st.showDetail = true
		a.st.renameValue = "会话 Alpha"
		a.st.detail = &sessiondata.SessionDetailResult{
			Session:  sampleSessions()[0],
			Totals:   sessiondata.SessionDetailTotals{Main: *sampleTotals()},
			Children: sampleSessions()[1:2],
			Requests: sampleRequests(),
		}
	})
	write("rename", func(a *app) {
		a.st.tab = tabManage
		a.st.renameOpen = true
		a.st.renameID = "uuid-1"
		a.st.renameValue = "新名字"
	})
}
