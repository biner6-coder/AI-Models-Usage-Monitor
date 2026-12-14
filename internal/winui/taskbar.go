//go:build windows

package winui

import (
	"fmt"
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
	Service        *core.MonitorService
	HInstance      uintptr
	TaskbarHwnd    uintptr
	TooltipHwnd    uintptr
	Flyout         *FlyoutWindow
	Settings       *SettingsWindow
	History        *HistoryWindow

	iconApp       uintptr
	iconTrayLight uintptr
	iconTrayDark  uintptr
	logoLightBmp  *GdipBitmap
	logoDarkBmp   *GdipBitmap

	trayAdded        bool
	lastTaskbarLight bool
	isHovering       bool
	msgTaskbarCreate uint32
	curPollSec       int
	curRect          RECT
}

var globalApp *AppController

func RunApp(service *core.MonitorService) error {
	InitGDIPlus()
	defer ShutdownGDIPlus()

	hInst, _, _ := procGetModuleHandleW.Call(0)
	trayPx := int(float64(GetWindowDPI(0)) / 96.0 * 16.0)
	if trayPx < 16 {
		trayPx = 16
	}
	if trayPx > 32 {
		trayPx = 32
	}

	app := &AppController{
		Service:       service,
		HInstance:     hInst,
		iconApp:       CreateHIconFromICO(assets.AppICO, 32),
		iconTrayLight: CreateHIconFromICO(assets.TrayLightICO, trayPx),
		iconTrayDark:  CreateHIconFromICO(assets.TrayDarkICO, trayPx),
		logoLightBmp:  LoadPNGToGdipBitmap(assets.Logo128PNG),
		logoDarkBmp:   LoadPNGToGdipBitmap(assets.LogoDark128PNG),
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

	app.addOrUpdateTrayIcon(true)
	defer app.removeTrayIcon()

	// Sync autostart registry on startup if enabled
	if exePath, err := osExecutablePath(); err == nil {
		SetAutoStartRegistry(service.Config.Get().AutoStart, exePath)
	}

	service.OnChange(func() {
		if app.TaskbarHwnd != 0 {
			procPostMessageW.Call(app.TaskbarHwnd, WM_REFRESH_UI, 0, 0)
		}
	})

	app.renderAndDockTaskbar()

	// Start periodic timers: 450ms taskbar position/TrafficMonitor/fullscreen watcher, N sec quota poller
	procSetTimer.Call(app.TaskbarHwnd, timerTaskbarWatch, 450, 0)
	app.curPollSec = service.Config.Get().RefreshIntervalSec
	if app.curPollSec < 10 {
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
		HIcon:         a.iconApp,
		HCursor:       cursor,
		LpszClassName: clsName,
		HIconSm:       a.iconApp,
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	exStyle := uintptr(WS_EX_LAYERED | WS_EX_TOOLWINDOW | WS_EX_NOACTIVATE | WS_EX_TOPMOST)
	hwnd, _, _ := procCreateWindowExW.Call(
		exStyle,
		uintptr(unsafe.Pointer(clsName)),
		uintptr(unsafe.Pointer(u16("AI Models Usage Monitor"))),
		WS_POPUP,
		0, 0, 120, 40,
		0, 0, a.HInstance, 0,
	)
	if hwnd == 0 {
		return fmt.Errorf("failed to create taskbar overlay window")
	}
	a.TaskbarHwnd = hwnd

	// Floating hover tooltip window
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
			a.Service.RefreshAll(false)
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
		return 0

	case WM_SETTINGCHANGE, WM_DPICHANGED:
		a.addOrUpdateTrayIcon(false)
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
		icon = a.iconApp
	}

	cfg := a.Service.Config.Get()
	txt := core.T(cfg.Language)
	tip := txt.FlyoutTitle
	snaps := a.Service.ActiveSnapshots()
	if len(snaps) > 0 {
		s := snaps[0]
		tip = fmt.Sprintf("%s | %s W:%.0f%% 5H:%.0f%%", txt.FlyoutTitle, s.ShortLabel, s.WeeklyPct, s.FiveHourPct)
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
		(a.History != nil && fg == a.History.Hwnd) {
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

// findTrafficMonitorLeftEdge inspects both child windows of Shell_TrayWnd and top-level taskbar-band windows
// belonging to TrafficMonitor.exe so AI Models Usage Monitor docks seamlessly beside it without overlapping.
func (a *AppController) findTrafficMonitorLeftEdge(hwndTray uintptr, trayRect RECT, notifyLeft int32) (int32, bool) {
	bestLeft := notifyLeft
	found := false

	checkCandidate := func(hwnd uintptr) {
		if hwnd == 0 || hwnd == a.TaskbarHwnd || hwnd == a.TooltipHwnd {
			return
		}
		vis, _, _ := procIsWindowVisible.Call(hwnd)
		if vis == 0 {
			return
		}
		var rc RECT
		procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
		w := rc.Right - rc.Left
		h := rc.Bottom - rc.Top
		trayH := trayRect.Bottom - trayRect.Top
		if w <= 15 || w > 900 || h <= 10 || h > trayH+16 {
			return
		}
		// Must vertically overlap the taskbar band
		overlapTop := rc.Top
		if trayRect.Top > overlapTop {
			overlapTop = trayRect.Top
		}
		overlapBot := rc.Bottom
		if trayRect.Bottom < overlapBot {
			overlapBot = trayRect.Bottom
		}
		if overlapBot-overlapTop < trayH/2 {
			return
		}

		// Quick match by class/title or executable name
		cls := strings.ToLower(WindowClassName(hwnd))
		title := strings.ToLower(WindowTitle(hwnd))
		isTM := strings.Contains(cls, "trafficmonitor") || strings.Contains(title, "trafficmonitor")
		if !isTM {
			exe := ProcessExeBaseName(hwnd)
			isTM = strings.Contains(exe, "trafficmonitor")
		}
		if isTM && rc.Left > trayRect.Left+80 && rc.Left <= bestLeft+8 {
			if rc.Left < bestLeft {
				bestLeft = rc.Left
			}
			found = true
		}
	}

	cb := syscall.NewCallback(func(hwnd uintptr, lParam uintptr) uintptr {
		checkCandidate(hwnd)
		return 1
	})
	procEnumChildWindows.Call(hwndTray, cb, 0)
	procEnumWindows.Call(cb, 0)

	return bestLeft, found
}

type taskbarColLayout struct {
	header  string
	row1Lbl string
	row1Val string
	row1Col ARGB
	row2Lbl string
	row2Val string
	row2Col ARGB
	single  bool
	width   float32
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
	pal := GetPalette(!isLightTaskbar)

	labelCol := RGB(242, 245, 250)
	mutedCol := RGB(180, 190, 205)
	if isLightTaskbar {
		labelCol = RGB(24, 32, 44)
		mutedCol = RGB(84, 96, 114)
	}

	txt := core.T(cfg.Language)
	lblWeekly := "Weekly"
	lblFiveHr := "5 Hours"
	if !cfg.KeepEnglishLabels {
		lblWeekly = txt.WeeklyShort
		lblFiveHr = txt.FiveHoursShort
	}

	// Temporary canvas to measure exact widths
	measureSurf := NewMemorySurface(16, 16)
	mc := NewCanvas(measureSurf.HDC, true)

	fontSize := float32(11.5) * scale
	if trayH < int32(34*scale) {
		fontSize = float32(10.5) * scale
	}

	showModelPrefix := len(snaps) > 1 || cfg.ShowSingleModelLabel
	cols := make([]taskbarColLayout, 0, len(snaps))

	for _, s := range snaps {
		var col taskbarColLayout
		prefix := ""
		if showModelPrefix {
			prefix = s.ShortLabel + " "
		}

		wVal := fmt.Sprintf("%.0f%%", s.WeeklyPct)
		fVal := fmt.Sprintf("%.0f%%", s.FiveHourPct)
		if cfg.ShowRefreshTime && cfg.ShowWeekly && cfg.ShowFiveHours {
			wVal = fmt.Sprintf("%.0f%% (%s)", s.WeeklyPct, core.FormatRefreshCompact(cfg.Language, s.WeeklyRemaining))
			fVal = fmt.Sprintf("%.0f%% (%s)", s.FiveHourPct, core.FormatRefreshCompact(cfg.Language, s.FiveHourRemaining))
		}

		wCol := StatusColor(s.WeeklyPct, cfg.WarnThresholdPct, cfg.CritThresholdPct, pal)
		fCol := StatusColor(s.FiveHourPct, cfg.WarnThresholdPct, cfg.CritThresholdPct, pal)
		// When below warning threshold, keep percentage crisp high-contrast or emerald accent
		if s.WeeklyPct < float64(cfg.WarnThresholdPct) {
			wCol = labelCol
		}
		if s.FiveHourPct < float64(cfg.WarnThresholdPct) {
			fCol = labelCol
		}

		switch {
		case cfg.ShowWeekly && cfg.ShowFiveHours:
			col.row1Lbl = prefix + lblWeekly
			col.row1Val = wVal
			col.row1Col = wCol
			col.row2Lbl = prefix + lblFiveHr
			if len(snaps) > 1 && showModelPrefix {
				// Keep second row cleanly aligned under first row
				col.row2Lbl = lblFiveHr
			}
			col.row2Val = fVal
			col.row2Col = fCol
		case cfg.ShowWeekly && cfg.ShowRefreshTime:
			col.row1Lbl = prefix + lblWeekly
			col.row1Val = fmt.Sprintf("%.0f%%", s.WeeklyPct)
			col.row1Col = wCol
			col.row2Lbl = core.FormatRefreshEnglishExact(s.WeeklyRemaining)
			if cfg.Language != core.LangEnUS {
				col.row2Lbl = "↻ " + core.FormatRefreshCompact(cfg.Language, s.WeeklyRemaining)
			}
			col.row2Col = mutedCol
		case cfg.ShowFiveHours && cfg.ShowRefreshTime:
			col.row1Lbl = prefix + lblFiveHr
			col.row1Val = fmt.Sprintf("%.0f%%", s.FiveHourPct)
			col.row1Col = fCol
			col.row2Lbl = core.FormatRefreshEnglishExact(s.FiveHourRemaining)
			if cfg.Language != core.LangEnUS {
				col.row2Lbl = "↻ " + core.FormatRefreshCompact(cfg.Language, s.FiveHourRemaining)
			}
			col.row2Col = mutedCol
		case cfg.ShowWeekly:
			col.single = true
			col.row1Lbl = prefix + lblWeekly
			col.row1Val = wVal
			col.row1Col = wCol
		case cfg.ShowFiveHours:
			col.single = true
			col.row1Lbl = prefix + lblFiveHr
			col.row1Val = fVal
			col.row1Col = fCol
		default: // Only ShowRefreshTime checked
			col.single = true
			col.row1Lbl = prefix + core.FormatRefreshEnglishExact(s.WeeklyRemaining)
			col.row1Col = labelCol
		}

		lblW1 := mc.MeasureTextWidth(col.row1Lbl, fontSize, false)
		valW1 := mc.MeasureTextWidth(col.row1Val, fontSize, true)
		row1W := lblW1 + valW1
		if col.row1Val != "" {
			row1W += 10 * scale
		}

		row2W := float32(0)
		if !col.single {
			lblW2 := mc.MeasureTextWidth(col.row2Lbl, fontSize, false)
			valW2 := mc.MeasureTextWidth(col.row2Val, fontSize, true)
			row2W = lblW2 + valW2
			if col.row2Val != "" {
				row2W += 10 * scale
			}
		}

		col.width = row1W
		if row2W > col.width {
			col.width = row2W
		}
		if col.width < 76*scale {
			col.width = 76 * scale
		}
		cols = append(cols, col)
	}

	mc.Close()
	measureSurf.Destroy()

	padX := float32(8) * scale
	gapX := float32(cfg.ModelColumnGap) * scale
	if gapX < 6*scale {
		gapX = 6 * scale
	}

	totalWf := padX * 2
	for i, c := range cols {
		totalWf += c.width
		if i < len(cols)-1 {
			totalWf += gapX
		}
	}
	winW := int32(totalWf + 2)
	winH := trayH

	// Determine horizontal docking coordinate (to the left of TrafficMonitor if running, else left of TrayNotifyWnd)
	anchorRight := trayRect.Right - int32(140*scale)
	hwndNotify, _, _ := procFindWindowExW.Call(hwndTray, 0, uintptr(unsafe.Pointer(u16("TrayNotifyWnd"))), 0)
	if hwndNotify != 0 {
		var notifyRect RECT
		procGetWindowRect.Call(hwndNotify, uintptr(unsafe.Pointer(&notifyRect)))
		if notifyRect.Left > trayRect.Left+100 {
			anchorRight = notifyRect.Left - int32(4*scale)
		}
	}

	if cfg.CoexistTrafficMonitor {
		if tmLeft, ok := a.findTrafficMonitorLeftEdge(hwndTray, trayRect, anchorRight); ok {
			tmGap := int32(float32(cfg.TrafficMonitorGap) * scale)
			anchorRight = tmLeft - tmGap
		}
	}

	posX := anchorRight - winW + int32(float32(cfg.TaskbarOffsetX)*scale)
	posY := trayRect.Top

	// Paint onto 32-bit per-pixel alpha DIB surface
	surf := NewMemorySurface(winW, winH)
	defer surf.Destroy()

	cv := NewCanvas(surf.HDC, true)
	// Alpha=2 invisible hit-test backing so mouse hover/clicks work across the entire widget box
	if a.isHovering {
		hoverBg := NewARGB(34, 255, 255, 255)
		if isLightTaskbar {
			hoverBg = NewARGB(24, 0, 0, 0)
		}
		cv.FillRoundRect(1, 3*scale, float32(winW-2), float32(winH)-6*scale, 5*scale, hoverBg)
	} else {
		cv.FillRect(0, 0, float32(winW), float32(winH), NewARGB(2, 128, 128, 128))
	}

	lineH := float32(15.5) * scale
	if float32(winH) < 34*scale {
		lineH = float32(winH) * 0.44
	}
	topStart := (float32(winH) - lineH*2) / 2.0
	if topStart < 1 {
		topStart = 1
	}

	curX := padX
	for i, c := range cols {
		if c.single {
			r := RectF{X: curX, Y: 0, Width: c.width, Height: float32(winH)}
			cv.DrawText(c.row1Lbl, r, fontSize, false, labelCol, 0, 1, true)
			if c.row1Val != "" {
				cv.DrawText(c.row1Val, r, fontSize, true, c.row1Col, 2, 1, true)
			}
		} else {
			r1 := RectF{X: curX, Y: topStart, Width: c.width, Height: lineH}
			r2 := RectF{X: curX, Y: topStart + lineH, Width: c.width, Height: lineH}

			cv.DrawText(c.row1Lbl, r1, fontSize, false, labelCol, 0, 1, true)
			if c.row1Val != "" {
				cv.DrawText(c.row1Val, r1, fontSize, true, c.row1Col, 2, 1, true)
			}
			row2LblCol := labelCol
			if c.row2Val == "" {
				row2LblCol = c.row2Col
			}
			cv.DrawText(c.row2Lbl, r2, fontSize, false, row2LblCol, 0, 1, true)
			if c.row2Val != "" {
				cv.DrawText(c.row2Val, r2, fontSize, true, c.row2Col, 2, 1, true)
			}
		}

		curX += c.width
		if i < len(cols)-1 {
			sepX := curX + gapX/2
			sepCol := NewARGB(60, 255, 255, 255)
			if isLightTaskbar {
				sepCol = NewARGB(55, 0, 0, 0)
			}
			cv.DrawLine(sepX, 7*scale, sepX, float32(winH)-7*scale, 1.0, sepCol)
			curX += gapX
		}
	}
	cv.Close()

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
		lines = append(lines, fmt.Sprintf("%s  —  Weekly %.0f%%  |  5 Hours %.0f%%", s.DisplayName, s.WeeklyPct, s.FiveHourPct))
		lines = append(lines, "Weekly: "+core.FormatRefreshSentence(cfg.Language, s.WeeklyRemaining))
		lines = append(lines, "5 Hours: "+core.FormatRefreshSentence(cfg.Language, s.FiveHourRemaining))
	}

	ms := NewMemorySurface(16, 16)
	mc := NewCanvas(ms.HDC, true)
	fSize := float32(12) * scale
	maxW := float32(220) * scale
	for _, ln := range lines {
		w := mc.MeasureTextWidth(ln, fSize, strings.Contains(ln, "—"))
		if w > maxW {
			maxW = w
		}
	}
	mc.Close()
	ms.Destroy()

	pad := float32(12) * scale
	lineStep := float32(18) * scale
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
		a.Service.RefreshAll(true)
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
