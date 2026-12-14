package core

import (
	"bufio"
	"context"
	"encoding/json"
	"io/fs"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

type QuotaSnapshot struct {
	ModelID             string        `json:"model_id"`
	Platform            string        `json:"platform"`
	DisplayName         string        `json:"display_name"`
	ShortLabel          string        `json:"short_label"`
	WeeklyPct           float64       `json:"weekly_pct"`
	FiveHourPct         float64       `json:"five_hour_pct"`
	WeeklyRemaining     time.Duration `json:"-"`
	FiveHourRemaining   time.Duration `json:"-"`
	WeeklyHasReset      bool          `json:"weekly_has_reset"`
	FiveHourHasReset    bool          `json:"five_hour_has_reset"`
	WeeklyResetAt       time.Time     `json:"weekly_reset_at"`
	FiveHourResetAt     time.Time     `json:"five_hour_reset_at"`
	ActiveSource        string        `json:"active_source"` // "agy-cli", "codex-log", "custom", "calibrated"
	DiagnosticNote      string        `json:"diagnostic_note"`
	UpdatedAt           time.Time     `json:"updated_at"`
}

type customQuotaJSON struct {
	WeeklyPct         float64 `json:"weekly_pct"`
	FiveHourPct       float64 `json:"five_hour_pct"`
	WeeklyResetUnix   int64   `json:"weekly_reset_unix"`
	FiveHourResetUnix int64   `json:"five_hour_reset_unix"`
}

// Official Antigravity CLI (`agy usage --json`) output structures
type agyBucket struct {
	ID                string  `json:"id"`
	RemainingFraction float64 `json:"remaining_fraction"`
	ResetTime         string  `json:"reset_time"`
}

type agyGroup struct {
	ID          string      `json:"id"`
	Description string      `json:"description"`
	Buckets     []agyBucket `json:"buckets"`
}

type agyUsageEnvelope struct {
	Status  string `json:"status"`
	Command struct {
		Name string `json:"name"`
		Data struct {
			Groups []agyGroup `json:"groups"`
		} `json:"data"`
	} `json:"command"`
	Data struct {
		Groups []agyGroup `json:"groups"`
	} `json:"data"`
	Groups []agyGroup `json:"groups"`
}

var (
	agyCacheMu     sync.Mutex
	agyCachedAt    time.Time
	agyCachedGroups []agyGroup
	agyCachedErr   string
)

// FindAgyExecutable locates the official Google Antigravity CLI binary (`agy`).
func FindAgyExecutable() string {
	if p, err := exec.LookPath("agy"); err == nil && p != "" {
		return p
	}
	if runtime.GOOS == "windows" {
		var candidates []string
		if local := os.Getenv("LOCALAPPDATA"); local != "" {
			candidates = append(candidates,
				filepath.Join(local, "agy", "bin", "agy.exe"),
				filepath.Join(local, "Programs", "agy", "bin", "agy.exe"),
				filepath.Join(local, "Programs", "Antigravity", "bin", "agy.exe"),
			)
		}
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			candidates = append(candidates,
				filepath.Join(home, "AppData", "Local", "agy", "bin", "agy.exe"),
				filepath.Join(home, ".local", "bin", "agy.exe"),
			)
		}
		for _, c := range candidates {
			if st, err := os.Stat(c); err == nil && !st.IsDir() {
				return c
			}
		}
	} else {
		var candidates []string
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			candidates = append(candidates,
				filepath.Join(home, ".local", "bin", "agy"),
				filepath.Join(home, ".agy", "bin", "agy"),
			)
		}
		candidates = append(candidates, "/opt/homebrew/bin/agy", "/usr/local/bin/agy")
		for _, c := range candidates {
			if st, err := os.Stat(c); err == nil && !st.IsDir() {
				return c
			}
		}
	}
	return ""
}

func ParseAgyUsageJSON(raw []byte) ([]agyGroup, bool) {
	// agy CLI might emit leading non-JSON lines in some environments; trim before first '{'
	s := string(raw)
	idx := strings.IndexByte(s, '{')
	if idx < 0 {
		return nil, false
	}
	var env agyUsageEnvelope
	if err := json.Unmarshal([]byte(s[idx:]), &env); err != nil {
		return nil, false
	}
	groups := env.Command.Data.Groups
	if len(groups) == 0 {
		groups = env.Data.Groups
	}
	if len(groups) == 0 {
		groups = env.Groups
	}
	return groups, len(groups) > 0
}

