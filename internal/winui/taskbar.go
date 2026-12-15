//go:build windows

package winui

import (
	"fmt"
	"math"
	"strings"
	"syscall"
	"unsafe"

	"github.com/biner6-coder/AI-Models-Usage-Monitor/assets"
	"github.com/biner6-coder/AI-Models-Usage-Monitor/internal/core"
)

const (
	cmdMenuRefresh         = 2001
	cmdMenuToggleTaskbar   = 2002
	cmdMenuToggleCountdown = 2003
	cmdMenuHistory         = 2004
	cmdMenuSettings        = 2005
	cmdMenuAbout           = 2006
	cmdMenuExit            = 2007

	timerTaskbarWatch = 101
	timerQuotaPoll    = 102
)

type AppController struct {
	Service     *core.MonitorService
	HInstance   uintptr
	TaskbarHwnd uintptr
	TooltipHwnd uintptr
	Flyout      *FlyoutWindow
	Settings    *SettingsWindow
	History     *HistoryWindow
	Wizard      *OnboardingWindow

	iconAppDarkBig    uintptr
	iconAppDarkSmall  uintptr
	iconAppLightBig   uintptr
	iconAppLightSmall uintptr
	iconTrayLight     uintptr
	iconTrayDark      uintptr
	logoLightBmp      *GdipBitmap
	logoDarkBmp       *GdipBitmap

	trayAdded        bool
	lastTaskbarLight bool
	isHovering       bool
	msgTaskbarCreate uint32
	curPollSec       int
	curRect          RECT
}

var globalApp *AppController

// Package-level single-allocation EnumWindows callback to prevent Go's 2000-slot Win32 callback table exhaustion crash!
type adjacentScanState struct {
	app        *AppController
	trayRect   RECT
	bestLeft   int32
	found      bool
}

var (
	adjScanState         adjacentScanState
	enumAdjacentCallback = syscall.NewCallback(enumAdjacentWndProc)
)

func enumAdjacentWndProc(hwnd uintptr, lParam uintptr) uintptr {
	st := &adjScanState
	a := st.app
	if a == nil || hwnd == 0 || hwnd == a.TaskbarHwnd || hwnd == a.TooltipHwnd {
		return 1
	}
	vis, _, _ := procIsWindowVisible.Call(hwnd)
	if vis == 0 {
		return 1
	}
	var rc RECT
	procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
	w := rc.Right - rc.Left
	h := rc.Bottom - rc.Top
	trayH := st.trayRect.Bottom - st.trayRect.Top
	if w <= 15 || w > 900 || h <= 10 || h > trayH+16 {
		return 1
	}
	overlapTop := rc.Top
	if st.trayRect.Top > overlapTop {
		overlapTop = st.trayRect.Top
	}
	overlapBot := rc.Bottom
	if st.trayRect.Bottom < overlapBot {
		overlapBot = st.trayRect.Bottom
	}
	if overlapBot-overlapTop < trayH/2 {
		return 1
	}

	cls := strings.ToLower(WindowClassName(hwnd))
	title := strings.ToLower(WindowTitle(hwnd))
	isNeighbor := strings.Contains(cls, "trafficmonitor") || strings.Contains(title, "trafficmonitor")
	if !isNeighbor {
		exe := ProcessExeBaseName(hwnd)
		isNeighbor = strings.Contains(exe, "trafficmonitor")
	}
	if isNeighbor && rc.Left > st.trayRect.Left+80 && rc.Left <= st.bestLeft+8 {
		if rc.Left < st.bestLeft {
			st.bestLeft = rc.Left
		}
		st.found = true
	}
	return 1
}

func (a *AppController) CurrentAppIconBig() uintptr {
	if IsSystemTaskbarLight() {
		if a.iconAppLightBig != 0 {
			return a.iconAppLightBig
		}
	}
	if a.iconAppDarkBig != 0 {
		return a.iconAppDarkBig
	}
	return a.iconAppLightBig
}

func (a *AppController) CurrentAppIconSmall() uintptr {
	if IsSystemTaskbarLight() {
		if a.iconAppLightSmall != 0 {
			return a.iconAppLightSmall
		}
	}
	if a.iconAppDarkSmall != 0 {
		return a.iconAppDarkSmall
	}
	return a.iconAppLightSmall
}

func (a *AppController) ApplyWindowIcon(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
	if big := a.CurrentAppIconBig(); big != 0 {
		procSendMessageW.Call(hwnd, WM_SETICON, ICON_BIG, big)
	}
	if sm := a.CurrentAppIconSmall(); sm != 0 {
		procSendMessageW.Call(hwnd, WM_SETICON, ICON_SMALL, sm)
	}
}

