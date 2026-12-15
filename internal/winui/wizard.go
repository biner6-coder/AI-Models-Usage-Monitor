//go:build windows

package winui

import (
	"fmt"
	"math"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/biner6-coder/AI-Models-Usage-Monitor/internal/core"
)

type OnboardingWindow struct {
	App        *AppController
	Hwnd       uintptr
	step       int // 0=Select Models, 1=Data Source & Calibration, 2=Interval & Finish
	zones      []HitZone
	hoverID    string
	calibIdx   int
}

var globalWizard *OnboardingWindow

func NewOnboardingWindow(app *AppController) *OnboardingWindow {
	ow := &OnboardingWindow{App: app}
	globalWizard = ow

	cls := u16("AIModelsUsageMonitor_OnboardingWizard")
	arrow, _, _ := procLoadCursorW.Call(0, IDC_ARROW)
	wc := WNDCLASSEXW{
		CbSize:        uint32(unsafe.Sizeof(WNDCLASSEXW{})),
		LpfnWndProc:   syscall.NewCallback(wizardWndProc),
		HInstance:     app.HInstance,
		HIcon:         app.CurrentAppIconBig(),
		HCursor:       arrow,
		LpszClassName: cls,
		HIconSm:       app.CurrentAppIconSmall(),
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	return ow
}

func (ow *OnboardingWindow) ensureCreated() {
	if ow.Hwnd != 0 {
		return
	}
	cfg := ow.App.Service.Config.Get()
	t3 := core.T3(cfg.Language)
	scale := float32(GetWindowDPI(ow.App.TaskbarHwnd)) / 96.0

	winW := int32(640 * scale)
	winH := int32(500 * scale)

	cls := u16("AIModelsUsageMonitor_OnboardingWizard")
	hwnd, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(cls)),
		uintptr(unsafe.Pointer(u16(t3.WizardTitle))),
		WS_OVERLAPPED|WS_CAPTION|WS_SYSMENU|WS_MINIMIZEBOX,
		240, 160, uintptr(winW), uintptr(winH),
		0, 0, ow.App.HInstance, 0,
	)
	ow.Hwnd = hwnd
	ow.App.ApplyWindowIcon(hwnd)
}

func (ow *OnboardingWindow) IsVisible() bool {
	if ow.Hwnd == 0 {
		return false
	}
	v, _, _ := procIsWindowVisible.Call(ow.Hwnd)
	return v != 0
}

func (ow *OnboardingWindow) Show() {
	ow.ensureCreated()
	if ow.Hwnd == 0 {
		return
	}
	ow.step = 0
	cfg := ow.App.Service.Config.Get()
	ApplyWin11WindowAttributes(ow.Hwnd, ResolveAppDarkTheme(cfg.ThemeMode), true)
	ow.App.ApplyWindowIcon(ow.Hwnd)
	procSetWindowTextW.Call(ow.Hwnd, uintptr(unsafe.Pointer(u16(core.T3(cfg.Language).WizardTitle))))
	procShowWindow.Call(ow.Hwnd, SW_RESTORE)
	procSetForegroundWindow.Call(ow.Hwnd)
	procInvalidateRect.Call(ow.Hwnd, 0, 0)
}

func (ow *OnboardingWindow) Invalidate() {
	if ow.Hwnd != 0 {
		procInvalidateRect.Call(ow.Hwnd, 0, 0)
	}
}

func (ow *OnboardingWindow) finishAndClose() {
	_ = ow.App.Service.Config.Update(func(c *core.AppConfig) {
		c.OnboardingCompleted = true
	})
	core.InvalidateAgyCache()
	ow.App.Service.NotifyChanged()
	ow.App.Service.RefreshAsync(true)
	if ow.Hwnd != 0 {
		procShowWindow.Call(ow.Hwnd, SW_HIDE)
	}
}

func wizardWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	ow := globalWizard
	if ow == nil {
		r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
		return r
	}

	switch msg {
	case WM_ERASEBKGND:
		return 1
	case WM_CLOSE:
		ow.finishAndClose()
		return 0
	case WM_SETCURSOR:
		if (lParam&0xFFFF) == 1 && ow.hoverID != "" {
			hand, _, _ := procLoadCursorW.Call(0, IDC_HAND)
			procSetCursor.Call(hand)
			return 1
		}
		r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
		return r
	case WM_MOUSEMOVE:
		mx := float32(int16(lParam & 0xFFFF))
		my := float32(int16((lParam >> 16) & 0xFFFF))
		nh := ""
		for _, z := range ow.zones {
			if z.Contains(mx, my) {
				nh = z.ID
				break
			}
		}
		if nh != ow.hoverID {
			ow.hoverID = nh
			procInvalidateRect.Call(hwnd, 0, 0)
		}
		return 0
	case WM_LBUTTONUP:
		mx := float32(int16(lParam & 0xFFFF))
		my := float32(int16((lParam >> 16) & 0xFFFF))
		for _, z := range ow.zones {
			if z.Contains(mx, my) && z.OnClick != nil {
				z.OnClick()
				break
			}
		}
		return 0
	case WM_PAINT:
		var ps PAINTSTRUCT
		hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		ow.paint(hdc)
		procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0
	}

	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}

func (ow *OnboardingWindow) paint(hdc uintptr) {
	var rc RECT
	procGetClientRect.Call(ow.Hwnd, uintptr(unsafe.Pointer(&rc)))
	w := rc.Right - rc.Left
	h := rc.Bottom - rc.Top
	if w <= 0 || h <= 0 {
		return
	}

	surf := NewMemorySurface(w, h)
	defer surf.Destroy()

	cfg := ow.App.Service.Config.Get()
	dark := ResolveAppDarkTheme(cfg.ThemeMode)
	pal := GetPalette(dark)
	txt := core.T(cfg.Language)
	t3 := core.T3(cfg.Language)
	scale := float32(GetWindowDPI(ow.Hwnd)) / 96.0

	cv := NewCanvas(surf.HDC, false)
	cv.Clear(pal.BgWindow)
	ow.zones = ow.zones[:0]

	pad := 26 * scale
	cw := float32(w) - pad*2

	// Header Banner with Logo & Step Dots
	hdrH := 82 * scale
	cv.FillRect(0, 0, float32(w), hdrH, pal.BgCard)
	cv.DrawLine(0, hdrH, float32(w), hdrH, 1, pal.Border)

	logo := ow.App.logoLightBmp
	if dark {
		logo = ow.App.logoDarkBmp
	}
	cv.DrawBitmap(logo, pad, 17*scale, 46*scale, 46*scale)
	cv.DrawText("AI Models Usage Monitor v"+core.AppVersion, RectF{X: pad + 58*scale, Y: 16 * scale, Width: cw - 150*scale, Height: 24 * scale}, 15.5*scale, true, pal.TextPrimary, 0, 1, true)
	cv.DrawText(t3.WizardSubtitle, RectF{X: pad + 58*scale, Y: 42 * scale, Width: cw - 150*scale, Height: 20 * scale}, 11.5*scale, false, pal.TextMuted, 0, 1, true)

	// Step Indicator Pills (1 / 2 / 3)
	for s := 0; s < 3; s++ {
		sx := float32(w) - pad - float32(3-s)*30*scale + 6*scale
		sy := 28 * scale
		sz := 24 * scale
		col := pal.TrackBg
		fg := pal.TextMuted
		if s == ow.step {
			col = pal.Accent
			fg = RGB(255, 255, 255)
		} else if s < ow.step {
			col = NewARGB(65, 22, 185, 121)
			fg = pal.Accent
		}
		cv.FillRoundRect(sx, sy, sz, sz, 12*scale, col)
		cv.DrawText(fmt.Sprintf("%d", s+1), RectF{X: sx, Y: sy, Width: sz, Height: sz}, 11.5*scale, true, fg, 1, 1, true)
	}

	cy := hdrH + 20*scale

	switch ow.step {
	case 0:
		ow.paintStepModels(cv, pad, cy, cw, scale, cfg, t3, pal)
	case 1:
		ow.paintStepCalibration(cv, pad, cy, cw, scale, cfg, txt, t3, pal)
	case 2:
		ow.paintStepInterval(cv, pad, cy, cw, scale, cfg, txt, t3, pal)
	}

	// Footer Navigation Bar
	botY := float32(h) - 58*scale
	cv.DrawLine(0, botY, float32(w), botY, 1, pal.Border)

	drawBtn := func(id, label string, rx, rw float32, primary bool, fn func()) {
		r := RectF{X: rx, Y: botY + 12*scale, Width: rw, Height: 34 * scale}
		bg := pal.BgCard
		fg := pal.TextPrimary
		if primary {
			bg = pal.Accent
			fg = RGB(255, 255, 255)
			if ow.hoverID == id {
				bg = pal.AccentHover
			}
		} else if ow.hoverID == id {
			bg = pal.BgCardHover
		}
		cv.FillRoundRect(r.X, r.Y, r.Width, r.Height, 6*scale, bg)
		if !primary {
			cv.StrokeRoundRect(r.X, r.Y, r.Width, r.Height, 6*scale, 1, pal.Border)
		}
		cv.DrawText(label, r, 12.5*scale, primary, fg, 1, 1, true)
		ow.zones = append(ow.zones, HitZone{ID: id, Bounds: r, OnClick: fn})
	}

	// Left Skip button
	skipW := cv.MeasureTextWidth(t3.WizardBtnSkip, 12*scale, false) + 28*scale
	drawBtn("wiz_skip", t3.WizardBtnSkip, pad, skipW, false, func() {
		ow.finishAndClose()
	})

	// Right Back & Next/Finish buttons
	rightEdge := float32(w) - pad
	if ow.step < 2 {
		nextW := cv.MeasureTextWidth(t3.WizardBtnNext, 12.5*scale, true) + 36*scale
		drawBtn("wiz_next", t3.WizardBtnNext, rightEdge-nextW, nextW, true, func() {
			ow.step++
			// Default calibration target to first enabled model when entering step 2
			if ow.step == 1 {
				c := ow.App.Service.Config.Get()
				for i, m := range c.Models {
					if m.Enabled {
						ow.calibIdx = i
						break
					}
				}
			}
			procInvalidateRect.Call(ow.Hwnd, 0, 0)
		})
		rightEdge -= nextW + 10*scale
	} else {
		finW := cv.MeasureTextWidth(t3.WizardBtnFinish, 12.5*scale, true) + 34*scale
		drawBtn("wiz_finish", t3.WizardBtnFinish, rightEdge-finW, finW, true, func() {
			ow.finishAndClose()
		})
		rightEdge -= finW + 10*scale
	}

	if ow.step > 0 {
		backW := cv.MeasureTextWidth(t3.WizardBtnBack, 12*scale, false) + 28*scale
		drawBtn("wiz_back", t3.WizardBtnBack, rightEdge-backW, backW, false, func() {
			ow.step--
			procInvalidateRect.Call(ow.Hwnd, 0, 0)
		})
	}

	cv.Close()
	BitBltSurface(hdc, surf)
}

