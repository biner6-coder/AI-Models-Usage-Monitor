package core

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"sync"
	"time"
)

const AppVersion = "0.1"
const AppFolderName = "AIModelsUsageMonitor"

const (
	SourceModeAuto   = "auto"
	SourceModeCustom = "custom"
	SourceModeManual = "manual"
)

const (
	ThemeModeSystem = "system"
	ThemeModeLight  = "light"
	ThemeModeDark   = "dark"
)

type ModelConfig struct {
	ID                string  `json:"id"`
	Platform          string  `json:"platform"`
	DisplayName       string  `json:"display_name"`
	ShortLabel        string  `json:"short_label"`
	Enabled           bool    `json:"enabled"`
	Order             int     `json:"order"`
	SourceMode        string  `json:"source_mode"`
	CustomPath        string  `json:"custom_path"`
	ManualWeeklyPct   float64 `json:"manual_weekly_pct"`
	ManualFiveHourPct float64 `json:"manual_five_hour_pct"`
	WeeklyResetUnix   int64   `json:"weekly_reset_unix"`
	FiveHourResetUnix int64   `json:"five_hour_reset_unix"`
}

type AppConfig struct {
	Language              string        `json:"language"`
	ThemeMode             string        `json:"theme_mode"`
	ShowTaskbarOverlay    bool          `json:"show_taskbar_overlay"`
	ShowWeekly            bool          `json:"show_weekly"`
	ShowFiveHours         bool          `json:"show_five_hours"`
	ShowRefreshTime       bool          `json:"show_refresh_time"`
	ShowSingleModelLabel  bool          `json:"show_single_model_label"`
	KeepEnglishLabels     bool          `json:"keep_english_labels"`
	CoexistTrafficMonitor bool          `json:"coexist_traffic_monitor"`
	TaskbarOffsetX        int           `json:"taskbar_offset_x"`
	TrafficMonitorGap     int           `json:"traffic_monitor_gap"`
	ModelColumnGap        int           `json:"model_column_gap"`
	WarnThresholdPct      int           `json:"warn_threshold_pct"`
	CritThresholdPct      int           `json:"crit_threshold_pct"`
	RefreshIntervalSec    int           `json:"refresh_interval_sec"`
	AutoStart             bool          `json:"auto_start"`
	Models                []ModelConfig `json:"models"`
}

// AppDataDir returns %LOCALAPPDATA%\AIModelsUsageMonitor on Windows
// and ~/Library/Application Support/AIModelsUsageMonitor on macOS (Microsoft Store & Apple Sandbox compliant).
func AppDataDir() string {
	if runtime.GOOS == "windows" {
		if local := os.Getenv("LOCALAPPDATA"); local != "" {
			dir := filepath.Join(local, AppFolderName)
			_ = os.MkdirAll(dir, 0755)
			return dir
		}
	}
	if cfgDir, err := os.UserConfigDir(); err == nil && cfgDir != "" {
		dir := filepath.Join(cfgDir, AppFolderName)
		_ = os.MkdirAll(dir, 0755)
		return dir
	}
	dir := filepath.Join(".", AppFolderName)
	_ = os.MkdirAll(dir, 0755)
	return dir
}

func ConfigFilePath() string {
	return filepath.Join(AppDataDir(), "config.json")
}

