//go:build windows

package winui

import (
	"fmt"
	"math"
	"syscall"
	"time"
	"unsafe"

	"github.com/biner6-coder/AI-Models-Usage-Monitor/internal/core"
)

type SettingsWindow struct {
	App            *AppController
	Hwnd           uintptr
	activeTab      int // 0=Models&Order, 1=Taskbar, 2=Calibration, 3=Theme&Language
	selectedIdx    int
	calibModelIdx  int
	zones          []HitZone
	hoverID        string
	toastMsg       string
	toastUntil     time.Time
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

	winW := int32(780 * scale)
	winH := int32(550 * scale)

	cls := u16("AIModelsUsageMonitor_Settings")
	hwnd, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(cls)),
		uintptr(unsafe.Pointer(u16(txt.SettingsTitle))),
		WS_OVERLAPPED|WS_CAPTION|WS_SYSMENU|WS_MINIMIZEBOX,
		220, 160, uintptr(winW), uintptr(winH),
		0, 0, sw.App.HInstance, 0,
	)
	sw.Hwnd = hwnd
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

	case WM_CLOSE:
		procShowWindow.Call(hwnd, SW_HIDE)
		return 0

	case WM_MOUSEMOVE:
		mx := float32(int16(lParam & 0xFFFF))
		my := float32(int16((lParam >> 16) & 0xFFFF))
		newHover := ""
		for _, z := range sw.zones {
			if z.Contains(mx, my) {
				newHover = z.ID
				break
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
	sw.toastUntil = time.Now().Add(2500 * time.Millisecond)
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

	// Left Sidebar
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
				sw.Invalidate()
			},
		})
	}

	// Content Area
	cx := sideW + 24*scale
	cw := float32(w) - cx - 24*scale
	cy := 22 * scale

	switch sw.activeTab {
	case 0:
		sw.paintTabModels(cv, cx, cy, cw, scale, cfg, txt, pal)
	case 1:
		sw.paintTabTaskbar(cv, cx, cy, cw, scale, cfg, txt, pal)
	case 2:
		sw.paintTabCalibration(cv, cx, cy, cw, scale, cfg, txt, pal)
	case 3:
		sw.paintTabGeneral(cv, cx, cy, cw, scale, cfg, txt, pal)
	}

	// Bottom Bar with Toast & Save Button
	botY := float32(h) - 52*scale
	cv.DrawLine(sideW, botY, float32(w), botY, 1, pal.Border)
	if time.Now().Before(sw.toastUntil) && sw.toastMsg != "" {
		cv.DrawText("✓ "+sw.toastMsg, RectF{X: cx, Y: botY + 10*scale, Width: cw - 140*scale, Height: 32 * scale}, 12*scale, false, pal.Accent, 0, 1, true)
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
			sw.App.Service.RefreshAll(false)
			sw.showSavedToast(txt.SavedToast)
		},
	})

	cv.Close()
	BitBltSurface(hdc, surf)
}

func (sw *SettingsWindow) drawCheckbox(cv *Canvas, id string, x, y, w, scale float32, checked bool, label string, pal ThemePalette, onToggle func()) float32 {
	rowH := 30 * scale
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
	cv.DrawText(label, RectF{X: x + boxSz + 10*scale, Y: y, Width: w - boxSz - 12*scale, Height: rowH}, 12.5*scale, false, pal.TextPrimary, 0, 1, true)
	sw.zones = append(sw.zones, HitZone{ID: id, Bounds: r, OnClick: onToggle})
	return y + rowH + 4*scale
}

