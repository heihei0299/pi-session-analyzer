package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSettingsRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	s := defaultSettings()
	s.Dir = "/work/pi"
	s.CodexDir = "/work/codex"
	s.DBPath = "/work/ledger.db"
	s.Source = "codex"
	s.Preset = "30d"
	s.AutoRefresh = "5s"
	s.GroupBy = "date"
	s.Tab = tabManage
	s.SessionsSize = 50
	s.RequestsSize = 100
	s.SessionsSort = sortOrder{Key: "cost", Dir: "asc"}
	s.RequestsSort = sortOrder{Key: "timestamp", Dir: "asc"}
	if err := saveSettings(path, s); err != nil {
		t.Fatal(err)
	}
	got := loadSettings(path)
	if got != s {
		t.Fatalf("round trip mismatch: got %+v want %+v", got, s)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("settings permissions = %v", perm)
	}
}

func TestSettingsNormalizeRepairsInvalidValues(t *testing.T) {
	s := settings{
		Source:       "mysql",
		Preset:       "yesterday",
		AutoRefresh:  "7s",
		GroupBy:      "branch",
		Tab:          99,
		SessionsSize: 7,
		RequestsSize: 0,
		SessionsSort: sortOrder{Key: "", Dir: "sideways"},
		RequestsSort: sortOrder{},
	}
	got := s.normalize()
	want := defaultSettings()
	if got.Source != want.Source || got.Preset != want.Preset || got.AutoRefresh != want.AutoRefresh || got.GroupBy != want.GroupBy {
		t.Fatalf("normalized = %+v", got)
	}
	if got.Tab != tabOverview || got.SessionsSize != 20 || got.RequestsSize != 20 {
		t.Fatalf("normalized sizes = %+v", got)
	}
	if got.SessionsSort.Dir != "desc" || got.SessionsSort.Key != "timestamp" {
		t.Fatalf("normalized sort = %+v", got.SessionsSort)
	}
}

func TestLoadSettingsMissingFileUsesDefaults(t *testing.T) {
	got := loadSettings(filepath.Join(t.TempDir(), "missing.json"))
	if got.Source != "pi" || got.Preset != "today" || got.SessionsSize != 20 {
		t.Fatalf("defaults = %+v", got)
	}
}

func TestSettingsPath(t *testing.T) {
	if got := settingsFilePath("/home/u/.config/app"); got != filepath.Join("/home/u/.config/app", "settings.json") {
		t.Fatalf("path = %q", got)
	}
	if got := settingsFilePath(""); got != "" {
		t.Fatalf("empty path = %q", got)
	}
}
