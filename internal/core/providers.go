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
	ModelID           string        `json:"model_id"`
	Platform          string        `json:"platform"`
	DisplayName       string        `json:"display_name"`
	ShortLabel        string        `json:"short_label"`
	Synced            bool          `json:"synced"`
	WeeklyPct         float64       `json:"weekly_pct"`
	FiveHourPct       float64       `json:"five_hour_pct"`
	WeeklyRemaining   time.Duration `json:"-"`
	FiveHourRemaining time.Duration `json:"-"`
	WeeklyHasReset    bool          `json:"weekly_has_reset"`
	FiveHourHasReset  bool          `json:"five_hour_has_reset"`
	WeeklyResetAt     time.Time     `json:"weekly_reset_at"`
	FiveHourResetAt   time.Time     `json:"five_hour_reset_at"`
	ActiveSource      string        `json:"active_source"` // "agy-cli", "codex-log", "custom", "calibrated", "unconnected"
	DiagnosticNote    string        `json:"diagnostic_note"`
	UpdatedAt         time.Time     `json:"updated_at"`
}

type customQuotaJSON struct {
	WeeklyPct         float64 `json:"weekly_pct"`
	FiveHourPct       float64 `json:"five_hour_pct"`
	WeeklyResetUnix   int64   `json:"weekly_reset_unix"`
	FiveHourResetUnix int64   `json:"five_hour_reset_unix"`
}

// Official Antigravity CLI (`agy usage --json`) flexible schema supporting both snake_case and camelCase
type agyBucket struct {
	ID                     string   `json:"id"`
	Name                   string   `json:"name"`
	DisplayName            string   `json:"displayName"`
	DisplayNameSnake       string   `json:"display_name"`
	Label                  string   `json:"label"`
	WindowSeconds          int64    `json:"window_seconds"`
	WindowSecondsCamel     int64    `json:"windowSeconds"`
	RemainingFraction      *float64 `json:"remaining_fraction"`
	RemainingFractionCamel *float64 `json:"remainingFraction"`
	RemainingPercent       *float64 `json:"remaining_percent"`
	RemainingPercentCamel  *float64 `json:"remainingPercent"`
	ResetTime              string   `json:"reset_time"`
	ResetTimeCamel         string   `json:"resetTime"`
}

func (b agyBucket) bucketKey() string {
	return strings.ToLower(strings.TrimSpace(b.ID + " " + b.Name + " " + b.DisplayName + " " + b.DisplayNameSnake + " " + b.Label))
}

func (b agyBucket) remainingPct() float64 {
	switch {
	case b.RemainingFraction != nil:
		return clampPct(math.Round(*b.RemainingFraction * 100.0))
	case b.RemainingFractionCamel != nil:
		return clampPct(math.Round(*b.RemainingFractionCamel * 100.0))
	case b.RemainingPercent != nil:
		return clampPct(math.Round(*b.RemainingPercent))
	case b.RemainingPercentCamel != nil:
		return clampPct(math.Round(*b.RemainingPercentCamel))
	default:
		return 100
	}
}

func (b agyBucket) resetTimeStr() string {
	if b.ResetTime != "" {
		return b.ResetTime
	}
	return b.ResetTimeCamel
}

func (b agyBucket) isFiveHour() bool {
	ws := b.WindowSeconds
	if ws == 0 {
		ws = b.WindowSecondsCamel
	}
	if ws > 0 && ws <= 12*3600 {
		return true
	}
	k := b.bucketKey()
	return strings.Contains(k, "5") || strings.Contains(k, "five") || strings.Contains(k, "hour") || strings.Contains(k, "short")
}

func (b agyBucket) isWeekly() bool {
	ws := b.WindowSeconds
	if ws == 0 {
		ws = b.WindowSecondsCamel
	}
	if ws >= 24*3600 {
		return true
	}
	k := b.bucketKey()
	return strings.Contains(k, "week") || strings.Contains(k, "7") || strings.Contains(k, "long")
}

type agyGroup struct {
	ID               string      `json:"id"`
	Name             string      `json:"name"`
	DisplayName      string      `json:"displayName"`
	DisplayNameSnake string      `json:"display_name"`
	Description      string      `json:"description"`
	Buckets          []agyBucket `json:"buckets"`
}