func (sw *SettingsWindow) drawStepperRow(cv *Canvas, idPrefix, label, valText string, x, y, w, scale float32, pal ThemePalette, onDec, onInc func()) float32 {
	rowH := 34 * scale
	cv.DrawText(label, RectF{X: x, Y: y, Width: w * 0.62, Height: rowH}, 12.5*scale, false, pal.TextPrimary, 0, 1, true)

	btnW := 30 * scale
	valW := 68 * scale
	rightX := x + w - (btnW*2 + valW + 8*scale)

	// Minus button
	decR := RectF{X: rightX, Y: y + 3*scale, Width: btnW, Height: rowH - 6*scale}
	decBg := pal.BgCard
	if sw.hoverID == idPrefix+"_dec" {
		decBg = pal.BgCardHover
	}
	cv.FillRoundRect(decR.X, decR.Y, decR.Width, decR.Height, 5*scale, decBg)
	cv.StrokeRoundRect(decR.X, decR.Y, decR.Width, decR.Height, 5*scale, 1, pal.Border)
	cv.DrawText("−", decR, 14*scale, true, pal.TextPrimary, 1, 1, true)
	sw.zones = append(sw.zones, HitZone{ID: idPrefix + "_dec", Bounds: decR, OnClick: onDec})

	// Value pill
	valR := RectF{X: decR.X + btnW + 4*scale, Y: y + 3*scale, Width: valW, Height: rowH - 6*scale}
	cv.FillRoundRect(valR.X, valR.Y, valR.Width, valR.Height, 5*scale, pal.BgInput)
	cv.StrokeRoundRect(valR.X, valR.Y, valR.Width, valR.Height, 5*scale, 1, pal.Border)
	cv.DrawText(valText, valR, 12*scale, true, pal.Accent, 1, 1, true)

	// Plus button
	incR := RectF{X: valR.X + valW + 4*scale, Y: y + 3*scale, Width: btnW, Height: rowH - 6*scale}
	incBg := pal.BgCard
	if sw.hoverID == idPrefix+"_inc" {
		incBg = pal.BgCardHover
	}
	cv.FillRoundRect(incR.X, incR.Y, incR.Width, incR.Height, 5*scale, incBg)
	cv.StrokeRoundRect(incR.X, incR.Y, incR.Width, incR.Height, 5*scale, 1, pal.Border)
	cv.DrawText("+", incR, 14*scale, true, pal.TextPrimary, 1, 1, true)
	sw.zones = append(sw.zones, HitZone{ID: idPrefix + "_inc", Bounds: incR, OnClick: onInc})

	return y + rowH + 6*scale
}

