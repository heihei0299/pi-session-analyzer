package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/egoist/mygo"

	"github.com/heihei0299/token-analyzer/internal/domain"
	"github.com/heihei0299/token-analyzer/internal/serialize"
	"github.com/heihei0299/token-analyzer/internal/sessiondata"
)

func dateStamp() string {
	return time.Now().Format("20060102-150405")
}

// export writes the filtered totals, sessions and requests through a native
// save dialog, with the web panel's payload shapes and file names.
func (a *app) export(format string) {
	if a.st == nil || a.st.exporting {
		return
	}
	filter, err := a.st.filter()
	if err != nil {
		a.st.banner = err.Error()
		a.refreshUI()
		return
	}
	source := a.st.source
	a.st.exporting = true
	a.refreshUI()

	go func() {
		data, name, err := a.buildExport(filter, source, format)
		a.win.Update(func() {
			a.st.exporting = false
			if err != nil {
				a.st.banner = "导出失败: " + err.Error()
				a.refreshUI()
				return
			}
			path, dialogErr := mygo.Dialog.Save(mygo.SaveDialogOptions{
				Title:       "导出 " + strings.ToUpper(format),
				DefaultPath: name,
				Filters:     []mygo.FileFilter{{Name: strings.ToUpper(format), Extensions: []string{format}}},
			})
			if dialogErr != nil {
				a.st.banner = "导出失败: " + dialogErr.Error()
				a.refreshUI()
				return
			}
			if path == "" {
				a.refreshUI()
				return
			}
			if writeErr := os.WriteFile(path, data, 0o644); writeErr != nil {
				a.st.banner = "写入失败: " + writeErr.Error()
				a.refreshUI()
				return
			}
			a.st.notice = "已导出: " + path
			a.refreshUI()
		})
	}()
}

type exportPayload struct {
	Totals   *domain.Totals           `json:"totals"`
	Sessions *sessiondata.QueryResult `json:"sessions"`
	Requests *sessiondata.QueryResult `json:"requests"`
}

func (a *app) buildExport(filter sessiondata.Filter, source, format string) ([]byte, string, error) {
	totalsRes, err := a.b.Query(filter, sessiondata.View{Kind: sessiondata.ViewTotals})
	if err != nil {
		return nil, "", err
	}
	sessionsRes, err := a.b.Query(filter, sessiondata.View{Kind: sessiondata.ViewSessions})
	if err != nil {
		return nil, "", err
	}
	requestsUnsupported := source != "pi"
	requestsRes := &sessiondata.QueryResult{Window: "requests", Rows: []domain.RequestRow{}}
	if !requestsUnsupported {
		requestsRes, err = a.b.Query(filter, sessiondata.View{Kind: sessiondata.ViewRequests})
		if err != nil {
			return nil, "", err
		}
	}
	stamp := dateStamp()

	if format == "json" {
		payload := exportPayload{Sessions: sessionsRes, Requests: requestsRes}
		if totalsRes != nil {
			payload.Totals = totalsRes.Totals
		}
		data, err := serialize.SerializeJSON(payload)
		if err != nil {
			return nil, "", err
		}
		return data, fmt.Sprintf("token-analyzer-%s.json", stamp), nil
	}

	var parts []string
	totals := domain.Totals{}
	if totalsRes != nil && totalsRes.Totals != nil {
		totals = *totalsRes.Totals
	}
	totalsCSV, err := serialize.SerializeCSV("totals", totals)
	if err != nil {
		return nil, "", err
	}
	parts = append(parts, "# totals\n"+string(totalsCSV))
	sessionsCSV, err := serialize.SerializeCSV("sessions", asSessionRows(sessionsRes.Rows))
	if err != nil {
		return nil, "", err
	}
	parts = append(parts, "# sessions\n"+string(sessionsCSV))
	requestsCSV, err := serialize.SerializeCSV("requests", asRequestRows(requestsRes.Rows))
	if err != nil {
		return nil, "", err
	}
	parts = append(parts, "# requests\n"+string(requestsCSV))
	if requestsUnsupported {
		parts = append(parts, "# requests: 当前数据源不支持 requests 导出")
	}
	return []byte(strings.Join(parts, "\n")), fmt.Sprintf("token-analyzer-%s.csv", stamp), nil
}
