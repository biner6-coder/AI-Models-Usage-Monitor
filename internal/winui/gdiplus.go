//go:build windows

package winui

import (
	"bytes"
	"image/color"
	"image/png"
	"math"
	"syscall"
	"unsafe"
)

var (
	procGdiplusStartup               = gdiplus.NewProc("GdiplusStartup")
	procGdiplusShutdown              = gdiplus.NewProc("GdiplusShutdown")
	procGdipCreateFromHDC            = gdiplus.NewProc("GdipCreateFromHDC")
	procGdipDeleteGraphics           = gdiplus.NewProc("GdipDeleteGraphics")
	procGdipSetSmoothingMode         = gdiplus.NewProc("GdipSetSmoothingMode")
	procGdipSetTextRenderingHint     = gdiplus.NewProc("GdipSetTextRenderingHint")
	procGdipSetTextContrast          = gdiplus.NewProc("GdipSetTextContrast")
	procGdipGraphicsClear            = gdiplus.NewProc("GdipGraphicsClear")
	procGdipCreateSolidFill          = gdiplus.NewProc("GdipCreateSolidFill")
	procGdipDeleteBrush              = gdiplus.NewProc("GdipDeleteBrush")
	procGdipCreatePen1               = gdiplus.NewProc("GdipCreatePen1")
	procGdipDeletePen                = gdiplus.NewProc("GdipDeletePen")
	procGdipFillRectangleI           = gdiplus.NewProc("GdipFillRectangleI")
	procGdipDrawRectangleI           = gdiplus.NewProc("GdipDrawRectangleI")
	procGdipDrawLineI                = gdiplus.NewProc("GdipDrawLineI")
	procGdipFillPolygonI             = gdiplus.NewProc("GdipFillPolygonI")
	procGdipDrawPolygonI             = gdiplus.NewProc("GdipDrawPolygonI")
	procGdipCreateFontFromLogfontW   = gdiplus.NewProc("GdipCreateFontFromLogfontW")
	procGdipDeleteFont               = gdiplus.NewProc("GdipDeleteFont")
	procGdipCreateStringFormat       = gdiplus.NewProc("GdipCreateStringFormat")
	procGdipDeleteStringFormat       = gdiplus.NewProc("GdipDeleteStringFormat")
	procGdipSetStringFormatAlign     = gdiplus.NewProc("GdipSetStringFormatAlign")
	procGdipSetStringFormatLineAlign = gdiplus.NewProc("GdipSetStringFormatLineAlign")
	procGdipSetStringFormatFlags     = gdiplus.NewProc("GdipSetStringFormatFlags")
	procGdipSetStringFormatTrimming  = gdiplus.NewProc("GdipSetStringFormatTrimming")
	procGdipDrawString               = gdiplus.NewProc("GdipDrawString")
	procGdipMeasureString            = gdiplus.NewProc("GdipMeasureString")
	procGdipCreateBitmapFromScan0    = gdiplus.NewProc("GdipCreateBitmapFromScan0")
	procGdipDrawImageRectI           = gdiplus.NewProc("GdipDrawImageRectI")
	procGdipDisposeImage             = gdiplus.NewProc("GdipDisposeImage")
)

type gdiplusStartupInput struct {
	GdiplusVersion           uint32
	DebugEventCallback       uintptr
	SuppressBackgroundThread int32
	SuppressExternalCodecs   int32
}

type LOGFONTW struct {
	LfHeight         int32
	LfWidth          int32
	LfEscapement     int32
	LfOrientation    int32
	LfWeight         int32
	LfItalic         byte
	LfUnderline      byte
	LfStrikeOut      byte
	LfCharSet        byte
	LfOutPrecision   byte
	LfClipPrecision  byte
	LfQuality        byte
	LfPitchAndFamily byte
	LfFaceName       [32]uint16
}

type RectF struct {
	X, Y, Width, Height float32
}

type ARGB uint32

func NewARGB(a, r, g, b uint8) ARGB {
	return ARGB(uint32(a)<<24 | uint32(r)<<16 | uint32(g)<<8 | uint32(b))
}

