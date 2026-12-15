package core

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

const AppVersion = "0.3"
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

type TaskbarPresetDef struct {
	ID         string
	FontFamily string
	FontSizePt float64
	LineGapPx  int
	ModelGap   int
}

var TaskbarPresets = []TaskbarPresetDef{
	{ID: "default", FontFamily: "Segoe UI", FontSizePt: 10.5, LineGapPx: 0, ModelGap: 16},
	{ID: "large", FontFamily: "Segoe UI", FontSizePt: 11.5, LineGapPx: 1, ModelGap: 20},
	{ID: "monospace", FontFamily: "Consolas", FontSizePt: 10.5, LineGapPx: 0, ModelGap: 16},
	{ID: "developer", FontFamily: "Cascadia Mono", FontSizePt: 10.0, LineGapPx: 0, ModelGap: 16},
	{ID: "compact", FontFamily: "Microsoft YaHei UI", FontSizePt: 9.5, LineGapPx: -1, ModelGap: 12},
}

var TaskbarFontFamilies = []string{
	"Segoe UI",
	"Microsoft YaHei UI",
	"Consolas",
	"Cascadia Mono",
	"Calibri",
	"Verdana",
	"Tahoma",
	"Arial",
}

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
	Language             string        `json:"language"`
	ThemeMode            string        `json:"theme_mode"`
	OnboardingCompleted  bool          `json:"onboarding_completed"`
	ShowTaskbarOverlay   bool          `json:"show_taskbar_overlay"`
	ShowWeekly           bool          `json:"show_weekly"`
	ShowFiveHours        bool          `json:"show_five_hours"`
	ShowRefreshTime      bool          `json:"show_refresh_time"`
	ShowSingleModelLabel bool          `json:"show_single_model_label"`
	KeepEnglishLabels    bool          `json:"keep_english_labels"`
	TaskbarPreset        string        `json:"taskbar_preset"`
	TaskbarFontFamily    string        `json:"taskbar_font_family"`
	TaskbarFontSizePt    float64       `json:"taskbar_font_size_pt"`
	TaskbarLineGapPx     int           `json:"taskbar_line_gap_px"`
	TaskbarOffsetX       int           `json:"taskbar_offset_x"`
	AdjacentWidgetGap    int           `json:"adjacent_widget_gap"`
	ModelColumnGap       int           `json:"model_column_gap"`
	RefreshIntervalSec   int           `json:"refresh_interval_sec"`
	AutoStart            bool          `json:"auto_start"`
	Models               []ModelConfig `json:"models"`
}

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

