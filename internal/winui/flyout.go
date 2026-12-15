//go:build windows

package winui

import (
	"fmt"
	"syscall"
	"time"
	"unsafe"

	"github.com/biner6-coder/AI-Models-Usage-Monitor/internal/core"
)

type HitZone struct {
	ID     string
	Bounds RectF
	OnClick func()
}

func (hz HitZone) Contains(x, y float32) bool {
	return x >= hz.Bounds.X && x <= hz.Bounds.X+hz.Bounds.Width &&
		y >= hz.Bounds.Y && y <= hz.Bounds.Y+hz.Bounds.Height
}

type FlyoutWindow struct {
	App       *AppController
	Hwnd      uintptr
	zones     []HitZone
	hoverID   string
	lastClose time.Time
}

var globalFlyout *FlyoutWindow

func NewFlyoutWindow(app *AppController) *FlyoutWindow {
	fw := &FlyoutWindow{App: app}
	globalFlyout = fw

	cls := u16("AIModelsUsageMonitor_Flyout")
	arrow, _, _ := procLoadCursorW.Call(0, IDC_ARROW)
	wc := WNDCLASSEXW{
		CbSize:        uint32(unsafe.Sizeof(WNDCLASSEXW{})),
		LpfnWndProc:   syscall.NewCallback(flyoutWndProc),
		HInstance:     app.HInstance,
		HIcon:         app.CurrentAppIconBig(),
		HCursor:       arrow,
		LpszClassName: cls,
		HIconSm:       app.CurrentAppIconSmall(),
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	hwnd, _, _ := procCreateWindowExW.Call(
		WS_EX_TOOLWINDOW|WS_EX_TOPMOST,
		uintptr(unsafe.Pointer(cls)),
		uintptr(unsafe.Pointer(u16("AI Models Usage Monitor"))),
		WS_POPUP,
		0, 0, 380, 320,
		0, 0, app.HInstance, 0,
	)
	fw.Hwnd = hwnd
	return fw
}

func (fw *FlyoutWindow) IsVisible() bool {
	if fw.Hwnd == 0 {
		return false
	}
	v, _, _ := procIsWindowVisible.Call(fw.Hwnd)
	return v != 0
}

func (fw *FlyoutWindow) Invalidate() {
	if fw.Hwnd != 0 {
		procInvalidateRect.Call(fw.Hwnd, 0, 0)
	}
}

func (fw *FlyoutWindow) ToggleNear(anchor RECT) {
	if fw.IsVisible() {
		procShowWindow.Call(fw.Hwnd, SW_HIDE)
		fw.lastClose = time.Now()
		return
	}
	if time.Since(fw.lastClose) < 220*time.Millisecond {
		return
	}

	cfg := fw.App.Service.Config.Get()
	dark := ResolveAppDarkTheme(cfg.ThemeMode)
	ApplyWin11WindowAttributes(fw.Hwnd, dark, true)

	dpi := GetWindowDPI(fw.App.TaskbarHwnd)
	scale := float32(dpi) / 96.0

	snaps := fw.App.Service.ActiveSnapshots()
	count := len(snaps)
	if count == 0 {
		count = 1
	}
	if count > 4 {
		count = 4
	}

	winW := int32(396 * scale)
	headerH := float32(66) * scale
	cardH := float32(126) * scale
	footerH := float32(20) * scale
	winH := int32(headerH + float32(count)*cardH + footerH)
	if len(snaps) == 0 {
		winH = int32(170 * scale)
	}

	// Clamp within monitor work area near anchor
	pt := POINT{X: (anchor.Left + anchor.Right) / 2, Y: anchor.Top}
	mon, _, _ := procMonitorFromPoint.Call(uintptr(uint32(pt.X))|(uintptr(uint32(pt.Y))<<32), MONITOR_DEFAULTTONEAREST)
	var mi MONITORINFO
	mi.CbSize = uint32(unsafe.Sizeof(mi))
	if mon != 0 {
		procGetMonitorInfoW.Call(mon, uintptr(unsafe.Pointer(&mi)))
	} else {
		mi.RcWork = RECT{Left: 0, Top: 0, Right: 1920, Bottom: 1040}
	}

	posX := anchor.Right - winW
	if posX < mi.RcWork.Left+8 {
		posX = mi.RcWork.Left + 8
	}
	if posX+winW > mi.RcWork.Right-8 {
		posX = mi.RcWork.Right - winW - 8
	}
	posY := anchor.Top - winH - int32(10*scale)
	if posY < mi.RcWork.Top+8 {
		posY = mi.RcWork.Bottom - winH - int32(10*scale)
	}

	procSetWindowPos.Call(fw.Hwnd, HWND_TOPMOST, uintptr(posX), uintptr(posY), uintptr(winW), uintptr(winH), SWP_SHOWWINDOW)
	procShowWindow.Call(fw.Hwnd, SW_SHOW)
	procSetForegroundWindow.Call(fw.Hwnd)
	fw.Invalidate()
}

func flyoutWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	fw := globalFlyout
	if fw == nil {
		r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
		return r
	}

	switch msg {
	case WM_ERASEBKGND:
		return 1

	case WM_ACTIVATE:
		if (wParam & 0xFFFF) == WA_INACTIVE {
			procShowWindow.Call(hwnd, SW_HIDE)
			fw.lastClose = time.Now()
		}
		return 0

	case WM_MOUSEMOVE:
		mx := float32(int16(lParam & 0xFFFF))
		my := float32(int16((lParam >> 16) & 0xFFFF))
		newHover := ""
		for _, z := range fw.zones {
			if z.Contains(mx, my) {
				newHover = z.ID
				break
			}
		}
		if newHover != "" {
			hand, _, _ := procLoadCursorW.Call(0, IDC_HAND)
			procSetCursor.Call(hand)
		}
		if newHover != fw.hoverID {
			fw.hoverID = newHover
			fw.Invalidate()
		}
		return 0

	case WM_LBUTTONUP:
		mx := float32(int16(lParam & 0xFFFF))
		my := float32(int16((lParam >> 16) & 0xFFFF))
		for _, z := range fw.zones {
			if z.Contains(mx, my) && z.OnClick != nil {
				z.OnClick()
				break
			}
		}
		return 0

	case WM_PAINT:
		var ps PAINTSTRUCT
		hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		fw.paint(hdc)
		procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0
	}

	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}