func RGB(r, g, b uint8) ARGB {
	return NewARGB(255, r, g, b)
}

var gdipToken uintptr

func InitGDIPlus() {
	if gdipToken != 0 {
		return
	}
	in := gdiplusStartupInput{GdiplusVersion: 1}
	procGdiplusStartup.Call(uintptr(unsafe.Pointer(&gdipToken)), uintptr(unsafe.Pointer(&in)), 0)
}

func ShutdownGDIPlus() {
	if gdipToken != 0 {
		procGdiplusShutdown.Call(gdipToken)
		gdipToken = 0
	}
}

type ThemePalette struct {
	IsDark      bool
	BgWindow    ARGB
	BgCard      ARGB
	BgCardHover ARGB
	BgInput     ARGB
	Border      ARGB
	TextPrimary ARGB
	TextMuted   ARGB
	Accent      ARGB
	AccentHover ARGB
	TrackBg     ARGB
	GoodGreen   ARGB
	WarnAmber   ARGB
	CritRed     ARGB
}

func GetPalette(dark bool) ThemePalette {
	if dark {
		return ThemePalette{
			IsDark:      true,
			BgWindow:    RGB(24, 26, 32),
			BgCard:      RGB(33, 37, 45),
			BgCardHover: RGB(42, 47, 57),
			BgInput:     RGB(20, 23, 29),
			Border:      NewARGB(190, 62, 69, 82),
			TextPrimary: RGB(243, 246, 250),
			TextMuted:   RGB(158, 167, 182),
			Accent:      RGB(22, 185, 121),
			AccentHover: RGB(32, 204, 136),
			TrackBg:     RGB(54, 60, 72),
			GoodGreen:   RGB(26, 196, 128),
			WarnAmber:   RGB(245, 174, 46),
			CritRed:     RGB(244, 88, 88),
		}
	}
	return ThemePalette{
		IsDark:      false,
		BgWindow:    RGB(245, 247, 250),
		BgCard:      RGB(255, 255, 255),
		BgCardHover: RGB(237, 241, 247),
		BgInput:     RGB(255, 255, 255),
		Border:      NewARGB(210, 214, 221, 231),
		TextPrimary: RGB(23, 30, 41),
		TextMuted:   RGB(104, 115, 133),
		Accent:      RGB(16, 163, 108),
		AccentHover: RGB(13, 142, 93),
		TrackBg:     RGB(226, 232, 240),
		GoodGreen:   RGB(16, 168, 110),
		WarnAmber:   RGB(224, 142, 16),
		CritRed:     RGB(220, 58, 58),
	}
}

func StatusColor(pct float64, warnPct, critPct int, pal ThemePalette) ARGB {
	if pct >= float64(critPct) {
		return pal.CritRed
	}
	if pct >= float64(warnPct) {
		return pal.WarnAmber
	}
	return pal.GoodGreen
}

type Canvas struct {
	g   uintptr
	hdc uintptr
}

func NewCanvas(hdc uintptr, layeredTransparent bool) *Canvas {
	var g uintptr
	procGdipCreateFromHDC.Call(hdc, uintptr(unsafe.Pointer(&g)))
	// SmoothingModeAntiAlias = 4
	procGdipSetSmoothingMode.Call(g, 4)
	if layeredTransparent {
		// TextRenderingHintAntiAliasGridFit = 3 (grid-fitted glyph stems on per-pixel transparent taskbar window)
		procGdipSetTextRenderingHint.Call(g, 3)
		procGdipSetTextContrast.Call(g, 4)
	} else {
		// TextRenderingHintClearTypeGridFit = 5 (razor-sharp ClearType on opaque surfaces)
		procGdipSetTextRenderingHint.Call(g, 5)
	}
	return &Canvas{g: g, hdc: hdc}
}

func (c *Canvas) Close() {
	if c.g != 0 {
		procGdipDeleteGraphics.Call(c.g)
		c.g = 0
	}
}

func (c *Canvas) Clear(col ARGB) {
	procGdipGraphicsClear.Call(c.g, uintptr(col))
}