func RunApp(service *core.MonitorService) error {
	InitGDIPlus()
	defer ShutdownGDIPlus()

	hInst, _, _ := procGetModuleHandleW.Call(0)
	dpi := GetWindowDPI(0)
	trayPx := int(math.Round(float64(dpi) / 96.0 * 16.0))
	if trayPx < 16 {
		trayPx = 16
	}
	if trayPx > 32 {
		trayPx = 32
	}
	bigPx := int(math.Round(float64(dpi) / 96.0 * 32.0))
	if bigPx < 32 {
		bigPx = 32
	}

	app := &AppController{
		Service:           service,
		HInstance:         hInst,
		iconAppDarkBig:    CreateHIconFromICO(assets.AppDarkICO, bigPx),
		iconAppDarkSmall:  CreateHIconFromICO(assets.AppDarkICO, trayPx),
		iconAppLightBig:   CreateHIconFromICO(assets.AppLightICO, bigPx),
		iconAppLightSmall: CreateHIconFromICO(assets.AppLightICO, trayPx),
		iconTrayLight:     CreateHIconFromICO(assets.TrayLightICO, trayPx),
		iconTrayDark:      CreateHIconFromICO(assets.TrayDarkICO, trayPx),
		logoLightBmp:      LoadPNGToGdipBitmap(assets.Logo128PNG),
		logoDarkBmp:       LoadPNGToGdipBitmap(assets.LogoDark128PNG),
	}
	globalApp = app

	msgID, _, _ := procRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(u16("TaskbarCreated"))))
	app.msgTaskbarCreate = uint32(msgID)

	if err := app.initTaskbarAndTooltipWindows(); err != nil {
		return err
	}

	app.Flyout = NewFlyoutWindow(app)
	app.Settings = NewSettingsWindow(app)
	app.History = NewHistoryWindow(app)
	app.Wizard = NewOnboardingWindow(app)

	app.addOrUpdateTrayIcon(true)
	defer app.removeTrayIcon()

	if exePath, err := osExecutablePath(); err == nil {
		SetAutoStartRegistry(service.Config.Get().AutoStart, exePath)
	}

	service.OnChange(func() {
		if app.TaskbarHwnd != 0 {
			procPostMessageW.Call(app.TaskbarHwnd, WM_REFRESH_UI, 0, 0)
		}
	})

	app.renderAndDockTaskbar()

	// Launch First-Run Onboarding Wizard automatically on first install/launch
	if !service.Config.Get().OnboardingCompleted && app.Wizard != nil {
		app.Wizard.Show()
	}

	procSetTimer.Call(app.TaskbarHwnd, timerTaskbarWatch, 450, 0)
	app.curPollSec = service.Config.Get().RefreshIntervalSec
	if app.curPollSec < 5 {
		app.curPollSec = 30
	}
	procSetTimer.Call(app.TaskbarHwnd, timerQuotaPoll, uintptr(app.curPollSec*1000), 0)

	var msg MSG
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
	return nil
}

func osExecutablePath() (string, error) {
	var buf [512]uint16
	procGetModuleFileName := kernel32.NewProc("GetModuleFileNameW")
	n, _, _ := procGetModuleFileName.Call(0, uintptr(unsafe.Pointer(&buf[0])), 512)
	if n == 0 {
		return "", fmt.Errorf("GetModuleFileNameW failed")
	}
	return syscall.UTF16ToString(buf[:n]), nil
}

func (a *AppController) initTaskbarAndTooltipWindows() error {
	clsName := u16("AIModelsUsageMonitor_TaskbarOverlay")
	cursor, _, _ := procLoadCursorW.Call(0, IDC_HAND)

	wc := WNDCLASSEXW{
		CbSize:        uint32(unsafe.Sizeof(WNDCLASSEXW{})),
		LpfnWndProc:   syscall.NewCallback(taskbarWndProc),
		HInstance:     a.HInstance,
		HIcon:         a.CurrentAppIconBig(),
		HCursor:       cursor,
		LpszClassName: clsName,
		HIconSm:       a.CurrentAppIconSmall(),
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	exStyle := uintptr(WS_EX_LAYERED | WS_EX_TOOLWINDOW | WS_EX_NOACTIVATE | WS_EX_TOPMOST)
	hwnd, _, _ := procCreateWindowExW.Call(
		exStyle,
		uintptr(unsafe.Pointer(clsName)),
		uintptr(unsafe.Pointer(u16("AI Models Usage Monitor"))),
		WS_POPUP,
		0, 0, 140, 40,
		0, 0, a.HInstance, 0,
	)
	if hwnd == 0 {
		return fmt.Errorf("failed to create taskbar overlay window")
	}
	a.TaskbarHwnd = hwnd

	tipCls := u16("AIModelsUsageMonitor_Tooltip")
	tipWc := WNDCLASSEXW{
		CbSize:        uint32(unsafe.Sizeof(WNDCLASSEXW{})),
		LpfnWndProc:   syscall.NewCallback(tooltipWndProc),
		HInstance:     a.HInstance,
		HCursor:       cursor,
		LpszClassName: tipCls,
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&tipWc)))
	tipHwnd, _, _ := procCreateWindowExW.Call(
		WS_EX_LAYERED|WS_EX_TOOLWINDOW|WS_EX_NOACTIVATE|WS_EX_TOPMOST,
		uintptr(unsafe.Pointer(tipCls)),
		uintptr(unsafe.Pointer(u16(""))),
		WS_POPUP,
		0, 0, 10, 10,
		0, 0, a.HInstance, 0,
	)
	a.TooltipHwnd = tipHwnd
	return nil
}

func taskbarWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	a := globalApp
	if a == nil {
		r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
		return r
	}

	if a.msgTaskbarCreate != 0 && msg == a.msgTaskbarCreate {
		a.trayAdded = false
		a.addOrUpdateTrayIcon(true)
		a.renderAndDockTaskbar()
		return 0
	}

	switch msg {
	case WM_TIMER:
		if wParam == timerTaskbarWatch {
			a.watchTaskbarAndTheme()
		} else if wParam == timerQuotaPoll {
			// Run quota polling asynchronously so UI never lags!
			a.Service.RefreshAsync(false)
		}
		return 0

	case WM_REFRESH_UI:
		cfg := a.Service.Config.Get()
		if cfg.RefreshIntervalSec != a.curPollSec && cfg.RefreshIntervalSec >= 5 {
			a.curPollSec = cfg.RefreshIntervalSec
			procSetTimer.Call(a.TaskbarHwnd, timerQuotaPoll, uintptr(a.curPollSec*1000), 0)
		}
		a.addOrUpdateTrayIcon(false)
		a.renderAndDockTaskbar()
		if a.Flyout != nil && a.Flyout.IsVisible() {
			a.Flyout.Invalidate()
		}
		if a.Settings != nil && a.Settings.IsVisible() {
			a.Settings.Invalidate()
		}
		if a.History != nil && a.History.IsVisible() {
			a.History.Invalidate()
		}
		if a.Wizard != nil && a.Wizard.IsVisible() {
			a.Wizard.Invalidate()
		}
		return 0

	case WM_SETTINGCHANGE, WM_DPICHANGED:
		a.addOrUpdateTrayIcon(false)
		a.refreshAllWindowIcons()
		a.renderAndDockTaskbar()
		return 0

	case WM_MOUSEMOVE:
		if !a.isHovering {
			a.isHovering = true
			tme := TRACKMOUSEEVENT{
				CbSize:    uint32(unsafe.Sizeof(TRACKMOUSEEVENT{})),
				DwFlags:   TME_LEAVE,
				HwndTrack: hwnd,
			}
			procTrackMouseEvent.Call(uintptr(unsafe.Pointer(&tme)))
			a.renderAndDockTaskbar()
			a.showHoverTooltip()
		}
		return 0

	case WM_MOUSELEAVE:
		if a.isHovering {
			a.isHovering = false
			a.hideHoverTooltip()
			a.renderAndDockTaskbar()
		}
		return 0

	case WM_LBUTTONUP:
		a.hideHoverTooltip()
		if a.Flyout != nil {
			a.Flyout.ToggleNear(a.curRect)
		}
		return 0

	case WM_RBUTTONUP:
		a.hideHoverTooltip()
		a.showContextMenu()
		return 0

	case WM_TRAYICON:
		low := uint32(lParam & 0xFFFF)
		switch low {
		case WM_LBUTTONUP:
			if a.Flyout != nil {
				var pt POINT
				procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
				anchor := RECT{Left: pt.X - 20, Top: pt.Y - 10, Right: pt.X + 20, Bottom: pt.Y + 10}
				a.Flyout.ToggleNear(anchor)
			}
		case WM_RBUTTONUP:
			a.showContextMenu()
		}
		return 0

	case WM_DESTROY:
		procPostQuitMessage.Call(0)
		return 0
	}

	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}

func (a *AppController) refreshAllWindowIcons() {
	if a.Settings != nil && a.Settings.Hwnd != 0 {
		a.ApplyWindowIcon(a.Settings.Hwnd)
	}
	if a.History != nil && a.History.Hwnd != 0 {
		a.ApplyWindowIcon(a.History.Hwnd)
	}
	if a.Wizard != nil && a.Wizard.Hwnd != 0 {
		a.ApplyWindowIcon(a.Wizard.Hwnd)
	}
}

func tooltipWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}

func (a *AppController) addOrUpdateTrayIcon(forceAdd bool) {
	isLight := IsSystemTaskbarLight()
	a.lastTaskbarLight = isLight
	icon := a.iconTrayDark
	if isLight {
		icon = a.iconTrayLight
	}
	if icon == 0 {
		icon = a.CurrentAppIconSmall()
	}

	cfg := a.Service.Config.Get()
	txt := core.T(cfg.Language)
	tip := txt.FlyoutTitle
	snaps := a.Service.ActiveSnapshots()
	if len(snaps) > 0 {
		s := snaps[0]
		if s.Synced {
			tip = fmt.Sprintf("%s | %s W:%.0f%% 5H:%.0f%%", txt.FlyoutTitle, s.ShortLabel, s.WeeklyPct, s.FiveHourPct)
		} else {
			tip = fmt.Sprintf("%s | %s: %s", txt.FlyoutTitle, s.ShortLabel, core.NotConnectedText(cfg.Language))
		}
	}

	var nid NOTIFYICONDATAW
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.HWnd = a.TaskbarHwnd
	nid.UID = 1
	nid.UFlags = NIF_MESSAGE | NIF_ICON | NIF_TIP
	nid.UCallbackMessage = WM_TRAYICON
	nid.HIcon = icon

	u16Tip, _ := syscall.UTF16FromString(tip)
	if len(u16Tip) > 127 {
		u16Tip = u16Tip[:127]
	}
	copy(nid.SzTip[:], u16Tip)

	if !a.trayAdded || forceAdd {
		ret, _, _ := procShellNotifyIconW.Call(NIM_ADD, uintptr(unsafe.Pointer(&nid)))
		if ret != 0 {
			a.trayAdded = true
		} else {
			procShellNotifyIconW.Call(NIM_MODIFY, uintptr(unsafe.Pointer(&nid)))
			a.trayAdded = true
		}
	} else {
		procShellNotifyIconW.Call(NIM_MODIFY, uintptr(unsafe.Pointer(&nid)))
	}
}

func (a *AppController) removeTrayIcon() {
	if !a.trayAdded {
		return
	}
	var nid NOTIFYICONDATAW
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.HWnd = a.TaskbarHwnd
	nid.UID = 1
	procShellNotifyIconW.Call(NIM_DELETE, uintptr(unsafe.Pointer(&nid)))
	a.trayAdded = false
}

func (a *AppController) watchTaskbarAndTheme() {
	isLight := IsSystemTaskbarLight()
	if isLight != a.lastTaskbarLight {
		a.addOrUpdateTrayIcon(false)
		a.refreshAllWindowIcons()
	}
	a.renderAndDockTaskbar()
}

