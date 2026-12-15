//go:build windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/biner6-coder/AI-Models-Usage-Monitor/internal/core"
	"github.com/biner6-coder/AI-Models-Usage-Monitor/internal/winui"
)

func main() {
	silent := false
	for _, arg := range os.Args[1:] {
		u := strings.ToUpper(strings.TrimSpace(arg))
		if u == "/S" || u == "/SILENT" || u == "/VERYSILENT" {
			silent = true
		}
	}

	cfgStore := core.NewConfigStore(core.LangEnUS)
	lang := cfgStore.Get().Language
	txt := core.T(lang)

	if !silent {
		ans := winui.ShowMessageBox(0, txt.UninstallConfirm, txt.UninstallTitle, winui.MB_YESNO|winui.MB_ICONQUESTION)
		if ans != winui.IDYES {
			return
		}
	}

	removeUserData := false
	if !silent {
		ansData := winui.ShowMessageBox(0, txt.UninstallKeepData, txt.UninstallTitle, winui.MB_YESNO|winui.MB_ICONQUESTION)
		removeUserData = (ansData == winui.IDYES)
	}

	// 1. Stop running app instance
	winui.StopRunningMonitorInstance()
	time.Sleep(350 * time.Millisecond)

	// 2. Remove shortcuts
	if desk := winui.GetSpecialFolderPath(winui.CSIDL_DESKTOPDIRECTORY); desk != "" {
		_ = os.Remove(filepath.Join(desk, "AI Models Usage Monitor.lnk"))
	}
	if progs := winui.GetSpecialFolderPath(winui.CSIDL_PROGRAMS); progs != "" {
		_ = os.RemoveAll(filepath.Join(progs, "AI Models Usage Monitor"))
	}

	// 3. Remove autostart & Control Panel Uninstall registry entries
	winui.SetAutoStartRegistry(false, "")
	winui.RemoveUninstallEntry()

	// 4. Remove %LOCALAPPDATA%\AIModelsUsageMonitor if user opted in
	if removeUserData {
		_ = os.RemoveAll(core.AppDataDir())
	}

	// 5. Remove main executable, optional config.yaml & schedule self-cleanup of unins000.exe + install directory
	selfExe, err := os.Executable()
	if err == nil {
		installDir := filepath.Dir(selfExe)
		_ = os.Remove(filepath.Join(installDir, "AIModelsUsageMonitor.exe"))
		if removeUserData {
			_ = os.Remove(filepath.Join(installDir, "config.yaml"))
		}

		cmdLine := `ping 127.0.0.1 -n 2 > nul & del /f /q "` + selfExe + `" & rmdir "` + installDir + `"`
		cmd := exec.Command("cmd.exe", "/C", cmdLine)
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		_ = cmd.Start()
	}

	if !silent {
		winui.ShowMessageBox(0, txt.UninstallDone, txt.UninstallTitle, winui.MB_OK|winui.MB_ICONINFO)
	}
}
