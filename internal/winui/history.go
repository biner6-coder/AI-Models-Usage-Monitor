//go:build windows

package winui

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"

	"github.com/biner6-coder/AI-Models-Usage-Monitor/internal/core"
)

type HistoryWindow struct {
	App         *AppController
	Hwnd        uintptr
	period      string
	targetDate  time.Time
	modelFilter string
	scrollRow   int
	zones       []HitZone
	hoverID     string
}

var globalHistory *HistoryWindow

func NewHistoryWindow(app *AppController) *HistoryWindow {
	hw := &HistoryWindow{
		App:         app,
		period:      core.PeriodByDate,
		targetDate:  time.Now(),
		modelFilter: "all",
	}
	globalHistory = hw

	cls := u16("AIModelsUsageMonitor_History")
	arrow, _, _ := procLoadCursorW.Call(0, IDC_ARROW)
	wc := WNDCLASSEXW{
		CbSize:        uint32(unsafe.Sizeof(WNDCLASSEXW{})),
		LpfnWndProc:   syscall.NewCallback(historyWndProc),
		HInstance:     app.HInstance,
		HIcon:         app.iconApp,
		HCursor:       arrow,
		LpszClassName: cls,
		HIconSm:       app.iconApp,
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	return hw
}

func (hw *HistoryWindow) ensureCreated() {
	if hw.Hwnd != 0 {
		return
	}
	cfg := hw.App.Service.Config.Get()
	txt := core.T(cfg.Language)
	scale := float32(GetWindowDPI(hw.App.TaskbarHwnd)) / 96.0

	winW := int32(880 * scale)
	winH := int32(620 * scale)

	cls := u16("AIModelsUsageMonitor_History")
	hwnd, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(cls)),
		uintptr(unsafe.Pointer(u16(txt.HistoryTitle))),
		WS_OVERLAPPED|WS_CAPTION|WS_SYSMENU|WS_MINIMIZEBOX,
		180, 120, uintptr(winW), uintptr(winH),
		0, 0, hw.App.HInstance, 0,
	)
	hw.Hwnd = hwnd
}

func (hw *HistoryWindow) IsVisible() bool {
	if hw.Hwnd == 0 {
		return false
	}
	v, _, _ := procIsWindowVisible.Call(hw.Hwnd)
	return v != 0
}

func (hw *HistoryWindow) Show() {
	hw.ensureCreated()
	if hw.Hwnd == 0 {
		return
	}
	cfg := hw.App.Service.Config.Get()
	ApplyWin11WindowAttributes(hw.Hwnd, ResolveAppDarkTheme(cfg.ThemeMode), true)
	procSetWindowTextW.Call(hw.Hwnd, uintptr(unsafe.Pointer(u16(core.T(cfg.Language).HistoryTitle))))
	procShowWindow.Call(hw.Hwnd, SW_RESTORE)
	procSetForegroundWindow.Call(hw.Hwnd)
	hw.Invalidate()
}

func (hw *HistoryWindow) Invalidate() {
	if hw.Hwnd != 0 {
		cfg := hw.App.Service.Config.Get()
		ApplyWin11WindowAttributes(hw.Hwnd, ResolveAppDarkTheme(cfg.ThemeMode), true)
		procSetWindowTextW.Call(hw.Hwnd, uintptr(unsafe.Pointer(u16(core.T(cfg.Language).HistoryTitle))))
		procInvalidateRect.Call(hw.Hwnd, 0, 0)
	}
}

func historyWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	hw := globalHistory
	if hw == nil {
		r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
		return r
	}

	switch msg {
	case WM_ERASEBKGND:
		return 1

	case WM_CLOSE:
		procShowWindow.Call(hwnd, SW_HIDE)
		return 0

	case WM_MOUSEWHEEL:
		delta := int16((wParam >> 16) & 0xFFFF)
		if delta < 0 {
			hw.scrollRow++
		} else if delta > 0 && hw.scrollRow > 0 {
			hw.scrollRow--
		}
		procInvalidateRect.Call(hwnd, 0, 0)
		return 0

	case WM_MOUSEMOVE:
		mx := float32(int16(lParam & 0xFFFF))
		my := float32(int16((lParam >> 16) & 0xFFFF))
		newHover := ""
		for _, z := range hw.zones {
			if z.Contains(mx, my) {
				newHover = z.ID
				break
			}
		}
		if newHover != "" {
			hand, _, _ := procLoadCursorW.Call(0, IDC_HAND)
			procSetCursor.Call(hand)
		}
		if newHover != hw.hoverID {
			hw.hoverID = newHover
			procInvalidateRect.Call(hwnd, 0, 0)
		}
		return 0

	case WM_LBUTTONUP:
		mx := float32(int16(lParam & 0xFFFF))
		my := float32(int16((lParam >> 16) & 0xFFFF))
		for _, z := range hw.zones {
			if z.Contains(mx, my) && z.OnClick != nil {
				z.OnClick()
				break
			}
		}
		return 0

	case WM_PAINT:
		var ps PAINTSTRUCT
		hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		hw.paint(hdc)
		procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0
	}

	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}

