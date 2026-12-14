//go:build windows

package winui

import (
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"github.com/biner6-coder/AI-Models-Usage-Monitor/assets"
	"github.com/biner6-coder/AI-Models-Usage-Monitor/internal/core"
)

type InstallerOptions struct {
	AppExeGzip   []byte
	UninsExeGzip []byte
}

type installerWindow struct {
	opts         InstallerOptions
	hwnd         uintptr
	hInst        uintptr
	iconApp      uintptr
	logoLight    *GdipBitmap
	logoDark     *GdipBitmap
	lang         string
	installDir   string
	optDesktop   bool
	optStartMenu bool
	optLaunchNow bool
	installing   bool
	zones        []HitZone
	hoverID      string
}

var globalInstaller *installerWindow

func DefaultInstallDir() string {
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		return filepath.Join(local, "Programs", "AI Models Usage Monitor")
	}
	return `C:\AI Models Usage Monitor`
}

func gunzipBytes(gz []byte) ([]byte, error) {
	r, err := gzip.NewReader(bytes.NewReader(gz))
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return io.ReadAll(r)
}

func PerformInstallation(opts InstallerOptions, installDir, lang string, createDesktop, createStartMenu, launchNow bool) error {
	StopRunningMonitorInstance()

	if err := os.MkdirAll(installDir, 0755); err != nil {
		return err
	}

	appBytes, err := gunzipBytes(opts.AppExeGzip)
	if err != nil {
		return err
	}
	uninsBytes, err := gunzipBytes(opts.UninsExeGzip)
	if err != nil {
		return err
	}

	mainExe := filepath.Join(installDir, "AIModelsUsageMonitor.exe")
	uninsExe := filepath.Join(installDir, "unins000.exe")

	if err := os.WriteFile(mainExe, appBytes, 0755); err != nil {
		return err
	}
	if err := os.WriteFile(uninsExe, uninsBytes, 0755); err != nil {
		return err
	}

	// Seed selected language into %LOCALAPPDATA%\AIModelsUsageMonitor\config.json
	cfgStore := core.NewConfigStore(lang)
	_ = cfgStore.Update(func(c *core.AppConfig) {
		c.Language = core.NormalizeLang(lang)
	})

	txt := core.T(lang)
	if createDesktop {
		if desk := GetSpecialFolderPath(CSIDL_DESKTOPDIRECTORY); desk != "" {
			_ = CreateShortcutLNK(
				filepath.Join(desk, "AI Models Usage Monitor.lnk"),
				mainExe,
				installDir,
				txt.AppDesc,
				mainExe,
			)
		}
	}

	if createStartMenu {
		if progs := GetSpecialFolderPath(CSIDL_PROGRAMS); progs != "" {
			grp := filepath.Join(progs, "AI Models Usage Monitor")
			_ = os.MkdirAll(grp, 0755)
			_ = CreateShortcutLNK(
				filepath.Join(grp, "AI Models Usage Monitor.lnk"),
				mainExe,
				installDir,
				txt.AppDesc,
				mainExe,
			)
			_ = CreateShortcutLNK(
				filepath.Join(grp, "Uninstall AI Models Usage Monitor.lnk"),
				uninsExe,
				installDir,
				txt.UninstallTitle,
				uninsExe,
			)
		}
	}

	estKB := uint32((len(appBytes) + len(uninsBytes)) / 1024)
	if err := RegisterUninstallEntry(installDir, mainExe, uninsExe, estKB); err != nil {
		return err
	}

	if launchNow {
		cmd := exec.Command(mainExe)
		cmd.Dir = installDir
		_ = cmd.Start()
	}
	return nil
}