func i32(v float32) uintptr {
	return uintptr(int32(math.Round(float64(v))))
}

func (c *Canvas) FillRect(x, y, w, h float32, col ARGB) {
	var brush uintptr
	procGdipCreateSolidFill.Call(uintptr(col), uintptr(unsafe.Pointer(&brush)))
	if brush != 0 {
		procGdipFillRectangleI.Call(c.g, brush, i32(x), i32(y), i32(w), i32(h))
		procGdipDeleteBrush.Call(brush)
	}
}

func (c *Canvas) DrawLine(x1, y1, x2, y2, _ float32, col ARGB) {
	var pen uintptr
	// width 0 in XMM1 creates a crisp 1-pixel cosmetic pen in GDI+ without Win64 float ABI issues
	procGdipCreatePen1.Call(uintptr(col), 0, 0, uintptr(unsafe.Pointer(&pen)))
	if pen != 0 {
		procGdipDrawLineI.Call(c.g, pen, i32(x1), i32(y1), i32(x2), i32(y2))
		procGdipDeletePen.Call(pen)
	}
}

func buildRoundRectPoints(x, y, w, h, r float32) []POINT {
	if r*2 > w {
		r = w / 2
	}
	if r*2 > h {
		r = h / 2
	}
	const steps = 6
	pts := make([]POINT, 0, (steps+1)*4)
	corners := [4]struct {
		cx, cy, startDeg float64
	}{
		{float64(x + w - r), float64(y + r), -90},
		{float64(x + w - r), float64(y + h - r), 0},
		{float64(x + r), float64(y + h - r), 90},
		{float64(x + r), float64(y + r), 180},
	}
	rf := float64(r)
	for _, cn := range corners {
		for s := 0; s <= steps; s++ {
			ang := (cn.startDeg + float64(s)*(90.0/float64(steps))) * math.Pi / 180.0
			px := int32(math.Round(cn.cx + math.Cos(ang)*rf))
			py := int32(math.Round(cn.cy + math.Sin(ang)*rf))
			pts = append(pts, POINT{X: px, Y: py})
		}
	}
	return pts
}

func (c *Canvas) FillRoundRect(x, y, w, h, radius float32, col ARGB) {
	if radius <= 1.0 || w <= 3 || h <= 3 {
		c.FillRect(x, y, w, h, col)
		return
	}
	pts := buildRoundRectPoints(x, y, w, h, radius)
	var brush uintptr
	procGdipCreateSolidFill.Call(uintptr(col), uintptr(unsafe.Pointer(&brush)))
	if brush != 0 {
		// FillModeWinding = 1
		procGdipFillPolygonI.Call(c.g, brush, uintptr(unsafe.Pointer(&pts[0])), uintptr(len(pts)), 1)
		procGdipDeleteBrush.Call(brush)
	}
}

func (c *Canvas) StrokeRoundRect(x, y, w, h, radius, _ float32, col ARGB) {
	if w <= 2 || h <= 2 {
		return
	}
	var pen uintptr
	procGdipCreatePen1.Call(uintptr(col), 0, 0, uintptr(unsafe.Pointer(&pen)))
	if pen == 0 {
		return
	}
	defer procGdipDeletePen.Call(pen)

	if radius <= 1.0 {
		procGdipDrawRectangleI.Call(c.g, pen, i32(x), i32(y), i32(w), i32(h))
		return
	}
	pts := buildRoundRectPoints(x, y, w, h, radius)
	procGdipDrawPolygonI.Call(c.g, pen, uintptr(unsafe.Pointer(&pts[0])), uintptr(len(pts)))
}