func (ow *OnboardingWindow) paintStepModels(cv *Canvas, cx, cy, cw, scale float32, cfg core.AppConfig, t3 core.V3Texts, pal ThemePalette) {
	cv.DrawText(t3.WizardStep1Title, RectF{X: cx, Y: cy, Width: cw, Height: 24 * scale}, 15*scale, true, pal.TextPrimary, 0, 1, true)
	cy += 26 * scale
	cv.DrawText(t3.WizardStep1Desc, RectF{X: cx, Y: cy, Width: cw, Height: 26 * scale}, 11.5*scale, false, pal.TextMuted, 0, 0, false)
	cy += 32 * scale

	for i, m := range cfg.Models {
		modelID := m.ID
		rowH := 42 * scale
		r := RectF{X: cx, Y: cy, Width: cw, Height: rowH}
		id := fmt.Sprintf("wm_%d", i)
		bg := pal.BgCard
		if ow.hoverID == id {
			bg = pal.BgCardHover
		}
		cv.FillRoundRect(r.X, r.Y, r.Width, r.Height, 7*scale, bg)
		border := pal.Border
		if m.Enabled {
			border = pal.Accent
		}
		cv.StrokeRoundRect(r.X, r.Y, r.Width, r.Height, 7*scale, 1, border)

		bsz := 18 * scale
		bx := cx + 14*scale
		by := cy + (rowH-bsz)/2
		if m.Enabled {
			cv.FillRoundRect(bx, by, bsz, bsz, 4*scale, pal.Accent)
			cv.DrawText("✓", RectF{X: bx, Y: by - 1*scale, Width: bsz, Height: bsz}, 12.5*scale, true, RGB(255, 255, 255), 1, 1, true)
		} else {
			cv.FillRoundRect(bx, by, bsz, bsz, 4*scale, pal.BgInput)
			cv.StrokeRoundRect(bx, by, bsz, bsz, 4*scale, 1.2, pal.Border)
		}

		cv.DrawText(m.DisplayName, RectF{X: cx + 44*scale, Y: cy, Width: cw * 0.55, Height: rowH}, 12.5*scale, true, pal.TextPrimary, 0, 1, true)
		cv.DrawText(m.Platform, RectF{X: cx + cw*0.60, Y: cy, Width: cw*0.40 - 14*scale, Height: rowH}, 11.5*scale, false, pal.TextMuted, 2, 1, true)

		ow.zones = append(ow.zones, HitZone{
			ID:     id,
			Bounds: r,
			OnClick: func() {
				_ = ow.App.Service.Config.Update(func(c *core.AppConfig) {
					for j := range c.Models {
						if c.Models[j].ID == modelID {
							c.Models[j].Enabled = !c.Models[j].Enabled
						}
					}
				})
				ow.App.Service.NotifyChanged()
				procInvalidateRect.Call(ow.Hwnd, 0, 0)
			},
		})
		cy += rowH + 8*scale
	}
}

