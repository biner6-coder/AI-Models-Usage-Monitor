package core

import (
	"bufio"
	"encoding/json"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type QuotaSnapshot struct {
	ModelID           string        `json:"model_id"`
	Platform          string        `json:"platform"`
	DisplayName       string        `json:"display_name"`
	ShortLabel        string        `json:"short_label"`
	WeeklyPct         float64       `json:"weekly_pct"`
	FiveHourPct       float64       `json:"five_hour_pct"`
	WeeklyRemaining   time.Duration `json:"-"`
	FiveHourRemaining time.Duration `json:"-"`
	WeeklyResetAt     time.Time     `json:"weekly_reset_at"`
	FiveHourResetAt   time.Time     `json:"five_hour_reset_at"`
	ActiveSource      string        `json:"active_source"` // "auto-log", "custom", "calibrated"
	UpdatedAt         time.Time     `json:"updated_at"`
}

type customQuotaJSON struct {
	WeeklyPct         float64 `json:"weekly_pct"`
	FiveHourPct       float64 `json:"five_hour_pct"`
	WeeklyResetUnix   int64   `json:"weekly_reset_unix"`
	FiveHourResetUnix int64   `json:"five_hour_reset_unix"`
}

func FetchModelQuota(m ModelConfig, now time.Time) QuotaSnapshot {
	weeklyReset := normalizeFutureReset(m.WeeklyResetUnix, 7*24*time.Hour, now)
	fiveHrReset := normalizeFutureReset(m.FiveHourResetUnix, 5*time.Hour, now)

	snap := QuotaSnapshot{
		ModelID:           m.ID,
		Platform:          m.Platform,
		DisplayName:       m.DisplayName,
		ShortLabel:        m.ShortLabel,
		WeeklyPct:         clampPct(m.ManualWeeklyPct),
		FiveHourPct:       clampPct(m.ManualFiveHourPct),
		WeeklyResetAt:     weeklyReset,
		FiveHourResetAt:   fiveHrReset,
		WeeklyRemaining:   weeklyReset.Sub(now),
		FiveHourRemaining: fiveHrReset.Sub(now),
		ActiveSource:      "calibrated",
		UpdatedAt:         now,
	}

	// 1. Custom JSON file source
	if m.SourceMode == SourceModeCustom && strings.TrimSpace(m.CustomPath) != "" {
		if cq, ok := readCustomQuotaFile(m.CustomPath); ok {
			snap.WeeklyPct = clampPct(cq.WeeklyPct)
			snap.FiveHourPct = clampPct(cq.FiveHourPct)
			if cq.WeeklyResetUnix > now.Unix() {
				snap.WeeklyResetAt = time.Unix(cq.WeeklyResetUnix, 0)
				snap.WeeklyRemaining = snap.WeeklyResetAt.Sub(now)
			}
			if cq.FiveHourResetUnix > now.Unix() {
				snap.FiveHourResetAt = time.Unix(cq.FiveHourResetUnix, 0)
				snap.FiveHourRemaining = snap.FiveHourResetAt.Sub(now)
			}
			snap.ActiveSource = "custom"
			return snap
		}
	}

	// 2. Auto local log discovery
	if m.SourceMode == SourceModeAuto {
		if strings.Contains(strings.ToLower(m.Platform), "codex") {
			if found, ok := probeLocalCodexLogs(m.CustomPath, now); ok {
				snap.WeeklyPct = clampPct(found.WeeklyPct)
				snap.FiveHourPct = clampPct(found.FiveHourPct)
				if !found.WeeklyResetAt.IsZero() && found.WeeklyResetAt.After(now) {
					snap.WeeklyResetAt = found.WeeklyResetAt
					snap.WeeklyRemaining = found.WeeklyResetAt.Sub(now)
				}
				if !found.FiveHourResetAt.IsZero() && found.FiveHourResetAt.After(now) {
					snap.FiveHourResetAt = found.FiveHourResetAt
					snap.FiveHourRemaining = found.FiveHourResetAt.Sub(now)
				}
				snap.ActiveSource = "auto-log"
				return snap
			}
		} else if strings.Contains(strings.ToLower(m.Platform), "antigravity") {
			if found, ok := probeLocalAntigravityActivity(m.ID, m.CustomPath, now); ok {
				snap.WeeklyPct = clampPct(found.WeeklyPct)
				snap.FiveHourPct = clampPct(found.FiveHourPct)
				if !found.WeeklyResetAt.IsZero() && found.WeeklyResetAt.After(now) {
					snap.WeeklyResetAt = found.WeeklyResetAt
					snap.WeeklyRemaining = found.WeeklyResetAt.Sub(now)
				}
				if !found.FiveHourResetAt.IsZero() && found.FiveHourResetAt.After(now) {
					snap.FiveHourResetAt = found.FiveHourResetAt
					snap.FiveHourRemaining = found.FiveHourResetAt.Sub(now)
				}
				snap.ActiveSource = "auto-log"
				return snap
			}
		}
	}

	return snap
}

func normalizeFutureReset(resetUnix int64, period time.Duration, now time.Time) time.Time {
	if resetUnix <= 0 {
		return now.Add(period)
	}
	t := time.Unix(resetUnix, 0)
	for !t.After(now) {
		t = t.Add(period)
	}
	return t
}

func clampPct(v float64) float64 {
	if math.IsNaN(v) || v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return math.Round(v*10) / 10
}

func readCustomQuotaFile(path string) (customQuotaJSON, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return customQuotaJSON{}, false
	}
	var cq customQuotaJSON
	if err := json.Unmarshal(data, &cq); err != nil {
		return customQuotaJSON{}, false
	}
	return cq, true
}

