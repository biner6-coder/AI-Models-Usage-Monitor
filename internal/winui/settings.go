//go:build windows

package winui

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/biner6-coder/AI-Models-Usage-Monitor/internal/core"
)

const (
	WM_CTLCOLOREDIT = 0x0133
	WM_UPDATE_DONE  = WM_APP + 15
)

var (
	procCreateSolidBrush = gdi32.NewProc("CreateSolidBrush")
	procSetTextColor     = gdi32.NewProc("SetTextColor")
	procSetBkColor       = gdi32.NewProc("SetBkColor")
)

type DropdownOption struct {
	Value string
	Label string
}

type activeDropdown struct {
	ID       string
	BoxRect  RectF
	Options  []DropdownOption
	Selected string
	OnSelect func(val string)
}

type SettingsWindow struct {
	App           *AppController
	Hwnd          uintptr
	EditNameHwnd  uintptr
	EditPollHwnd  uintptr
	editFont      uintptr
	editBgBrush   uintptr
	lastEditDark  bool

	activeTab     int // 0=Models&Naming, 1=TaskbarStyle, 2=Data&Interval, 3=General&About
	selectedIdx   int
	calibModelIdx int
	scrollY       float32

	openDD        *activeDropdown
	ddZones       []HitZone
	zones         []HitZone
	hoverID       string

	toastMsg      string
	toastUntil    time.Time

	updateStatus  string
	updateURL     string
	checkingUpd   bool
}

var globalSettings *SettingsWindow

func NewSettingsWindow(app *AppController) *SettingsWindow {
	sw := &SettingsWindow{App: app}
	globalSettings = sw

	cls := u16("AIModelsUsageMonitor_Settings")
	arrow, _, _ := procLoadCursorW.Call(0, IDC_ARROW)
	wc := WNDCLASSEXW{
		CbSize:        uint32(unsafe.Sizeof(WNDCLASSEXW{})),
		LpfnWndProc:   syscall.NewCallback(settingsWndProc),
		HInstance:     app.HInstance,
		HIcon:         app.iconApp,
		HCursor:       arrow,
		LpszClassName: cls,
		HIconSm:       app.iconApp,
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	return sw
}

func (sw *SettingsWindow) ensureCreated() {
	if sw.Hwnd != 0 {
		return
	}
	cfg := sw.App.Service.Config.Get()
	txt := core.T(cfg.Language)
	dpi := GetWindowDPI(sw.App.TaskbarHwnd)
	scale := float32(dpi) / 96.0

	winW := int32(820 * scale)
	winH := int32(580 * scale)

	// WS_OVERLAPPEDWINDOW enables mouse edge/corner drag resizing & maximize button!
	cls := u16("AIModelsUsageMonitor_Settings")
	hwnd, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(cls)),
		uintptr(unsafe.Pointer(u16(txt.SettingsTitle))),
		WS_OVERLAPPEDWINDOW|WS_CLIPCHILDREN,
		200, 140, uintptr(winW), uintptr(winH),
		0, 0, sw.App.HInstance, 0,
	)
	sw.Hwnd = hwnd

	// Native Win32 EDIT controls for Custom Model Display Name & Custom Auto-Fetch Interval
	editCls := u16("EDIT")
	sw.EditNameHwnd, _, _ = procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(editCls)),
		uintptr(unsafe.Pointer(u16(""))),
		WS_CHILD|WS_BORDER|ES_AUTOHSCROLL,
		0, 0, 160, 28,
		hwnd, 3001, sw.App.HInstance, 0,
	)
	sw.EditPollHwnd, _, _ = procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(editCls)),
		uintptr(unsafe.Pointer(u16("30"))),
		WS_CHILD|WS_BORDER|ES_AUTOHSCROLL,
		0, 0, 80, 28,
		hwnd, 3002, sw.App.HInstance, 0,
	)

	sw.updateEditFont(scale)
	sw.loadSelectedModelNameIntoEdit()
	sw.loadPollSecIntoEdit()
}

func (sw *SettingsWindow) updateEditFont(scale float32) {
	if sw.editFont != 0 {
		procDeleteObject.Call(sw.editFont)
	}
	fHeight := -int32(math.Round(float64(13.5 * scale)))
	sw.editFont, _, _ = procCreateFontW.Call(
		uintptr(fHeight), 0, 0, 0, 400,
		0, 0, 0, 1, 0, 0, 5, 0,
		uintptr(unsafe.Pointer(u16("Microsoft YaHei UI"))),
	)
	if sw.EditNameHwnd != 0 {
		procSendMessageW.Call(sw.EditNameHwnd, WM_SETFONT, sw.editFont, 1)
	}
	if sw.EditPollHwnd != 0 {
		procSendMessageW.Call(sw.EditPollHwnd, WM_SETFONT, sw.editFont, 1)
	}
}

func (sw *SettingsWindow) loadSelectedModelNameIntoEdit() {
	if sw.EditNameHwnd == 0 {
		return
	}
	cfg := sw.App.Service.Config.Get()
	if sw.selectedIdx >= 0 && sw.selectedIdx < len(cfg.Models) {
		procSetWindowTextW.Call(sw.EditNameHwnd, uintptr(unsafe.Pointer(u16(cfg.Models[sw.selectedIdx].ShortLabel))))
	}
}

func (sw *SettingsWindow) loadPollSecIntoEdit() {
	if sw.EditPollHwnd == 0 {
		return
	}
	cfg := sw.App.Service.Config.Get()
	procSetWindowTextW.Call(sw.EditPollHwnd, uintptr(unsafe.Pointer(u16(strconv.Itoa(cfg.RefreshIntervalSec)))))
}

func getEditText(hwnd uintptr) string {
	if hwnd == 0 {
		return ""
	}
	n, _, _ := procGetWindowTextLengthW.Call(hwnd)
	if n == 0 {
		return ""
	}
	buf := make([]uint16, n+2)
	procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), n+1)
	return strings.TrimSpace(syscall.UTF16ToString(buf))
}

func (sw *SettingsWindow) IsVisible() bool {
	if sw.Hwnd == 0 {
		return false
	}
	v, _, _ := procIsWindowVisible.Call(sw.Hwnd)
	return v != 0
}

func (sw *SettingsWindow) Show() {
	sw.ensureCreated()
	if sw.Hwnd == 0 {
		return
	}
	cfg := sw.App.Service.Config.Get()
	dark := ResolveAppDarkTheme(cfg.ThemeMode)
	ApplyWin11WindowAttributes(sw.Hwnd, dark, true)
	procSetWindowTextW.Call(sw.Hwnd, uintptr(unsafe.Pointer(u16(core.T(cfg.Language).SettingsTitle))))
	sw.loadSelectedModelNameIntoEdit()
	sw.loadPollSecIntoEdit()
	procShowWindow.Call(sw.Hwnd, SW_RESTORE)
	procSetForegroundWindow.Call(sw.Hwnd)
	sw.Invalidate()
}

func (sw *SettingsWindow) Invalidate() {
	if sw.Hwnd != 0 {
		cfg := sw.App.Service.Config.Get()
		ApplyWin11WindowAttributes(sw.Hwnd, ResolveAppDarkTheme(cfg.ThemeMode), true)
		procSetWindowTextW.Call(sw.Hwnd, uintptr(unsafe.Pointer(u16(core.T(cfg.Language).SettingsTitle))))
		procInvalidateRect.Call(sw.Hwnd, 0, 0)
	}
}

func settingsWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	sw := globalSettings
	if sw == nil {
		r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
		return r
	}

	switch msg {
	case WM_ERASEBKGND:
		return 1

	case WM_GETMINMAXINFO:
		scale := float32(GetWindowDPI(hwnd)) / 96.0
		mmi := (*MINMAXINFO)(unsafe.Pointer(lParam))
		mmi.PtMinTrackSize.X = int32(690 * scale)
		mmi.PtMinTrackSize.Y = int32(480 * scale)
		return 0

	case WM_SIZE:
		sw.openDD = nil
		procInvalidateRect.Call(hwnd, 0, 0)
		return 0

	case WM_MOUSEWHEEL:
		delta := int16((wParam >> 16) & 0xFFFF)
		if sw.openDD != nil {
			return 0
		}
		if delta < 0 {
			sw.scrollY += 28
		} else if delta > 0 {
			sw.scrollY -= 28
			if sw.scrollY < 0 {
				sw.scrollY = 0
			}
		}
		procInvalidateRect.Call(hwnd, 0, 0)
		return 0

	case WM_CTLCOLOREDIT:
		hdcEdit := wParam
		cfg := sw.App.Service.Config.Get()
		dark := ResolveAppDarkTheme(cfg.ThemeMode)
		if sw.editBgBrush == 0 || sw.lastEditDark != dark {
			if sw.editBgBrush != 0 {
				procDeleteObject.Call(sw.editBgBrush)
			}
			sw.lastEditDark = dark
			if dark {
				// COLORREF 0x00BBGGRR for RGB(20, 23, 29)
				sw.editBgBrush, _, _ = procCreateSolidBrush.Call(0x001D1714)
			} else {
				sw.editBgBrush, _, _ = procCreateSolidBrush.Call(0x00FFFFFF)
			}
		}
		if dark {
			procSetTextColor.Call(hdcEdit, 0x00FAF6F3)
			procSetBkColor.Call(hdcEdit, 0x001D1714)
		} else {
			procSetTextColor.Call(hdcEdit, 0x00291E17)
			procSetBkColor.Call(hdcEdit, 0x00FFFFFF)
		}
		return sw.editBgBrush

	case WM_UPDATE_DONE:
		sw.Invalidate()
		return 0

	case WM_CLOSE:
		sw.openDD = nil
		procShowWindow.Call(hwnd, SW_HIDE)
		return 0

	case WM_SETCURSOR:
		// 非客户区边框（拉伸箭头）交给系统默认处理，客户区悬停按钮时显示手型光标
		if (lParam&0xFFFF) == 1 && sw.hoverID != "" {
			hand, _, _ := procLoadCursorW.Call(0, IDC_HAND)
			procSetCursor.Call(hand)
			return 1
		}
		r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
		return r

	case WM_MOUSEMOVE:
		mx := float32(int16(lParam & 0xFFFF))
		my := float32(int16((lParam >> 16) & 0xFFFF))
		newHover := ""
		// Check open dropdown items first
		for _, z := range sw.ddZones {
			if z.Contains(mx, my) {
				newHover = z.ID
				break
			}
		}
		if newHover == "" && sw.openDD == nil {
			for _, z := range sw.zones {
				if z.Contains(mx, my) {
					newHover = z.ID
					break
				}
			}
		}
		if newHover != "" {
			hand, _, _ := procLoadCursorW.Call(0, IDC_HAND)
			procSetCursor.Call(hand)
		}
		if newHover != sw.hoverID {
			sw.hoverID = newHover
			procInvalidateRect.Call(hwnd, 0, 0)
		}
		return 0

	case WM_LBUTTONUP:
		mx := float32(int16(lParam & 0xFFFF))
		my := float32(int16((lParam >> 16) & 0xFFFF))
		if sw.openDD != nil {
			for _, z := range sw.ddZones {
				if z.Contains(mx, my) && z.OnClick != nil {
					z.OnClick()
					return 0
				}
			}
			sw.openDD = nil
			procInvalidateRect.Call(hwnd, 0, 0)
			return 0
		}
		for _, z := range sw.zones {
			if z.Contains(mx, my) && z.OnClick != nil {
				z.OnClick()
				break
			}
		}
		return 0

	case WM_PAINT:
		var ps PAINTSTRUCT
		hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		sw.paint(hdc)
		procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0
	}

	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}

func (sw *SettingsWindow) showSavedToast(msg string) {
	sw.toastMsg = msg
	sw.toastUntil = time.Now().Add(2600 * time.Millisecond)
	sw.Invalidate()
}

func (sw *SettingsWindow) paint(hdc uintptr) {
	var rc RECT
	procGetClientRect.Call(sw.Hwnd, uintptr(unsafe.Pointer(&rc)))
	w := rc.Right - rc.Left
	h := rc.Bottom - rc.Top
	if w <= 0 || h <= 0 {
		return
	}

	surf := NewMemorySurface(w, h)
	defer surf.Destroy()

	cfg := sw.App.Service.Config.Get()
	dark := ResolveAppDarkTheme(cfg.ThemeMode)
	pal := GetPalette(dark)
	txt := core.T(cfg.Language)
	scale := float32(GetWindowDPI(sw.Hwnd)) / 96.0

	cv := NewCanvas(surf.HDC, false)
	cv.Clear(pal.BgWindow)
	sw.zones = sw.zones[:0]
	sw.ddZones = sw.ddZones[:0]

	// Hide child EDIT controls by default; individual tabs position & show only when active and no dropdown covers them
	showNameEdit := false
	showPollEdit := false

	// Left Navigation Sidebar
	sideW := float32(205) * scale
	cv.FillRect(0, 0, sideW, float32(h), pal.BgCard)
	cv.DrawLine(sideW, 0, sideW, float32(h), 1, pal.Border)

	logo := sw.App.logoLightBmp
	if dark {
		logo = sw.App.logoDarkBmp
	}
	cv.DrawBitmap(logo, 18*scale, 18*scale, 30*scale, 30*scale)
	cv.DrawText("AI Usage Monitor", RectF{X: 56 * scale, Y: 16 * scale, Width: sideW - 64*scale, Height: 20 * scale}, 13*scale, true, pal.TextPrimary, 0, 1, true)
	cv.DrawText("v"+core.AppVersion+" · Win10/11", RectF{X: 56 * scale, Y: 34 * scale, Width: sideW - 64*scale, Height: 16 * scale}, 10.5*scale, false, pal.TextMuted, 0, 1, true)

	tabs := []string{txt.TabModels, txt.TabTaskbar, txt.TabCalibration, txt.TabGeneral}
	for i, label := range tabs {
		idx := i
		ty := (72 + float32(i)*44) * scale
		r := RectF{X: 12 * scale, Y: ty, Width: sideW - 24*scale, Height: 38 * scale}
		id := fmt.Sprintf("tab_%d", idx)
		if sw.activeTab == idx {
			cv.FillRoundRect(r.X, r.Y, r.Width, r.Height, 7*scale, NewARGB(38, 22, 185, 121))
			cv.FillRoundRect(r.X, r.Y+8*scale, 3.5*scale, r.Height-16*scale, 2*scale, pal.Accent)
			cv.DrawText(label, RectF{X: r.X + 14*scale, Y: r.Y, Width: r.Width - 20*scale, Height: r.Height}, 12.5*scale, true, pal.Accent, 0, 1, true)
		} else {
			if sw.hoverID == id {
				cv.FillRoundRect(r.X, r.Y, r.Width, r.Height, 7*scale, pal.BgCardHover)
			}
			cv.DrawText(label, RectF{X: r.X + 14*scale, Y: r.Y, Width: r.Width - 20*scale, Height: r.Height}, 12.5*scale, false, pal.TextPrimary, 0, 1, true)
		}
		sw.zones = append(sw.zones, HitZone{
			ID:     id,
			Bounds: r,
			OnClick: func() {
				sw.activeTab = idx
				sw.scrollY = 0
				sw.openDD = nil
				sw.loadSelectedModelNameIntoEdit()
				sw.loadPollSecIntoEdit()
				sw.Invalidate()
			},
		})
	}

	cx := sideW + 24*scale
	cw := float32(w) - cx - 24*scale
	cy := 20*scale - sw.scrollY
	botY := float32(h) - 52*scale

	switch sw.activeTab {
	case 0:
		showNameEdit = sw.paintTabModels(cv, cx, cy, cw, botY, scale, cfg, txt, pal)
	case 1:
		sw.paintTabTaskbar(cv, cx, cy, cw, scale, cfg, txt, pal)
	case 2:
		showPollEdit = sw.paintTabCalibration(cv, cx, cy, cw, botY, scale, cfg, txt, pal)
	case 3:
		sw.paintTabGeneral(cv, cx, cy, cw, scale, cfg, txt, pal)
	}

	if sw.openDD != nil {
		showNameEdit = false
		showPollEdit = false
	}
	if sw.EditNameHwnd != 0 {
		if showNameEdit {
			procShowWindow.Call(sw.EditNameHwnd, SW_SHOW)
		} else {
			procShowWindow.Call(sw.EditNameHwnd, SW_HIDE)
		}
	}
	if sw.EditPollHwnd != 0 {
		if showPollEdit {
			procShowWindow.Call(sw.EditPollHwnd, SW_SHOW)
		} else {
			procShowWindow.Call(sw.EditPollHwnd, SW_HIDE)
		}
	}

	// Bottom Footer Bar (masks scrolled content cleanly)
	cv.FillRect(sideW+1, botY, float32(w)-sideW, float32(h)-botY, pal.BgWindow)
	cv.DrawLine(sideW, botY, float32(w), botY, 1, pal.Border)
	if time.Now().Before(sw.toastUntil) && sw.toastMsg != "" {
		cv.DrawText("✓ "+sw.toastMsg, RectF{X: cx, Y: botY + 10*scale, Width: cw - 145*scale, Height: 32 * scale}, 12*scale, false, pal.Accent, 0, 1, true)
	}

	saveR := RectF{X: float32(w) - 148*scale, Y: botY + 10*scale, Width: 124 * scale, Height: 32 * scale}
	saveCol := pal.Accent
	if sw.hoverID == "btn_save" {
		saveCol = pal.AccentHover
	}
	cv.FillRoundRect(saveR.X, saveR.Y, saveR.Width, saveR.Height, 6*scale, saveCol)
	cv.DrawText(txt.BtnSaveClose, saveR, 12.5*scale, true, RGB(255, 255, 255), 1, 1, true)
	sw.zones = append(sw.zones, HitZone{
		ID:     "btn_save",
		Bounds: saveR,
		OnClick: func() {
			sw.applyPendingEdits(txt)
			core.InvalidateAgyCache()
			sw.App.Service.RefreshAll(false)
			sw.showSavedToast(txt.SavedToast)
		},
	})

	// Paint open popup dropdown overlay on top of everything
	if sw.openDD != nil {
		sw.paintDropdownOverlay(cv, float32(h), scale, pal)
	}

	cv.Close()
	BitBltSurface(hdc, surf)
}

