package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// sortOrder is a column of a detail table sorted by, in the ledger's terms.
type sortOrder struct {
	Key string `json:"key,omitempty"`
	Dir string `json:"dir,omitempty"` // "asc" or "desc"
}

// settings is what the app remembers between launches. Window bounds are
// kept by MyGo through WindowOptions.StateKey.
type settings struct {
	Dir          string    `json:"dir,omitempty"`
	CodexDir     string    `json:"codexDir,omitempty"`
	DBPath       string    `json:"dbPath,omitempty"`
	Source       string    `json:"source,omitempty"`
	Preset       string    `json:"preset,omitempty"`
	Since        string    `json:"since,omitempty"`
	Until        string    `json:"until,omitempty"`
	AutoRefresh  string    `json:"autoRefresh,omitempty"`
	GroupBy      string    `json:"groupBy,omitempty"`
	Tab          int       `json:"tab,omitempty"`
	SessionsSize int       `json:"sessionsSize,omitempty"`
	RequestsSize int       `json:"requestsSize,omitempty"`
	SessionsSort sortOrder `json:"sessionsSort,omitempty"`
	RequestsSort sortOrder `json:"requestsSort,omitempty"`
}

func defaultSettings() settings {
	return settings{
		Source:       "pi",
		Preset:       "today",
		AutoRefresh:  "off",
		GroupBy:      "model",
		SessionsSize: 20,
		RequestsSize: 20,
		SessionsSort: sortOrder{Key: "timestamp", Dir: "desc"},
		RequestsSort: sortOrder{Key: "timestamp", Dir: "desc"},
	}
}

// normalize repairs values read from an older or hand-edited file.
func (s settings) normalize() settings {
	d := defaultSettings()
	if s.Source != "pi" && s.Source != "codex" {
		s.Source = d.Source
	}
	switch s.Preset {
	case "today", "7d", "30d", "all", "custom":
	default:
		s.Preset = d.Preset
	}
	switch s.AutoRefresh {
	case "off", "5s", "30s", "5min":
	default:
		s.AutoRefresh = d.AutoRefresh
	}
	switch s.GroupBy {
	case "model", "cwd", "date":
	default:
		s.GroupBy = d.GroupBy
	}
	if !validPageSize(s.SessionsSize) {
		s.SessionsSize = d.SessionsSize
	}
	if !validPageSize(s.RequestsSize) {
		s.RequestsSize = d.RequestsSize
	}
	s.SessionsSort = normalizeSort(s.SessionsSort, d.SessionsSort)
	s.RequestsSort = normalizeSort(s.RequestsSort, d.RequestsSort)
	if s.Tab < tabOverview || s.Tab > tabManage {
		s.Tab = tabOverview
	}
	return s
}

func validPageSize(n int) bool {
	return n == 20 || n == 50 || n == 100
}

func normalizeSort(o, fallback sortOrder) sortOrder {
	if o.Dir != "asc" && o.Dir != "desc" {
		o.Dir = fallback.Dir
	}
	if o.Key == "" {
		o.Key = fallback.Key
	}
	return o
}

// loadSettings reads path, returning defaults when it does not exist or
// cannot be read.
func loadSettings(path string) settings {
	data, err := os.ReadFile(path)
	if err != nil {
		return defaultSettings()
	}
	var s settings
	if err := json.Unmarshal(data, &s); err != nil {
		return defaultSettings()
	}
	return s.normalize()
}

// saveSettings writes s to path, creating its directory.
func saveSettings(path string, s settings) error {
	if path == "" {
		return errors.New("settings path is empty")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s.normalize(), "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o600)
}

// settingsFilePath is where the app keeps its settings, in the per-user
// directory MyGo gives the app.
func settingsFilePath(userDataDir string) string {
	if userDataDir == "" {
		return ""
	}
	return filepath.Join(userDataDir, "settings.json")
}

// defaultPiDir is the Pi session root the CLI uses as its default.
func defaultPiDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".pi", "agent", "sessions")
}

func presetIndexOf(key string) int {
	for i, k := range presetKeys {
		if k == key {
			return i
		}
	}
	return 0
}

func sourceIndex(key string) int {
	for i, k := range sourceKeys {
		if k == key {
			return i
		}
	}
	return 0
}

func autoRefreshIndex(key string) int {
	for i, k := range autoRefreshKeys {
		if k == key {
			return i
		}
	}
	return 0
}

func groupIndex(key string) int {
	for i, k := range groupKeys {
		if string(k) == key || (k == "" && key == "date") {
			return i
		}
	}
	return 0
}
