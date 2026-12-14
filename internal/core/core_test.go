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
		if txt.AppName == "" || txt.SetupBtnInstall == "" || txt.HistoryTitle == "" {
			t.Fatalf("missing translations for %s", opt.Code)
		}
		if s := FormatRefreshSentence(opt.Code, dur); s == "" {
			t.Fatalf("empty refresh sentence for %s", opt.Code)
		}
	}
}

func TestModelOrderingAndFetch(t *testing.T) {
	cfg := DefaultConfig(LangZhCN)
	if len(cfg.Models) < 2 {
		t.Fatalf("expected at least 2 models")
	}
	now := time.Now()
	snap := FetchModelQuota(cfg.Models[0], now)
	if snap.WeeklyPct != 68 || snap.FiveHourPct != 82 {
		t.Fatalf("unexpected initial quota: %+v", snap)
	}
	if snap.WeeklyRemaining <= 0 || snap.FiveHourRemaining <= 0 {
		t.Fatalf("expected positive remaining countdown")
	}
}
