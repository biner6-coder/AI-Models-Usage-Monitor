//go:build darwin

package main

import (
	"fmt"
	"time"

	"github.com/biner6-coder/AI-Models-Usage-Monitor/internal/core"
)

// macOS arm64 foundation entrypoint (v0.2 Menu Bar shell target)
func main() {
	svc := core.NewMonitorService(core.LangEnUS)
	for _, s := range svc.ActiveSnapshots() {
		fmt.Printf("[%s] Weekly %.0f%% | 5 Hours %.0f%% (%s)\n",
			s.DisplayName,
			s.WeeklyPct,
			s.FiveHourPct,
			core.FormatRefreshSentence(core.LangEnUS, time.Duration(s.WeeklyRemaining)),
		)
	}
}
