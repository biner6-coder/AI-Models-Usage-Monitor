//go:build windows

package main

import (
	_ "embed"
	"os"
	"runtime"

	"github.com/biner6-coder/AI-Models-Usage-Monitor/internal/winui"
)

//go:embed payload/AIModelsUsageMonitor.exe.gz
var embeddedAppGz []byte

//go:embed payload/unins000.exe.gz
var embeddedUninsGz []byte

func main() {
	runtime.LockOSThread()
	code := winui.RunInstaller(winui.InstallerOptions{
		AppExeGzip:   embeddedAppGz,
		UninsExeGzip: embeddedUninsGz,
	})
	os.Exit(code)
}