func (ow *OnboardingWindow) paintStepCalibration(cv *Canvas, cx, cy, cw, scale float32, cfg core.AppConfig, txt core.Texts, t3 core.V3Texts, pal ThemePalette) {
	cv.DrawText(t3.WizardStep2Title, RectF{X: cx, Y: cy, Width: cw, Height: 24 * scale}, 15*scale, true, pal.TextPrimary, 0, 1, true)
	cy += 26 * scale
	cv.DrawText(t3.WizardStep2Desc, RectF{X: cx, Y: cy, Width: cw, Height: 26 * scale}, 11.5*scale, false, pal.TextMuted, 0, 0, false)
	cy += 32 * scale

	if ow.calibIdx >= len(cfg.Models) {
		ow.calibIdx = 0
	}

	// Quick selector pills for enabled models (or first 3)
	px := cx
	for i, m := range cfg.Models {
		if !m.Enabled && i > 1 {
			continue
		}
		idx := i
		pw := cv.MeasureTextWidth(m.ShortLabel, 11.5*scale, true) + 22*scale
		if px+pw > cx+cw {
			break
		}
		r := RectF{X: px, Y: cy, Width: pw, Height: 28 * scale}
		active := ow.calibIdx == idx
		bg := pal.BgCard
		fg := pal.TextPrimary
		if active {
			bg = pal.Accent
			fg = RGB(255, 255, 255)
		} else if ow.hoverID == fmt.Sprintf("wmp_%d", idx) {
			bg = pal.BgCardHover
		}
		cv.FillRoundRect(r.X, r.Y, r.Width, r.Height, 6*scale, bg)
		if !active {
			cv.StrokeRoundRect(r.X, r.Y, r.Width, r.Height, 6*scale, 1, pal.Border)
		}
		cv.DrawText(m.ShortLabel, r, 11.5*scale, true, fg, 1, 1, true)
		ow.zones = append(ow.zones, HitZone{
			ID:     fmt.Sprintf("wmp_%d", idx),
			Bounds: r,
			OnClick: func() {
				ow.calibIdx = idx
				procInvalidateRect.Call(ow.Hwnd, 0, 0)
			},
		})
		px += pw + 8*scale
	}
	cy += 38 * scale

	curM := cfg.Models[ow.calibIdx]
	modelID := curM.ID

	// Source mode toggle buttons
	modes := []struct {
		code  string
		label string
	}{
		{core.SourceModeAuto, txt.SourceAuto},
		{core.SourceModeManual, txt.SourceManual},
	}
	mx := cx
	for _, md := range modes {
		mc := md.code
		mw := cv.MeasureTextWidth(md.label, 12*scale, true) + 28*scale
		r := RectF{X: mx, Y: cy, Width: mw, Height: 30 * scale}
		active := curM.SourceMode == mc
		bg := pal.BgCard
		fg := pal.TextPrimary
		border := pal.Border
		if active {
			bg = NewARGB(42, 22, 185, 121)
			fg = pal.Accent
			border = pal.Accent
		}
		cv.FillRoundRect(r.X, r.Y, r.Width, r.Height, 6*scale, bg)
		cv.StrokeRoundRect(r.X, r.Y, r.Width, r.Height, 6*scale, 1, border)
		cv.DrawText(md.label, r, 12*scale, active, fg, 1, 1, true)
		ow.zones = append(ow.zones, HitZone{
			ID:     "wmode_" + mc,
			Bounds: r,
			OnClick: func() {
				_ = ow.App.Service.Config.Update(func(c *core.AppConfig) {
					for j := range c.Models {
						if c.Models[j].ID == modelID {
							c.Models[j].SourceMode = mc
						}
					}
				})
				procInvalidateRect.Call(ow.Hwnd, 0, 0)
			},
		})
		mx += mw + 10*scale
	}
	cy += 42 * scale

	if curM.SourceMode == core.SourceModeAuto && strings.Contains(strings.ToLower(curM.Platform), "antigravity") {
		agyExe := core.FindAgyExecutable()
		boxH := 76 * scale
		cv.FillRoundRect(cx, cy, cw, boxH, 8*scale, pal.BgCard)
		cv.StrokeRoundRect(cx, cy, cw, boxH, 8*scale, 1, pal.Border)
		if agyExe != "" {
			cv.DrawText("✓ "+agyExe, RectF{X: cx + 14*scale, Y: cy + 16*scale, Width: cw - 28*scale, Height: 44 * scale}, 12*scale, true, pal.Accent, 0, 1, false)
		} else {
			cv.DrawText(core.NotConnectedHint(cfg.Language), RectF{X: cx + 14*scale, Y: cy + 10*scale, Width: cw - 28*scale, Height: 26 * scale}, 11.5*scale, false, pal.TextMuted, 0, 0, false)
			btnLbl := core.InstallAgyButtonText(cfg.Language)
			bw := cv.MeasureTextWidth(btnLbl, 12*scale, true) + 24*scale
			br := RectF{X: cx + 14*scale, Y: cy + 40*scale, Width: bw, Height: 28 * scale}
			bbg := pal.Accent
			if ow.hoverID == "wiz_inst_agy" {
				bbg = pal.AccentHover
			}
			cv.FillRoundRect(br.X, br.Y, br.Width, br.Height, 6*scale, bbg)
			cv.DrawText(btnLbl, br, 12*scale, true, RGB(255, 255, 255), 1, 1, true)
			ow.zones = append(ow.zones, HitZone{ID: "wiz_inst_agy", Bounds: br, OnClick: func() {
				LaunchOfficialAgyCLIInstaller()
			}})
		}
		return
	}

	// Quick Manual Calibration steppers
	drawWizStep := func(id, lbl, val string, dec, inc func()) {
		rh := 34 * scale
		cv.DrawText(lbl, RectF{X: cx, Y: cy, Width: cw * 0.58, Height: rh}, 12*scale, false, pal.TextPrimary, 0, 1, true)
		btnW := 30 * scale
		valW := 86 * scale
		rx := cx + cw - (btnW*2 + valW + 8*scale)

		dR := RectF{X: rx, Y: cy + 3*scale, Width: btnW, Height: rh - 6*scale}
		cv.FillRoundRect(dR.X, dR.Y, dR.Width, dR.Height, 5*scale, pal.BgCard)
		cv.StrokeRoundRect(dR.X, dR.Y, dR.Width, dR.Height, 5*scale, 1, pal.Border)
		cv.DrawText("−", dR, 14*scale, true, pal.TextPrimary, 1, 1, true)
		ow.zones = append(ow.zones, HitZone{ID: id + "_d", Bounds: dR, OnClick: dec})

		vR := RectF{X: rx + btnW + 4*scale, Y: cy + 3*scale, Width: valW, Height: rh - 6*scale}
		cv.FillRoundRect(vR.X, vR.Y, vR.Width, vR.Height, 5*scale, pal.BgInput)
		cv.StrokeRoundRect(vR.X, vR.Y, vR.Width, vR.Height, 5*scale, 1, pal.Border)
		cv.DrawText(val, vR, 12*scale, true, pal.Accent, 1, 1, true)

		iR := RectF{X: vR.X + valW + 4*scale, Y: cy + 3*scale, Width: btnW, Height: rh - 6*scale}
		cv.FillRoundRect(iR.X, iR.Y, iR.Width, iR.Height, 5*scale, pal.BgCard)
		cv.StrokeRoundRect(iR.X, iR.Y, iR.Width, iR.Height, 5*scale, 1, pal.Border)
		cv.DrawText("+", iR, 14*scale, true, pal.TextPrimary, 1, 1, true)
		ow.zones = append(ow.zones, HitZone{ID: id + "_i", Bounds: iR, OnClick: inc})
		cy += rh + 6*scale
	}

	upd := func(fn func(*core.ModelConfig)) {
		_ = ow.App.Service.Config.Update(func(c *core.AppConfig) {
			for j := range c.Models {
				if c.Models[j].ID == modelID {
					fn(&c.Models[j])
				}
			}
		})
		procInvalidateRect.Call(ow.Hwnd, 0, 0)
	}

	now := time.Now()
	wHrs := int(math.Max(1, math.Round(time.Unix(curM.WeeklyResetUnix, 0).Sub(now).Hours())))
	fMin := int(math.Max(5, math.Round(time.Unix(curM.FiveHourResetUnix, 0).Sub(now).Minutes())))

	drawWizStep("w_wp", txt.LblWeeklyUsedPct, fmt.Sprintf("%.0f%%", curM.ManualWeeklyPct),
		func() { upd(func(m *core.ModelConfig) { m.ManualWeeklyPct = math.Max(0, m.ManualWeeklyPct-2) }) },
		func() { upd(func(m *core.ModelConfig) { m.ManualWeeklyPct = math.Min(100, m.ManualWeeklyPct+2) }) },
	)
	drawWizStep("w_fp", txt.LblFiveHourUsedPct, fmt.Sprintf("%.0f%%", curM.ManualFiveHourPct),
		func() { upd(func(m *core.ModelConfig) { m.ManualFiveHourPct = math.Max(0, m.ManualFiveHourPct-2) }) },
		func() { upd(func(m *core.ModelConfig) { m.ManualFiveHourPct = math.Min(100, m.ManualFiveHourPct+2) }) },
	)
	drawWizStep("w_wh", txt.LblWeeklyRemHours, fmt.Sprintf("%dd %dh", wHrs/24, wHrs%24),
		func() {
			nh := wHrs - 2
			if nh < 1 {
				nh = 1
			}
			upd(func(m *core.ModelConfig) { m.WeeklyResetUnix = time.Now().Add(time.Duration(nh) * time.Hour).Unix() })
		},
		func() {
			nh := wHrs + 2
			if nh > 168 {
				nh = 168
			}
			upd(func(m *core.ModelConfig) { m.WeeklyResetUnix = time.Now().Add(time.Duration(nh) * time.Hour).Unix() })
		},
	)
	drawWizStep("w_fm", txt.LblFiveHourRemMins, fmt.Sprintf("%dh %dm", fMin/60, fMin%60),
		func() {
			nm := fMin - 10
			if nm < 5 {
				nm = 5
			}
			upd(func(m *core.ModelConfig) { m.FiveHourResetUnix = time.Now().Add(time.Duration(nm) * time.Minute).Unix() })
		},
		func() {
			nm := fMin + 10
			if nm > 300 {
				nm = 300
			}
			upd(func(m *core.ModelConfig) { m.FiveHourResetUnix = time.Now().Add(time.Duration(nm) * time.Minute).Unix() })
		},
	)
}

