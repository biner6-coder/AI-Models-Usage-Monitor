package core

import (
	"testing"
	"time"
)

func TestFormatRefreshSentence(t *testing.T) {
	dur := 6*24*time.Hour + 2*time.Hour + 15*time.Minute
	got := FormatRefreshSentence(LangEnUS, dur)
	want := "it will fully refresh in 6 days, 2 hours."
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}

	for _, opt := range SupportedLanguages {
		txt := T(opt.Code)
		if txt.AppName == "" || txt.SetupBtnInstall == "" || txt.HistoryTitle == "" || txt.BtnCheckUpdate == "" {
			t.Fatalf("missing translations for %s", opt.Code)
		}
		if s := FormatRefreshSentence(opt.Code, dur); s == "" {
			t.Fatalf("empty refresh sentence for %s", opt.Code)
		}
	}
}

func TestDefaultEnglishAndAntigravityNames(t *testing.T) {
	cfg := DefaultConfig("")
	if cfg.Language != LangEnUS {
		t.Fatalf("expected default language en-US, got %q", cfg.Language)
	}
	if SupportedLanguages[0].Code != LangEnUS {
		t.Fatalf("expected English first in dropdown options, got %q", SupportedLanguages[0].Code)
	}
	for _, m := range cfg.Models {
		if m.ShortLabel == "AGY-Pro" || m.ShortLabel == "AGY-Flash" {
			t.Fatalf("legacy AGY-* label still present: %+v", m)
		}
	}
	if DefaultShortLabel("antigravity-pro") != "Antigravity-Pro" {
		t.Fatalf("unexpected default short label for antigravity-pro")
	}
}

func TestParseAgyUsageJSON(t *testing.T) {
	sample := []byte(`{
	  "status": "SUCCESS",
	  "command": {
	    "name": "usage",
	    "data": {
	      "groups": [
	        {
	          "id": "gemini-flash-pro",
	          "description": "Gemini Models (Flash & Pro)",
	          "buckets": [
	            {"id": "5-hour", "remaining_fraction": 0.72, "reset_time": "2027-01-15T12:00:00Z"},
	            {"id": "weekly", "remaining_fraction": 1.0,  "reset_time": "1970-01-01T00:00:00Z"}
	          ]
	        }
	      ]
	    }
	  }
	}`)
	groups, ok := ParseAgyUsageJSON(sample)
	if !ok || len(groups) != 1 {
		t.Fatalf("ParseAgyUsageJSON failed: ok=%v len=%d", ok, len(groups))
	}
	if len(groups[0].Buckets) != 2 || groups[0].Buckets[0].remainingPct() != 72 {
		t.Fatalf("unexpected buckets: %+v", groups[0].Buckets)
	}
}

func TestAntigravityAutoModeNeverFakesData(t *testing.T) {
	if FindAgyExecutable() != "" {
		t.Skip("agy CLI installed on this machine; skip disconnected-state test")
	}
	InvalidateAgyCache()
	m := ModelConfig{ID: "antigravity-main", Platform: "Gemini Antigravity", SourceMode: SourceModeAuto, ManualWeeklyPct: 47, ManualFiveHourPct: 10}
	snap := FetchModelQuota(m, time.Now())
	if snap.Synced || snap.ActiveSource != "unconnected" {
		t.Fatalf("expected unconnected snapshot without agy CLI, got %+v", snap)
	}
}

func TestAgyBucketRemainingAndResetMatchesUI(t *testing.T) {
	// 模拟 Antigravity 界面：Weekly 41% / 5d 23h，5 Hours 6% / 2h 50m
	now := time.Date(2026, 12, 14, 9, 19, 0, 0, time.UTC)
	wReset := now.Add(5*24*time.Hour + 23*time.Hour + 30*time.Second).Format(time.RFC3339)
	fReset := now.Add(2*time.Hour + 50*time.Minute + 30*time.Second).Format(time.RFC3339)
	raw := []byte(`{"command":{"data":{"groups":[{"id":"gemini","displayName":"Gemini Models","buckets":[
		{"id":"weekly","remainingFraction":0.41,"resetTime":"` + wReset + `"},
		{"id":"five_hour","remainingFraction":0.06,"resetTime":"` + fReset + `"}]}]}}}`)
	groups, ok := ParseAgyUsageJSON(raw)
	if !ok {
		t.Fatalf("parse failed")
	}
	g := selectAgyGroupForModel(groups, "antigravity-main")
	var wPct, fPct float64
	var wRem, fRem time.Duration
	for _, b := range g.Buckets {
		rt, _ := time.Parse(time.RFC3339, b.resetTimeStr())
		if b.isFiveHour() {
			fPct, fRem = b.remainingPct(), rt.Sub(now)
		} else if b.isWeekly() {
			wPct, wRem = b.remainingPct(), rt.Sub(now)
		}
	}
	if wPct != 41 || fPct != 6 {
		t.Fatalf("pct mismatch: weekly=%v five=%v", wPct, fPct)
	}
	if got := FormatRefreshSentence(LangEnUS, wRem); got != "it will fully refresh in 5 days, 23 hours." {
		t.Fatalf("weekly sentence mismatch: %q", got)
	}
	if got := FormatRefreshSentence(LangEnUS, fRem); got != "it will fully refresh in 2 hours, 50 minutes." {
		t.Fatalf("5h sentence mismatch: %q", got)
	}
}

func TestConfigYAMLRoundTrip(t *testing.T) {
	orig := DefaultConfig(LangZhCN)
	orig.TaskbarLineGapPx = 3
	orig.OnboardingCompleted = true
	orig.RefreshIntervalSec = 45
	orig.Models[1].Enabled = true

	data := MarshalConfigYAML(orig)
	var parsed AppConfig
	if err := UnmarshalConfigYAML(data, &parsed); err != nil {
		t.Fatalf("UnmarshalConfigYAML failed: %v", err)
	}
	if parsed.Language != LangZhCN || parsed.TaskbarLineGapPx != 3 || !parsed.OnboardingCompleted || parsed.RefreshIntervalSec != 45 {
		t.Fatalf("round-trip mismatch: %+v", parsed)
	}
	if len(parsed.Models) != len(orig.Models) || !parsed.Models[1].Enabled {
		t.Fatalf("models round-trip mismatch: %+v", parsed.Models)
	}
}

func TestCompareSemver(t *testing.T) {
	if compareSemver("0.3", "0.2") <= 0 {
		t.Fatalf("expected 0.3 > 0.2")
	}
	if compareSemver("0.2", "0.2") != 0 {
		t.Fatalf("expected 0.2 == 0.2")
	}
}