func (g agyGroup) groupKey() string {
	return strings.ToLower(g.ID + " " + g.Name + " " + g.DisplayName + " " + g.DisplayNameSnake + " " + g.Description)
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
	agyCacheMu      sync.Mutex
	agyCachedAt     time.Time
	agyCachedGroups []agyGroup
	agyCachedErr    string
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

	if !agyCachedAt.IsZero() && now.Sub(agyCachedAt) < 10*time.Second {
		return agyCachedGroups, agyCachedErr, len(agyCachedGroups) > 0
	}

	exe := FindAgyExecutable()
	if exe == "" {
		agyCachedAt = now
		agyCachedGroups = nil
		agyCachedErr = "agy-not-installed"
		return nil, agyCachedErr, false
	}

	ctx, cancel := context.WithTimeout(context.Background(), 7*time.Second)
	defer cancel()

	out, err := runHiddenCommand(ctx, exe, "usage", "--json")
	if err != nil {
		agyCachedAt = now
		agyCachedGroups = nil
		agyCachedErr = "agy-auth-or-exec-failed"
		return nil, agyCachedErr, false
	}

	groups, ok := ParseAgyUsageJSON(out)
	agyCachedAt = now
	if !ok {
		agyCachedGroups = nil
		agyCachedErr = "agy-json-unrecognized"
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

	base := QuotaSnapshot{
		ModelID:     m.ID,
		Platform:    m.Platform,
		DisplayName: m.DisplayName,
		ShortLabel:  m.ShortLabel,
		UpdatedAt:   now,
	}

	// 1. Custom JSON file source
	if m.SourceMode == SourceModeCustom && strings.TrimSpace(m.CustomPath) != "" {
		if cq, ok := readCustomQuotaFile(m.CustomPath); ok {
			base.Synced = true
			base.WeeklyPct = clampPct(cq.WeeklyPct)
			base.FiveHourPct = clampPct(cq.FiveHourPct)
			if cq.WeeklyResetUnix > now.Unix() {
				base.WeeklyResetAt = time.Unix(cq.WeeklyResetUnix, 0)
				base.WeeklyRemaining = base.WeeklyResetAt.Sub(now)
				base.WeeklyHasReset = true
			}
			if cq.FiveHourResetUnix > now.Unix() {
				base.FiveHourResetAt = time.Unix(cq.FiveHourResetUnix, 0)
				base.FiveHourRemaining = base.FiveHourResetAt.Sub(now)
				base.FiveHourHasReset = true
			}
			base.ActiveSource = "custom"
			return base
		}
	}

	// 2. Auto Discovery Mode
	if m.SourceMode == SourceModeAuto {
		if strings.Contains(strings.ToLower(m.Platform), "antigravity") {
			if found, diag, ok := probeLocalAntigravityQuota(m.ID, m.CustomPath, now); ok {
				base.Synced = true
				base.WeeklyPct = clampPct(found.WeeklyPct)
				base.FiveHourPct = clampPct(found.FiveHourPct)
				base.WeeklyHasReset = found.WeeklyHasReset
				base.FiveHourHasReset = found.FiveHourHasReset
				base.WeeklyResetAt = found.WeeklyResetAt
				base.FiveHourResetAt = found.FiveHourResetAt
				base.WeeklyRemaining = found.WeeklyRemaining
				base.FiveHourRemaining = found.FiveHourRemaining
				base.ActiveSource = found.ActiveSource
				return base
			} else {
				// NEVER display misleading stale/placeholder numbers when Auto mode is disconnected!
				base.Synced = false
				base.ActiveSource = "unconnected"
				base.DiagnosticNote = diag
				return base
			}
		}

		if strings.Contains(strings.ToLower(m.Platform), "codex") {
			if found, ok := probeLocalCodexLogs(m.CustomPath, now); ok {
				base.Synced = true
				base.WeeklyPct = clampPct(found.WeeklyPct)
				base.FiveHourPct = clampPct(found.FiveHourPct)
				if !found.WeeklyResetAt.IsZero() && found.WeeklyResetAt.After(now) {
					base.WeeklyResetAt = found.WeeklyResetAt
					base.WeeklyRemaining = found.WeeklyResetAt.Sub(now)
					base.WeeklyHasReset = true
				}
				if !found.FiveHourResetAt.IsZero() && found.FiveHourResetAt.After(now) {
					base.FiveHourResetAt = found.FiveHourResetAt
					base.FiveHourRemaining = found.FiveHourResetAt.Sub(now)
					base.FiveHourHasReset = true
				}
				base.ActiveSource = "codex-log"
				return base
			}
			// If no local ~/.codex logs exist yet, fall back cleanly or mark calibrated for Codex
			base.Synced = true
			base.WeeklyPct = clampPct(m.ManualWeeklyPct)
			base.FiveHourPct = clampPct(m.ManualFiveHourPct)
			base.WeeklyResetAt = weeklyReset
			base.FiveHourResetAt = fiveHrReset
			base.WeeklyRemaining = weeklyReset.Sub(now)
			base.FiveHourRemaining = fiveHrReset.Sub(now)
			base.WeeklyHasReset = true
			base.FiveHourHasReset = true
			base.ActiveSource = "calibrated"
			base.DiagnosticNote = "codex-log-not-found"
			return base
		}
	}

	// 3. Explicit Manual Calibration Mode
	base.Synced = true
	base.WeeklyPct = clampPct(m.ManualWeeklyPct)
	base.FiveHourPct = clampPct(m.ManualFiveHourPct)
	base.WeeklyResetAt = weeklyReset
	base.FiveHourResetAt = fiveHrReset
	base.WeeklyRemaining = weeklyReset.Sub(now)
	base.FiveHourRemaining = fiveHrReset.Sub(now)
	base.WeeklyHasReset = true
	base.FiveHourHasReset = true
	base.ActiveSource = "calibrated"
	return base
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
					// Convert used_percent to Remaining % to match Antigravity "Limit Remaining" convention
					s.FiveHourPct = clampPct(100.0 - rl.Primary.UsedPercent)
					if rl.Primary.ResetsAt > 0 {
						s.FiveHourResetAt = time.Unix(rl.Primary.ResetsAt, 0)
					} else if rl.Primary.ResetsInSeconds > 0 {
						s.FiveHourResetAt = recentFiles[i].modTime.Add(time.Duration(rl.Primary.ResetsInSeconds) * time.Second)
					}
				}
				if rl.Secondary != nil {
					s.WeeklyPct = clampPct(100.0 - rl.Secondary.UsedPercent)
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

func probeLocalAntigravityQuota(modelID, customPath string, now time.Time) (QuotaSnapshot, string, bool) {
	if strings.TrimSpace(customPath) != "" {
		if cq, ok := readCustomQuotaFile(customPath); ok {
			wReset := time.Unix(cq.WeeklyResetUnix, 0)
			fReset := time.Unix(cq.FiveHourResetUnix, 0)
			return QuotaSnapshot{
				Synced:            true,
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

	// 1. Official Google Antigravity CLI (`agy usage --json`)
	groups, diagErr, ok := fetchAgyGroupsCached(now)
	if ok && len(groups) > 0 {
		chosen := selectAgyGroupForModel(groups, modelID)
		var out QuotaSnapshot
		out.Synced = true
		out.ActiveSource = "agy-cli"
		out.WeeklyPct = 100
		out.FiveHourPct = 100

		for _, b := range chosen.Buckets {
			pct := b.remainingPct()
			var rst time.Time
			hasRst := false
			if rtStr := b.resetTimeStr(); rtStr != "" {
				if parsed, err := time.Parse(time.RFC3339Nano, rtStr); err == nil {
					if parsed.Year() > 1971 && parsed.After(now) {
						rst = parsed
						hasRst = true
					}
				} else if parsed2, err2 := time.Parse(time.RFC3339, rtStr); err2 == nil {
					if parsed2.Year() > 1971 && parsed2.After(now) {
						rst = parsed2
						hasRst = true
					}
				}
			}

			if b.isFiveHour() {
				out.FiveHourPct = pct
				out.FiveHourHasReset = hasRst
				if hasRst {
					out.FiveHourResetAt = rst
					out.FiveHourRemaining = rst.Sub(now)
				}
			} else if b.isWeekly() {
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
			Synced:            true,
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
		gk := g.groupKey()
		if (strings.Contains(mid, "claude") || strings.Contains(mid, "gpt")) &&
			(strings.Contains(gk, "claude") || strings.Contains(gk, "gpt")) {
			return g
		}
		if strings.Contains(mid, "flash") && strings.Contains(gk, "flash") {
			return g
		}
		if strings.Contains(mid, "pro") && strings.Contains(gk, "pro") {
			return g
		}
		if strings.Contains(gk, "gemini") && !strings.Contains(mid, "claude") {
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
