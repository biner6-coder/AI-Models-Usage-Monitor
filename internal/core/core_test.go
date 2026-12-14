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
	if len(groups[0].Buckets) != 2 || groups[0].Buckets[0].RemainingFraction != 0.72 {
		t.Fatalf("unexpected buckets: %+v", groups[0].Buckets)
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