func RunInstaller(opts InstallerOptions) int {
	silent := false
	customDir := ""
	lang := DetectWindowsLanguage()

	for _, arg := range os.Args[1:] {
		u := strings.ToUpper(strings.TrimSpace(arg))
		if u == "/S" || u == "/SILENT" || u == "/VERYSILENT" {
			silent = true
		} else if strings.HasPrefix(u, "/DIR=") {
			customDir = strings.Trim(arg[5:], `"`)
		} else if strings.HasPrefix(u, "/LANG=") {
			lang = core.NormalizeLang(strings.Trim(arg[6:], `"`))
		}
	}

	installDir := DefaultInstallDir()
	if customDir != "" {
		installDir = customDir
	}

	if silent {
		if err := PerformInstallation(opts, installDir, lang, true, true, false); err != nil {
			return 1
		}
		return 0
	}

	InitGDIPlus()
	defer ShutdownGDIPlus()

	hInst, _, _ := procGetModuleHandleW.Call(0)
	iw := &installerWindow{
		opts:         opts,
		hInst:        hInst,
		iconApp:      CreateHIconFromICO(assets.AppICO, 32),
		logoLight:    LoadPNGToGdipBitmap(assets.Logo128PNG),
		logoDark:     LoadPNGToGdipBitmap(assets.LogoDark128PNG),
		lang:         lang,
		installDir:   installDir,
		optDesktop:   true,
		optStartMenu: true,
		optLaunchNow: true,
	}
	globalInstaller = iw

	cls := u16("AIModelsUsageMonitor_SetupWizard")
	arrow, _, _ := procLoadCursorW.Call(0, IDC_ARROW)
	wc := WNDCLASSEXW{
		CbSize:        uint32(unsafe.Sizeof(WNDCLASSEXW{})),
		LpfnWndProc:   syscall.NewCallback(installerWndProc),
		HInstance:     hInst,
		HIcon:         iw.iconApp,
		HCursor:       arrow,
		LpszClassName: cls,
		HIconSm:       iw.iconApp,
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	scale := float32(GetWindowDPI(0)) / 96.0
	winW := int32(600 * scale)
	winH := int32(475 * scale)

	txt := core.T(iw.lang)
	hwnd, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(cls)),
		uintptr(unsafe.Pointer(u16(txt.SetupTitle))),
		WS_OVERLAPPED|WS_CAPTION|WS_SYSMENU|WS_MINIMIZEBOX,
		260, 180, uintptr(winW), uintptr(winH),
		0, 0, hInst, 0,
	)
	if hwnd == 0 {
		return 1
	}
	iw.hwnd = hwnd
	ApplyWin11WindowAttributes(hwnd, !IsAppsLightTheme(), true)
	procShowWindow.Call(hwnd, SW_SHOWNORMAL)
	procUpdateWindow.Call(hwnd)

	var msg MSG
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
	return 0
}

func installerWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	iw := globalInstaller
	if iw == nil {
		r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
		return r
	}

	switch msg {
	case WM_ERASEBKGND:
		return 1
	case WM_MOUSEMOVE:
		mx := float32(int16(lParam & 0xFFFF))
		my := float32(int16((lParam >> 16) & 0xFFFF))
		nh := ""
		for _, z := range iw.zones {
			if z.Contains(mx, my) {
				nh = z.ID
				break
			}
		}
		if nh != "" {
			hand, _, _ := procLoadCursorW.Call(0, IDC_HAND)
			procSetCursor.Call(hand)
		}
		if nh != iw.hoverID {
			iw.hoverID = nh
			procInvalidateRect.Call(hwnd, 0, 0)
		}
		return 0
	case WM_LBUTTONUP:
		if iw.installing {
			return 0
		}
		mx := float32(int16(lParam & 0xFFFF))
		my := float32(int16((lParam >> 16) & 0xFFFF))
		for _, z := range iw.zones {
			if z.Contains(mx, my) && z.OnClick != nil {
				z.OnClick()
				break
			}
		}
		return 0
	case WM_PAINT:
		var ps PAINTSTRUCT
		hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		iw.paint(hdc)
		procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0
	case WM_DESTROY:
		procPostQuitMessage.Call(0)
		return 0
	}

	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}