func DefaultConfig(detectedLang string) AppConfig {
	now := time.Now()
	defaultWeeklyReset := now.Add(6*24*time.Hour + 2*time.Hour).Unix()
	defaultFiveHrReset := now.Add(2*time.Hour + 45*time.Minute).Unix()

	lang := NormalizeLang(detectedLang)
	return AppConfig{
		Language:              lang,
		ThemeMode:             ThemeModeSystem,
		ShowTaskbarOverlay:    true,
		ShowWeekly:            true,
		ShowFiveHours:         true,
		ShowRefreshTime:       false,
		ShowSingleModelLabel:  false,
		KeepEnglishLabels:     true,
		CoexistTrafficMonitor: true,
		TaskbarOffsetX:        0,
		TrafficMonitorGap:     8,
		ModelColumnGap:        14,
		WarnThresholdPct:      75,
		CritThresholdPct:      90,
		RefreshIntervalSec:    30,
		AutoStart:             false,
		Models: []ModelConfig{
			{
				ID:                "codex-main",
				Platform:          "ChatGPT Codex",
				DisplayName:       "ChatGPT Codex",
				ShortLabel:        "Codex",
				Enabled:           true,
				Order:             0,
				SourceMode:        SourceModeAuto,
				ManualWeeklyPct:   68,
				ManualFiveHourPct: 82,
				WeeklyResetUnix:   defaultWeeklyReset,
				FiveHourResetUnix: defaultFiveHrReset,
			},
			{
				ID:                "antigravity-main",
				Platform:          "Gemini Antigravity",
				DisplayName:       "Gemini Antigravity",
				ShortLabel:        "Gemini",
				Enabled:           false,
				Order:             1,
				SourceMode:        SourceModeAuto,
				ManualWeeklyPct:   44,
				ManualFiveHourPct: 36,
				WeeklyResetUnix:   now.Add(5*24*time.Hour + 8*time.Hour).Unix(),
				FiveHourResetUnix: now.Add(3*time.Hour + 20*time.Minute).Unix(),
			},
			{
				ID:                "codex-o4-mini",
				Platform:          "ChatGPT Codex",
				DisplayName:       "Codex (o4-mini / o3)",
				ShortLabel:        "Codex-o4",
				Enabled:           false,
				Order:             2,
				SourceMode:        SourceModeAuto,
				ManualWeeklyPct:   32,
				ManualFiveHourPct: 25,
				WeeklyResetUnix:   defaultWeeklyReset,
				FiveHourResetUnix: defaultFiveHrReset,
			},
			{
				ID:                "antigravity-pro",
				Platform:          "Gemini Antigravity",
				DisplayName:       "Antigravity · Gemini Pro",
				ShortLabel:        "AGY-Pro",
				Enabled:           false,
				Order:             3,
				SourceMode:        SourceModeAuto,
				ManualWeeklyPct:   51,
				ManualFiveHourPct: 48,
				WeeklyResetUnix:   now.Add(4*24*time.Hour + 14*time.Hour).Unix(),
				FiveHourResetUnix: now.Add(1*time.Hour + 50*time.Minute).Unix(),
			},
			{
				ID:                "antigravity-flash",
				Platform:          "Gemini Antigravity",
				DisplayName:       "Antigravity · Gemini Flash",
				ShortLabel:        "AGY-Flash",
				Enabled:           false,
				Order:             4,
				SourceMode:        SourceModeAuto,
				ManualWeeklyPct:   19,
				ManualFiveHourPct: 14,
				WeeklyResetUnix:   now.Add(4*24*time.Hour + 14*time.Hour).Unix(),
				FiveHourResetUnix: now.Add(4*time.Hour + 10*time.Minute).Unix(),
			},
		},
	}
}

type ConfigStore struct {
	mu  sync.RWMutex
	cfg AppConfig
}

func NewConfigStore(detectedSysLang string) *ConfigStore {
	cs := &ConfigStore{}
	cs.loadOrInit(detectedSysLang)
	return cs
}

func (cs *ConfigStore) loadOrInit(detectedSysLang string) {
	path := ConfigFilePath()
	data, err := os.ReadFile(path)
	if err != nil {
		cs.cfg = DefaultConfig(detectedSysLang)
		_ = cs.saveUnlocked()
		return
	}
	var loaded AppConfig
	if err := json.Unmarshal(data, &loaded); err != nil {
		cs.cfg = DefaultConfig(detectedSysLang)
		_ = cs.saveUnlocked()
		return
	}
	// Ensure bounds and defaults
	loaded.Language = NormalizeLang(loaded.Language)
	if loaded.RefreshIntervalSec < 5 {
		loaded.RefreshIntervalSec = 30
	}
	if loaded.WarnThresholdPct <= 0 || loaded.WarnThresholdPct >= 100 {
		loaded.WarnThresholdPct = 75
	}
	if loaded.CritThresholdPct <= loaded.WarnThresholdPct || loaded.CritThresholdPct > 100 {
		loaded.CritThresholdPct = 90
	}
	if len(loaded.Models) == 0 {
		loaded.Models = DefaultConfig(loaded.Language).Models
	}
	sortModels(loaded.Models)
	cs.cfg = loaded
}

func sortModels(models []ModelConfig) {
	sort.SliceStable(models, func(i, j int) bool {
		return models[i].Order < models[j].Order
	})
	for i := range models {
		models[i].Order = i
	}
}

func (cs *ConfigStore) Get() AppConfig {
	cs.mu.RLock()
	defer cs.mu.RUnlock()
	cp := cs.cfg
	cp.Models = make([]ModelConfig, len(cs.cfg.Models))
	copy(cp.Models, cs.cfg.Models)
	return cp
}

func (cs *ConfigStore) EnabledModels() []ModelConfig {
	cfg := cs.Get()
	var out []ModelConfig
	for _, m := range cfg.Models {
		if m.Enabled {
			out = append(out, m)
		}
	}
	return out
}

func (cs *ConfigStore) Update(mutator func(*AppConfig)) error {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	mutator(&cs.cfg)
	sortModels(cs.cfg.Models)
	return cs.saveUnlocked()
}

func (cs *ConfigStore) saveUnlocked() error {
	data, err := json.MarshalIndent(cs.cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(ConfigFilePath(), data, 0644)
}
