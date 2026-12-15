//go:build windows

package winui

import (
	"bytes"
	"compress/gzip"
	"fmt"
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
	optAutoStart bool
	optLaunchNow bool
	installing   bool
	langDDOpen   bool
	ddZones      []HitZone
	zones        []HitZone
	hoverID      string
}

var globalInstaller *installerWindow

func DefaultInstallDir() string {
	// Detect previous installation location from Windows Uninstall registry first!
	if prev := ReadPreviousInstallDir(); prev != "" {
		return prev
	}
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

func PerformInstallation(opts InstallerOptions, installDir, lang string, createDesktop, createStartMenu, autoStart, launchNow bool) error {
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

	// Generate external config.yaml inside installDir (when writable & not Program Files) or AppData
	cfgPath := filepath.Join(installDir, "config.yaml")
	if strings.Contains(strings.ToLower(installDir), `\program files`) {
		cfgPath = filepath.Join(core.AppDataDir(), "config.yaml")
	}
	cfgStore := core.NewConfigStoreAt(cfgPath, lang)
	_ = cfgStore.Update(func(c *core.AppConfig) {
		c.Language = core.NormalizeLang(lang)
		c.AutoStart = autoStart
	})

	SetAutoStartRegistry(autoStart, mainExe)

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
	// Default language is English (en-US) per v0.2 specification
	lang := core.LangEnUS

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
		if err := PerformInstallation(opts, installDir, lang, true, true, false, false); err != nil {
			return 1
		}
		return 0
	}

	InitGDIPlus()
	defer ShutdownGDIPlus()

	hInst, _, _ := procGetModuleHandleW.Call(0)
	iconBytes := assets.AppDarkICO
	if IsSystemTaskbarLight() {
		iconBytes = assets.AppLightICO
	}
	iw := &installerWindow{
		opts:         opts,
		hInst:        hInst,
		iconApp:      CreateHIconFromICO(iconBytes, 32),
		logoLight:    LoadPNGToGdipBitmap(assets.Logo128PNG),
		logoDark:     LoadPNGToGdipBitmap(assets.LogoDark128PNG),
		lang:         lang,
		installDir:   installDir,
		optDesktop:   true,
		optStartMenu: true,
		optAutoStart: true,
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
	winH := int32(500 * scale)

	txt := core.T(iw.lang)
	hwnd, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(cls)),
		uintptr(unsafe.Pointer(u16(txt.SetupTitle))),
		WS_OVERLAPPED|WS_CAPTION|WS_SYSMENU|WS_MINIMIZEBOX,
		260, 170, uintptr(winW), uintptr(winH),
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
		for _, z := range iw.ddZones {
			if z.Contains(mx, my) {
				nh = z.ID
				break
			}
		}
		if nh == "" && !iw.langDDOpen {
			for _, z := range iw.zones {
				if z.Contains(mx, my) {
					nh = z.ID
					break
				}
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
		if iw.langDDOpen {
			for _, z := range iw.ddZones {
				if z.Contains(mx, my) && z.OnClick != nil {
					z.OnClick()
					return 0
				}
			}
			iw.langDDOpen = false
			procInvalidateRect.Call(hwnd, 0, 0)
			return 0
		}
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
	iw.ddZones = iw.ddZones[:0]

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
	cv.DrawText("AI Models Usage Monitor v"+core.AppVersion, RectF{X: pad + 62*scale, Y: 18 * scale, Width: cw - 62*scale, Height: 26 * scale}, 16.5*scale, true, pal.TextPrimary, 0, 1, true)
	cv.DrawText(txt.SetupSubtitle, RectF{X: pad + 62*scale, Y: 44 * scale, Width: cw - 62*scale, Height: 22 * scale}, 11.5*scale, false, pal.TextMuted, 0, 1, true)

	cy := 98 * scale

	// 1. Language Dropdown Selector (Default English, compact dropdown menu — never tiled!)
	cv.DrawText(txt.SetupLangLabel, RectF{X: pad, Y: cy, Width: 220 * scale, Height: 32 * scale}, 12.5*scale, true, pal.TextPrimary, 0, 1, true)

	curLangLabel := "English"
	for _, opt := range core.SupportedLanguages {
		if opt.Code == iw.lang {
			curLangLabel = opt.Label
			break
		}
	}
	ddBox := RectF{X: pad + cw - 220*scale, Y: cy, Width: 220 * scale, Height: 32 * scale}
	ddBg := pal.BgInput
	if iw.hoverID == "dd_setup_lang" {
		ddBg = pal.BgCardHover
	}
	cv.FillRoundRect(ddBox.X, ddBox.Y, ddBox.Width, ddBox.Height, 6*scale, ddBg)
	ddBorder := pal.Border
	if iw.langDDOpen {
		ddBorder = pal.Accent
	}
	cv.StrokeRoundRect(ddBox.X, ddBox.Y, ddBox.Width, ddBox.Height, 6*scale, 1, ddBorder)
	cv.DrawText(curLangLabel, RectF{X: ddBox.X + 12*scale, Y: ddBox.Y, Width: ddBox.Width - 32*scale, Height: ddBox.Height}, 12*scale, false, pal.TextPrimary, 0, 1, true)
	cv.DrawText("▾", RectF{X: ddBox.X + ddBox.Width - 24*scale, Y: ddBox.Y, Width: 18 * scale, Height: ddBox.Height}, 12*scale, true, pal.TextMuted, 1, 1, true)

	iw.zones = append(iw.zones, HitZone{
		ID:     "dd_setup_lang",
		Bounds: ddBox,
		OnClick: func() {
			iw.langDDOpen = !iw.langDDOpen
			procInvalidateRect.Call(iw.hwnd, 0, 0)
		},
	})
	cy += 44 * scale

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
	cy += 46 * scale

	// 3. Installation Options Checkboxes (Desktop, Start Menu, AutoStart at Windows boot, Launch Now)
	drawChk := func(id, label string, val bool, toggle func()) {
		rowH := 29 * scale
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
	drawChk("chk_autostart", txt.SetupOptAutoStart, iw.optAutoStart, func() {
		iw.optAutoStart = !iw.optAutoStart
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

				err := PerformInstallation(iw.opts, iw.installDir, iw.lang, iw.optDesktop, iw.optStartMenu, iw.optAutoStart, iw.optLaunchNow)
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

	// Render Language Dropdown Overlay on top when opened
	if iw.langDDOpen {
		itemH := 30 * scale
		menuH := float32(len(core.SupportedLanguages))*itemH + 8*scale
		menuX := ddBox.X
		menuY := ddBox.Y + ddBox.Height + 3*scale
		menuW := ddBox.Width

		cv.FillRoundRect(menuX+2*scale, menuY+3*scale, menuW, menuH, 7*scale, NewARGB(70, 0, 0, 0))
		cv.FillRoundRect(menuX, menuY, menuW, menuH, 7*scale, pal.BgCard)
		cv.StrokeRoundRect(menuX, menuY, menuW, menuH, 7*scale, 1, pal.Accent)

		iy := menuY + 4*scale
		for i, opt := range core.SupportedLanguages {
			code := opt.Code
			itemID := fmt.Sprintf("setup_dd_%d", i)
			ir := RectF{X: menuX + 4*scale, Y: iy, Width: menuW - 8*scale, Height: itemH}
			isSel := code == iw.lang
			if iw.hoverID == itemID {
				cv.FillRoundRect(ir.X, ir.Y, ir.Width, ir.Height, 5*scale, pal.BgCardHover)
			} else if isSel {
				cv.FillRoundRect(ir.X, ir.Y, ir.Width, ir.Height, 5*scale, NewARGB(38, 22, 185, 121))
			}
			fg := pal.TextPrimary
			prefix := "   "
			if isSel {
				fg = pal.Accent
				prefix = "✓ "
			}
			cv.DrawText(prefix+opt.Label, RectF{X: ir.X + 6*scale, Y: ir.Y, Width: ir.Width - 12*scale, Height: ir.Height}, 12*scale, isSel, fg, 0, 1, true)
			iw.ddZones = append(iw.ddZones, HitZone{
				ID:     itemID,
				Bounds: ir,
				OnClick: func() {
					iw.lang = code
					iw.langDDOpen = false
					procSetWindowTextW.Call(iw.hwnd, uintptr(unsafe.Pointer(u16(core.T(code).SetupTitle))))
					procInvalidateRect.Call(iw.hwnd, 0, 0)
				},
			})
			iy += itemH
		}
	}

	cv.Close()
	BitBltSurface(hdc, surf)
}