func (sw *SettingsWindow) applyPendingEdits(txt core.Texts) {
	if sw.activeTab == 0 && sw.EditNameHwnd != 0 {
		newName := getEditText(sw.EditNameHwnd)
		if newName != "" {
			sel := sw.selectedIdx
			_ = sw.App.Service.Config.Update(func(c *core.AppConfig) {
				if sel >= 0 && sel < len(c.Models) {
					c.Models[sel].ShortLabel = newName
				}
			})
		}
	}
	if sw.activeTab == 2 && sw.EditPollHwnd != 0 {
		if sec, err := strconv.Atoi(getEditText(sw.EditPollHwnd)); err == nil && sec >= 5 && sec <= 3600 {
			_ = sw.App.Service.Config.Update(func(c *core.AppConfig) {
				c.RefreshIntervalSec = sec
			})
		}
	}
}

func (sw *SettingsWindow) drawDropdownSelect(cv *Canvas, id, label, currentVal string, options []DropdownOption, x, y, w, boxW, scale float32, pal ThemePalette, onSelect func(string)) float32 {
	rowH := 34 * scale
	if label != "" {
		cv.DrawText(label, RectF{X: x, Y: y, Width: w - boxW - 12*scale, Height: rowH}, 12.5*scale, false, pal.TextPrimary, 0, 1, true)
	}

	bx := x + w - boxW
	if label == "" {
		bx = x
	}
	boxR := RectF{X: bx, Y: y + 2*scale, Width: boxW, Height: rowH - 4*scale}

	curLabel := currentVal
	for _, opt := range options {
		if opt.Value == currentVal {
			curLabel = opt.Label
			break
		}
	}

	bg := pal.BgInput
	if sw.hoverID == id {
		bg = pal.BgCardHover
	}
	cv.FillRoundRect(boxR.X, boxR.Y, boxR.Width, boxR.Height, 6*scale, bg)
	borderCol := pal.Border
	if sw.openDD != nil && sw.openDD.ID == id {
		borderCol = pal.Accent
	}
	cv.StrokeRoundRect(boxR.X, boxR.Y, boxR.Width, boxR.Height, 6*scale, 1, borderCol)
	cv.DrawText(curLabel, RectF{X: boxR.X + 10*scale, Y: boxR.Y, Width: boxR.Width - 28*scale, Height: boxR.Height}, 12*scale, false, pal.TextPrimary, 0, 1, true)
	cv.DrawText("▾", RectF{X: boxR.X + boxR.Width - 22*scale, Y: boxR.Y, Width: 18 * scale, Height: boxR.Height}, 12*scale, true, pal.TextMuted, 1, 1, true)

	optsCopy := make([]DropdownOption, len(options))
	copy(optsCopy, options)

	sw.zones = append(sw.zones, HitZone{
		ID:     id,
		Bounds: boxR,
		OnClick: func() {
			sw.openDD = &activeDropdown{
				ID:       id,
				BoxRect:  boxR,
				Options:  optsCopy,
				Selected: currentVal,
				OnSelect: onSelect,
			}
			sw.Invalidate()
		},
	})
	return y + rowH + 6*scale
}

func (sw *SettingsWindow) paintDropdownOverlay(cv *Canvas, winH, scale float32, pal ThemePalette) {
	dd := sw.openDD
	if dd == nil || len(dd.Options) == 0 {
		return
	}
	itemH := 30 * scale
	menuH := float32(len(dd.Options))*itemH + 8*scale
	menuX := dd.BoxRect.X
	menuW := dd.BoxRect.Width
	menuY := dd.BoxRect.Y + dd.BoxRect.Height + 3*scale
	if menuY+menuH > winH-12*scale && dd.BoxRect.Y-menuH > 8*scale {
		menuY = dd.BoxRect.Y - menuH - 3*scale
	}

	// Subtle shadow + crisp menu container
	cv.FillRoundRect(menuX+2*scale, menuY+3*scale, menuW, menuH, 7*scale, NewARGB(70, 0, 0, 0))
	cv.FillRoundRect(menuX, menuY, menuW, menuH, 7*scale, pal.BgCard)
	cv.StrokeRoundRect(menuX, menuY, menuW, menuH, 7*scale, 1, pal.Accent)

	iy := menuY + 4*scale
	for i, opt := range dd.Options {
		val := opt.Value
		itemID := fmt.Sprintf("dd_item_%d", i)
		ir := RectF{X: menuX + 4*scale, Y: iy, Width: menuW - 8*scale, Height: itemH}

		isSel := val == dd.Selected
		if sw.hoverID == itemID {
			cv.FillRoundRect(ir.X, ir.Y, ir.Width, ir.Height, 5*scale, pal.BgCardHover)
		} else if isSel {
			cv.FillRoundRect(ir.X, ir.Y, ir.Width, ir.Height, 5*scale, NewARGB(38, 22, 185, 121))
		}

		fg := pal.TextPrimary
		if isSel {
			fg = pal.Accent
		}
		prefix := "   "
		if isSel {
			prefix = "✓ "
		}
		cv.DrawText(prefix+opt.Label, RectF{X: ir.X + 6*scale, Y: ir.Y, Width: ir.Width - 12*scale, Height: ir.Height}, 12*scale, isSel, fg, 0, 1, true)

		cb := dd.OnSelect
		sw.ddZones = append(sw.ddZones, HitZone{
			ID:     itemID,
			Bounds: ir,
			OnClick: func() {
				sw.openDD = nil
				if cb != nil {
					cb(val)
				}
				sw.Invalidate()
			},
		})
		iy += itemH
	}
}

func (sw *SettingsWindow) drawCheckbox(cv *Canvas, id string, x, y, w, scale float32, checked bool, label string, pal ThemePalette, onToggle func()) float32 {
	rowH := 29 * scale
	r := RectF{X: x, Y: y, Width: w, Height: rowH}
	boxSz := 18 * scale
	by := y + (rowH-boxSz)/2
	if checked {
		cv.FillRoundRect(x, by, boxSz, boxSz, 4*scale, pal.Accent)
		cv.DrawText("✓", RectF{X: x, Y: by - 1*scale, Width: boxSz, Height: boxSz}, 12.5*scale, true, RGB(255, 255, 255), 1, 1, true)
	} else {
		bg := pal.BgInput
		if sw.hoverID == id {
			bg = pal.BgCardHover
		}
		cv.FillRoundRect(x, by, boxSz, boxSz, 4*scale, bg)
		cv.StrokeRoundRect(x, by, boxSz, boxSz, 4*scale, 1.2, pal.Border)
	}
	cv.DrawText(label, RectF{X: x + boxSz + 10*scale, Y: y, Width: w - boxSz - 12*scale, Height: rowH}, 12*scale, false, pal.TextPrimary, 0, 1, true)
	sw.zones = append(sw.zones, HitZone{ID: id, Bounds: r, OnClick: onToggle})
	return y + rowH + 4*scale
}