// probeLocalCodexLogs inspects ~/.codex/sessions for OpenAI Codex CLI rate_limits events or rolling session activity.
func probeLocalCodexLogs(customDir string, now time.Time) (QuotaSnapshot, bool) {
	baseDir := strings.TrimSpace(customDir)
	if baseDir == "" {
		home, err := os.UserHomeDir()
		if err != nil || home == "" {
			return QuotaSnapshot{}, false
		}
		baseDir = filepath.Join(home, ".codex", "sessions")
	}

	info, err := os.Stat(baseDir)
	if err != nil || !info.IsDir() {
		return QuotaSnapshot{}, false
	}

	type fileEntry struct {
		path    string
		modTime time.Time
	}
	var recentFiles []fileEntry
	cutoff7d := now.Add(-7 * 24 * time.Hour)

	_ = filepath.WalkDir(baseDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(strings.ToLower(d.Name()), ".jsonl") {
			return nil
		}
		if fi, e := d.Info(); e == nil && fi.ModTime().After(cutoff7d) {
			recentFiles = append(recentFiles, fileEntry{path: path, modTime: fi.ModTime()})
		}
		return nil
	})

	if len(recentFiles) == 0 {
		return QuotaSnapshot{}, false
	}

	sort.Slice(recentFiles, func(i, j int) bool {
		return recentFiles[i].modTime.After(recentFiles[j].modTime)
	})

	// Check newest session files first for explicit rate_limits payload from Codex CLI
	type rateWindow struct {
		UsedPercent      float64 `json:"used_percent"`
		WindowMinutes    int     `json:"window_minutes"`
		ResetsAt         int64   `json:"resets_at"`
		ResetsInSeconds  int64   `json:"resets_in_seconds"`
	}
	type codexLine struct {
		Payload struct {
			Type       string `json:"type"`
			RateLimits *struct {
				Primary   *rateWindow `json:"primary"`
				Secondary *rateWindow `json:"secondary"`
			} `json:"rate_limits"`
		} `json:"payload"`
	}

	maxScan := 5
	if len(recentFiles) < maxScan {
		maxScan = len(recentFiles)
	}
	for i := 0; i < maxScan; i++ {
		f, err := os.Open(recentFiles[i].path)
		if err != nil {
			continue
		}
		var bestSnap *QuotaSnapshot
		sc := bufio.NewScanner(f)
		buf := make([]byte, 0, 64*1024)
		sc.Buffer(buf, 512*1024)
		for sc.Scan() {
			line := sc.Bytes()
			if !strings.Contains(string(line), "rate_limits") {
				continue
			}
			var cl codexLine
			if json.Unmarshal(line, &cl) == nil && cl.Payload.RateLimits != nil {
				rl := cl.Payload.RateLimits
				s := QuotaSnapshot{}
				if rl.Primary != nil {
					s.FiveHourPct = rl.Primary.UsedPercent
					if rl.Primary.ResetsAt > 0 {
						s.FiveHourResetAt = time.Unix(rl.Primary.ResetsAt, 0)
					} else if rl.Primary.ResetsInSeconds > 0 {
						s.FiveHourResetAt = recentFiles[i].modTime.Add(time.Duration(rl.Primary.ResetsInSeconds) * time.Second)
					}
				}
				if rl.Secondary != nil {
					s.WeeklyPct = rl.Secondary.UsedPercent
					if rl.Secondary.ResetsAt > 0 {
						s.WeeklyResetAt = time.Unix(rl.Secondary.ResetsAt, 0)
					} else if rl.Secondary.ResetsInSeconds > 0 {
						s.WeeklyResetAt = recentFiles[i].modTime.Add(time.Duration(rl.Secondary.ResetsInSeconds) * time.Second)
					}
				}
				bestSnap = &s
			}
		}
		f.Close()
		if bestSnap != nil {
			return *bestSnap, true
		}
	}

	return QuotaSnapshot{}, false
}

// probeLocalAntigravityActivity checks optional quota.json in %LOCALAPPDATA%\AIModelsUsageMonitor or custom JSON file.
func probeLocalAntigravityActivity(modelID, customPath string, now time.Time) (QuotaSnapshot, bool) {
	if strings.TrimSpace(customPath) != "" {
		if cq, ok := readCustomQuotaFile(customPath); ok {
			return QuotaSnapshot{
				WeeklyPct:       cq.WeeklyPct,
				FiveHourPct:     cq.FiveHourPct,
				WeeklyResetAt:   time.Unix(cq.WeeklyResetUnix, 0),
				FiveHourResetAt: time.Unix(cq.FiveHourResetUnix, 0),
			}, true
		}
	}
	// Check optional local bridge file %LOCALAPPDATA%\AIModelsUsageMonitor\antigravity_quota.json
	bridgePath := filepath.Join(AppDataDir(), "antigravity_quota.json")
	if cq, ok := readCustomQuotaFile(bridgePath); ok {
		return QuotaSnapshot{
			WeeklyPct:       cq.WeeklyPct,
			FiveHourPct:     cq.FiveHourPct,
			WeeklyResetAt:   time.Unix(cq.WeeklyResetUnix, 0),
			FiveHourResetAt: time.Unix(cq.FiveHourResetUnix, 0),
		}, true
	}
	return QuotaSnapshot{}, false
}