func (iw *installerWindow) paint(hdc uintptr) {
	var rc RECT
	procGetClientRect.Call(iw.hwnd, uintptr(unsafe.Pointer(&rc)))
	w := rc.Right - rc.Left
	h := rc.Bottom - rc.Top
	if w <= 0 || h <= 0 {
		return
	}

	surf := NewMemorySurface(w, h)
	defer surf.Destroy()

	dark := !IsAppsLightTheme()
	pal := GetPalette(dark)
	txt := core.T(iw.lang)
	scale := float32(GetWindowDPI(iw.hwnd)) / 96.0

	cv := NewCanvas(surf.HDC, false)
	cv.Clear(pal.BgWindow)
	iw.zones = iw.zones[:0]

	pad := 24 * scale
	cw := float32(w) - pad*2

	// Header Card
	cv.FillRect(0, 0, float32(w), 84*scale, pal.BgCard)
	cv.DrawLine(0, 84*scale, float32(w), 84*scale, 1, pal.Border)

	logo := iw.logoLight
	if dark {
		logo = iw.logoDark
	}
	cv.DrawBitmap(logo, pad, 18*scale, 48*scale, 48*scale)
	cv.DrawText("AI Models Usage Monitor v0.1", RectF{X: pad + 62*scale, Y: 18 * scale, Width: cw - 62*scale, Height: 26 * scale}, 16.5*scale, true, pal.TextPrimary, 0, 1, true)
	cv.DrawText(txt.SetupSubtitle, RectF{X: pad + 62*scale, Y: 44 * scale, Width: cw - 62*scale, Height: 22 * scale}, 11.5*scale, false, pal.TextMuted, 0, 1, true)

	cy := 100 * scale

	// 1. 5-Language Selection Bar
	cv.DrawText(txt.SetupLangLabel, RectF{X: pad, Y: cy, Width: cw, Height: 20 * scale}, 12*scale, true, pal.TextPrimary, 0, 1, true)
	cy += 24 * scale

	lx := pad
	for _, opt := range core.SupportedLanguages {
		code := opt.Code
		lw := cv.MeasureTextWidth(opt.Label, 11.5*scale, true) + 22*scale
		r := RectF{X: lx, Y: cy, Width: lw, Height: 29 * scale}
		active := iw.lang == code
		bg := pal.BgCard
		fg := pal.TextPrimary
		if active {
			bg = pal.Accent
			fg = RGB(255, 255, 255)
		} else if iw.hoverID == "ilang_"+code {
			bg = pal.BgCardHover
		}
		cv.FillRoundRect(r.X, r.Y, r.Width, r.Height, 6*scale, bg)
		if !active {
			cv.StrokeRoundRect(r.X, r.Y, r.Width, r.Height, 6*scale, 1, pal.Border)
		}
		cv.DrawText(opt.Label, r, 11.5*scale, true, fg, 1, 1, true)
		iw.zones = append(iw.zones, HitZone{
			ID:     "ilang_" + code,
			Bounds: r,
			OnClick: func() {
				iw.lang = code
				procSetWindowTextW.Call(iw.hwnd, uintptr(unsafe.Pointer(u16(core.T(code).SetupTitle))))
				procInvalidateRect.Call(iw.hwnd, 0, 0)
			},
		})
		lx += lw + 7*scale
	}
	cy += 42 * scale

	// 2. Destination Directory Picker
	cv.DrawText(txt.SetupDirLabel, RectF{X: pad, Y: cy, Width: cw, Height: 20 * scale}, 12*scale, true, pal.TextPrimary, 0, 1, true)
	cy += 24 * scale

	browseW := 96 * scale
	dirBoxW := cw - browseW - 10*scale
	dirR := RectF{X: pad, Y: cy, Width: dirBoxW, Height: 34 * scale}
	cv.FillRoundRect(dirR.X, dirR.Y, dirR.Width, dirR.Height, 6*scale, pal.BgInput)
	cv.StrokeRoundRect(dirR.X, dirR.Y, dirR.Width, dirR.Height, 6*scale, 1, pal.Border)
	cv.DrawText(iw.installDir, RectF{X: dirR.X + 10*scale, Y: dirR.Y, Width: dirR.Width - 20*scale, Height: dirR.Height}, 11.5*scale, false, pal.TextPrimary, 0, 1, true)

	brR := RectF{X: pad + dirBoxW + 10*scale, Y: cy, Width: browseW, Height: 34 * scale}
	brBg := pal.BgCard
	if iw.hoverID == "btn_browse" {
		brBg = pal.BgCardHover
	}
	cv.FillRoundRect(brR.X, brR.Y, brR.Width, brR.Height, 6*scale, brBg)
	cv.StrokeRoundRect(brR.X, brR.Y, brR.Width, brR.Height, 6*scale, 1, pal.Border)
	cv.DrawText(txt.SetupBrowseBtn, brR, 12*scale, false, pal.TextPrimary, 1, 1, true)
	iw.zones = append(iw.zones, HitZone{
		ID:     "btn_browse",
		Bounds: brR,
		OnClick: func() {
			chosen := BrowseForFolder(iw.hwnd, txt.SetupDirLabel)
			if chosen != "" {
				if !strings.EqualFold(filepath.Base(chosen), "AI Models Usage Monitor") {
					chosen = filepath.Join(chosen, "AI Models Usage Monitor")
				}
				iw.installDir = chosen
				procInvalidateRect.Call(iw.hwnd, 0, 0)
			}
		},
	})
	cy += 48 * scale

	// 3. Shortcut & Launch Checkboxes
	drawChk := func(id, label string, val bool, toggle func()) {
		rowH := 30 * scale
		r := RectF{X: pad, Y: cy, Width: cw, Height: rowH}
		bsz := 18 * scale
		by := cy + (rowH-bsz)/2
		if val {
			cv.FillRoundRect(pad, by, bsz, bsz, 4*scale, pal.Accent)
			cv.DrawText("✓", RectF{X: pad, Y: by - 1*scale, Width: bsz, Height: bsz}, 12.5*scale, true, RGB(255, 255, 255), 1, 1, true)
		} else {
			cv.FillRoundRect(pad, by, bsz, bsz, 4*scale, pal.BgInput)
			cv.StrokeRoundRect(pad, by, bsz, bsz, 4*scale, 1.2, pal.Border)
		}
		cv.DrawText(label, RectF{X: pad + bsz + 10*scale, Y: cy, Width: cw - bsz - 12*scale, Height: rowH}, 12*scale, false, pal.TextPrimary, 0, 1, true)
		iw.zones = append(iw.zones, HitZone{ID: id, Bounds: r, OnClick: toggle})
		cy += rowH + 4*scale
	}

	drawChk("chk_desk", txt.SetupOptDesktop, iw.optDesktop, func() {
		iw.optDesktop = !iw.optDesktop
		procInvalidateRect.Call(iw.hwnd, 0, 0)
	})
	drawChk("chk_start", txt.SetupOptStartMenu, iw.optStartMenu, func() {
		iw.optStartMenu = !iw.optStartMenu
		procInvalidateRect.Call(iw.hwnd, 0, 0)
	})
	drawChk("chk_launch", txt.SetupOptLaunchNow, iw.optLaunchNow, func() {
		iw.optLaunchNow = !iw.optLaunchNow
		procInvalidateRect.Call(iw.hwnd, 0, 0)
	})

	// Bottom Footer
	botY := float32(h) - 58*scale
	cv.DrawLine(0, botY, float32(w), botY, 1, pal.Border)

	if iw.installing {
		cv.DrawText(txt.SetupInstalling, RectF{X: pad, Y: botY + 12*scale, Width: cw, Height: 34 * scale}, 12.5*scale, true, pal.Accent, 0, 1, true)
	} else {
		instR := RectF{X: float32(w) - pad - 134*scale, Y: botY + 12*scale, Width: 134 * scale, Height: 34 * scale}
		instBg := pal.Accent
		if iw.hoverID == "btn_install" {
			instBg = pal.AccentHover
		}
		cv.FillRoundRect(instR.X, instR.Y, instR.Width, instR.Height, 6*scale, instBg)
		cv.DrawText(txt.SetupBtnInstall, instR, 12.5*scale, true, RGB(255, 255, 255), 1, 1, true)
		iw.zones = append(iw.zones, HitZone{
			ID:     "btn_install",
			Bounds: instR,
			OnClick: func() {
				iw.installing = true
				procInvalidateRect.Call(iw.hwnd, 0, 0)
				procUpdateWindow.Call(iw.hwnd)

				err := PerformInstallation(iw.opts, iw.installDir, iw.lang, iw.optDesktop, iw.optStartMenu, iw.optLaunchNow)
				iw.installing = false
				if err != nil {
					ShowMessageBox(iw.hwnd, err.Error(), txt.SetupTitle, MB_OK)
					procInvalidateRect.Call(iw.hwnd, 0, 0)
					return
				}
				ShowMessageBox(iw.hwnd, txt.SetupSuccessMsg, txt.SetupSuccessTitle, MB_OK|MB_ICONINFO)
				procDestroyWindow.Call(iw.hwnd)
			},
		})

		canR := RectF{X: instR.X - 106*scale, Y: botY + 12*scale, Width: 96 * scale, Height: 34 * scale}
		canBg := pal.BgCard
		if iw.hoverID == "btn_cancel" {
			canBg = pal.BgCardHover
		}
		cv.FillRoundRect(canR.X, canR.Y, canR.Width, canR.Height, 6*scale, canBg)
		cv.StrokeRoundRect(canR.X, canR.Y, canR.Width, canR.Height, 6*scale, 1, pal.Border)
		cv.DrawText(txt.SetupBtnCancel, canR, 12*scale, false, pal.TextPrimary, 1, 1, true)
		iw.zones = append(iw.zones, HitZone{
			ID:     "btn_cancel",
			Bounds: canR,
			OnClick: func() {
				procDestroyWindow.Call(iw.hwnd)
			},
		})
	}

	cv.Close()
	BitBltSurface(hdc, surf)
}