func (sw *SettingsWindow) paintTabModels(cv *Canvas, cx, cy, cw, scale float32, cfg core.AppConfig, txt core.Texts, pal ThemePalette) {
	cv.DrawText(txt.TabModels, RectF{X: cx, Y: cy, Width: cw, Height: 24 * scale}, 16*scale, true, pal.TextPrimary, 0, 1, true)
	cy += 28 * scale
	cv.DrawText(txt.ModelsSectionDesc, RectF{X: cx, Y: cy, Width: cw, Height: 34 * scale}, 11.5*scale, false, pal.TextMuted, 0, 0, false)
	cy += 38 * scale

	// Reorder toolbar buttons
	drawBtn := func(id, label string, bx float32, onClick func()) float32 {
		bw := cv.MeasureTextWidth(label, 12*scale, false) + 24*scale
		r := RectF{X: bx, Y: cy, Width: bw, Height: 29 * scale}
		bg := pal.BgCard
		if sw.hoverID == id {
			bg = pal.BgCardHover
		}
		cv.FillRoundRect(r.X, r.Y, r.Width, r.Height, 6*scale, bg)
		cv.StrokeRoundRect(r.X, r.Y, r.Width, r.Height, 6*scale, 1, pal.Border)
		cv.DrawText(label, r, 12*scale, false, pal.TextPrimary, 1, 1, true)
		sw.zones = append(sw.zones, HitZone{ID: id, Bounds: r, OnClick: onClick})
		return bx + bw + 8*scale
	}

	nextX := drawBtn("btn_up", txt.BtnMoveUp, cx, func() {
		if sw.selectedIdx > 0 && sw.selectedIdx < len(cfg.Models) {
			sel := sw.selectedIdx
			_ = sw.App.Service.Config.Update(func(c *core.AppConfig) {
				c.Models[sel-1], c.Models[sel] = c.Models[sel], c.Models[sel-1]
				for i := range c.Models {
					c.Models[i].Order = i
				}
			})
			sw.selectedIdx--
			sw.App.Service.RefreshAll(false)
			sw.showSavedToast(txt.SavedToast)
		}
	})
	_ = drawBtn("btn_down", txt.BtnMoveDown, nextX, func() {
		if sw.selectedIdx >= 0 && sw.selectedIdx < len(cfg.Models)-1 {
			sel := sw.selectedIdx
			_ = sw.App.Service.Config.Update(func(c *core.AppConfig) {
				c.Models[sel+1], c.Models[sel] = c.Models[sel], c.Models[sel+1]
				for i := range c.Models {
					c.Models[i].Order = i
				}
			})
			sw.selectedIdx++
			sw.App.Service.RefreshAll(false)
			sw.showSavedToast(txt.SavedToast)
		}
	})
	cy += 38 * scale

	// Table header
	cv.FillRoundRect(cx, cy, cw, 28*scale, 6*scale, pal.BgCard)
	cv.DrawText(txt.ColShow, RectF{X: cx + 10*scale, Y: cy, Width: 45 * scale, Height: 28 * scale}, 11*scale, true, pal.TextMuted, 0, 1, true)
	cv.DrawText(txt.ColOrder, RectF{X: cx + 55*scale, Y: cy, Width: 45 * scale, Height: 28 * scale}, 11*scale, true, pal.TextMuted, 0, 1, true)
	cv.DrawText(txt.ColModelName, RectF{X: cx + 105*scale, Y: cy, Width: 185 * scale, Height: 28 * scale}, 11*scale, true, pal.TextMuted, 0, 1, true)
	cv.DrawText(txt.ColPlatform, RectF{X: cx + 295*scale, Y: cy, Width: 130 * scale, Height: 28 * scale}, 11*scale, true, pal.TextMuted, 0, 1, true)
	cv.DrawText(txt.ColStatus, RectF{X: cx + 425*scale, Y: cy, Width: cw - 435*scale, Height: 28 * scale}, 11*scale, true, pal.TextMuted, 2, 1, true)
	cy += 34 * scale

	snaps := sw.App.Service.AllSnapshots()
	snapMap := make(map[string]core.QuotaSnapshot)
	for _, s := range snaps {
		snapMap[s.ModelID] = s
	}

	for i, m := range cfg.Models {
		idx := i
		modelID := m.ID
		rowH := 44 * scale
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

		// Checkbox hit zone
		boxSz := 18 * scale
		bx := cx + 14*scale
		by := cy + (rowH-boxSz)/2
		if m.Enabled {
			cv.FillRoundRect(bx, by, boxSz, boxSz, 4*scale, pal.Accent)
			cv.DrawText("✓", RectF{X: bx, Y: by - 1*scale, Width: boxSz, Height: boxSz}, 12.5*scale, true, RGB(255, 255, 255), 1, 1, true)
		} else {
			cv.FillRoundRect(bx, by, boxSz, boxSz, 4*scale, pal.BgInput)
			cv.StrokeRoundRect(bx, by, boxSz, boxSz, 4*scale, 1.2, pal.Border)
		}

		chkZone := RectF{X: cx, Y: cy, Width: 50 * scale, Height: rowH}
		sw.zones = append(sw.zones, HitZone{
			ID:     fmt.Sprintf("mchk_%d", idx),
			Bounds: chkZone,
			OnClick: func() {
				sw.selectedIdx = idx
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

		cv.DrawText(fmt.Sprintf("#%d", idx+1), RectF{X: cx + 58*scale, Y: cy, Width: 40 * scale, Height: rowH}, 12*scale, true, pal.TextMuted, 0, 1, true)
		cv.DrawText(m.DisplayName, RectF{X: cx + 105*scale, Y: cy, Width: 185 * scale, Height: rowH}, 12.5*scale, true, pal.TextPrimary, 0, 1, true)
		cv.DrawText(m.Platform, RectF{X: cx + 295*scale, Y: cy, Width: 130 * scale, Height: rowH}, 11.5*scale, false, pal.TextMuted, 0, 1, true)

		if s, ok := snapMap[m.ID]; ok {
			qStr := fmt.Sprintf("W:%.0f%% · 5H:%.0f%%", s.WeeklyPct, s.FiveHourPct)
			cv.DrawText(qStr, RectF{X: cx + 415*scale, Y: cy, Width: cw - 427*scale, Height: rowH}, 11.5*scale, true, pal.Accent, 2, 1, true)
		}

		rowSelectZone := RectF{X: cx + 50*scale, Y: cy, Width: cw - 50*scale, Height: rowH}
		sw.zones = append(sw.zones, HitZone{
			ID:     fmt.Sprintf("mrow_%d", idx),
			Bounds: rowSelectZone,
			OnClick: func() {
				sw.selectedIdx = idx
				sw.Invalidate()
			},
		})

		cy += rowH + 7*scale
	}
}

func (sw *SettingsWindow) paintTabTaskbar(cv *Canvas, cx, cy, cw, scale float32, cfg core.AppConfig, txt core.Texts, pal ThemePalette) {
	cv.DrawText(txt.TaskbarMetricsHeader, RectF{X: cx, Y: cy, Width: cw, Height: 24 * scale}, 15*scale, true, pal.TextPrimary, 0, 1, true)
	cy += 30 * scale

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
	})
	cy = sw.drawCheckbox(cv, "chk_en_lbl", cx, cy, cw, scale, cfg.KeepEnglishLabels, txt.OptKeepEnglishLabels, pal, func() {
		_ = sw.App.Service.Config.Update(func(c *core.AppConfig) { c.KeepEnglishLabels = !c.KeepEnglishLabels })
		sw.App.Service.NotifyChanged()
	})

	cy += 12 * scale
	cv.DrawLine(cx, cy, cx+cw, cy, 1, pal.Border)
	cy += 12 * scale

	cv.DrawText(txt.TaskbarLayoutHeader, RectF{X: cx, Y: cy, Width: cw, Height: 22 * scale}, 14.5*scale, true, pal.TextPrimary, 0, 1, true)
	cy += 28 * scale

	cy = sw.drawCheckbox(cv, "chk_tm_coex", cx, cy, cw, scale, cfg.CoexistTrafficMonitor, txt.OptTrafficMonitorCoex, pal, func() {
		_ = sw.App.Service.Config.Update(func(c *core.AppConfig) { c.CoexistTrafficMonitor = !c.CoexistTrafficMonitor })
		sw.App.Service.NotifyChanged()
		sw.showSavedToast(txt.SavedToast)
	})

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
	cy = sw.drawStepperRow(cv, "step_gap", txt.LblModelGap, fmt.Sprintf("%d px", cfg.ModelColumnGap), cx, cy, cw, scale, pal,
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
	cy = sw.drawStepperRow(cv, "step_warn", txt.LblWarnThreshold, fmt.Sprintf("%d%%", cfg.WarnThresholdPct), cx, cy, cw, scale, pal,
		func() {
			_ = sw.App.Service.Config.Update(func(c *core.AppConfig) {
				if c.WarnThresholdPct > 40 {
					c.WarnThresholdPct -= 5
				}
			})
			sw.App.Service.NotifyChanged()
		},
		func() {
			_ = sw.App.Service.Config.Update(func(c *core.AppConfig) {
				if c.WarnThresholdPct+5 < c.CritThresholdPct {
					c.WarnThresholdPct += 5
				}
			})
			sw.App.Service.NotifyChanged()
		},
	)
	_ = sw.drawStepperRow(cv, "step_crit", txt.LblCritThreshold, fmt.Sprintf("%d%%", cfg.CritThresholdPct), cx, cy, cw, scale, pal,
		func() {
			_ = sw.App.Service.Config.Update(func(c *core.AppConfig) {
				if c.CritThresholdPct-5 > c.WarnThresholdPct {
					c.CritThresholdPct -= 5
				}
			})
			sw.App.Service.NotifyChanged()
		},
		func() {
			_ = sw.App.Service.Config.Update(func(c *core.AppConfig) {
				if c.CritThresholdPct < 99 {
					c.CritThresholdPct += 5
				}
			})
			sw.App.Service.NotifyChanged()
		},
	)
}

func (sw *SettingsWindow) paintTabCalibration(cv *Canvas, cx, cy, cw, scale float32, cfg core.AppConfig, txt core.Texts, pal ThemePalette) {
	cv.DrawText(txt.TabCalibration, RectF{X: cx, Y: cy, Width: cw, Height: 24 * scale}, 16*scale, true, pal.TextPrimary, 0, 1, true)
	cy += 28 * scale
	cv.DrawText(txt.CalibSectionDesc, RectF{X: cx, Y: cy, Width: cw, Height: 34 * scale}, 11.5*scale, false, pal.TextMuted, 0, 0, false)
	cy += 38 * scale

	if sw.calibModelIdx >= len(cfg.Models) {
		sw.calibModelIdx = 0
	}
	// Model selector pills
	px := cx
	for i, m := range cfg.Models {
		idx := i
		pw := cv.MeasureTextWidth(m.ShortLabel, 11.5*scale, true) + 22*scale
		r := RectF{X: px, Y: cy, Width: pw, Height: 28 * scale}
		active := sw.calibModelIdx == idx
		bg := pal.BgCard
		fg := pal.TextPrimary
		if active {
			bg = pal.Accent
			fg = RGB(255, 255, 255)
		} else if sw.hoverID == fmt.Sprintf("cpill_%d", idx) {
			bg = pal.BgCardHover
		}
		cv.FillRoundRect(r.X, r.Y, r.Width, r.Height, 6*scale, bg)
		if !active {
			cv.StrokeRoundRect(r.X, r.Y, r.Width, r.Height, 6*scale, 1, pal.Border)
		}
		cv.DrawText(m.ShortLabel, r, 11.5*scale, true, fg, 1, 1, true)
		sw.zones = append(sw.zones, HitZone{
			ID:     fmt.Sprintf("cpill_%d", idx),
			Bounds: r,
			OnClick: func() {
				sw.calibModelIdx = idx
				sw.Invalidate()
			},
		})
		px += pw + 7*scale
	}
	cy += 38 * scale

	curModel := cfg.Models[sw.calibModelIdx]
	modelID := curModel.ID

	// Source Mode selector
	cv.DrawText(txt.LblSourceMode, RectF{X: cx, Y: cy, Width: 150 * scale, Height: 28 * scale}, 12*scale, true, pal.TextPrimary, 0, 1, true)
	modes := []struct {
		code  string
		label string
	}{
		{core.SourceModeAuto, txt.SourceAuto},
		{core.SourceModeManual, txt.SourceManual},
	}
	mx := cx + 155*scale
	for _, md := range modes {
		modeCode := md.code
		mw := cv.MeasureTextWidth(md.label, 11.5*scale, false) + 22*scale
		r := RectF{X: mx, Y: cy, Width: mw, Height: 28 * scale}
		active := curModel.SourceMode == modeCode
		bg := pal.BgCard
		fg := pal.TextPrimary
		if active {
			bg = NewARGB(45, 22, 185, 121)
			fg = pal.Accent
		}
		cv.FillRoundRect(r.X, r.Y, r.Width, r.Height, 6*scale, bg)
		borderCol := pal.Border
		if active {
			borderCol = pal.Accent
		}
		cv.StrokeRoundRect(r.X, r.Y, r.Width, r.Height, 6*scale, 1, borderCol)
		cv.DrawText(md.label, r, 11.5*scale, active, fg, 1, 1, true)
		sw.zones = append(sw.zones, HitZone{
			ID:     "smode_" + modeCode,
			Bounds: r,
			OnClick: func() {
				_ = sw.App.Service.Config.Update(func(c *core.AppConfig) {
					for j := range c.Models {
						if c.Models[j].ID == modelID {
							c.Models[j].SourceMode = modeCode
						}
					}
				})
				sw.App.Service.RefreshAll(false)
			},
		})
		mx += mw + 8*scale
	}
	cy += 40 * scale

	now := time.Now()
	wRemHrs := int(math.Max(1, math.Round(time.Unix(curModel.WeeklyResetUnix, 0).Sub(now).Hours())))
	if wRemHrs > 168 {
		wRemHrs = 168
	}
	fRemMins := int(math.Max(5, math.Round(time.Unix(curModel.FiveHourResetUnix, 0).Sub(now).Minutes())))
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
		func() { updateModel(func(m *core.ModelConfig) { m.ManualWeeklyPct = math.Max(0, m.ManualWeeklyPct-2) }) },
		func() { updateModel(func(m *core.ModelConfig) { m.ManualWeeklyPct = math.Min(100, m.ManualWeeklyPct+2) }) },
	)
	cy = sw.drawStepperRow(cv, "cal_fpct", txt.LblFiveHourUsedPct, fmt.Sprintf("%.0f%%", curModel.ManualFiveHourPct), cx, cy, cw, scale, pal,
		func() { updateModel(func(m *core.ModelConfig) { m.ManualFiveHourPct = math.Max(0, m.ManualFiveHourPct-2) }) },
		func() { updateModel(func(m *core.ModelConfig) { m.ManualFiveHourPct = math.Min(100, m.ManualFiveHourPct+2) }) },
	)
	cy = sw.drawStepperRow(cv, "cal_whrs", txt.LblWeeklyRemHours, fmt.Sprintf("%dh (%dd%dh)", wRemHrs, wRemHrs/24, wRemHrs%24), cx, cy, cw, scale, pal,
		func() {
			nh := wRemHrs - 2
			if nh < 1 {
				nh = 1
			}
			updateModel(func(m *core.ModelConfig) { m.WeeklyResetUnix = time.Now().Add(time.Duration(nh) * time.Hour).Unix() })
		},
		func() {
			nh := wRemHrs + 2
			if nh > 168 {
				nh = 168
			}
			updateModel(func(m *core.ModelConfig) { m.WeeklyResetUnix = time.Now().Add(time.Duration(nh) * time.Hour).Unix() })
		},
	)
	cy = sw.drawStepperRow(cv, "cal_fmin", txt.LblFiveHourRemMins, fmt.Sprintf("%dm (%dh%dm)", fRemMins, fRemMins/60, fRemMins%60), cx, cy, cw, scale, pal,
		func() {
			nm := fRemMins - 10
			if nm < 5 {
				nm = 5
			}
			updateModel(func(m *core.ModelConfig) { m.FiveHourResetUnix = time.Now().Add(time.Duration(nm) * time.Minute).Unix() })
		},
		func() {
			nm := fRemMins + 10
			if nm > 300 {
				nm = 300
			}
			updateModel(func(m *core.ModelConfig) { m.FiveHourResetUnix = time.Now().Add(time.Duration(nm) * time.Minute).Unix() })
		},
	)

	cy += 10 * scale
	// Preview exact English/Localized countdown sentence
	preview := core.FormatRefreshSentence(cfg.Language, time.Duration(wRemHrs)*time.Hour)
	cv.FillRoundRect(cx, cy, cw, 38*scale, 7*scale, pal.BgCard)
	cv.DrawText("↻ "+preview, RectF{X: cx + 12*scale, Y: cy, Width: cw - 24*scale, Height: 38 * scale}, 11.5*scale, false, pal.TextMuted, 0, 1, true)
	cy += 48 * scale

	// Rescan button
	btnW := cv.MeasureTextWidth(txt.BtnAutoScanNow, 12*scale, true) + 28*scale
	scanR := RectF{X: cx, Y: cy, Width: btnW, Height: 32 * scale}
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
			sw.App.Service.RefreshAll(true)
			sw.showSavedToast(txt.SavedToast)
		},
	})
}