func fetchAgyGroupsCached(now time.Time) ([]agyGroup, string, bool) {
	agyCacheMu.Lock()
	defer agyCacheMu.Unlock()

	if !agyCachedAt.IsZero() && now.Sub(agyCachedAt) < 12*time.Second {
		return agyCachedGroups, agyCachedErr, len(agyCachedGroups) > 0
	}

	exe := FindAgyExecutable()
	if exe == "" {
		agyCachedAt = now
		agyCachedGroups = nil
		agyCachedErr = "agy-not-installed"
		return nil, agyCachedErr, false
	}

	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()

	out, err := runHiddenCommand(ctx, exe, "usage", "--json")
	if err != nil {
		agyCachedAt = now
		agyCachedGroups = nil
		agyCachedErr = err.Error()
		return nil, agyCachedErr, false
	}

	groups, ok := ParseAgyUsageJSON(out)
	agyCachedAt = now
	if !ok {
		agyCachedGroups = nil
		agyCachedErr = "invalid-agy-json"
		return nil, agyCachedErr, false
	}
	agyCachedGroups = groups
	agyCachedErr = ""
	return groups, "", true
}

func InvalidateAgyCache() {
	agyCacheMu.Lock()
	agyCachedAt = time.Time{}
	agyCacheMu.Unlock()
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
		WeeklyHasReset:    true,
		FiveHourHasReset:  true,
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

	// 2. Auto discovery
	if m.SourceMode == SourceModeAuto {
		if strings.Contains(strings.ToLower(m.Platform), "codex") {
			if found, ok := probeLocalCodexLogs(m.CustomPath, now); ok {
				snap.WeeklyPct = clampPct(found.WeeklyPct)
				snap.FiveHourPct = clampPct(found.FiveHourPct)
				if !found.WeeklyResetAt.IsZero() && found.WeeklyResetAt.After(now) {
					snap.WeeklyResetAt = found.WeeklyResetAt
					snap.WeeklyRemaining = found.WeeklyResetAt.Sub(now)
					snap.WeeklyHasReset = true
				}
				if !found.FiveHourResetAt.IsZero() && found.FiveHourResetAt.After(now) {
					snap.FiveHourResetAt = found.FiveHourResetAt
					snap.FiveHourRemaining = found.FiveHourResetAt.Sub(now)
					snap.FiveHourHasReset = true
				}
				snap.ActiveSource = "codex-log"
				return snap
			}
			snap.DiagnosticNote = "codex-log-not-found"
		} else if strings.Contains(strings.ToLower(m.Platform), "antigravity") {
			if found, diag, ok := probeLocalAntigravityQuota(m.ID, m.CustomPath, now); ok {
				snap.WeeklyPct = clampPct(found.WeeklyPct)
				snap.FiveHourPct = clampPct(found.FiveHourPct)
				snap.WeeklyHasReset = found.WeeklyHasReset
				snap.FiveHourHasReset = found.FiveHourHasReset
				snap.WeeklyResetAt = found.WeeklyResetAt
				snap.FiveHourResetAt = found.FiveHourResetAt
				snap.WeeklyRemaining = found.WeeklyRemaining
				snap.FiveHourRemaining = found.FiveHourRemaining
				snap.ActiveSource = found.ActiveSource
				return snap
			} else {
				snap.DiagnosticNote = diag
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

	type rateWindow struct {
		UsedPercent     float64 `json:"used_percent"`
		WindowMinutes   int     `json:"window_minutes"`
		ResetsAt        int64   `json:"resets_at"`
		ResetsInSeconds int64   `json:"resets_in_seconds"`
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
					// Match remaining quota percentage convention (or used percentage) consistently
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

// probeLocalAntigravityQuota queries the official Google Antigravity CLI (`agy usage --json`),
// or falls back to custom/bridge JSON if configured.
func probeLocalAntigravityQuota(modelID, customPath string, now time.Time) (QuotaSnapshot, string, bool) {
	if strings.TrimSpace(customPath) != "" {
		if cq, ok := readCustomQuotaFile(customPath); ok {
			wReset := time.Unix(cq.WeeklyResetUnix, 0)
			fReset := time.Unix(cq.FiveHourResetUnix, 0)
			return QuotaSnapshot{
				WeeklyPct:         cq.WeeklyPct,
				FiveHourPct:       cq.FiveHourPct,
				WeeklyResetAt:     wReset,
				FiveHourResetAt:   fReset,
				WeeklyRemaining:   maxDur(0, wReset.Sub(now)),
				FiveHourRemaining: maxDur(0, fReset.Sub(now)),
				WeeklyHasReset:    wReset.After(now),
				FiveHourHasReset:  fReset.After(now),
				ActiveSource:      "custom",
			}, "", true
		}
	}

	// 1. Official Antigravity CLI (`agy usage --json`)
	groups, diagErr, ok := fetchAgyGroupsCached(now)
	if ok && len(groups) > 0 {
		chosen := selectAgyGroupForModel(groups, modelID)
		var out QuotaSnapshot
		out.ActiveSource = "agy-cli"
		out.WeeklyPct = 100
		out.FiveHourPct = 100

		for _, b := range chosen.Buckets {
			bid := strings.ToLower(b.ID)
			// Antigravity UI displays remaining allowance percentage (remaining_fraction * 100)
			pct := clampPct(b.RemainingFraction * 100.0)
			var rst time.Time
			hasRst := false
			if b.ResetTime != "" {
				if parsed, err := time.Parse(time.RFC3339Nano, b.ResetTime); err == nil {
					if parsed.Year() > 1971 && parsed.After(now) {
						rst = parsed
						hasRst = true
					}
				} else if parsed2, err2 := time.Parse(time.RFC3339, b.ResetTime); err2 == nil {
					if parsed2.Year() > 1971 && parsed2.After(now) {
						rst = parsed2
						hasRst = true
					}
				}
			}

			if strings.Contains(bid, "5") || strings.Contains(bid, "hour") || strings.Contains(bid, "short") {
				out.FiveHourPct = pct
				out.FiveHourHasReset = hasRst
				if hasRst {
					out.FiveHourResetAt = rst
					out.FiveHourRemaining = rst.Sub(now)
				}
			} else if strings.Contains(bid, "week") || strings.Contains(bid, "7") || strings.Contains(bid, "long") {
				out.WeeklyPct = pct
				out.WeeklyHasReset = hasRst
				if hasRst {
					out.WeeklyResetAt = rst
					out.WeeklyRemaining = rst.Sub(now)
				}
			}
		}
		return out, "", true
	}

	// 2. Optional local JSON bridge file
	bridgePath := filepath.Join(AppDataDir(), "antigravity_quota.json")
	if cq, ok := readCustomQuotaFile(bridgePath); ok {
		wReset := time.Unix(cq.WeeklyResetUnix, 0)
		fReset := time.Unix(cq.FiveHourResetUnix, 0)
		return QuotaSnapshot{
			WeeklyPct:         cq.WeeklyPct,
			FiveHourPct:       cq.FiveHourPct,
			WeeklyResetAt:     wReset,
			FiveHourResetAt:   fReset,
			WeeklyRemaining:   maxDur(0, wReset.Sub(now)),
			FiveHourRemaining: maxDur(0, fReset.Sub(now)),
			WeeklyHasReset:    wReset.After(now),
			FiveHourHasReset:  fReset.After(now),
			ActiveSource:      "custom",
		}, "", true
	}

	return QuotaSnapshot{}, diagErr, false
}

func selectAgyGroupForModel(groups []agyGroup, modelID string) agyGroup {
	mid := strings.ToLower(modelID)
	for _, g := range groups {
		gid := strings.ToLower(g.ID + " " + g.Description)
		if strings.Contains(mid, "flash") && strings.Contains(gid, "flash") {
			return g
		}
		if strings.Contains(mid, "pro") && strings.Contains(gid, "pro") {
			return g
		}
		if strings.Contains(gid, "gemini") {
			return g
		}
	}
	return groups[0]
}

func maxDur(a, b time.Duration) time.Duration {
	if a > b {
		return a
	}
	return b
}