func (sw *SettingsWindow) drawStepperRow(cv *Canvas, idPrefix, label, valText string, x, y, w, scale float32, pal ThemePalette, onDec, onInc func()) float32 {
	rowH := 33 * scale
	cv.DrawText(label, RectF{X: x, Y: y, Width: w * 0.60, Height: rowH}, 12.5*scale, false, pal.TextPrimary, 0, 1, true)

	btnW := 30 * scale
	valW := 86 * scale
	rightX := x + w - (btnW*2 + valW + 8*scale)

	decR := RectF{X: rightX, Y: y + 3*scale, Width: btnW, Height: rowH - 6*scale}
	decBg := pal.BgCard
	if sw.hoverID == idPrefix+"_dec" {
		decBg = pal.BgCardHover
	}
	cv.FillRoundRect(decR.X, decR.Y, decR.Width, decR.Height, 5*scale, decBg)
	cv.StrokeRoundRect(decR.X, decR.Y, decR.Width, decR.Height, 5*scale, 1, pal.Border)
	cv.DrawText("−", decR, 14*scale, true, pal.TextPrimary, 1, 1, true)
	sw.zones = append(sw.zones, HitZone{ID: idPrefix + "_dec", Bounds: decR, OnClick: onDec})

	valR := RectF{X: decR.X + btnW + 4*scale, Y: y + 3*scale, Width: valW, Height: rowH - 6*scale}
	cv.FillRoundRect(valR.X, valR.Y, valR.Width, valR.Height, 5*scale, pal.BgInput)
	cv.StrokeRoundRect(valR.X, valR.Y, valR.Width, valR.Height, 5*scale, 1, pal.Border)
	cv.DrawText(valText, valR, 12*scale, true, pal.Accent, 1, 1, true)

	incR := RectF{X: valR.X + valW + 4*scale, Y: y + 3*scale, Width: btnW, Height: rowH - 6*scale}
	incBg := pal.BgCard
	if sw.hoverID == idPrefix+"_inc" {
		incBg = pal.BgCardHover
	}
	cv.FillRoundRect(incR.X, incR.Y, incR.Width, incR.Height, 5*scale, incBg)
	cv.StrokeRoundRect(incR.X, incR.Y, incR.Width, incR.Height, 5*scale, 1, pal.Border)
	cv.DrawText("+", incR, 14*scale, true, pal.TextPrimary, 1, 1, true)
	sw.zones = append(sw.zones, HitZone{ID: idPrefix + "_inc", Bounds: incR, OnClick: onInc})

	return y + rowH + 5*scale
}

// Tab 1: Models, Order & Custom Display Name
func (sw *SettingsWindow) paintTabModels(cv *Canvas, cx, cy, cw, botY, scale float32, cfg core.AppConfig, txt core.Texts, pal ThemePalette) bool {
	cv.DrawText(txt.TabModels, RectF{X: cx, Y: cy, Width: cw, Height: 24 * scale}, 16*scale, true, pal.TextPrimary, 0, 1, true)
	cy += 26 * scale
	cv.DrawText(txt.ModelsSectionDesc, RectF{X: cx, Y: cy, Width: cw, Height: 34 * scale}, 11.5*scale, false, pal.TextMuted, 0, 0, false)
	cy += 36 * scale

	drawBtn := func(id, label string, bx, by float32, accent bool, onClick func()) float32 {
		bw := cv.MeasureTextWidth(label, 11.5*scale, accent) + 22*scale
		r := RectF{X: bx, Y: by, Width: bw, Height: 28 * scale}
		bg := pal.BgCard
		fg := pal.TextPrimary
		if accent {
			bg = pal.Accent
			fg = RGB(255, 255, 255)
			if sw.hoverID == id {
				bg = pal.AccentHover
			}
		} else if sw.hoverID == id {
			bg = pal.BgCardHover
		}
		cv.FillRoundRect(r.X, r.Y, r.Width, r.Height, 6*scale, bg)
		if !accent {
			cv.StrokeRoundRect(r.X, r.Y, r.Width, r.Height, 6*scale, 1, pal.Border)
		}
		cv.DrawText(label, r, 11.5*scale, accent, fg, 1, 1, true)
		sw.zones = append(sw.zones, HitZone{ID: id, Bounds: r, OnClick: onClick})
		return bx + bw + 8*scale
	}

	nx := drawBtn("btn_up", txt.BtnMoveUp, cx, cy, false, func() {
		if sw.selectedIdx > 0 && sw.selectedIdx < len(cfg.Models) {
			sel := sw.selectedIdx
			_ = sw.App.Service.Config.Update(func(c *core.AppConfig) {
				c.Models[sel-1], c.Models[sel] = c.Models[sel], c.Models[sel-1]
				for i := range c.Models {
					c.Models[i].Order = i
				}
			})
			sw.selectedIdx--
			sw.loadSelectedModelNameIntoEdit()
			sw.App.Service.RefreshAll(false)
			sw.showSavedToast(txt.SavedToast)
		}
	})
	_ = drawBtn("btn_down", txt.BtnMoveDown, nx, cy, false, func() {
		if sw.selectedIdx >= 0 && sw.selectedIdx < len(cfg.Models)-1 {
			sel := sw.selectedIdx
			_ = sw.App.Service.Config.Update(func(c *core.AppConfig) {
				c.Models[sel+1], c.Models[sel] = c.Models[sel], c.Models[sel+1]
				for i := range c.Models {
					c.Models[i].Order = i
				}
			})
			sw.selectedIdx++
			sw.loadSelectedModelNameIntoEdit()
			sw.App.Service.RefreshAll(false)
			sw.showSavedToast(txt.SavedToast)
		}
	})
	cy += 35 * scale

	// Table Header (responsive column widths proportional to cw!)
	cv.FillRoundRect(cx, cy, cw, 27*scale, 6*scale, pal.BgCard)
	colOrderX := cx + 48*scale
	colModelX := cx + 94*scale
	colNameX := cx + cw*0.48
	colStatX := cx + cw*0.74

	cv.DrawText(txt.ColShow, RectF{X: cx + 10*scale, Y: cy, Width: 38 * scale, Height: 27 * scale}, 11*scale, true, pal.TextMuted, 0, 1, true)
	cv.DrawText(txt.ColOrder, RectF{X: colOrderX, Y: cy, Width: 44 * scale, Height: 27 * scale}, 11*scale, true, pal.TextMuted, 0, 1, true)
	cv.DrawText(txt.ColModelName, RectF{X: colModelX, Y: cy, Width: colNameX - colModelX - 8*scale, Height: 27 * scale}, 11*scale, true, pal.TextMuted, 0, 1, true)
	cv.DrawText(txt.ColDisplayName, RectF{X: colNameX, Y: cy, Width: colStatX - colNameX - 8*scale, Height: 27 * scale}, 11*scale, true, pal.TextMuted, 0, 1, true)
	cv.DrawText(txt.ColStatus, RectF{X: colStatX, Y: cy, Width: cx + cw - colStatX - 10*scale, Height: 27 * scale}, 11*scale, true, pal.TextMuted, 2, 1, true)
	cy += 32 * scale

	snaps := sw.App.Service.AllSnapshots()
	snapMap := make(map[string]core.QuotaSnapshot)
	for _, s := range snaps {
		snapMap[s.ModelID] = s
	}

	for i, m := range cfg.Models {
		idx := i
		modelID := m.ID
		rowH := 40 * scale
		r := RectF{X: cx, Y: cy, Width: cw, Height: rowH}
		bg := pal.BgCard
		if sw.selectedIdx == idx {
			bg = NewARGB(32, 22, 185, 121)
		} else if sw.hoverID == fmt.Sprintf("mrow_%d", idx) {
			bg = pal.BgCardHover
		}
		cv.FillRoundRect(r.X, r.Y, r.Width, r.Height, 7*scale, bg)
		borderCol := pal.Border
		if sw.selectedIdx == idx {
			borderCol = pal.Accent
		}
		cv.StrokeRoundRect(r.X, r.Y, r.Width, r.Height, 7*scale, 1, borderCol)

		boxSz := 18 * scale
		bx := cx + 13*scale
		by := cy + (rowH-boxSz)/2
		if m.Enabled {
			cv.FillRoundRect(bx, by, boxSz, boxSz, 4*scale, pal.Accent)
			cv.DrawText("✓", RectF{X: bx, Y: by - 1*scale, Width: boxSz, Height: boxSz}, 12.5*scale, true, RGB(255, 255, 255), 1, 1, true)
		} else {
			cv.FillRoundRect(bx, by, boxSz, boxSz, 4*scale, pal.BgInput)
			cv.StrokeRoundRect(bx, by, boxSz, boxSz, 4*scale, 1.2, pal.Border)
		}

		sw.zones = append(sw.zones, HitZone{
			ID:     fmt.Sprintf("mchk_%d", idx),
			Bounds: RectF{X: cx, Y: cy, Width: 46 * scale, Height: rowH},
			OnClick: func() {
				sw.selectedIdx = idx
				sw.loadSelectedModelNameIntoEdit()
				_ = sw.App.Service.Config.Update(func(c *core.AppConfig) {
					for j := range c.Models {
						if c.Models[j].ID == modelID {
							c.Models[j].Enabled = !c.Models[j].Enabled
						}
					}
				})
				sw.App.Service.RefreshAll(false)
				sw.showSavedToast(txt.SavedToast)
			},
		})

		cv.DrawText(fmt.Sprintf("#%d", idx+1), RectF{X: colOrderX, Y: cy, Width: 42 * scale, Height: rowH}, 11.5*scale, true, pal.TextMuted, 0, 1, true)
		cv.DrawText(m.DisplayName, RectF{X: colModelX, Y: cy, Width: colNameX - colModelX - 8*scale, Height: rowH}, 12*scale, true, pal.TextPrimary, 0, 1, true)
		cv.DrawText(m.ShortLabel, RectF{X: colNameX, Y: cy, Width: colStatX - colNameX - 8*scale, Height: rowH}, 12*scale, false, pal.Accent, 0, 1, true)

		if s, ok := snapMap[m.ID]; ok {
			qStr := fmt.Sprintf("W:%.0f%% · 5H:%.0f%%", s.WeeklyPct, s.FiveHourPct)
			cv.DrawText(qStr, RectF{X: colStatX, Y: cy, Width: cx + cw - colStatX - 10*scale, Height: rowH}, 11.5*scale, false, pal.TextMuted, 2, 1, true)
		}

		sw.zones = append(sw.zones, HitZone{
			ID:     fmt.Sprintf("mrow_%d", idx),
			Bounds: RectF{X: cx + 46*scale, Y: cy, Width: cw - 46*scale, Height: rowH},
			OnClick: func() {
				sw.selectedIdx = idx
				sw.loadSelectedModelNameIntoEdit()
				sw.Invalidate()
			},
		})
		cy += rowH + 6*scale
	}

	// Custom Display Name Editor Bar for Selected Model
	cy += 6 * scale
	editCardH := 52 * scale
	cv.FillRoundRect(cx, cy, cw, editCardH, 8*scale, pal.BgCard)
	cv.StrokeRoundRect(cx, cy, cw, editCardH, 8*scale, 1, pal.Border)

	lblW := cv.MeasureTextWidth(txt.LblCustomDisplayName, 12*scale, true) + 12*scale
	cv.DrawText(txt.LblCustomDisplayName, RectF{X: cx + 12*scale, Y: cy, Width: lblW, Height: editCardH}, 12*scale, true, pal.TextPrimary, 0, 1, true)

	editX := int32(cx + 14*scale + lblW)
	editY := int32(cy + 12*scale)
	editW := int32(165 * scale)
	editH := int32(28 * scale)
	showEdit := float32(editY+editH) < botY-4*scale && editY > 8
	if sw.EditNameHwnd != 0 && showEdit {
		procMoveWindow.Call(sw.EditNameHwnd, uintptr(editX), uintptr(editY), uintptr(editW), uintptr(editH), 1)
	}

	btnStartX := float32(editX+editW) + 10*scale
	afterApply := drawBtn("btn_apply_name", txt.BtnApplyName, btnStartX, cy+12*scale, true, func() {
		newName := getEditText(sw.EditNameHwnd)
		if newName != "" && sw.selectedIdx >= 0 && sw.selectedIdx < len(cfg.Models) {
			selID := cfg.Models[sw.selectedIdx].ID
			_ = sw.App.Service.Config.Update(func(c *core.AppConfig) {
				for j := range c.Models {
					if c.Models[j].ID == selID {
						c.Models[j].ShortLabel = newName
					}
				}
			})
			sw.App.Service.RefreshAll(false)
			sw.showSavedToast(txt.SavedToast)
		}
	})
	_ = drawBtn("btn_reset_name", txt.BtnResetName, afterApply, cy+12*scale, false, func() {
		if sw.selectedIdx >= 0 && sw.selectedIdx < len(cfg.Models) {
			selID := cfg.Models[sw.selectedIdx].ID
			defName := core.DefaultShortLabel(selID)
			_ = sw.App.Service.Config.Update(func(c *core.AppConfig) {
				for j := range c.Models {
					if c.Models[j].ID == selID {
						c.Models[j].ShortLabel = defName
					}
				}
			})
			procSetWindowTextW.Call(sw.EditNameHwnd, uintptr(unsafe.Pointer(u16(defName))))
			sw.App.Service.RefreshAll(false)
			sw.showSavedToast(txt.SavedToast)
		}
	})

	return showEdit
}