// ConfigFilePath stores config.yaml right alongside the executable when its folder is writable
// (excluding Program Files / WindowsApps / temp go-test dirs), and falls back to %LOCALAPPDATA%\AIModelsUsageMonitor\config.yaml.
func ConfigFilePath() string {
	if exe, err := os.Executable(); err == nil && exe != "" {
		exeDir := filepath.Dir(exe)
		low := strings.ToLower(exeDir)
		isTemp := strings.Contains(low, "go-build") || strings.Contains(low, `\temp\`) || strings.Contains(low, `/tmp/`)
		isReadOnlySystem := strings.Contains(low, `\program files`) || strings.Contains(low, `\windowsapps\`)
		if !isTemp && !isReadOnlySystem {
			candidate := filepath.Join(exeDir, "config.yaml")
			if _, stErr := os.Stat(candidate); stErr == nil {
				return candidate
			}
			// Check directory writability
			probe := filepath.Join(exeDir, ".write_test_tmp")
			if f, wErr := os.Create(probe); wErr == nil {
				_ = f.Close()
				_ = os.Remove(probe)
				return candidate
			}
		}
	}
	return filepath.Join(AppDataDir(), "config.yaml")
}

func DefaultShortLabel(modelID string) string {
	switch modelID {
	case "codex-main":
		return "Codex"
	case "antigravity-main":
		return "Antigravity"
	case "codex-o4-mini":
		return "Codex-o4"
	case "antigravity-pro":
		return "Antigravity-Pro"
	case "antigravity-flash":
		return "Antigravity-Flash"
	default:
		return "AI"
	}
}

func DefaultConfig(preferredLang string) AppConfig {
	now := time.Now()
	defaultWeeklyReset := now.Add(6*24*time.Hour + 2*time.Hour).Unix()
	defaultFiveHrReset := now.Add(2*time.Hour + 45*time.Minute).Unix()

	lang := LangEnUS
	if strings.TrimSpace(preferredLang) != "" {
		lang = NormalizeLang(preferredLang)
	}

	return AppConfig{
		Language:             lang,
		ThemeMode:            ThemeModeSystem,
		OnboardingCompleted:  false,
		ShowTaskbarOverlay:   true,
		ShowWeekly:           true,
		ShowFiveHours:        true,
		ShowRefreshTime:      false,
		ShowSingleModelLabel: false,
		KeepEnglishLabels:    true,
		TaskbarPreset:        "default",
		TaskbarFontFamily:    "Segoe UI",
		TaskbarFontSizePt:    10.5,
		TaskbarLineGapPx:     0,
		TaskbarOffsetX:       0,
		AdjacentWidgetGap:    8,
		ModelColumnGap:       16,
		RefreshIntervalSec:   30,
		AutoStart:            false,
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
				ShortLabel:        "Antigravity",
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
				ShortLabel:        "Antigravity-Pro",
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
				ShortLabel:        "Antigravity-Flash",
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
	mu   sync.RWMutex
	path string
	cfg  AppConfig
}

func NewConfigStore(defaultLang string) *ConfigStore {
	return NewConfigStoreAt(ConfigFilePath(), defaultLang)
}

func NewConfigStoreAt(configPath, defaultLang string) *ConfigStore {
	cs := &ConfigStore{path: configPath}
	cs.loadOrInit(defaultLang)
	return cs
}

func (cs *ConfigStore) FilePath() string {
	return cs.path
}

func (cs *ConfigStore) loadOrInit(defaultLang string) {
	if defaultLang == "" {
		defaultLang = LangEnUS
	}
	base := DefaultConfig(defaultLang)

	// 1. Primary external config.yaml
	if data, err := os.ReadFile(cs.path); err == nil && len(data) > 0 {
		if uErr := UnmarshalConfigYAML(data, &base); uErr == nil {
			cs.cfg = sanitizeConfig(base)
			return
		}
	}

	// 2. Migrate legacy v0.1/v0.2 config.json from AppData if present
	legacyPath := filepath.Join(AppDataDir(), "config.json")
	if legacyBytes, err := os.ReadFile(legacyPath); err == nil && len(legacyBytes) > 0 {
		var legacy AppConfig
		if json.Unmarshal(legacyBytes, &legacy) == nil {
			// Keep onboarding_completed=false once on v0.3 upgrade so user can experience the wizard
			cs.cfg = sanitizeConfig(legacy)
			_ = cs.saveUnlocked()
			return
		}
	}

	cs.cfg = sanitizeConfig(base)
	_ = cs.saveUnlocked()
}

func sanitizeConfig(loaded AppConfig) AppConfig {
	loaded.Language = NormalizeLang(loaded.Language)
	if loaded.RefreshIntervalSec < 5 {
		loaded.RefreshIntervalSec = 30
	}
	if loaded.TaskbarFontFamily == "" {
		loaded.TaskbarFontFamily = "Segoe UI"
	}
	if loaded.TaskbarFontSizePt < 8.0 || loaded.TaskbarFontSizePt > 18.0 {
		loaded.TaskbarFontSizePt = 10.5
	}
	if loaded.TaskbarLineGapPx < -8 || loaded.TaskbarLineGapPx > 16 {
		loaded.TaskbarLineGapPx = 0
	}
	if loaded.TaskbarPreset == "" {
		loaded.TaskbarPreset = "default"
	}
	if loaded.AdjacentWidgetGap <= 0 {
		loaded.AdjacentWidgetGap = 8
	}
	if loaded.ModelColumnGap < 6 {
		loaded.ModelColumnGap = 16
	}
	if len(loaded.Models) == 0 {
		loaded.Models = DefaultConfig(loaded.Language).Models
	}
	for i := range loaded.Models {
		loaded.Models[i].Order = i
		// Always normalize to canonical short labels
		loaded.Models[i].ShortLabel = DefaultShortLabel(loaded.Models[i].ID)
	}
	return loaded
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
	cs.cfg = sanitizeConfig(cs.cfg)
	return cs.saveUnlocked()
}

func (cs *ConfigStore) saveUnlocked() error {
	_ = os.MkdirAll(filepath.Dir(cs.path), 0755)
	data := MarshalConfigYAML(cs.cfg)
	return os.WriteFile(cs.path, data, 0644)
}