func (hw *HistoryWindow) paint(hdc uintptr) {
	var rc RECT
	procGetClientRect.Call(hw.Hwnd, uintptr(unsafe.Pointer(&rc)))
	w := rc.Right - rc.Left
	h := rc.Bottom - rc.Top
	if w <= 0 || h <= 0 {
		return
	}

	surf := NewMemorySurface(w, h)
	defer surf.Destroy()

	cfg := hw.App.Service.Config.Get()
	dark := ResolveAppDarkTheme(cfg.ThemeMode)
	pal := GetPalette(dark)
	txt := core.T(cfg.Language)
	scale := float32(GetWindowDPI(hw.Hwnd)) / 96.0

	cv := NewCanvas(surf.HDC, false)
	cv.Clear(pal.BgWindow)
	hw.zones = hw.zones[:0]

	pad := 20 * scale
	cw := float32(w) - pad*2
	cy := 16 * scale

	// Row 1: Period Selector Tabs + Export / Reset Buttons
	periods := []struct {
		id    string
		label string
	}{
		{core.PeriodByDate, txt.PeriodByDate},
		{core.PeriodLast24H, txt.PeriodLast24H},
		{core.PeriodLast7D, txt.PeriodLast7D},
		{core.PeriodLast30D, txt.PeriodLast30D},
	}

	px := pad
	for _, p := range periods {
		pid := p.id
		pw := cv.MeasureTextWidth(p.label, 12*scale, true) + 22*scale
		r := RectF{X: px, Y: cy, Width: pw, Height: 30 * scale}
		active := hw.period == pid
		bg := pal.BgCard
		fg := pal.TextPrimary
		if active {
			bg = pal.Accent
			fg = RGB(255, 255, 255)
		} else if hw.hoverID == "per_"+pid {
			bg = pal.BgCardHover
		}
		cv.FillRoundRect(r.X, r.Y, r.Width, r.Height, 6*scale, bg)
		if !active {
			cv.StrokeRoundRect(r.X, r.Y, r.Width, r.Height, 6*scale, 1, pal.Border)
		}
		cv.DrawText(p.label, r, 12*scale, true, fg, 1, 1, true)
		hw.zones = append(hw.zones, HitZone{
			ID:     "per_" + pid,
			Bounds: r,
			OnClick: func() {
				hw.period = pid
				hw.scrollRow = 0
				hw.Invalidate()
			},
		})
		px += pw + 7*scale
	}

	rep := hw.App.Service.History.Query(hw.period, hw.targetDate, hw.modelFilter, txt.FilterAllModels)

	// Right-side Export CSV & Reset buttons
	rightX := float32(w) - pad
	drawActionBtn := func(id, label string, danger bool, fn func()) {
		bw := cv.MeasureTextWidth(label, 11.5*scale, false) + 20*scale
		bx := rightX - bw
		r := RectF{X: bx, Y: cy, Width: bw, Height: 30 * scale}
		bg := pal.BgCard
		if hw.hoverID == id {
			bg = pal.BgCardHover
		}
		cv.FillRoundRect(r.X, r.Y, r.Width, r.Height, 6*scale, bg)
		fg := pal.TextPrimary
		if danger {
			fg = pal.CritRed
		}
		cv.StrokeRoundRect(r.X, r.Y, r.Width, r.Height, 6*scale, 1, pal.Border)
		cv.DrawText(label, r, 11.5*scale, false, fg, 1, 1, true)
		hw.zones = append(hw.zones, HitZone{ID: id, Bounds: r, OnClick: fn})
		rightX = bx - 8*scale
	}

	drawActionBtn("btn_clear", txt.BtnClearHistory, true, func() {
		res, _, _ := procMessageBoxW.Call(hw.Hwnd, uintptr(unsafe.Pointer(u16(txt.ClearConfirmMsg))), uintptr(unsafe.Pointer(u16(txt.HistoryTitle))), MB_YESNO|MB_ICONQUESTION)
		if res == IDYES {
			_ = hw.App.Service.History.Clear()
			hw.Invalidate()
		}
	})
	drawActionBtn("btn_export", txt.BtnExportCSV, false, func() {
		outDir := core.AppDataDir()
		if home, err := os.UserHomeDir(); err == nil {
			desk := filepath.Join(home, "Desktop")
			if st, e := os.Stat(desk); e == nil && st.IsDir() {
				outDir = desk
			}
		}
		fname := filepath.Join(outDir, fmt.Sprintf("AI_Usage_History_%s.csv", time.Now().Format("20060102_150405")))
		if err := core.ExportReportCSV(rep, fname); err == nil {
			msg := txt.ExportSuccessMsg + "\n" + fname
			procMessageBoxW.Call(hw.Hwnd, uintptr(unsafe.Pointer(u16(msg))), uintptr(unsafe.Pointer(u16(txt.BtnExportCSV))), MB_OK|MB_ICONINFO)
		}
	})
	cy += 38 * scale

	// Row 2: Model Filter Pills + Date Navigator (when PeriodByDate is active)
	mx := pad
	modelOpts := []struct {
		id    string
		label string
	}{
		{"all", txt.FilterAllModels},
		{"codex-main", "ChatGPT Codex"},
		{"antigravity-main", "Gemini Antigravity"},
	}
	for _, m := range cfg.Models {
		if m.ID != "codex-main" && m.ID != "antigravity-main" && m.Enabled {
			modelOpts = append(modelOpts, struct{ id, label string }{m.ID, m.ShortLabel})
		}
	}

	for _, mo := range modelOpts {
		mid := mo.id
		mw := cv.MeasureTextWidth(mo.label, 11.5*scale, false) + 20*scale
		r := RectF{X: mx, Y: cy, Width: mw, Height: 27 * scale}
		active := hw.modelFilter == mid
		bg := pal.BgCard
		fg := pal.TextMuted
		if active {
			bg = NewARGB(42, 22, 185, 121)
			fg = pal.Accent
		} else if hw.hoverID == "mf_"+mid {
			bg = pal.BgCardHover
		}
		cv.FillRoundRect(r.X, r.Y, r.Width, r.Height, 6*scale, bg)
		border := pal.Border
		if active {
			border = pal.Accent
		}
		cv.StrokeRoundRect(r.X, r.Y, r.Width, r.Height, 6*scale, 1, border)
		cv.DrawText(mo.label, r, 11.5*scale, active, fg, 1, 1, true)
		hw.zones = append(hw.zones, HitZone{
			ID:     "mf_" + mid,
			Bounds: r,
			OnClick: func() {
				hw.modelFilter = mid
				hw.scrollRow = 0
				hw.Invalidate()
			},
		})
		mx += mw + 6*scale
	}

	if hw.period == core.PeriodByDate {
		dx := float32(w) - pad
		drawDateBtn := func(id, lbl string, fn func()) {
			bw := cv.MeasureTextWidth(lbl, 11.5*scale, false) + 18*scale
			bx := dx - bw
			r := RectF{X: bx, Y: cy, Width: bw, Height: 27 * scale}
			bg := pal.BgCard
			if hw.hoverID == id {
				bg = pal.BgCardHover
			}
			cv.FillRoundRect(r.X, r.Y, r.Width, r.Height, 6*scale, bg)
			cv.StrokeRoundRect(r.X, r.Y, r.Width, r.Height, 6*scale, 1, pal.Border)
			cv.DrawText(lbl, r, 11.5*scale, false, pal.TextPrimary, 1, 1, true)
			hw.zones = append(hw.zones, HitZone{ID: id, Bounds: r, OnClick: fn})
			dx = bx - 6*scale
		}

		drawDateBtn("dt_today", txt.BtnToday, func() {
			hw.targetDate = time.Now()
			hw.scrollRow = 0
			hw.Invalidate()
		})
		drawDateBtn("dt_next", txt.BtnNextDay, func() {
			hw.targetDate = hw.targetDate.AddDate(0, 0, 1)
			hw.scrollRow = 0
			hw.Invalidate()
		})

		dateLbl := hw.targetDate.Format("2006-01-02")
		dw := 98 * scale
		dr := RectF{X: dx - dw, Y: cy, Width: dw, Height: 27 * scale}
		cv.FillRoundRect(dr.X, dr.Y, dr.Width, dr.Height, 6*scale, pal.BgInput)
		cv.StrokeRoundRect(dr.X, dr.Y, dr.Width, dr.Height, 6*scale, 1, pal.Accent)
		cv.DrawText(dateLbl, dr, 12*scale, true, pal.Accent, 1, 1, true)
		dx = dr.X - 6*scale

		drawDateBtn("dt_prev", txt.BtnPrevDay, func() {
			hw.targetDate = hw.targetDate.AddDate(0, 0, -1)
			hw.scrollRow = 0
			hw.Invalidate()
		})
	}
	cy += 36 * scale

	// Row 3: 4 Summary KPI Cards
	kpis := []struct {
		title string
		val   string
		col   ARGB
	}{
		{txt.StatTotalDelta, fmt.Sprintf("%.1f%%", rep.TotalDelta), pal.Accent},
		{txt.StatPeakFiveHour, fmt.Sprintf("%.0f%%", rep.PeakFiveHour), StatusColor(rep.PeakFiveHour, cfg.WarnThresholdPct, cfg.CritThresholdPct, pal)},
		{txt.StatPeakWeekly, fmt.Sprintf("%.0f%%", rep.PeakWeekly), StatusColor(rep.PeakWeekly, cfg.WarnThresholdPct, cfg.CritThresholdPct, pal)},
		{txt.StatActiveSlots, fmt.Sprintf("%d", rep.ActiveSlots), pal.TextPrimary},
	}
	kpiGap := 12 * scale
	kpiW := (cw - kpiGap*3) / 4.0
	kpiH := 62 * scale
	for i, k := range kpis {
		kx := pad + float32(i)*(kpiW+kpiGap)
		cv.FillRoundRect(kx, cy, kpiW, kpiH, 8*scale, pal.BgCard)
		cv.StrokeRoundRect(kx, cy, kpiW, kpiH, 8*scale, 1, pal.Border)
		cv.DrawText(k.title, RectF{X: kx + 12*scale, Y: cy + 8*scale, Width: kpiW - 24*scale, Height: 18 * scale}, 11*scale, false, pal.TextMuted, 0, 1, true)
		cv.DrawText(k.val, RectF{X: kx + 12*scale, Y: cy + 28*scale, Width: kpiW - 24*scale, Height: 26 * scale}, 18*scale, true, k.col, 0, 1, true)
	}
	cy += kpiH + 12*scale

	// Row 4: Interactive Usage Distribution Bar Chart
	chartH := 188 * scale
	cv.FillRoundRect(pad, cy, cw, chartH, 9*scale, pal.BgCard)
	cv.StrokeRoundRect(pad, cy, cw, chartH, 9*scale, 1, pal.Border)

	chartTitle := txt.ChartHourlyTitle
	if hw.period == core.PeriodLast7D || hw.period == core.PeriodLast30D {
		chartTitle = txt.ChartDailyTitle
	}
	cv.DrawText(chartTitle, RectF{X: pad + 14*scale, Y: cy + 8*scale, Width: cw - 28*scale, Height: 20 * scale}, 12.5*scale, true, pal.TextPrimary, 0, 1, true)

	plotX := pad + 42*scale
	plotY := cy + 34*scale
	plotW := cw - 58*scale
	plotH := chartH - 60*scale

	maxVal := float64(10.0)
	for _, b := range rep.Buckets {
		v := b.UsageDelta
		if v == 0 && b.PeakFiveHour > 0 {
			v = b.PeakFiveHour * 0.25
		}
		if v > maxVal {
			maxVal = v
		}
	}
	maxVal *= 1.15

	// Horizontal grid lines
	for g := 0; g <= 3; g++ {
		gy := plotY + plotH - (plotH*float32(g))/3.0
		cv.DrawLine(plotX, gy, plotX+plotW, gy, 1, pal.TrackBg)
		gVal := maxVal * float64(g) / 3.0
		cv.DrawText(fmt.Sprintf("%.0f", gVal), RectF{X: pad + 4*scale, Y: gy - 8*scale, Width: 34 * scale, Height: 16 * scale}, 10*scale, false, pal.TextMuted, 2, 1, true)
	}

	nBars := len(rep.Buckets)
	if nBars > 0 {
		slotW := plotW / float32(nBars)
		barW := slotW * 0.62
		if barW > 28*scale {
			barW = 28 * scale
		}
		if barW < 4*scale {
			barW = 4 * scale
		}
		for i, b := range rep.Buckets {
			val := b.UsageDelta
			if val == 0 && b.PeakFiveHour > 0 {
				val = b.PeakFiveHour * 0.2
			}
			bh := float32(val/maxVal) * plotH
			if val > 0 && bh < 4*scale {
				bh = 4 * scale
			}
			bx := plotX + float32(i)*slotW + (slotW-barW)/2.0
			by := plotY + plotH - bh

			barID := fmt.Sprintf("bar_%d", i)
			if bh > 0 {
				barCol := pal.Accent
				if b.PeakFiveHour >= float64(cfg.CritThresholdPct) {
					barCol = pal.CritRed
				} else if b.PeakFiveHour >= float64(cfg.WarnThresholdPct) {
					barCol = pal.WarnAmber
				}
				if hw.hoverID == barID {
					barCol = pal.AccentHover
				}
				cv.FillRoundRect(bx, by, barW, bh, 3*scale, barCol)
			}

			hitR := RectF{X: plotX + float32(i)*slotW, Y: plotY, Width: slotW, Height: plotH + 20*scale}
			hw.zones = append(hw.zones, HitZone{ID: barID, Bounds: hitR})

			if hw.hoverID == barID && (b.UsageDelta > 0 || b.PeakFiveHour > 0) {
				callStr := fmt.Sprintf("%s | Δ %.1f%% | 5H %.0f%%", b.TimeSlot, b.UsageDelta, b.PeakFiveHour)
				cv.DrawText(callStr, RectF{X: pad + cw*0.42, Y: cy + 8*scale, Width: cw*0.58 - 14*scale, Height: 20 * scale}, 11.5*scale, true, pal.Accent, 2, 1, true)
			}

			if b.Label != "" {
				cv.DrawText(b.Label, RectF{X: plotX + float32(i)*slotW - 4*scale, Y: plotY + plotH + 4*scale, Width: slotW + 8*scale, Height: 16 * scale}, 9.5*scale, false, pal.TextMuted, 1, 1, true)
			}
		}
	}
	cy += chartH + 12*scale

	// Row 5: Detailed Time-Slot Breakdown Table
	tableH := float32(h) - cy - 14*scale
	if tableH > 60*scale {
		cv.FillRoundRect(pad, cy, cw, tableH, 9*scale, pal.BgCard)
		cv.StrokeRoundRect(pad, cy, cw, tableH, 9*scale, 1, pal.Border)

		hdrH := 28 * scale
		cv.DrawLine(pad, cy+hdrH, pad+cw, cy+hdrH, 1, pal.Border)

		c1 := pad + 14*scale
		c2 := pad + cw*0.36
		c3 := pad + cw*0.58
		c4 := pad + cw*0.76

		cv.DrawText(txt.TableTimeSlot, RectF{X: c1, Y: cy, Width: cw * 0.34, Height: hdrH}, 11*scale, true, pal.TextMuted, 0, 1, true)
		cv.DrawText(txt.TableModel, RectF{X: c2, Y: cy, Width: cw * 0.20, Height: hdrH}, 11*scale, true, pal.TextMuted, 0, 1, true)
		cv.DrawText(txt.TableFiveHourPeak, RectF{X: c3, Y: cy, Width: cw * 0.16, Height: hdrH}, 11*scale, true, pal.TextMuted, 0, 1, true)
		cv.DrawText(txt.TableWeeklyPeak, RectF{X: c4, Y: cy, Width: cw * 0.12, Height: hdrH}, 11*scale, true, pal.TextMuted, 0, 1, true)
		cv.DrawText(txt.TableUsageDelta, RectF{X: pad + cw*0.86, Y: cy, Width: cw*0.14 - 14*scale, Height: hdrH}, 11*scale, true, pal.TextMuted, 2, 1, true)

		rowH := 26 * scale
		maxRows := int((tableH - hdrH - 4*scale) / rowH)
		if maxRows < 1 {
			maxRows = 1
		}
		if hw.scrollRow > len(rep.TableRows)-maxRows {
			hw.scrollRow = len(rep.TableRows) - maxRows
		}
		if hw.scrollRow < 0 {
			hw.scrollRow = 0
		}

		ry := cy + hdrH + 2*scale
		for i := 0; i < maxRows && (hw.scrollRow+i) < len(rep.TableRows); i++ {
			row := rep.TableRows[hw.scrollRow+i]
			if i%2 == 1 {
				cv.FillRect(pad+2, ry, cw-4, rowH, NewARGB(18, 128, 128, 128))
			}
			cv.DrawText(row.TimeSlot, RectF{X: c1, Y: ry, Width: cw * 0.34, Height: rowH}, 11.5*scale, false, pal.TextPrimary, 0, 1, true)
			cv.DrawText(row.ModelSummary, RectF{X: c2, Y: ry, Width: cw * 0.20, Height: rowH}, 11.5*scale, false, pal.TextMuted, 0, 1, true)
			cv.DrawText(fmt.Sprintf("%.0f%%", row.PeakFiveHour), RectF{X: c3, Y: ry, Width: cw * 0.16, Height: rowH}, 11.5*scale, true, StatusColor(row.PeakFiveHour, cfg.WarnThresholdPct, cfg.CritThresholdPct, pal), 0, 1, true)
			cv.DrawText(fmt.Sprintf("%.0f%%", row.PeakWeekly), RectF{X: c4, Y: ry, Width: cw * 0.12, Height: rowH}, 11.5*scale, false, pal.TextPrimary, 0, 1, true)
			cv.DrawText(fmt.Sprintf("+%.1f%%", row.UsageDelta), RectF{X: pad + cw*0.86, Y: ry, Width: cw*0.14 - 14*scale, Height: rowH}, 11.5*scale, true, pal.Accent, 2, 1, true)
			ry += rowH
		}
	}

	cv.Close()
	BitBltSurface(hdc, surf)
}