// Tab 2: Taskbar Appearance, Font, Presets & Position (No yellow/red thresholds, no TrafficMonitor mentions)
func (sw *SettingsWindow) paintTabTaskbar(cv *Canvas, cx, cy, cw, scale float32, cfg core.AppConfig, txt core.Texts, pal ThemePalette) {
	cv.DrawText(txt.TaskbarMetricsHeader, RectF{X: cx, Y: cy, Width: cw, Height: 24 * scale}, 15*scale, true, pal.TextPrimary, 0, 1, true)
	cy += 28 * scale

	cy = sw.drawCheckbox(cv, "chk_weekly", cx, cy, cw, scale, cfg.ShowWeekly, txt.OptShowWeekly, pal, func() {
		_ = sw.App.Service.Config.Update(func(c *core.AppConfig) { c.ShowWeekly = !c.ShowWeekly })
		sw.App.Service.NotifyChanged()
		sw.showSavedToast(txt.SavedToast)
	})
	cy = sw.drawCheckbox(cv, "chk_5h", cx, cy, cw, scale, cfg.ShowFiveHours, txt.OptShowFiveHours, pal, func() {
		_ = sw.App.Service.Config.Update(func(c *core.AppConfig) { c.ShowFiveHours = !c.ShowFiveHours })
		sw.App.Service.NotifyChanged()
		sw.showSavedToast(txt.SavedToast)
	})
	cy = sw.drawCheckbox(cv, "chk_refresh_rem", cx, cy, cw, scale, cfg.ShowRefreshTime, txt.OptShowRefreshTime, pal, func() {
		_ = sw.App.Service.Config.Update(func(c *core.AppConfig) { c.ShowRefreshTime = !c.ShowRefreshTime })
		sw.App.Service.NotifyChanged()
		sw.showSavedToast(txt.SavedToast)
	})
	cy = sw.drawCheckbox(cv, "chk_single_lbl", cx, cy, cw, scale, cfg.ShowSingleModelLabel, txt.OptShowSingleLabel, pal, func() {
		_ = sw.App.Service.Config.Update(func(c *core.AppConfig) { c.ShowSingleModelLabel = !c.ShowSingleModelLabel })
		sw.App.Service.NotifyChanged()
		sw.showSavedToast(txt.SavedToast)
	})
	cy = sw.drawCheckbox(cv, "chk_en_lbl", cx, cy, cw, scale, cfg.KeepEnglishLabels, txt.OptKeepEnglishLabels, pal, func() {
		_ = sw.App.Service.Config.Update(func(c *core.AppConfig) { c.KeepEnglishLabels = !c.KeepEnglishLabels })
		sw.App.Service.NotifyChanged()
	})

	cy += 10 * scale
	cv.DrawLine(cx, cy, cx+cw, cy, 1, pal.Border)
	cy += 12 * scale

	// Typography & Style Presets
	cv.DrawText(txt.TaskbarFontHeader, RectF{X: cx, Y: cy, Width: cw, Height: 22 * scale}, 14.5*scale, true, pal.TextPrimary, 0, 1, true)
	cy += 28 * scale

	var presetOpts []DropdownOption
	for _, p := range core.TaskbarPresets {
		presetOpts = append(presetOpts, DropdownOption{Value: p.ID, Label: core.PresetDisplayName(cfg.Language, p.ID)})
	}
	if cfg.TaskbarPreset == "custom" {
		presetOpts = append(presetOpts, DropdownOption{Value: "custom", Label: txt.PresetCustom})
	}

	ddW := float32(math.Min(float64(300*scale), float64(cw*0.56)))
	cy = sw.drawDropdownSelect(cv, "dd_preset", txt.LblPreset, cfg.TaskbarPreset, presetOpts, cx, cy, cw, ddW, scale, pal, func(val string) {
		for _, p := range core.TaskbarPresets {
			if p.ID == val {
				pr := p
				_ = sw.App.Service.Config.Update(func(c *core.AppConfig) {
					c.TaskbarPreset = pr.ID
					c.TaskbarFontFamily = pr.FontFamily
					c.TaskbarFontSizePt = pr.FontSizePt
					c.ModelColumnGap = pr.ModelGap
				})
				sw.App.Service.NotifyChanged()
				sw.showSavedToast(txt.SavedToast)
				break
			}
		}
	})

	var fontOpts []DropdownOption
	for _, ff := range core.TaskbarFontFamilies {
		fontOpts = append(fontOpts, DropdownOption{Value: ff, Label: ff})
	}
	cy = sw.drawDropdownSelect(cv, "dd_font", txt.LblFontFamily, cfg.TaskbarFontFamily, fontOpts, cx, cy, cw, ddW, scale, pal, func(val string) {
		_ = sw.App.Service.Config.Update(func(c *core.AppConfig) {
			c.TaskbarFontFamily = val
			c.TaskbarPreset = "custom"
		})
		sw.App.Service.NotifyChanged()
		sw.showSavedToast(txt.SavedToast)
	})

	cy = sw.drawStepperRow(cv, "step_fsize", txt.LblFontSize, fmt.Sprintf("%.1f pt", cfg.TaskbarFontSizePt), cx, cy, cw, scale, pal,
		func() {
			_ = sw.App.Service.Config.Update(func(c *core.AppConfig) {
				if c.TaskbarFontSizePt > 8.0 {
					c.TaskbarFontSizePt = math.Round((c.TaskbarFontSizePt-0.5)*10) / 10
					c.TaskbarPreset = "custom"
				}
			})
			sw.App.Service.NotifyChanged()
		},
		func() {
			_ = sw.App.Service.Config.Update(func(c *core.AppConfig) {
				if c.TaskbarFontSizePt < 16.0 {
					c.TaskbarFontSizePt = math.Round((c.TaskbarFontSizePt+0.5)*10) / 10
					c.TaskbarPreset = "custom"
				}
			})
			sw.App.Service.NotifyChanged()
		},
	)

	cy += 8 * scale
	cv.DrawLine(cx, cy, cx+cw, cy, 1, pal.Border)
	cy += 12 * scale

	// Taskbar Position Adjustment (Only Horizontal Offset & Model Gap!)
	cv.DrawText(txt.TaskbarLayoutHeader, RectF{X: cx, Y: cy, Width: cw, Height: 22 * scale}, 14.5*scale, true, pal.TextPrimary, 0, 1, true)
	cy += 26 * scale

	cy = sw.drawStepperRow(cv, "step_offx", txt.LblHorizontalOffset, fmt.Sprintf("%+d px", cfg.TaskbarOffsetX), cx, cy, cw, scale, pal,
		func() {
			_ = sw.App.Service.Config.Update(func(c *core.AppConfig) { c.TaskbarOffsetX -= 4 })
			sw.App.Service.NotifyChanged()
		},
		func() {
			_ = sw.App.Service.Config.Update(func(c *core.AppConfig) { c.TaskbarOffsetX += 4 })
			sw.App.Service.NotifyChanged()
		},
	)
	_ = sw.drawStepperRow(cv, "step_gap", txt.LblModelGap, fmt.Sprintf("%d px", cfg.ModelColumnGap), cx, cy, cw, scale, pal,
		func() {
			_ = sw.App.Service.Config.Update(func(c *core.AppConfig) {
				if c.ModelColumnGap > 6 {
					c.ModelColumnGap -= 2
				}
			})
			sw.App.Service.NotifyChanged()
		},
		func() {
			_ = sw.App.Service.Config.Update(func(c *core.AppConfig) {
				if c.ModelColumnGap < 48 {
					c.ModelColumnGap += 2
				}
			})
			sw.App.Service.NotifyChanged()
		},
	)
}