func (fw *FlyoutWindow) paint(hdc uintptr) {
	var rc RECT
	procGetClientRect.Call(fw.Hwnd, uintptr(unsafe.Pointer(&rc)))
	w := rc.Right - rc.Left
	h := rc.Bottom - rc.Top
	if w <= 0 || h <= 0 {
		return
	}

	surf := NewMemorySurface(w, h)
	defer surf.Destroy()

	cfg := fw.App.Service.Config.Get()
	dark := ResolveAppDarkTheme(cfg.ThemeMode)
	pal := GetPalette(dark)
	txt := core.T(cfg.Language)
	scale := float32(GetWindowDPI(fw.Hwnd)) / 96.0

	cv := NewCanvas(surf.HDC, false)
	cv.Clear(pal.BgWindow)
	cv.StrokeRoundRect(0.5, 0.5, float32(w)-1, float32(h)-1, 8*scale, 1.0, pal.Border)

	fw.zones = fw.zones[:0]
	pad := float32(16) * scale

	// Header with transparent AI ring logo
	logo := fw.App.logoLightBmp
	if dark {
		logo = fw.App.logoDarkBmp
	}
	logoSz := float32(28) * scale
	cv.DrawBitmap(logo, pad, 15*scale, logoSz, logoSz)

	cv.DrawText(txt.FlyoutTitle, RectF{X: pad + logoSz + 10*scale, Y: 12 * scale, Width: 185 * scale, Height: 20 * scale}, 14*scale, true, pal.TextPrimary, 0, 1, true)
	updStr := fmt.Sprintf("%s %s", txt.FlyoutUpdatedAt, fw.App.Service.LastUpdated().Format("15:04:05"))
	cv.DrawText(updStr, RectF{X: pad + logoSz + 10*scale, Y: 32 * scale, Width: 185 * scale, Height: 16 * scale}, 11*scale, false, pal.TextMuted, 0, 1, true)

	// Top-right action buttons: Refresh | History | Settings
	btnH := float32(26) * scale
	btnY := float32(18) * scale
	curRight := float32(w) - pad

	drawSmallBtn := func(id, label string, onClick func()) {
		bw := cv.MeasureTextWidth(label, 11.5*scale, false) + 18*scale
		bx := curRight - bw
		r := RectF{X: bx, Y: btnY, Width: bw, Height: btnH}
		bg := pal.BgCard
		if fw.hoverID == id {
			bg = pal.BgCardHover
		}
		cv.FillRoundRect(r.X, r.Y, r.Width, r.Height, 6*scale, bg)
		cv.StrokeRoundRect(r.X, r.Y, r.Width, r.Height, 6*scale, 1, pal.Border)
		cv.DrawText(label, r, 11.5*scale, false, pal.TextPrimary, 1, 1, true)
		fw.zones = append(fw.zones, HitZone{ID: id, Bounds: r, OnClick: onClick})
		curRight = bx - 6*scale
	}

	drawSmallBtn("btn_settings", txt.FlyoutSettingBtn, func() {
		procShowWindow.Call(fw.Hwnd, SW_HIDE)
		fw.App.Settings.Show()
	})
	drawSmallBtn("btn_history", txt.FlyoutHistoryBtn, func() {
		procShowWindow.Call(fw.Hwnd, SW_HIDE)
		fw.App.History.Show()
	})
	drawSmallBtn("btn_refresh", txt.FlyoutRefreshBtn, func() {
		core.InvalidateAgyCache()
		fw.App.Service.RefreshAsync(true)
	})

	snaps := fw.App.Service.ActiveSnapshots()
	curY := float32(62) * scale

	if len(snaps) == 0 {
		cv.FillRoundRect(pad, curY, float32(w)-pad*2, 82*scale, 8*scale, pal.BgCard)
		cv.DrawText(txt.FlyoutNoModels, RectF{X: pad + 12*scale, Y: curY, Width: float32(w) - (pad+12*scale)*2, Height: 82 * scale}, 12.5*scale, false, pal.TextMuted, 1, 1, false)
	} else {
		maxShow := len(snaps)
		if maxShow > 4 {
			maxShow = 4
		}
		for i := 0; i < maxShow; i++ {
			s := snaps[i]
			cardW := float32(w) - pad*2
			cardH := float32(116) * scale
			cv.FillRoundRect(pad, curY, cardW, cardH, 9*scale, pal.BgCard)
			cv.StrokeRoundRect(pad, curY, cardW, cardH, 9*scale, 1, pal.Border)

			// Card title + platform badge
			titleLabel := s.DisplayName
			if s.ShortLabel != "" && s.ShortLabel != s.DisplayName {
				titleLabel = fmt.Sprintf("%s (%s)", s.DisplayName, s.ShortLabel)
			}
			cv.DrawText(titleLabel, RectF{X: pad + 12*scale, Y: curY + 8*scale, Width: cardW * 0.68, Height: 20 * scale}, 13*scale, true, pal.TextPrimary, 0, 1, true)
			if !s.Synced {
				// 未连接：显示状态与一键安装官方 CLI 按钮，不显示虚假进度
				cv.DrawText(core.NotConnectedText(cfg.Language), RectF{X: pad + cardW*0.5, Y: curY + 8*scale, Width: cardW*0.5 - 12*scale, Height: 20 * scale}, 10.5*scale, false, pal.WarnAmber, 2, 1, true)
				cv.DrawText(core.NotConnectedHint(cfg.Language), RectF{X: pad + 12*scale, Y: curY + 32*scale, Width: cardW - 24*scale, Height: 38 * scale}, 11*scale, false, pal.TextMuted, 0, 0, false)
				btnLbl := core.InstallAgyButtonText(cfg.Language)
				bw := cv.MeasureTextWidth(btnLbl, 11.5*scale, true) + 24*scale
				br := RectF{X: pad + 12*scale, Y: curY + 76*scale, Width: bw, Height: 28 * scale}
				bbg := pal.Accent
				if fw.hoverID == "btn_install_agy" {
					bbg = pal.AccentHover
				}
				cv.FillRoundRect(br.X, br.Y, br.Width, br.Height, 6*scale, bbg)
				cv.DrawText(btnLbl, br, 11.5*scale, true, RGB(255, 255, 255), 1, 1, true)
				fw.zones = append(fw.zones, HitZone{ID: "btn_install_agy", Bounds: br, OnClick: func() {
					procShowWindow.Call(fw.Hwnd, SW_HIDE)
					LaunchOfficialAgyCLIInstaller()
				}})
				curY += cardH + 10*scale
				continue
			}

			srcBadge := txt.SourceManual
			if s.ActiveSource == "agy-cli" || s.ActiveSource == "codex-log" {
				srcBadge = txt.SourceAuto
			} else if s.ActiveSource == "custom" {
				srcBadge = txt.SourceCustom
			}
			cv.DrawText(srcBadge, RectF{X: pad + cardW*0.5, Y: curY + 8*scale, Width: cardW*0.5 - 12*scale, Height: 20 * scale}, 10.5*scale, false, pal.Accent, 2, 1, true)

			// Row 1: Weekly Quota bar + refresh text
			drawQuotaBar := func(yOff float32, title string, pct float64, hasReset bool, rem time.Duration) {
				col := pal.Accent
				cv.DrawText(title, RectF{X: pad + 12*scale, Y: yOff, Width: cardW * 0.6, Height: 16 * scale}, 11.5*scale, false, pal.TextPrimary, 0, 1, true)
				cv.DrawText(fmt.Sprintf("%.0f%%", pct), RectF{X: pad + cardW - 80*scale, Y: yOff, Width: 68 * scale, Height: 16 * scale}, 12*scale, true, col, 2, 1, true)

				barX := pad + 12*scale
				barY := yOff + 18*scale
				barW := cardW - 24*scale
				barH := 6 * scale
				cv.FillRoundRect(barX, barY, barW, barH, 3*scale, pal.TrackBg)
				fillW := barW * float32(pct/100.0)
				if fillW > 0 && fillW < 6*scale {
					fillW = 6 * scale
				}
				if fillW > barW {
					fillW = barW
				}
				if fillW > 0 {
					cv.FillRoundRect(barX, barY, fillW, barH, 3*scale, col)
				}

				remText := core.FormatBucketRefreshSentence(cfg.Language, hasReset, rem)
				cv.DrawText(remText, RectF{X: barX, Y: barY + 7*scale, Width: barW, Height: 15 * scale}, 10.5*scale, false, pal.TextMuted, 0, 1, true)
			}

			drawQuotaBar(curY+32*scale, txt.WeeklyQuotaLabel, s.WeeklyPct, s.WeeklyHasReset, s.WeeklyRemaining)
			drawQuotaBar(curY+73*scale, txt.FiveHourLabel, s.FiveHourPct, s.FiveHourHasReset, s.FiveHourRemaining)

			curY += cardH + 10*scale
		}
	}

	cv.Close()
	BitBltSurface(hdc, surf)
}