// openFontWithFamily uses GdipCreateFontFromLogfontW (100% pointer/integer args, immune to Win64 XMM float register ABI!).
func (c *Canvas) openFontWithFamily(familyName string, pxSize float32, bold bool) uintptr {
	h := int32(math.Round(float64(pxSize)))
	if h < 8 {
		h = 8
	}
	weight := int32(400)
	if bold {
		weight = 600
	}
	var lf LOGFONTW
	lf.LfHeight = -h
	lf.LfWeight = weight
	lf.LfCharSet = 1 // DEFAULT_CHARSET (full Unicode CJK + Latin fallback)
	lf.LfQuality = 5 // CLEARTYPE_QUALITY

	if familyName == "" {
		familyName = "Microsoft YaHei UI"
	}
	face, _ := syscall.UTF16FromString(familyName)
	copy(lf.LfFaceName[:], face)

	var font uintptr
	ret, _, _ := procGdipCreateFontFromLogfontW.Call(c.hdc, uintptr(unsafe.Pointer(&lf)), uintptr(unsafe.Pointer(&font)))
	if ret != 0 || font == 0 {
		face2, _ := syscall.UTF16FromString("Segoe UI")
		for i := range lf.LfFaceName {
			lf.LfFaceName[i] = 0
		}
		copy(lf.LfFaceName[:], face2)
		procGdipCreateFontFromLogfontW.Call(c.hdc, uintptr(unsafe.Pointer(&lf)), uintptr(unsafe.Pointer(&font)))
	}
	return font
}

func (c *Canvas) openFont(pxSize float32, bold bool) uintptr {
	return c.openFontWithFamily("Microsoft YaHei UI", pxSize, bold)
}

func (c *Canvas) DrawText(text string, r RectF, pxSize float32, bold bool, col ARGB, align, vAlign int, noWrap bool) {
	c.DrawTextFont(text, "", r, pxSize, bold, col, align, vAlign, noWrap)
}

// align: 0=left, 1=center, 2=right; vAlign: 0=top, 1=middle, 2=bottom
func (c *Canvas) DrawTextFont(text, familyName string, r RectF, pxSize float32, bold bool, col ARGB, align, vAlign int, noWrap bool) {
	if text == "" {
		return
	}
	font := c.openFontWithFamily(familyName, pxSize, bold)
	if font == 0 {
		return
	}
	defer procGdipDeleteFont.Call(font)

	var sf uintptr
	procGdipCreateStringFormat.Call(0, 0, uintptr(unsafe.Pointer(&sf)))
	if sf != 0 {
		defer procGdipDeleteStringFormat.Call(sf)
		procGdipSetStringFormatAlign.Call(sf, uintptr(align))
		procGdipSetStringFormatLineAlign.Call(sf, uintptr(vAlign))
		if noWrap {
			procGdipSetStringFormatFlags.Call(sf, 0x1000)
			procGdipSetStringFormatTrimming.Call(sf, 3)
		}
	}

	var brush uintptr
	procGdipCreateSolidFill.Call(uintptr(col), uintptr(unsafe.Pointer(&brush)))
	if brush == 0 {
		return
	}
	defer procGdipDeleteBrush.Call(brush)

	// Snap layout rect to integer pixel boundaries to prevent vertical/horizontal sub-pixel stem blur
	snapped := RectF{
		X:      float32(math.Round(float64(r.X))),
		Y:      float32(math.Round(float64(r.Y))),
		Width:  float32(math.Ceil(float64(r.Width))),
		Height: float32(math.Round(float64(r.Height))),
	}

	procGdipDrawString.Call(
		c.g,
		uintptr(unsafe.Pointer(u16(text))),
		^uintptr(0),
		font,
		uintptr(unsafe.Pointer(&snapped)),
		sf,
		brush,
	)
}

func (c *Canvas) MeasureTextWidth(text string, pxSize float32, bold bool) float32 {
	return c.MeasureTextWidthFont(text, "", pxSize, bold)
}

func (c *Canvas) MeasureTextWidthFont(text, familyName string, pxSize float32, bold bool) float32 {
	if text == "" {
		return 0
	}
	font := c.openFontWithFamily(familyName, pxSize, bold)
	if font == 0 {
		return float32(len(text)) * pxSize * 0.6
	}
	defer procGdipDeleteFont.Call(font)

	layout := RectF{X: 0, Y: 0, Width: 4000, Height: 200}
	var bound RectF
	procGdipMeasureString.Call(
		c.g,
		uintptr(unsafe.Pointer(u16(text))),
		^uintptr(0),
		font,
		uintptr(unsafe.Pointer(&layout)),
		0,
		uintptr(unsafe.Pointer(&bound)),
		0,
		0,
	)
	return bound.Width
}