// Tab 3: Data Sources, Custom Auto-Fetch Interval & Minute-Accurate Calibration
func (sw *SettingsWindow) paintTabCalibration(cv *Canvas, cx, cy, cw, botY, scale float32, cfg core.AppConfig, txt core.Texts, pal ThemePalette) bool {
	cv.DrawText(txt.TabCalibration, RectF{X: cx, Y: cy, Width: cw, Height: 24 * scale}, 16*scale, true, pal.TextPrimary, 0, 1, true)
	cy += 26 * scale
	cv.DrawText(txt.CalibSectionDesc, RectF{X: cx, Y: cy, Width: cw, Height: 34 * scale}, 11.5*scale, false, pal.TextMuted, 0, 0, false)
	cy += 36 * scale

	// 1. Custom Auto-Fetch Interval Card with editable numeric input + quick presets
	pollCardH := 50 * scale
	cv.FillRoundRect(cx, cy, cw, pollCardH, 8*scale, pal.BgCard)
	cv.StrokeRoundRect(cx, cy, cw, pollCardH, 8*scale, 1, pal.Border)

	lblW := cv.MeasureTextWidth(txt.LblAutoFetchSec, 12*scale, true) + 10*scale
	cv.DrawText(txt.LblAutoFetchSec, RectF{X: cx + 12*scale, Y: cy, Width: lblW, Height: pollCardH}, 12*scale, true, pal.TextPrimary, 0, 1, true)

	editX := int32(cx + 14*scale + lblW)
	editY := int32(cy + 11*scale)
	editW := int32(72 * scale)
	editH := int32(28 * scale)
	showPollEdit := float32(editY+editH) < botY-4*scale && editY > 8
	if sw.EditPollHwnd != 0 && showPollEdit {
		procMoveWindow.Call(sw.EditPollHwnd, uintptr(editX), uintptr(editY), uintptr(editW), uintptr(editH), 1)
	}

	bx := float32(editX+editW) + 8*scale
	appW := cv.MeasureTextWidth(txt.BtnApplyInterval, 11.5*scale, true) + 20*scale
	appR := RectF{X: bx, Y: cy + 11*scale, Width: appW, Height: 28 * scale}
	appBg := pal.Accent
	if sw.hoverID == "btn_apply_poll" {
		appBg = pal.AccentHover
	}
	cv.FillRoundRect(appR.X, appR.Y, appR.Width, appR.Height, 6*scale, appBg)
	cv.DrawText(txt.BtnApplyInterval, appR, 11.5*scale, true, RGB(255, 255, 255), 1, 1, true)
	sw.zones = append(sw.zones, HitZone{
		ID:     "btn_apply_poll",
		Bounds: appR,
		OnClick: func() {
			if sec, err := strconv.Atoi(getEditText(sw.EditPollHwnd)); err == nil && sec >= 5 && sec <= 3600 {
				_ = sw.App.Service.Config.Update(func(c *core.AppConfig) { c.RefreshIntervalSec = sec })
				sw.App.Service.NotifyChanged()
				sw.showSavedToast(txt.SavedToast)
			}
		},
	})
	bx += appW + 10*scale

	for _, presetSec := range []int{15, 30, 60, 300} {
		ps := presetSec
		plbl := fmt.Sprintf("%ds", ps)
		pw := 42 * scale
		if bx+pw > cx+cw-10*scale {
			break
		}
		pr := RectF{X: bx, Y: cy + 11*scale, Width: pw, Height: 28 * scale}
		pActive := cfg.RefreshIntervalSec == ps
		pbg := pal.BgInput
		pfg := pal.TextMuted
		if pActive {
			pbg = NewARGB(42, 22, 185, 121)
			pfg = pal.Accent
		} else if sw.hoverID == fmt.Sprintf("psec_%d", ps) {
			pbg = pal.BgCardHover
		}
		cv.FillRoundRect(pr.X, pr.Y, pr.Width, pr.Height, 5*scale, pbg)
		cv.StrokeRoundRect(pr.X, pr.Y, pr.Width, pr.Height, 5*scale, 1, pal.Border)
		cv.DrawText(plbl, pr, 11*scale, pActive, pfg, 1, 1, true)
		sw.zones = append(sw.zones, HitZone{
			ID:     fmt.Sprintf("psec_%d", ps),
			Bounds: pr,
			OnClick: func() {
				_ = sw.App.Service.Config.Update(func(c *core.AppConfig) { c.RefreshIntervalSec = ps })
				procSetWindowTextW.Call(sw.EditPollHwnd, uintptr(unsafe.Pointer(u16(strconv.Itoa(ps)))))
				sw.App.Service.NotifyChanged()
				sw.showSavedToast(txt.SavedToast)
			},
		})
		bx += pw + 5*scale
	}
	cy += pollCardH + 14*scale

	// 2. Target Model Dropdown
	if sw.calibModelIdx >= len(cfg.Models) {
		sw.calibModelIdx = 0
	}
	var modOpts []DropdownOption
	for i, m := range cfg.Models {
		modOpts = append(modOpts, DropdownOption{
			Value: strconv.Itoa(i),
			Label: fmt.Sprintf("%s (%s)", m.DisplayName, m.ShortLabel),
		})
	}
	ddW := float32(math.Min(float64(310*scale), float64(cw*0.58)))
	cy = sw.drawDropdownSelect(cv, "dd_calib_model", txt.LblSelectModel, strconv.Itoa(sw.calibModelIdx), modOpts, cx, cy, cw, ddW, scale, pal, func(val string) {
		if idx, err := strconv.Atoi(val); err == nil && idx >= 0 && idx < len(cfg.Models) {
			sw.calibModelIdx = idx
		}
	})

	curModel := cfg.Models[sw.calibModelIdx]
	modelID := curModel.ID

	// Source Mode Dropdown
	srcOpts := []DropdownOption{
		{Value: core.SourceModeAuto, Label: txt.SourceAuto},
		{Value: core.SourceModeManual, Label: txt.SourceManual},
	}
	cy = sw.drawDropdownSelect(cv, "dd_src_mode", txt.LblSourceMode, curModel.SourceMode, srcOpts, cx, cy, cw, ddW, scale, pal, func(val string) {
		_ = sw.App.Service.Config.Update(func(c *core.AppConfig) {
			for j := range c.Models {
				if c.Models[j].ID == modelID {
					c.Models[j].SourceMode = val
				}
			}
		})
		core.InvalidateAgyCache()
		sw.App.Service.RefreshAll(false)
	})

	// Show live CLI diagnostic banner for Antigravity models
	if strings.Contains(strings.ToLower(curModel.Platform), "antigravity") && curModel.SourceMode == core.SourceModeAuto {
		agyExe := core.FindAgyExecutable()
		diagR := RectF{X: cx, Y: cy, Width: cw, Height: 32 * scale}
		if agyExe != "" {
			cv.FillRoundRect(diagR.X, diagR.Y, diagR.Width, diagR.Height, 6*scale, NewARGB(32, 22, 185, 121))
			cv.DrawText("✓ Antigravity CLI (agy usage --json): "+agyExe, RectF{X: cx + 10*scale, Y: cy, Width: cw - 20*scale, Height: 32 * scale}, 11*scale, false, pal.Accent, 0, 1, true)
		} else {
			cv.FillRoundRect(diagR.X, diagR.Y, diagR.Width, diagR.Height, 6*scale, pal.BgCard)
			cv.StrokeRoundRect(diagR.X, diagR.Y, diagR.Width, diagR.Height, 6*scale, 1, pal.WarnAmber)
			note := "⚠ Official 'agy' CLI not found — taskbar shows '--' until it is installed & signed in (or switch to manual calibration)."
			if cfg.Language == core.LangZhCN {
				note = "⚠ 未检测到官方 agy CLI：安装并登录后即可与 Antigravity 软件内的额度和刷新时间完全一致（未连接时任务栏显示 --）。"
			}
			btnLbl := core.InstallAgyButtonText(cfg.Language)
			bw := cv.MeasureTextWidth(btnLbl, 11.5*scale, true) + 22*scale
			cv.DrawText(note, RectF{X: cx + 10*scale, Y: cy, Width: cw - bw - 30*scale, Height: 32 * scale}, 10.8*scale, false, pal.TextMuted, 0, 1, true)
			br := RectF{X: cx + cw - bw - 6*scale, Y: cy + 3*scale, Width: bw, Height: 26 * scale}
			bbg := pal.Accent
			if sw.hoverID == "btn_install_agy" {
				bbg = pal.AccentHover
			}
			cv.FillRoundRect(br.X, br.Y, br.Width, br.Height, 6*scale, bbg)
			cv.DrawText(btnLbl, br, 11.5*scale, true, RGB(255, 255, 255), 1, 1, true)
			sw.zones = append(sw.zones, HitZone{ID: "btn_install_agy", Bounds: br, OnClick: func() {
				LaunchOfficialAgyCLIInstaller()
			}})
		}
		cy += 38 * scale
	}

	now := time.Now()
	wRemMinsTotal := int(math.Max(10, math.Round(time.Unix(curModel.WeeklyResetUnix, 0).Sub(now).Minutes())))
	if wRemMinsTotal > 7*24*60 {
		wRemMinsTotal = 7 * 24 * 60
	}
	fRemMins := int(math.Max(1, math.Round(time.Unix(curModel.FiveHourResetUnix, 0).Sub(now).Minutes())))
	if fRemMins > 300 {
		fRemMins = 300
	}

	updateModel := func(fn func(*core.ModelConfig)) {
		_ = sw.App.Service.Config.Update(func(c *core.AppConfig) {
			for j := range c.Models {
				if c.Models[j].ID == modelID {
					fn(&c.Models[j])
				}
			}
		})
		sw.App.Service.RefreshAll(true)
	}

	cy = sw.drawStepperRow(cv, "cal_wpct", txt.LblWeeklyUsedPct, fmt.Sprintf("%.0f%%", curModel.ManualWeeklyPct), cx, cy, cw, scale, pal,
		func() { updateModel(func(m *core.ModelConfig) { m.ManualWeeklyPct = math.Max(0, m.ManualWeeklyPct-1) }) },
		func() { updateModel(func(m *core.ModelConfig) { m.ManualWeeklyPct = math.Min(100, m.ManualWeeklyPct+1) }) },
	)
	cy = sw.drawStepperRow(cv, "cal_fpct", txt.LblFiveHourUsedPct, fmt.Sprintf("%.0f%%", curModel.ManualFiveHourPct), cx, cy, cw, scale, pal,
		func() { updateModel(func(m *core.ModelConfig) { m.ManualFiveHourPct = math.Max(0, m.ManualFiveHourPct-1) }) },
		func() { updateModel(func(m *core.ModelConfig) { m.ManualFiveHourPct = math.Min(100, m.ManualFiveHourPct+1) }) },
	)

	wDays := wRemMinsTotal / (24 * 60)
	wHrs := (wRemMinsTotal % (24 * 60)) / 60
	cy = sw.drawStepperRow(cv, "cal_whrs", txt.LblWeeklyRemHours, fmt.Sprintf("%dd %dh", wDays, wHrs), cx, cy, cw, scale, pal,
		func() {
			nm := wRemMinsTotal - 60
			if nm < 60 {
				nm = 60
			}
			updateModel(func(m *core.ModelConfig) { m.WeeklyResetUnix = time.Now().Add(time.Duration(nm) * time.Minute).Unix() })
		},
		func() {
			nm := wRemMinsTotal + 60
			if nm > 7*24*60 {
				nm = 7 * 24 * 60
			}
			updateModel(func(m *core.ModelConfig) { m.WeeklyResetUnix = time.Now().Add(time.Duration(nm) * time.Minute).Unix() })
		},
	)
	cy = sw.drawStepperRow(cv, "cal_fmin", txt.LblFiveHourRemMins, fmt.Sprintf("%dh %dm", fRemMins/60, fRemMins%60), cx, cy, cw, scale, pal,
		func() {
			nm := fRemMins - 5
			if nm < 1 {
				nm = 1
			}
			updateModel(func(m *core.ModelConfig) { m.FiveHourResetUnix = time.Now().Add(time.Duration(nm) * time.Minute).Unix() })
		},
		func() {
			nm := fRemMins + 5
			if nm > 300 {
				nm = 300
			}
			updateModel(func(m *core.ModelConfig) { m.FiveHourResetUnix = time.Now().Add(time.Duration(nm) * time.Minute).Unix() })
		},
	)

	cy += 6 * scale
	btnW := cv.MeasureTextWidth(txt.BtnAutoScanNow, 12*scale, true) + 28*scale
	scanR := RectF{X: cx, Y: cy, Width: btnW, Height: 31 * scale}
	scanBg := pal.BgCard
	if sw.hoverID == "btn_rescan" {
		scanBg = pal.BgCardHover
	}
	cv.FillRoundRect(scanR.X, scanR.Y, scanR.Width, scanR.Height, 6*scale, scanBg)
	cv.StrokeRoundRect(scanR.X, scanR.Y, scanR.Width, scanR.Height, 6*scale, 1, pal.Accent)
	cv.DrawText(txt.BtnAutoScanNow, scanR, 12*scale, true, pal.Accent, 1, 1, true)
	sw.zones = append(sw.zones, HitZone{
		ID:     "btn_rescan",
		Bounds: scanR,
		OnClick: func() {
			core.InvalidateAgyCache()
			sw.App.Service.RefreshAll(true)
			sw.showSavedToast(txt.SavedToast)
		},
	})

	return showPollEdit
}