func (a *AppController) isFullscreenAppCoveringTaskbar(hwndTray uintptr) bool {
	fg, _, _ := procGetForegroundWindow.Call()
	if fg == 0 || fg == hwndTray || fg == a.TaskbarHwnd {
		return false
	}
	if (a.Flyout != nil && fg == a.Flyout.Hwnd) ||
		(a.Settings != nil && fg == a.Settings.Hwnd) ||
		(a.History != nil && fg == a.History.Hwnd) ||
		(a.Wizard != nil && fg == a.Wizard.Hwnd) {
		return false
	}
	cls := WindowClassName(fg)
	if cls == "Progman" || cls == "WorkerW" || cls == "Shell_TrayWnd" || cls == "Shell_SecondaryTrayWnd" {
		return false
	}

	var fgRect RECT
	procGetWindowRect.Call(fg, uintptr(unsafe.Pointer(&fgRect)))
	monTray, _, _ := procMonitorFromWindow.Call(hwndTray, MONITOR_DEFAULTTONEAREST)
	monFg, _, _ := procMonitorFromWindow.Call(fg, MONITOR_DEFAULTTONEAREST)
	if monTray == 0 || monTray != monFg {
		return false
	}

	var mi MONITORINFO
	mi.CbSize = uint32(unsafe.Sizeof(mi))
	procGetMonitorInfoW.Call(monTray, uintptr(unsafe.Pointer(&mi)))

	return fgRect.Left <= mi.RcMonitor.Left &&
		fgRect.Top <= mi.RcMonitor.Top &&
		fgRect.Right >= mi.RcMonitor.Right &&
		fgRect.Bottom >= mi.RcMonitor.Bottom
}

func (a *AppController) findAdjacentWidgetLeftEdge(hwndTray uintptr, trayRect RECT, notifyLeft int32) (int32, bool) {
	adjScanState = adjacentScanState{
		app:      a,
		trayRect: trayRect,
		bestLeft: notifyLeft,
		found:    false,
	}
	procEnumChildWindows.Call(hwndTray, enumAdjacentCallback, 0)
	procEnumWindows.Call(enumAdjacentCallback, 0)
	return adjScanState.bestLeft, adjScanState.found
}

type taskbarColLayout struct {
	modelLabel string
	nameWidth  float32
	nameGap    float32

	// Separate aligned columns: Right-aligned Labels | Right-aligned Percentages | Left-aligned Countdown
	labelColW float32
	pctGap    float32
	pctColW   float32
	remGap    float32
	remColW   float32

	row1Lbl string
	row1Pct string
	row1Rem string
	row2Lbl string
	row2Pct string
	row2Rem string

	single      bool
	freeRow2Txt string // Used when single metric + full countdown sentence on row 2
	freeRow2W   float32
	totalWidth  float32
}

func enhanceTaskbarGlyphCrispness(surf *MemorySurface) {
	if surf == nil || surf.Bits == nil || surf.Width <= 0 || surf.Height <= 0 {
		return
	}
	count := int(surf.Width * surf.Height)
	pix := unsafe.Slice((*byte)(surf.Bits), count*4)
	for off := 0; off < len(pix); off += 4 {
		a := pix[off+3]
		if a <= 36 || a == 255 {
			continue
		}
		b0, g0, r0 := float64(pix[off+0]), float64(pix[off+1]), float64(pix[off+2])
		a0 := float64(a)
		ur, ug, ub := r0/a0, g0/a0, b0/a0
		normA := a0 / 255.0
		newA := math.Pow(normA, 0.72) * 255.0
		if newA > 255 {
			newA = 255
		}
		na := uint8(math.Round(newA))
		nf := float64(na)
		pix[off+0] = uint8(math.Min(255, math.Round(ub*nf)))
		pix[off+1] = uint8(math.Min(255, math.Round(ug*nf)))
		pix[off+2] = uint8(math.Min(255, math.Round(ur*nf)))
		pix[off+3] = na
	}
}