func (ow *OnboardingWindow) paintStepInterval(cv *Canvas, cx, cy, cw, scale float32, cfg core.AppConfig, txt core.Texts, t3 core.V3Texts, pal ThemePalette) {
	cv.DrawText(t3.WizardStep3Title, RectF{X: cx, Y: cy, Width: cw, Height: 24 * scale}, 15*scale, true, pal.TextPrimary, 0, 1, true)
	cy += 26 * scale
	cv.DrawText(t3.WizardStep3Desc, RectF{X: cx, Y: cy, Width: cw, Height: 26 * scale}, 11.5*scale, false, pal.TextMuted, 0, 0, false)
	cy += 36 * scale

	// Quick interval pills
	cv.DrawText(txt.LblAutoFetchSec, RectF{X: cx, Y: cy, Width: cw, Height: 22 * scale}, 12.5*scale, true, pal.TextPrimary, 0, 1, true)
	cy += 28 * scale

	px := cx
	for _, sec := range []int{15, 30, 60, 120, 300} {
		sv := sec
		lbl := fmt.Sprintf("%d s", sv)
		pw := 74 * scale
		r := RectF{X: px, Y: cy, Width: pw, Height: 34 * scale}
		active := cfg.RefreshIntervalSec == sv
		bg := pal.BgCard
		fg := pal.TextPrimary
		if active {
			bg = pal.Accent
			fg = RGB(255, 255, 255)
		} else if ow.hoverID == fmt.Sprintf("wsec_%d", sv) {
			bg = pal.BgCardHover
		}
		cv.FillRoundRect(r.X, r.Y, r.Width, r.Height, 6*scale, bg)
		if !active {
			cv.StrokeRoundRect(r.X, r.Y, r.Width, r.Height, 6*scale, 1, pal.Border)
		}
		cv.DrawText(lbl, r, 12*scale, true, fg, 1, 1, true)
		ow.zones = append(ow.zones, HitZone{
			ID:     fmt.Sprintf("wsec_%d", sv),
			Bounds: r,
			OnClick: func() {
				_ = ow.App.Service.Config.Update(func(c *core.AppConfig) { c.RefreshIntervalSec = sv })
				procInvalidateRect.Call(ow.Hwnd, 0, 0)
			},
		})
		px += pw + 10*scale
	}
	cy += 52 * scale

	// Show Refresh Remaining Time checkbox
	rowH := 30 * scale
	r := RectF{X: cx, Y: cy, Width: cw, Height: rowH}
	bsz := 18 * scale
	by := cy + (rowH-bsz)/2
	if cfg.ShowRefreshTime {
		cv.FillRoundRect(cx, by, bsz, bsz, 4*scale, pal.Accent)
		cv.DrawText("✓", RectF{X: cx, Y: by - 1*scale, Width: bsz, Height: bsz}, 12.5*scale, true, RGB(255, 255, 255), 1, 1, true)
	} else {
		cv.FillRoundRect(cx, by, bsz, bsz, 4*scale, pal.BgInput)
		cv.StrokeRoundRect(cx, by, bsz, bsz, 4*scale, 1.2, pal.Border)
	}
	cv.DrawText(txt.OptShowRefreshTime, RectF{X: cx + bsz + 10*scale, Y: cy, Width: cw - bsz - 12*scale, Height: rowH}, 12.5*scale, false, pal.TextPrimary, 0, 1, true)
	ow.zones = append(ow.zones, HitZone{
		ID:     "wiz_show_rem",
		Bounds: r,
		OnClick: func() {
			_ = ow.App.Service.Config.Update(func(c *core.AppConfig) { c.ShowRefreshTime = !c.ShowRefreshTime })
			procInvalidateRect.Call(ow.Hwnd, 0, 0)
		},
	})
	cy += 48 * scale

	// External config.yaml info card
	cv.FillRoundRect(cx, cy, cw, 54*scale, 8*scale, pal.BgCard)
	cv.StrokeRoundRect(cx, cy, cw, 54*scale, 8*scale, 1, pal.Border)
	cv.DrawText(t3.WizardIntervalTip, RectF{X: cx + 14*scale, Y: cy + 6*scale, Width: cw - 28*scale, Height: 22 * scale}, 11.5*scale, false, pal.TextPrimary, 0, 1, true)
	cv.DrawText(ow.App.Service.Config.FilePath(), RectF{X: cx + 14*scale, Y: cy + 28*scale, Width: cw - 28*scale, Height: 18 * scale}, 10.5*scale, false, pal.Accent, 0, 1, true)
}
