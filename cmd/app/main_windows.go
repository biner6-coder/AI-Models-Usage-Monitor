//go:build windows

package main

import (
	"os"
	"runtime"

	"github.com/biner6-coder/AI-Models-Usage-Monitor/internal/core"
	"github.com/biner6-coder/AI-Models-Usage-Monitor/internal/winui"
)

func main() {
	runtime.LockOSThread()

	for _, arg := range os.Args[1:] {
		if arg == "--self-test" {
			svc := core.NewMonitorService(core.LangEnUS)
			if len(svc.ActiveSnapshots()) == 0 {
				os.Exit(1)
			}
			os.Exit(0)
		}
	}

	_, ok := winui.AcquireSingleInstanceMutex(`Local\AIModelsUsageMonitor_SingleInstance_v1`)
	if !ok {
		return
	}

	// Default language is English (en-US) unless overridden in saved config.json
	svc := core.NewMonitorService(core.LangEnUS)
	_ = winui.RunApp(svc)
}