func (a *AppController) renderAndDockTaskbar() {
	if a.TaskbarHwnd == 0 {
		return
	}
	cfg := a.Service.Config.Get()
	snaps := a.Service.ActiveSnapshots()

	hwndTray, _, _ := procFindWindowW.Call(uintptr(unsafe.Pointer(u16("Shell_TrayWnd"))), 0)
	if !cfg.ShowTaskbarOverlay || len(snaps) == 0 || hwndTray == 0 || (!cfg.ShowWeekly && !cfg.ShowFiveHours && !cfg.ShowRefreshTime) {
		procShowWindow.Call(a.TaskbarHwnd, SW_HIDE)
		return
	}

	if a.isFullscreenAppCoveringTaskbar(hwndTray) {
		procShowWindow.Call(a.TaskbarHwnd, SW_HIDE)
		return
	}

	var trayRect RECT
	procGetWindowRect.Call(hwndTray, uintptr(unsafe.Pointer(&trayRect)))
	trayH := trayRect.Bottom - trayRect.Top
	if trayH < 24 {
		trayH = 40
	}

	dpi := GetWindowDPI(hwndTray)
	scale := float32(dpi) / 96.0

	isLightTaskbar := IsSystemTaskbarLight()
	textCol := RGB(246, 248, 252)
	subCol := RGB(205, 214, 226)
	if isLightTaskbar {
		textCol = RGB(20, 27, 38)
		subCol = RGB(72, 84, 102)
	}

	txt := core.T(cfg.Language)
	lblWeekly := "Weekly"
	lblFiveHr := "5 Hours"
	if !cfg.KeepEnglishLabels {
		lblWeekly = txt.WeeklyShort
		lblFiveHr = txt.FiveHoursShort
	}

	fontFamily := cfg.TaskbarFontFamily
	if fontFamily == "" {
		fontFamily = "Segoe UI"
	}
	ptSize := cfg.TaskbarFontSizePt
	if ptSize < 8.0 {
		ptSize = 10.5
	}
	fontSizePx := float32(math.Round(ptSize * float64(dpi) / 72.0))
	maxTwoRowPx := float32(trayH)/2.0 - 2.0
	if cfg.ShowWeekly && cfg.ShowFiveHours && fontSizePx > maxTwoRowPx && maxTwoRowPx >= 10 {
		fontSizePx = float32(math.Floor(float64(maxTwoRowPx)))
	}

	measureSurf := NewMemorySurface(16, 16)
	mc := NewCanvas(measureSurf.HDC, true)

	showModelName := len(snaps) > 1 || cfg.ShowSingleModelLabel
	cols := make([]taskbarColLayout, 0, len(snaps))

	for _, s := range snaps {
		var col taskbarColLayout
		if showModelName && strings.TrimSpace(s.ShortLabel) != "" {
			col.modelLabel = strings.TrimSpace(s.ShortLabel)
			col.nameWidth = float32(math.Ceil(float64(mc.MeasureTextWidthFont(col.modelLabel, fontFamily, fontSizePx, false))))
			col.nameGap = float32(math.Round(float64(8 * scale)))
		}

		wPct := fmt.Sprintf("%.0f%%", s.WeeklyPct)
		fPct := fmt.Sprintf("%.0f%%", s.FiveHourPct)
		wRem := core.FormatBucketRefreshCompact(cfg.Language, s.WeeklyHasReset, s.WeeklyRemaining)
		fRem := core.FormatBucketRefreshCompact(cfg.Language, s.FiveHourHasReset, s.FiveHourRemaining)
		if !s.Synced {
			wPct, fPct = "--%", "--%"
			wRem, fRem = "", ""
		}

		switch {
		case cfg.ShowWeekly && cfg.ShowFiveHours:
			col.row1Lbl = lblWeekly
			col.row1Pct = wPct
			col.row2Lbl = lblFiveHr
			col.row2Pct = fPct
			if cfg.ShowRefreshTime {
				if wRem != "" {
					col.row1Rem = "(" + wRem + ")"
				}
				if fRem != "" {
					col.row2Rem = "(" + fRem + ")"
				}
			}
		case cfg.ShowWeekly && cfg.ShowRefreshTime:
			col.row1Lbl = lblWeekly
			col.row1Pct = wPct
			col.freeRow2Txt = core.FormatBucketRefreshSentence(cfg.Language, s.WeeklyHasReset, s.WeeklyRemaining)
			if !s.Synced {
				col.freeRow2Txt = core.NotConnectedText(cfg.Language)
			} else if cfg.Language != core.LangEnUS && wRem != "" {
				col.freeRow2Txt = "↻ " + wRem
			}
		case cfg.ShowFiveHours && cfg.ShowRefreshTime:
			col.row1Lbl = lblFiveHr
			col.row1Pct = fPct
			col.freeRow2Txt = core.FormatBucketRefreshSentence(cfg.Language, s.FiveHourHasReset, s.FiveHourRemaining)
			if !s.Synced {
				col.freeRow2Txt = core.NotConnectedText(cfg.Language)
			} else if cfg.Language != core.LangEnUS && fRem != "" {
				col.freeRow2Txt = "↻ " + fRem
			}
		case cfg.ShowWeekly:
			col.single = true
			col.row1Lbl = lblWeekly
			col.row1Pct = wPct
		case cfg.ShowFiveHours:
			col.single = true
			col.row1Lbl = lblFiveHr
			col.row1Pct = fPct
		default:
			col.single = true
			if !s.Synced {
				col.row1Lbl = core.NotConnectedText(cfg.Language)
			} else if s.FiveHourHasReset && s.FiveHourRemaining > 0 {
				col.row1Lbl = core.FormatBucketRefreshSentence(cfg.Language, true, s.FiveHourRemaining)
			} else {
				col.row1Lbl = core.FormatBucketRefreshSentence(cfg.Language, s.WeeklyHasReset, s.WeeklyRemaining)
			}
		}

		// Measure dedicated aligned columns:
		// 1) Label column (right-aligned so 'y' in Weekly and 's' in 5 Hours align vertically)
		lw1 := mc.MeasureTextWidthFont(col.row1Lbl, fontFamily, fontSizePx, false)
		lw2 := mc.MeasureTextWidthFont(col.row2Lbl, fontFamily, fontSizePx, false)
		col.labelColW = float32(math.Ceil(math.Max(float64(lw1), float64(lw2))))

		// 2) Percentage column (right-aligned so '%' signs align vertically!)
		pw1 := mc.MeasureTextWidthFont(col.row1Pct, fontFamily, fontSizePx, false)
		pw2 := mc.MeasureTextWidthFont(col.row2Pct, fontFamily, fontSizePx, false)
		col.pctColW = float32(math.Ceil(math.Max(float64(pw1), float64(pw2))))
		if col.pctColW > 0 {
			col.pctGap = float32(math.Round(float64(8 * scale)))
		}

		// 3) Optional Refresh Countdown column (left-aligned right after '%')
		rw1 := mc.MeasureTextWidthFont(col.row1Rem, fontFamily, fontSizePx, false)
		rw2 := mc.MeasureTextWidthFont(col.row2Rem, fontFamily, fontSizePx, false)
		col.remColW = float32(math.Ceil(math.Max(float64(rw1), float64(rw2))))
		if col.remColW > 0 {
			col.remGap = float32(math.Round(float64(5 * scale)))
		}

		metricsW := col.labelColW + col.pctGap + col.pctColW + col.remGap + col.remColW
		if col.freeRow2Txt != "" {
			col.freeRow2W = float32(math.Ceil(float64(mc.MeasureTextWidthFont(col.freeRow2Txt, fontFamily, fontSizePx, false))))
			if col.freeRow2W > metricsW {
				metricsW = col.freeRow2W
			}
		}

		col.totalWidth = col.nameWidth + col.nameGap + metricsW
		cols = append(cols, col)
	}

	mc.Close()
	measureSurf.Destroy()

	padX := float32(math.Round(float64(8 * scale)))
	gapX := float32(math.Round(float64(float32(cfg.ModelColumnGap) * scale)))
	if gapX < 8*scale {
		gapX = float32(math.Round(float64(8 * scale)))
	}

	totalWf := padX * 2
	for i, c := range cols {
		totalWf += c.totalWidth
		if i < len(cols)-1 {
			totalWf += gapX
		}
	}
	winW := int32(math.Ceil(float64(totalWf))) + 2
	winH := trayH

	anchorRight := trayRect.Right - int32(140*scale)
	hwndNotify, _, _ := procFindWindowExW.Call(hwndTray, 0, uintptr(unsafe.Pointer(u16("TrayNotifyWnd"))), 0)
	if hwndNotify != 0 {
		var notifyRect RECT
		procGetWindowRect.Call(hwndNotify, uintptr(unsafe.Pointer(&notifyRect)))
		if notifyRect.Left > trayRect.Left+100 {
			anchorRight = notifyRect.Left - int32(4*scale)
		}
	}

	if adjLeft, ok := a.findAdjacentWidgetLeftEdge(hwndTray, trayRect, anchorRight); ok {
		adjGap := int32(float32(cfg.AdjacentWidgetGap) * scale)
		anchorRight = adjLeft - adjGap
	}

	posX := anchorRight - winW + int32(float32(cfg.TaskbarOffsetX)*scale)
	posY := trayRect.Top

	surf := NewMemorySurface(winW, winH)
	defer surf.Destroy()

	cv := NewCanvas(surf.HDC, true)
	if a.isHovering {
		hoverBg := NewARGB(34, 255, 255, 255)
		if isLightTaskbar {
			hoverBg = NewARGB(24, 0, 0, 0)
		}
		cv.FillRoundRect(1, float32(math.Round(float64(3*scale))), float32(winW-2), float32(winH)-float32(math.Round(float64(6*scale))), 5*scale, hoverBg)
	} else {
		cv.FillRect(0, 0, float32(winW), float32(winH), NewARGB(2, 128, 128, 128))
	}

	// Vertical midline alignment with user-adjustable line gap (cfg.TaskbarLineGapPx)
	midY := float32(winH) / 2.0
	rowH := float32(math.Ceil(float64(fontSizePx) * 1.18))
	lineGap := float32(cfg.TaskbarLineGapPx) * scale
	row1Y := float32(math.Round(float64(midY - lineGap/2.0 - rowH)))
	row2Y := float32(math.Round(float64(midY + lineGap/2.0)))

	curX := padX
	for i, c := range cols {
		metricX := curX
		// 1. Single merged model name vertically centered on the left
		if c.modelLabel != "" {
			nameRect := RectF{X: curX, Y: 0, Width: c.nameWidth + 2, Height: float32(winH)}
			cv.DrawTextFont(c.modelLabel, fontFamily, nameRect, fontSizePx, false, textCol, 0, 1, true)
			metricX += c.nameWidth + c.nameGap
		}

		pctX := metricX + c.labelColW + c.pctGap
		remX := pctX + c.pctColW + c.remGap

		if c.single {
			// Single row vertically centered on midline
			lblAlign := 2
			if c.row1Pct == "" {
				lblAlign = 0
			}
			cv.DrawTextFont(c.row1Lbl, fontFamily, RectF{X: metricX, Y: 0, Width: c.labelColW + 2, Height: float32(winH)}, fontSizePx, false, textCol, lblAlign, 1, true)
			if c.row1Pct != "" {
				cv.DrawTextFont(c.row1Pct, fontFamily, RectF{X: pctX, Y: 0, Width: c.pctColW + 2, Height: float32(winH)}, fontSizePx, false, textCol, 2, 1, true)
			}
		} else {
			// Row 1 (Weekly) - Label right-aligned ('y' aligned with 's'), Percentage right-aligned ('%' aligned!)
			cv.DrawTextFont(c.row1Lbl, fontFamily, RectF{X: metricX, Y: row1Y, Width: c.labelColW + 2, Height: rowH}, fontSizePx, false, textCol, 2, 1, true)
			if c.row1Pct != "" {
				cv.DrawTextFont(c.row1Pct, fontFamily, RectF{X: pctX, Y: row1Y, Width: c.pctColW + 2, Height: rowH}, fontSizePx, false, textCol, 2, 1, true)
			}
			if c.row1Rem != "" {
				cv.DrawTextFont(c.row1Rem, fontFamily, RectF{X: remX, Y: row1Y, Width: c.remColW + 2, Height: rowH}, fontSizePx, false, subCol, 0, 1, true)
			}

			// Row 2 (5 Hours or full countdown sentence)
			if c.freeRow2Txt != "" {
				cv.DrawTextFont(c.freeRow2Txt, fontFamily, RectF{X: metricX, Y: row2Y, Width: c.totalWidth - (c.nameWidth + c.nameGap) + 2, Height: rowH}, fontSizePx, false, subCol, 0, 1, true)
			} else {
				cv.DrawTextFont(c.row2Lbl, fontFamily, RectF{X: metricX, Y: row2Y, Width: c.labelColW + 2, Height: rowH}, fontSizePx, false, textCol, 2, 1, true)
				if c.row2Pct != "" {
					cv.DrawTextFont(c.row2Pct, fontFamily, RectF{X: pctX, Y: row2Y, Width: c.pctColW + 2, Height: rowH}, fontSizePx, false, textCol, 2, 1, true)
				}
				if c.row2Rem != "" {
					cv.DrawTextFont(c.row2Rem, fontFamily, RectF{X: remX, Y: row2Y, Width: c.remColW + 2, Height: rowH}, fontSizePx, false, subCol, 0, 1, true)
				}
			}
		}

		curX += c.totalWidth
		if i < len(cols)-1 {
			sepX := float32(math.Round(float64(curX + gapX/2)))
			sepCol := NewARGB(60, 255, 255, 255)
			if isLightTaskbar {
				sepCol = NewARGB(55, 0, 0, 0)
			}
			cv.DrawLine(sepX, 8*scale, sepX, float32(winH)-8*scale, 1.0, sepCol)
			curX += gapX
		}
	}
	cv.Close()

	enhanceTaskbarGlyphCrispness(surf)

	a.curRect = RECT{Left: posX, Top: posY, Right: posX + winW, Bottom: posY + winH}

	screenDC, _, _ := procGetDC.Call(0)
	ptDst := POINT{X: posX, Y: posY}
	sz := SIZE{CX: winW, CY: winH}
	ptSrc := POINT{X: 0, Y: 0}
	blend := BLENDFUNCTION{
		BlendOp:             AC_SRC_OVER,
		SourceConstantAlpha: 255,
		AlphaFormat:         AC_SRC_ALPHA,
	}
	procUpdateLayeredWindow.Call(
		a.TaskbarHwnd,
		screenDC,
		uintptr(unsafe.Pointer(&ptDst)),
		uintptr(unsafe.Pointer(&sz)),
		surf.HDC,
		uintptr(unsafe.Pointer(&ptSrc)),
		0,
		uintptr(unsafe.Pointer(&blend)),
		ULW_ALPHA,
	)
	procReleaseDC.Call(0, screenDC)

	procSetWindowPos.Call(
		a.TaskbarHwnd,
		HWND_TOPMOST,
		uintptr(posX),
		uintptr(posY),
		uintptr(winW),
		uintptr(winH),
		SWP_NOACTIVATE|SWP_SHOWWINDOW,
	)
}