// Tab 4: General (Language Dropdown, Theme Dropdown, AutoStart) & About (Version, GitHub Link, Check Updates)
func (sw *SettingsWindow) paintTabGeneral(cv *Canvas, cx, cy, cw, scale float32, cfg core.AppConfig, txt core.Texts, pal ThemePalette) {
	cv.DrawText(txt.GeneralHeader, RectF{X: cx, Y: cy, Width: cw, Height: 24 * scale}, 16*scale, true, pal.TextPrimary, 0, 1, true)
	cy += 32 * scale

	ddW := float32(math.Min(float64(250*scale), float64(cw*0.50)))

	// 1. Language Dropdown (Default English, compact single dropdown — never tiled!)
	var langOpts []DropdownOption
	for _, opt := range core.SupportedLanguages {
		langOpts = append(langOpts, DropdownOption{Value: opt.Code, Label: opt.Label})
	}
	cy = sw.drawDropdownSelect(cv, "dd_lang", txt.LblLanguage, cfg.Language, langOpts, cx, cy, cw, ddW, scale, pal, func(val string) {
		_ = sw.App.Service.Config.Update(func(c *core.AppConfig) { c.Language = val })
		sw.updateStatus = ""
		sw.App.Service.NotifyChanged()
		sw.showSavedToast(core.T(val).SavedToast)
	})

	// 2. Theme Mode Dropdown
	themeOpts := []DropdownOption{
		{Value: core.ThemeModeSystem, Label: txt.ThemeSystem},
		{Value: core.ThemeModeLight, Label: txt.ThemeLight},
		{Value: core.ThemeModeDark, Label: txt.ThemeDark},
	}
	cy = sw.drawDropdownSelect(cv, "dd_theme", txt.LblThemeMode, cfg.ThemeMode, themeOpts, cx, cy, cw, ddW, scale, pal, func(val string) {
		_ = sw.App.Service.Config.Update(func(c *core.AppConfig) { c.ThemeMode = val })
		sw.App.Service.NotifyChanged()
		sw.showSavedToast(txt.SavedToast)
	})

	cy += 6 * scale
	cy = sw.drawCheckbox(cv, "chk_autostart", cx, cy, cw, scale, cfg.AutoStart, txt.OptAutoStart, pal, func() {
		var next bool
		_ = sw.App.Service.Config.Update(func(c *core.AppConfig) {
			c.AutoStart = !c.AutoStart
			next = c.AutoStart
		})
		if exePath, err := osExecutablePath(); err == nil {
			SetAutoStartRegistry(next, exePath)
		}
		sw.showSavedToast(txt.SavedToast)
	})

	cy += 16 * scale
	cv.DrawLine(cx, cy, cx+cw, cy, 1, pal.Border)
	cy += 16 * scale

	// 3. About, GitHub Repository & Check for Updates Card
	cv.DrawText(txt.AboutSectionHeader, RectF{X: cx, Y: cy, Width: cw, Height: 22 * scale}, 15*scale, true, pal.TextPrimary, 0, 1, true)
	cy += 28 * scale

	cardH := 152 * scale
	cv.FillRoundRect(cx, cy, cw, cardH, 9*scale, pal.BgCard)
	cv.StrokeRoundRect(cx, cy, cw, cardH, 9*scale, 1, pal.Border)

	inX := cx + 16*scale
	inW := cw - 32*scale
	iy := cy + 14*scale

	// Version Row
	cv.DrawText(txt.LblCurrentVersion+"  AI Models Usage Monitor v"+core.AppVersion, RectF{X: inX, Y: iy, Width: inW, Height: 22 * scale}, 12.5*scale, true, pal.TextPrimary, 0, 1, true)
	iy += 28 * scale

	// GitHub Link Row (clickable)
	ghLabel := txt.LblGitHubRepo + "  " + core.GitHubRepoURL
	ghR := RectF{X: inX, Y: iy, Width: inW, Height: 22 * scale}
	ghCol := pal.Accent
	if sw.hoverID == "lnk_github" {
		ghCol = pal.AccentHover
	}
	cv.DrawText(ghLabel, ghR, 12*scale, false, ghCol, 0, 1, true)
	sw.zones = append(sw.zones, HitZone{
		ID:     "lnk_github",
		Bounds: ghR,
		OnClick: func() {
			OpenBrowserURL(core.GitHubRepoURL)
		},
	})
	iy += 32 * scale

	// Action Buttons: [Check for Updates] & [Open GitHub]
	chkW := cv.MeasureTextWidth(txt.BtnCheckUpdate, 12*scale, true) + 26*scale
	chkR := RectF{X: inX, Y: iy, Width: chkW, Height: 31 * scale}
	chkBg := pal.Accent
	if sw.hoverID == "btn_chk_upd" {
		chkBg = pal.AccentHover
	}
	cv.FillRoundRect(chkR.X, chkR.Y, chkR.Width, chkR.Height, 6*scale, chkBg)
	cv.DrawText(txt.BtnCheckUpdate, chkR, 12*scale, true, RGB(255, 255, 255), 1, 1, true)
	sw.zones = append(sw.zones, HitZone{
		ID:     "btn_chk_upd",
		Bounds: chkR,
		OnClick: func() {
			if sw.checkingUpd {
				return
			}
			sw.checkingUpd = true
			sw.updateStatus = txt.UpdateChecking
			sw.updateURL = ""
			sw.Invalidate()

			go func(lang string, hwnd uintptr) {
				res := core.CheckGitHubUpdate()
				t := core.T(lang)
				sw.checkingUpd = false
				if res.ErrMsg != "" {
					sw.updateStatus = t.UpdateFailed + res.ErrMsg
				} else if res.HasUpdate {
					sw.updateStatus = t.UpdateAvailable + res.LatestTag + "  ↗"
					sw.updateURL = res.ReleaseURL
				} else {
					sw.updateStatus = "✓ " + t.UpdateLatest
				}
				if hwnd != 0 {
					procPostMessageW.Call(hwnd, WM_UPDATE_DONE, 0, 0)
				}
			}(cfg.Language, sw.Hwnd)
		},
	})

	openW := cv.MeasureTextWidth(txt.BtnOpenGitHub, 12*scale, false) + 24*scale
	openR := RectF{X: inX + chkW + 10*scale, Y: iy, Width: openW, Height: 31 * scale}
	openBg := pal.BgInput
	if sw.hoverID == "btn_open_gh" {
		openBg = pal.BgCardHover
	}
	cv.FillRoundRect(openR.X, openR.Y, openR.Width, openR.Height, 6*scale, openBg)
	cv.StrokeRoundRect(openR.X, openR.Y, openR.Width, openR.Height, 6*scale, 1, pal.Border)
	cv.DrawText(txt.BtnOpenGitHub, openR, 12*scale, false, pal.TextPrimary, 1, 1, true)
	sw.zones = append(sw.zones, HitZone{
		ID:     "btn_open_gh",
		Bounds: openR,
		OnClick: func() {
			OpenBrowserURL(core.GitHubRepoURL)
		},
	})
	iy += 38 * scale

	if sw.updateStatus != "" {
		stR := RectF{X: inX, Y: iy, Width: inW, Height: 22 * scale}
		stCol := pal.TextMuted
		if sw.updateURL != "" {
			stCol = pal.Accent
			sw.zones = append(sw.zones, HitZone{
				ID:     "lnk_upd_dl",
				Bounds: stR,
				OnClick: func() {
					OpenBrowserURL(sw.updateURL)
				},
			})
		} else if strings.HasPrefix(sw.updateStatus, "✓") {
			stCol = pal.Accent
		}
		cv.DrawText(sw.updateStatus, stR, 11.5*scale, sw.updateURL != "", stCol, 0, 1, true)
	}
}