func (sw *SettingsWindow) paintTabGeneral(cv *Canvas, cx, cy, cw, scale float32, cfg core.AppConfig, txt core.Texts, pal ThemePalette) {
	cv.DrawText(txt.GeneralHeader, RectF{X: cx, Y: cy, Width: cw, Height: 24 * scale}, 16*scale, true, pal.TextPrimary, 0, 1, true)
	cy += 34 * scale

	// Language Selector (5 Languages)
	cv.DrawText(txt.LblLanguage, RectF{X: cx, Y: cy, Width: cw, Height: 22 * scale}, 13*scale, true, pal.TextPrimary, 0, 1, true)
	cy += 28 * scale

	lx := cx
	for _, opt := range core.SupportedLanguages {
		langCode := opt.Code
		lw := cv.MeasureTextWidth(opt.Label, 12*scale, true) + 26*scale
		r := RectF{X: lx, Y: cy, Width: lw, Height: 32 * scale}
		active := cfg.Language == langCode
		bg := pal.BgCard
		fg := pal.TextPrimary
		if active {
			bg = pal.Accent
			fg = RGB(255, 255, 255)
		} else if sw.hoverID == "lang_"+langCode {
			bg = pal.BgCardHover
		}
		cv.FillRoundRect(r.X, r.Y, r.Width, r.Height, 6*scale, bg)
		if !active {
			cv.StrokeRoundRect(r.X, r.Y, r.Width, r.Height, 6*scale, 1, pal.Border)
		}
		cv.DrawText(opt.Label, r, 12*scale, true, fg, 1, 1, true)
		sw.zones = append(sw.zones, HitZone{
			ID:     "lang_" + langCode,
			Bounds: r,
			OnClick: func() {
				_ = sw.App.Service.Config.Update(func(c *core.AppConfig) { c.Language = langCode })
				sw.App.Service.NotifyChanged()
				sw.showSavedToast(core.T(langCode).SavedToast)
			},
		})
		lx += lw + 8*scale
	}
	cy += 48 * scale

	// Theme Selector (System / Light / Dark)
	cv.DrawText(txt.LblThemeMode, RectF{X: cx, Y: cy, Width: cw, Height: 22 * scale}, 13*scale, true, pal.TextPrimary, 0, 1, true)
	cy += 28 * scale

	themes := []struct {
		mode  string
		label string
	}{
		{core.ThemeModeSystem, txt.ThemeSystem},
		{core.ThemeModeLight, txt.ThemeLight},
		{core.ThemeModeDark, txt.ThemeDark},
	}
	tx := cx
	for _, th := range themes {
		tMode := th.mode
		tw := cv.MeasureTextWidth(th.label, 12*scale, true) + 26*scale
		r := RectF{X: tx, Y: cy, Width: tw, Height: 32 * scale}
		active := cfg.ThemeMode == tMode
		bg := pal.BgCard
		fg := pal.TextPrimary
		if active {
			bg = pal.Accent
			fg = RGB(255, 255, 255)
		} else if sw.hoverID == "theme_"+tMode {
			bg = pal.BgCardHover
		}
		cv.FillRoundRect(r.X, r.Y, r.Width, r.Height, 6*scale, bg)
		if !active {
			cv.StrokeRoundRect(r.X, r.Y, r.Width, r.Height, 6*scale, 1, pal.Border)
		}
		cv.DrawText(th.label, r, 12*scale, true, fg, 1, 1, true)
		sw.zones = append(sw.zones, HitZone{
			ID:     "theme_" + tMode,
			Bounds: r,
			OnClick: func() {
				_ = sw.App.Service.Config.Update(func(c *core.AppConfig) { c.ThemeMode = tMode })
				sw.App.Service.NotifyChanged()
				sw.showSavedToast(txt.SavedToast)
			},
		})
		tx += tw + 8*scale
	}
	cy += 48 * scale

	cy = sw.drawStepperRow(cv, "step_poll", txt.LblRefreshSec, fmt.Sprintf("%ds", cfg.RefreshIntervalSec), cx, cy, cw, scale, pal,
		func() {
			_ = sw.App.Service.Config.Update(func(c *core.AppConfig) {
				if c.RefreshIntervalSec > 10 {
					c.RefreshIntervalSec -= 10
				}
			})
			sw.App.Service.NotifyChanged()
		},
		func() {
			_ = sw.App.Service.Config.Update(func(c *core.AppConfig) {
				if c.RefreshIntervalSec < 300 {
					c.RefreshIntervalSec += 10
				}
			})
			sw.App.Service.NotifyChanged()
		},
	)

	cy += 8 * scale
	_ = sw.drawCheckbox(cv, "chk_autostart", cx, cy, cw, scale, cfg.AutoStart, txt.OptAutoStart, pal, func() {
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
}