func (a *AppController) showHoverTooltip() {
	if a.TooltipHwnd == 0 || (a.Flyout != nil && a.Flyout.IsVisible()) {
		return
	}
	cfg := a.Service.Config.Get()
	snaps := a.Service.ActiveSnapshots()
	if len(snaps) == 0 {
		return
	}

	dpi := GetWindowDPI(a.TaskbarHwnd)
	scale := float32(dpi) / 96.0
	dark := ResolveAppDarkTheme(cfg.ThemeMode)
	pal := GetPalette(dark)

	var lines []string
	for idx, s := range snaps {
		if idx > 0 {
			lines = append(lines, "")
		}
		if !s.Synced {
			lines = append(lines, fmt.Sprintf("%s (%s)  —  %s", s.DisplayName, s.ShortLabel, core.NotConnectedText(cfg.Language)))
			lines = append(lines, core.NotConnectedHint(cfg.Language))
			continue
		}
		lines = append(lines, fmt.Sprintf("%s (%s)  —  Weekly %.0f%%  |  5 Hours %.0f%%", s.DisplayName, s.ShortLabel, s.WeeklyPct, s.FiveHourPct))
		lines = append(lines, "Weekly: "+core.FormatBucketRefreshSentence(cfg.Language, s.WeeklyHasReset, s.WeeklyRemaining))
		lines = append(lines, "5 Hours: "+core.FormatBucketRefreshSentence(cfg.Language, s.FiveHourHasReset, s.FiveHourRemaining))
	}

	ms := NewMemorySurface(16, 16)
	mc := NewCanvas(ms.HDC, true)
	fSize := float32(math.Round(12.5 * float64(scale)))
	maxW := float32(230) * scale
	for _, ln := range lines {
		w := mc.MeasureTextWidth(ln, fSize, strings.Contains(ln, "—"))
		if w > maxW {
			maxW = w
		}
	}
	mc.Close()
	ms.Destroy()

	pad := float32(12) * scale
	lineStep := float32(19) * scale
	tipW := int32(maxW + pad*2 + 8*scale)
	tipH := int32(pad*2 + float32(len(lines))*lineStep)

	surf := NewMemorySurface(tipW, tipH)
	defer surf.Destroy()

	cv := NewCanvas(surf.HDC, true)
	cv.FillRoundRect(1, 1, float32(tipW-2), float32(tipH-2), 8*scale, pal.BgCard)
	cv.StrokeRoundRect(1, 1, float32(tipW-2), float32(tipH-2), 8*scale, 1.2, pal.Border)

	curY := pad
	for _, ln := range lines {
		if ln == "" {
			curY += lineStep * 0.4
			continue
		}
		isHeader := strings.Contains(ln, "—")
		col := pal.TextMuted
		if isHeader {
			col = pal.TextPrimary
		}
		cv.DrawText(ln, RectF{X: pad, Y: curY, Width: float32(tipW) - pad*2, Height: lineStep}, fSize, isHeader, col, 0, 1, true)
		curY += lineStep
	}
	cv.Close()

	posX := a.curRect.Right - tipW
	if posX < 8 {
		posX = 8
	}
	posY := a.curRect.Top - tipH - int32(8*scale)
	if posY < 8 {
		posY = a.curRect.Bottom + int32(8*scale)
	}

	screenDC, _, _ := procGetDC.Call(0)
	ptDst := POINT{X: posX, Y: posY}
	sz := SIZE{CX: tipW, CY: tipH}
	ptSrc := POINT{X: 0, Y: 0}
	blend := BLENDFUNCTION{BlendOp: AC_SRC_OVER, SourceConstantAlpha: 255, AlphaFormat: AC_SRC_ALPHA}
	procUpdateLayeredWindow.Call(
		a.TooltipHwnd,
		screenDC,
		uintptr(unsafe.Pointer(&ptDst)),
		uintptr(unsafe.Pointer(&sz)),
		surf.HDC,
		uintptr(unsafe.Pointer(&ptSrc)),
		0,
		uintptr(unsafe.Pointer(&blend)),
		ULW_ALPHA,
	)
	procReleaseDC.Call(0, screenDC)
	procSetWindowPos.Call(a.TooltipHwnd, HWND_TOPMOST, uintptr(posX), uintptr(posY), uintptr(tipW), uintptr(tipH), SWP_NOACTIVATE|SWP_SHOWWINDOW)
}