type GdipBitmap struct {
	bmp    uintptr
	pixels []byte
}

func LoadPNGToGdipBitmap(pngBytes []byte) *GdipBitmap {
	img, err := png.Decode(bytes.NewReader(pngBytes))
	if err != nil {
		return nil
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	// PixelFormat32bppPARGB = 0x000E200B (premultiplied BGRA)
	pix := make([]byte, w*h*4)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := color.NRGBAModel.Convert(img.At(b.Min.X+x, b.Min.Y+y)).(color.NRGBA)
			a := uint32(c.A)
			off := (y*w + x) * 4
			pix[off+0] = byte((uint32(c.B)*a + 127) / 255)
			pix[off+1] = byte((uint32(c.G)*a + 127) / 255)
			pix[off+2] = byte((uint32(c.R)*a + 127) / 255)
			pix[off+3] = c.A
		}
	}
	var gpBmp uintptr
	procGdipCreateBitmapFromScan0.Call(
		uintptr(w),
		uintptr(h),
		uintptr(w*4),
		0x000E200B,
		uintptr(unsafe.Pointer(&pix[0])),
		uintptr(unsafe.Pointer(&gpBmp)),
	)
	if gpBmp == 0 {
		return nil
	}
	return &GdipBitmap{bmp: gpBmp, pixels: pix}
}

func (b *GdipBitmap) Dispose() {
	if b != nil && b.bmp != 0 {
		procGdipDisposeImage.Call(b.bmp)
		b.bmp = 0
	}
}

func (c *Canvas) DrawBitmap(b *GdipBitmap, x, y, w, h float32) {
	if b == nil || b.bmp == 0 {
		return
	}
	procGdipDrawImageRectI.Call(c.g, b.bmp, i32(x), i32(y), i32(w), i32(h))
}

type MemorySurface struct {
	HDC     uintptr
	HBitmap uintptr
	OldBmp  uintptr
	Bits    unsafe.Pointer
	Width   int32
	Height  int32
}

func NewMemorySurface(w, h int32) *MemorySurface {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	screenDC, _, _ := procGetDC.Call(0)
	memDC, _, _ := procCreateCompatibleDC.Call(screenDC)
	procReleaseDC.Call(0, screenDC)

	bi := BITMAPINFO{
		BmiHeader: BITMAPINFOHEADER{
			BiSize:        uint32(unsafe.Sizeof(BITMAPINFOHEADER{})),
			BiWidth:       w,
			BiHeight:      -h, // Top-down DIB
			BiPlanes:      1,
			BiBitCount:    32,
			BiCompression: 0,
		},
	}
	var bits unsafe.Pointer
	hBmp, _, _ := procCreateDIBSection.Call(memDC, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	old, _, _ := procSelectObject.Call(memDC, hBmp)
	return &MemorySurface{
		HDC:     memDC,
		HBitmap: hBmp,
		OldBmp:  old,
		Bits:    bits,
		Width:   w,
		Height:  h,
	}
}

func (ms *MemorySurface) Destroy() {
	if ms == nil {
		return
	}
	if ms.HDC != 0 {
		if ms.OldBmp != 0 {
			procSelectObject.Call(ms.HDC, ms.OldBmp)
		}
		procDeleteDC.Call(ms.HDC)
	}
	if ms.HBitmap != 0 {
		procDeleteObject.Call(ms.HBitmap)
	}
}

var procBitBlt = gdi32.NewProc("BitBlt")

func BitBltSurface(dstHDC uintptr, ms *MemorySurface) {
	const SRCCOPY = 0x00CC0020
	procBitBlt.Call(dstHDC, 0, 0, uintptr(ms.Width), uintptr(ms.Height), ms.HDC, 0, 0, SRCCOPY)
}