func (a *AppController) hideHoverTooltip() {
	if a.TooltipHwnd != 0 {
		procShowWindow.Call(a.TooltipHwnd, SW_HIDE)
	}
}

func (a *AppController) showContextMenu() {
	cfg := a.Service.Config.Get()
	txt := core.T(cfg.Language)

	hMenu, _, _ := procCreatePopupMenu.Call()
	if hMenu == 0 {
		return
	}
	defer procDestroyMenu.Call(hMenu)

	procAppendMenuW.Call(hMenu, MF_STRING, cmdMenuRefresh, uintptr(unsafe.Pointer(u16(txt.MenuRefresh))))

	tbFlags := uintptr(MF_STRING)
	if cfg.ShowTaskbarOverlay {
		tbFlags |= MF_CHECKED
	}
	procAppendMenuW.Call(hMenu, tbFlags, cmdMenuToggleTaskbar, uintptr(unsafe.Pointer(u16(txt.MenuShowTaskbar))))

	cdFlags := uintptr(MF_STRING)
	if cfg.ShowRefreshTime {
		cdFlags |= MF_CHECKED
	}
	procAppendMenuW.Call(hMenu, cdFlags, cmdMenuToggleCountdown, uintptr(unsafe.Pointer(u16(txt.MenuShowRefreshTime))))

	procAppendMenuW.Call(hMenu, MF_SEPARATOR, 0, 0)
	procAppendMenuW.Call(hMenu, MF_STRING, cmdMenuHistory, uintptr(unsafe.Pointer(u16(txt.MenuHistory))))
	procAppendMenuW.Call(hMenu, MF_STRING, cmdMenuSettings, uintptr(unsafe.Pointer(u16(txt.MenuSettings))))
	procAppendMenuW.Call(hMenu, MF_STRING, cmdMenuAbout, uintptr(unsafe.Pointer(u16(txt.MenuAbout))))
	procAppendMenuW.Call(hMenu, MF_SEPARATOR, 0, 0)
	procAppendMenuW.Call(hMenu, MF_STRING, cmdMenuExit, uintptr(unsafe.Pointer(u16(txt.MenuExit))))

	var pt POINT
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	procSetForegroundWindow.Call(a.TaskbarHwnd)
	cmd, _, _ := procTrackPopupMenu.Call(
		hMenu,
		TPM_RIGHTBUTTON|TPM_RETURNCMD|TPM_BOTTOMALIGN,
		uintptr(pt.X),
		uintptr(pt.Y),
		0,
		a.TaskbarHwnd,
		0,
	)

	switch cmd {
	case cmdMenuRefresh:
		core.InvalidateAgyCache()
		a.Service.RefreshAsync(true)
	case cmdMenuToggleTaskbar:
		_ = a.Service.Config.Update(func(c *core.AppConfig) {
			c.ShowTaskbarOverlay = !c.ShowTaskbarOverlay
		})
		a.Service.NotifyChanged()
	case cmdMenuToggleCountdown:
		_ = a.Service.Config.Update(func(c *core.AppConfig) {
			c.ShowRefreshTime = !c.ShowRefreshTime
		})
		a.Service.NotifyChanged()
	case cmdMenuHistory:
		if a.History != nil {
			a.History.Show()
		}
	case cmdMenuSettings:
		if a.Settings != nil {
			a.Settings.Show()
		}
	case cmdMenuAbout:
		procMessageBoxW.Call(a.TaskbarHwnd, uintptr(unsafe.Pointer(u16(txt.AboutMessage))), uintptr(unsafe.Pointer(u16(txt.MenuAbout))), MB_OK|MB_ICONINFO)
	case cmdMenuExit:
		a.removeTrayIcon()
		procDestroyWindow.Call(a.TaskbarHwnd)
	}
}
