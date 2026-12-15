package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"unicode/utf16"
)

func main() {
	srcPath := filepath.Join("image", "logo-white.jpeg")
	f, err := os.Open(srcPath)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	src, err := jpeg.Decode(f)
	if err != nil {
		panic(err)
	}

	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	fmt.Printf("Source JPEG: %dx%d\n", w, h)

	// Step 1: Detect the ring pixels (high saturation green OR medium-dark gray arc)
	// Notice the rounded square shadow is very faint gray (lum > 215), while the slate-gray ring arc has lum ~ 145-175,
	// and the green arc has strong green saturation (G - R > 40).
	var minX, minY = w, h
	var maxX, maxY = 0, 0
	isRingCore := func(r, g, bl uint8) bool {
		rf, gf, bf := float64(r), float64(g), float64(bl)
		// Green arc
		if gf-rf > 35 && gf > 120 {
			return true
		}
		// Slate-gray arc (roughly RGB 145, 155, 168) - exclude very dark "AI" text (lum < 80) and light shadow (lum > 195)
		lum := 0.299*rf + 0.587*gf + 0.114*bf
		if lum >= 115 && lum <= 185 && math.Abs(rf-bf) < 40 {
			return true
		}
		return false
	}

	// Only search within middle 75% of image to ignore any edge artifacts
	marginX, marginY := w/8, h/8
	for y := marginY; y < h-marginY; y++ {
		for x := marginX; x < w-marginX; x++ {
			c := color.NRGBAModel.Convert(src.At(x, y)).(color.NRGBA)
			if isRingCore(c.R, c.G, c.B) {
				if x < minX {
					minX = x
				}
				if x > maxX {
					maxX = x
				}
				if y < minY {
					minY = y
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}

	cx := float64(minX+maxX) / 2.0
	cy := float64(minY+maxY) / 2.0
	rOutApprox := (float64(maxX-minX) + float64(maxY-minY)) / 4.0

	// Refine exact rIn and rOut along 8 radial rays in the green arc (angles 0, 30, 60, 90, 120 deg from top clockwise)
	var rIns, rOuts []float64
	angles := []float64{-60, -30, 0, 30, 60, 90, 150, 180} // degrees where 0 is right (+x)
	for _, deg := range angles {
		rad := deg * math.Pi / 180.0
		dx, dy := math.Cos(rad), math.Sin(rad)
		first, last := -1.0, -1.0
		for dist := rOutApprox * 0.45; dist <= rOutApprox*1.12; dist += 0.25 {
			px := int(math.Round(cx + dx*dist))
			py := int(math.Round(cy + dy*dist))
			c := color.NRGBAModel.Convert(src.At(px, py)).(color.NRGBA)
			// Check contrast from white inner/outer tile (~246,248,250) - use strict core threshold to exclude soft outer glow!
			whiteness := (float64(c.R) + float64(c.G) + float64(c.B)) / 3.0
			sat := math.Max(math.Max(float64(c.R), float64(c.G)), float64(c.B)) - math.Min(math.Min(float64(c.R), float64(c.G)), float64(c.B))
			if whiteness < 182 || sat > 85 {
				if first < 0 {
					first = dist
				}
				last = dist
			}
		}
		if first > 0 && last > first {
			rIns = append(rIns, first)
			rOuts = append(rOuts, last)
		}
	}

	var rIn, rOut float64
	for i := range rIns {
		rIn += rIns[i]
		rOut += rOuts[i]
	}
	rIn /= float64(len(rIns))
	rOut /= float64(len(rOuts))
	fmt.Printf("Detected ring center=(%.1f, %.1f), rIn=%.2f, rOut=%.2f (bbox %d,%d - %d,%d)\n",
		cx, cy, rIn, rOut, minX, minY, maxX, maxY)

	// Measure background white inside the ring (away from AI text, e.g. near top of inner circle)
	bgSample := color.NRGBAModel.Convert(src.At(int(cx), int(cy-rIn*0.72))).(color.NRGBA)
	bgLum := (float64(bgSample.R) + float64(bgSample.G) + float64(bgSample.B)) / 3.0
	if bgLum < 235 {
		bgLum = 247.0
	}
	fmt.Printf("Inner white background luminance: %.1f\n", bgLum)

	// Crop square tightly around ring with 5% padding so tray icons look bold and full
	cropHalf := int(math.Ceil(rOut * 1.06))
	cropSize := cropHalf * 2
	startX := int(math.Round(cx)) - cropHalf
	startY := int(math.Round(cy)) - cropHalf

	lightImg := image.NewNRGBA(image.Rect(0, 0, cropSize, cropSize)) // Original dark navy "AI"
	darkImg := image.NewNRGBA(image.Rect(0, 0, cropSize, cropSize))  // Bright white "AI" for dark taskbar

	aa := math.Max(2.2, float64(w)/900.0) // Smooth ~2.5px anti-aliased edge at source resolution

	for y := 0; y < cropSize; y++ {
		sy := startY + y
		for x := 0; x < cropSize; x++ {
			sx := startX + x
			if sx < 0 || sy < 0 || sx >= w || sy >= h {
				continue
			}
			dx := float64(sx) - cx
			dy := float64(sy) - cy
			dist := math.Hypot(dx, dy)

			c := color.NRGBAModel.Convert(src.At(sx, sy)).(color.NRGBA)
			rf, gf, bf := float64(c.R), float64(c.G), float64(c.B)

			// Case 1: Inside inner circle -> extract "AI" typography
			if dist < rIn-aa*1.5 {
				// Ignore outer ring margin inside circle to avoid ring shadow bleeding
				if dist > rIn*0.84 {
					continue
				}
				lum := 0.299*rf + 0.587*gf + 0.114*bf
				// Dark navy text has lum ~ 28..42, inner bg has lum ~ 247
				darkness := (bgLum - 10.0 - lum) / (bgLum - 10.0 - 32.0)
				alpha := clamp01(darkness)
				if alpha <= 0.02 {
					continue
				}
				// Smooth gamma slightly for razor-sharp glyph edges
				a8 := uint8(math.Round(alpha * 255.0))
				// Original dark navy color (#18222F)
				lightImg.SetNRGBA(x, y, color.NRGBA{R: 24, G: 34, B: 47, A: a8})
				// Crisp white color (#F8FAFC) for dark mode tray
				darkImg.SetNRGBA(x, y, color.NRGBA{R: 248, G: 250, B: 252, A: a8})
				continue
			}

			// Case 2: Ring region [rIn - aa*1.5, rOut + aa*1.5]
			if dist >= rIn-aa*1.5 && dist <= rOut+aa*1.5 {
				// Signed distance inside the ring band (positive inside, negative outside)
				dIn := dist - rIn
				dOut := rOut - dist
				dBand := math.Min(dIn, dOut)
				alphaGeom := smoothstep(-aa, aa, dBand)
				if alphaGeom <= 0.005 {
					continue
				}

				// Sample pure interior ring color slightly inward from edge (eliminating 100% of JPEG edge halo/glow!)
				sampleDist := math.Max(rIn+8.0, math.Min(rOut-8.0, dist))
				ang := math.Atan2(dy, dx)
				scx := int(math.Round(cx + math.Cos(ang)*sampleDist))
				scy := int(math.Round(cy + math.Sin(ang)*sampleDist))
				sc := color.NRGBAModel.Convert(src.At(scx, scy)).(color.NRGBA)

				pxColor := color.NRGBA{
					R: sc.R,
					G: sc.G,
					B: sc.B,
					A: uint8(math.Round(alphaGeom * 255.0)),
				}
				lightImg.SetNRGBA(x, y, pxColor)
				darkImg.SetNRGBA(x, y, pxColor)
			}
		}
	}

	if err := os.MkdirAll("assets", 0755); err != nil {
		panic(err)
	}

	// Build universal high-contrast app icon (bright white "AI" with subtle dark-navy outline so "AI" is clearly visible on BOTH dark taskbar and light Explorer!)
	universalImg := image.NewNRGBA(image.Rect(0, 0, cropSize, cropSize))
	copy(universalImg.Pix, darkImg.Pix)
	// Dilate inner "AI" alpha mask slightly to create a sleek dark-navy halo behind the white "AI" glyphs
	haloR := 18
	innerLimit := rIn * 0.86
	for y := 0; y < cropSize; y++ {
		dy := float64(startY+y) - cy
		for x := 0; x < cropSize; x++ {
			dx := float64(startX+x) - cx
			if math.Hypot(dx, dy) >= innerLimit {
				continue
			}
			cur := darkImg.NRGBAAt(x, y)
			if cur.A >= 240 {
				continue
			}
			// Sample neighborhood for max glyph alpha within haloR
			var maxA uint8
			for oy := -haloR; oy <= haloR; oy += 3 {
				ny := y + oy
				if ny < 0 || ny >= cropSize {
					continue
				}
				for ox := -haloR; ox <= haloR; ox += 3 {
					nx := x + ox
					if nx < 0 || nx >= cropSize || ox*ox+oy*oy > haloR*haloR {
						continue
					}
					if a := darkImg.NRGBAAt(nx, ny).A; a > maxA {
						maxA = a
					}
				}
			}
			if maxA > 20 {
				// Alpha-composite bright white glyph over dark-navy halo
				fa := float64(cur.A) / 255.0
				ba := float64(maxA) / 255.0 * 0.88
				outA := fa + ba*(1.0-fa)
				if outA > 0.01 {
					r := (255.0*fa + 24.0*ba*(1.0-fa)) / outA
					g := (255.0*fa + 34.0*ba*(1.0-fa)) / outA
					b := (255.0*fa + 47.0*ba*(1.0-fa)) / outA
					universalImg.SetNRGBA(x, y, color.NRGBA{
						R: uint8(math.Round(r)),
						G: uint8(math.Round(g)),
						B: uint8(math.Round(b)),
						A: uint8(math.Round(outA * 255.0)),
					})
				}
			}
		}
	}

	// Save 512x512 master transparent PNGs
	light512 := resizeArea(lightImg, 512, 512)
	dark512 := resizeArea(darkImg, 512, 512)
	mustSavePNG(filepath.Join("assets", "logo.png"), light512)
	mustSavePNG(filepath.Join("assets", "logo-dark.png"), dark512)

	// Also save 128x128 embeddable icons
	mustSavePNG(filepath.Join("assets", "logo-128.png"), resizeArea(lightImg, 128, 128))
	mustSavePNG(filepath.Join("assets", "logo-dark-128.png"), resizeArea(darkImg, 128, 128))

	// Generate multi-resolution Windows ICO files
	icoSizes := []int{16, 20, 24, 32, 48, 64, 128, 256}
	appIcoBytes := buildICO(universalImg, icoSizes)
	appDarkIcoBytes := buildICO(darkImg, icoSizes)
	appLightIcoBytes := buildICO(lightImg, icoSizes)
	trayLightIcoBytes := buildICO(lightImg, []int{16, 20, 24, 32, 48, 64})
	trayDarkIcoBytes := buildICO(darkImg, []int{16, 20, 24, 32, 48, 64})

	mustWriteFile(filepath.Join("assets", "app.ico"), appIcoBytes)
	mustWriteFile(filepath.Join("assets", "app-dark.ico"), appDarkIcoBytes)
	mustWriteFile(filepath.Join("assets", "app-light.ico"), appLightIcoBytes)
	mustWriteFile(filepath.Join("assets", "tray-light.ico"), trayLightIcoBytes)
	mustWriteFile(filepath.Join("assets", "tray-dark.ico"), trayDarkIcoBytes)

	// Generate Windows PE COFF .syso resource files for app, installer, and uninstaller
	targets := []struct {
		dir  string
		desc string
		orig string
	}{
		{"cmd/app", "AI Models Usage Monitor", "AIModelsUsageMonitor.exe"},
		{"cmd/installer", "AI Models Usage Monitor Setup", "AI Models Usage Monitor_v0.3-windows-x64.exe"},
		{"cmd/uninstaller", "AI Models Usage Monitor Uninstaller", "unins000.exe"},
	}

	for _, t := range targets {
		if err := os.MkdirAll(t.dir, 0755); err != nil {
			panic(err)
		}
		syso := buildWindowsSyso(universalImg, icoSizes, t.desc, t.orig)
		mustWriteFile(filepath.Join(t.dir, "rsrc_windows_amd64.syso"), syso)
	}

	fmt.Println("Successfully generated transparent PNGs, multi-size ICOs, and Windows COFF .syso resources!")
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func clamp255(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return v
}

func smoothstep(edge0, edge1, x float64) float64 {
	t := clamp01((x - edge0) / (edge1 - edge0))
	return t * t * (3.0 - 2.0*t)
}

// High-quality premultiplied area-averaging resampler (eliminates aliasing & dark fringes on transparent edges!)
func resizeArea(src *image.NRGBA, dstW, dstH int) *image.NRGBA {
	srcW := src.Bounds().Dx()
	srcH := src.Bounds().Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, dstW, dstH))

	scaleX := float64(srcW) / float64(dstW)
	scaleY := float64(srcH) / float64(dstH)

	for dy := 0; dy < dstH; dy++ {
		sy0 := float64(dy) * scaleY
		sy1 := float64(dy+1) * scaleY
		iy0 := int(math.Floor(sy0))
		iy1 := int(math.Ceil(sy1))
		if iy1 > srcH {
			iy1 = srcH
		}

		for dx := 0; dx < dstW; dx++ {
			sx0 := float64(dx) * scaleX
			sx1 := float64(dx+1) * scaleX
			ix0 := int(math.Floor(sx0))
			ix1 := int(math.Ceil(sx1))
			if ix1 > srcW {
				ix1 = srcW
			}

			var sumR, sumG, sumB, sumA, totalW float64
			for sy := iy0; sy < iy1; sy++ {
				wy := math.Min(float64(sy+1), sy1) - math.Max(float64(sy), sy0)
				if wy <= 0 {
					continue
				}
				for sx := ix0; sx < ix1; sx++ {
					wx := math.Min(float64(sx+1), sx1) - math.Max(float64(sx), sx0)
					if wx <= 0 {
						continue
					}
					w := wx * wy
					off := src.PixOffset(sx, sy)
					a := float64(src.Pix[off+3]) / 255.0
					// Premultiply before averaging!
					sumR += float64(src.Pix[off+0]) * a * w
					sumG += float64(src.Pix[off+1]) * a * w
					sumB += float64(src.Pix[off+2]) * a * w
					sumA += a * w
					totalW += w
				}
			}

			if totalW > 0 && sumA > 0 {
				avgA := sumA / totalW
				if avgA > 0.002 {
					invA := 1.0 / sumA
					r := clamp255(sumR * invA)
					g := clamp255(sumG * invA)
					b := clamp255(sumB * invA)
					// Boost tiny icons (<= 24px) alpha slightly so 16x16 tray rings look extra crisp
					if dstW <= 24 {
						avgA = clamp01(avgA * 1.12)
					}
					dst.SetNRGBA(dx, dy, color.NRGBA{
						R: uint8(math.Round(r)),
						G: uint8(math.Round(g)),
						B: uint8(math.Round(b)),
						A: uint8(math.Round(avgA * 255.0)),
					})
				}
			}
		}
	}
	return dst
}

func encodePNGBytes(img image.Image) []byte {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

// Build standard Windows ICO (PNG-compressed frames for crisp 32-bit alpha at all resolutions on Win10/11)
func buildICO(master *image.NRGBA, sizes []int) []byte {
	frames := make([][]byte, len(sizes))
	for i, sz := range sizes {
		resized := resizeArea(master, sz, sz)
		if sz < 256 {
			// Use uncompressed 32-bit BGRA DIB for < 256px for maximum legacy Win32 LoadIcon / Shell_NotifyIcon compatibility!
			frames[i] = encodeICODIB(resized)
		} else {
			frames[i] = encodePNGBytes(resized)
		}
	}

	var buf bytes.Buffer
	// ICONDIR header
	binary.Write(&buf, binary.LittleEndian, uint16(0))          // Reserved
	binary.Write(&buf, binary.LittleEndian, uint16(1))          // Type 1 = ICO
	binary.Write(&buf, binary.LittleEndian, uint16(len(sizes))) // Count

	offset := uint32(6 + 16*len(sizes))
	for i, sz := range sizes {
		wByte := uint8(sz)
		if sz >= 256 {
			wByte = 0
		}
		buf.WriteByte(wByte)                                            // Width
		buf.WriteByte(wByte)                                            // Height
		buf.WriteByte(0)                                                // ColorCount
		buf.WriteByte(0)                                                // Reserved
		binary.Write(&buf, binary.LittleEndian, uint16(1))              // Planes
		binary.Write(&buf, binary.LittleEndian, uint16(32))             // BitCount
		binary.Write(&buf, binary.LittleEndian, uint32(len(frames[i]))) // BytesInRes
		binary.Write(&buf, binary.LittleEndian, offset)                 // ImageOffset
		offset += uint32(len(frames[i]))
	}

	for _, fr := range frames {
		buf.Write(fr)
	}
	return buf.Bytes()
}

// 32-bit BGRA bottom-up BITMAPINFOHEADER + XOR pixels + AND 1-bit mask for Win32 GDI / Shell_NotifyIcon
func encodeICODIB(img *image.NRGBA) []byte {
	w := img.Bounds().Dx()
	h := img.Bounds().Dy()
	andRowBytes := ((w + 31) / 32) * 4
	xorSize := w * h * 4
	andSize := andRowBytes * h

	var buf bytes.Buffer
	// BITMAPINFOHEADER (40 bytes)
	binary.Write(&buf, binary.LittleEndian, uint32(40))               // biSize
	binary.Write(&buf, binary.LittleEndian, int32(w))                 // biWidth
	binary.Write(&buf, binary.LittleEndian, int32(h*2))               // biHeight (2x for XOR + AND)
	binary.Write(&buf, binary.LittleEndian, uint16(1))                // biPlanes
	binary.Write(&buf, binary.LittleEndian, uint16(32))               // biBitCount
	binary.Write(&buf, binary.LittleEndian, uint32(0))                // biCompression = BI_RGB
	binary.Write(&buf, binary.LittleEndian, uint32(xorSize+andSize))  // biSizeImage
	binary.Write(&buf, binary.LittleEndian, int32(0))                 // biXPelsPerMeter
	binary.Write(&buf, binary.LittleEndian, int32(0))                 // biYPelsPerMeter
	binary.Write(&buf, binary.LittleEndian, uint32(0))                // biClrUsed
	binary.Write(&buf, binary.LittleEndian, uint32(0))                // biClrImportant

	// Bottom-up BGRA pixels
	for y := h - 1; y >= 0; y-- {
		for x := 0; x < w; x++ {
			c := img.NRGBAAt(x, y)
			buf.WriteByte(c.B)
			buf.WriteByte(c.G)
			buf.WriteByte(c.R)
			buf.WriteByte(c.A)
		}
	}

	// Bottom-up 1-bit AND mask (1 = transparent when A == 0)
	andRow := make([]byte, andRowBytes)
	for y := h - 1; y >= 0; y-- {
		for i := range andRow {
			andRow[i] = 0
		}
		for x := 0; x < w; x++ {
			if img.NRGBAAt(x, y).A == 0 {
				andRow[x/8] |= 1 << (7 - uint(x%8))
			}
		}
		buf.Write(andRow)
	}
	return buf.Bytes()
}

func mustSavePNG(path string, img image.Image) {
	mustWriteFile(path, encodePNGBytes(img))
}

func mustWriteFile(path string, data []byte) {
	if err := os.WriteFile(path, data, 0644); err != nil {
		panic(err)
	}
}

// Build a valid x86_64 Windows COFF (.syso) containing .rsrc with RT_ICON (3), RT_GROUP_ICON (14), RT_VERSION (16), and RT_MANIFEST (24)
func buildWindowsSyso(master *image.NRGBA, sizes []int, fileDesc, origFilename string) []byte {
	iconFrames := make([][]byte, len(sizes))
	for i, sz := range sizes {
		resized := resizeArea(master, sz, sz)
		if sz < 256 {
			iconFrames[i] = encodeICODIB(resized)
		} else {
			iconFrames[i] = encodePNGBytes(resized)
		}
	}

	// Build GRPICONDIR (RT_GROUP_ICON payload)
	var grpBuf bytes.Buffer
	binary.Write(&grpBuf, binary.LittleEndian, uint16(0))
	binary.Write(&grpBuf, binary.LittleEndian, uint16(1))
	binary.Write(&grpBuf, binary.LittleEndian, uint16(len(sizes)))
	for i, sz := range sizes {
		wByte := uint8(sz)
		if sz >= 256 {
			wByte = 0
		}
		grpBuf.WriteByte(wByte)
		grpBuf.WriteByte(wByte)
		grpBuf.WriteByte(0)
		grpBuf.WriteByte(0)
		binary.Write(&grpBuf, binary.LittleEndian, uint16(1))
		binary.Write(&grpBuf, binary.LittleEndian, uint16(32))
		binary.Write(&grpBuf, binary.LittleEndian, uint32(len(iconFrames[i])))
		binary.Write(&grpBuf, binary.LittleEndian, uint16(i+1)) // nID = 1..N
	}
	grpIconData := grpBuf.Bytes()

	manifestXML := []byte(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<assembly xmlns="urn:schemas-microsoft-com:asm.v1" manifestVersion="1.0" xmlns:asmv3="urn:schemas-microsoft-com:asm.v3">
  <assemblyIdentity version="0.3.0.0" processorArchitecture="amd64" name="AIModelsUsageMonitor" type="win32"/>
  <description>AI Models Usage Monitor</description>
  <dependency>
    <dependentAssembly>
      <assemblyIdentity type="win32" name="Microsoft.Windows.Common-Controls" version="6.0.0.0" processorArchitecture="*" publicKeyToken="6595b64144ccf1df" language="*"/>
    </dependentAssembly>
  </dependency>
  <trustInfo xmlns="urn:schemas-microsoft-com:asm.v3">
    <security>
      <requestedPrivileges>
        <requestedExecutionLevel level="asInvoker" uiAccess="false"/>
      </requestedPrivileges>
    </security>
  </trustInfo>
  <compatibility xmlns="urn:schemas-microsoft-com:compatibility.v1">
    <application>
      <supportedOS Id="{8e0f7a12-bfb3-4fe8-b9a5-48fd50a15a9a}"/>
    </application>
  </compatibility>
  <asmv3:application>
    <asmv3:windowsSettings>
      <dpiAware xmlns="http://schemas.microsoft.com/SMI/2005/WindowsSettings">true/pm</dpiAware>
      <dpiAwareness xmlns="http://schemas.microsoft.com/SMI/2016/WindowsSettings">PerMonitorV2, PerMonitor</dpiAwareness>
    </asmv3:windowsSettings>
  </asmv3:application>
</assembly>`)

	versionData := buildVersionResource(fileDesc, origFilename)

	// Resource types in sorted ID order:
	// Type 3  (RT_ICON):       IDs 1..len(sizes)
	// Type 14 (RT_GROUP_ICON): ID 1
	// Type 16 (RT_VERSION):    ID 1
	// Type 24 (RT_MANIFEST):   ID 1
	type resItem struct {
		typeID uint16
		nameID uint16
		data   []byte
	}
	var items []resItem
	for i, fr := range iconFrames {
		items = append(items, resItem{typeID: 3, nameID: uint16(i + 1), data: fr})
	}
	items = append(items,
		resItem{typeID: 14, nameID: 1, data: grpIconData},
		resItem{typeID: 16, nameID: 1, data: versionData},
		resItem{typeID: 24, nameID: 1, data: manifestXML},
	)

	// Group by typeID
	type typeGroup struct {
		typeID uint16
		items  []int // indices in items
	}
	groups := []typeGroup{
		{typeID: 3},
		{typeID: 14},
		{typeID: 16},
		{typeID: 24},
	}
	for idx, it := range items {
		for gi := range groups {
			if groups[gi].typeID == it.typeID {
				groups[gi].items = append(groups[gi].items, idx)
			}
		}
	}

	// Layout .rsrc section:
	// Level 1: Root dir (16) + 4 entries (4*8 = 32) = 48 bytes
	// Level 2: 4 type dirs -> each 16 + len(group.items)*8 bytes
	// Level 3: len(items) lang dirs -> each 16 + 1*8 = 24 bytes (lang 0x0409)
	// Data entries: len(items) * 16 bytes
	// Payload data (8-byte aligned), recording RVA offsets for COFF relocations!
	var rsrc bytes.Buffer
	lvl1Size := 16 + len(groups)*8
	lvl2Offset := lvl1Size
	lvl2Size := 0
	for _, g := range groups {
		lvl2Size += 16 + len(g.items)*8
	}
	lvl3Offset := lvl2Offset + lvl2Size
	lvl3Size := len(items) * 24
	dataEntryOffset := lvl3Offset + lvl3Size
	dataEntriesSize := len(items) * 16
	payloadStart := align8(dataEntryOffset + dataEntriesSize)

	// Write Level 1
	writeResDirHeader(&rsrc, uint16(len(groups)))
	curLvl2 := lvl2Offset
	for _, g := range groups {
		binary.Write(&rsrc, binary.LittleEndian, uint32(g.typeID))
		binary.Write(&rsrc, binary.LittleEndian, uint32(0x80000000|curLvl2))
		curLvl2 += 16 + len(g.items)*8
	}

	// Write Level 2
	for _, g := range groups {
		writeResDirHeader(&rsrc, uint16(len(g.items)))
		for _, itemIdx := range g.items {
			curLvl3 := lvl3Offset + itemIdx*24
			binary.Write(&rsrc, binary.LittleEndian, uint32(items[itemIdx].nameID))
			binary.Write(&rsrc, binary.LittleEndian, uint32(0x80000000|curLvl3))
		}
	}

	// Write Level 3 (Language 0x0409 English US neutral)
	for itemIdx := range items {
		writeResDirHeader(&rsrc, 1)
		deOff := dataEntryOffset + itemIdx*16
		binary.Write(&rsrc, binary.LittleEndian, uint32(0x0409))
		binary.Write(&rsrc, binary.LittleEndian, uint32(deOff))
	}

	// Pre-compute payload offsets
	payloadOffsets := make([]int, len(items))
	curPayload := payloadStart
	for i, it := range items {
		payloadOffsets[i] = curPayload
		curPayload = align8(curPayload + len(it.data))
	}

	// Write IMAGE_RESOURCE_DATA_ENTRY (OffsetToData is RVA relative to .rsrc symbol + reloc)
	var relocAddrs []uint32
	for i, it := range items {
		relocAddrs = append(relocAddrs, uint32(rsrc.Len()))
		binary.Write(&rsrc, binary.LittleEndian, uint32(payloadOffsets[i])) // OffsetToData
		binary.Write(&rsrc, binary.LittleEndian, uint32(len(it.data)))      // Size
		binary.Write(&rsrc, binary.LittleEndian, uint32(0))                 // CodePage
		binary.Write(&rsrc, binary.LittleEndian, uint32(0))                 // Reserved
	}

	for rsrc.Len() < payloadStart {
		rsrc.WriteByte(0)
	}
	for i, it := range items {
		for rsrc.Len() < payloadOffsets[i] {
			rsrc.WriteByte(0)
		}
		rsrc.Write(it.data)
	}
	for rsrc.Len()%8 != 0 {
		rsrc.WriteByte(0)
	}
	rsrcBytes := rsrc.Bytes()

	// Wrap in AMD64 COFF Object File:
	// COFF Header (20 bytes) + 1 Section Header ".rsrc" (40 bytes) + section data + relocs (10 bytes each) + 1 symbol (18 bytes) + string table (4 bytes)
	var coff bytes.Buffer
	secDataOffset := uint32(20 + 40)
	relocOffset := secDataOffset + uint32(len(rsrcBytes))
	symTabOffset := relocOffset + uint32(len(relocAddrs)*10)

	// IMAGE_FILE_HEADER
	binary.Write(&coff, binary.LittleEndian, uint16(0x8664)) // IMAGE_FILE_MACHINE_AMD64
	binary.Write(&coff, binary.LittleEndian, uint16(1))      // NumberOfSections
	binary.Write(&coff, binary.LittleEndian, uint32(0))      // TimeDateStamp
	binary.Write(&coff, binary.LittleEndian, symTabOffset)   // PointerToSymbolTable
	binary.Write(&coff, binary.LittleEndian, uint32(1))      // NumberOfSymbols
	binary.Write(&coff, binary.LittleEndian, uint16(0))      // SizeOfOptionalHeader
	binary.Write(&coff, binary.LittleEndian, uint16(0))      // Characteristics

	// IMAGE_SECTION_HEADER (.rsrc)
	var secName [8]byte
	copy(secName[:], ".rsrc")
	coff.Write(secName[:])
	binary.Write(&coff, binary.LittleEndian, uint32(0))                   // VirtualSize
	binary.Write(&coff, binary.LittleEndian, uint32(0))                   // VirtualAddress
	binary.Write(&coff, binary.LittleEndian, uint32(len(rsrcBytes)))      // SizeOfRawData
	binary.Write(&coff, binary.LittleEndian, secDataOffset)               // PointerToRawData
	binary.Write(&coff, binary.LittleEndian, relocOffset)                 // PointerToRelocations
	binary.Write(&coff, binary.LittleEndian, uint32(0))                   // PointerToLinenumbers
	binary.Write(&coff, binary.LittleEndian, uint16(len(relocAddrs)))     // NumberOfRelocations
	binary.Write(&coff, binary.LittleEndian, uint16(0))                   // NumberOfLinenumbers
	binary.Write(&coff, binary.LittleEndian, uint32(0x40000040))          // CNT_INITIALIZED_DATA | MEM_READ

	// Section Raw Data
	coff.Write(rsrcBytes)

	// Relocations (IMAGE_REL_AMD64_ADDR32NB = 0x0003 against symbol 0 ".rsrc")
	for _, addr := range relocAddrs {
		binary.Write(&coff, binary.LittleEndian, addr)
		binary.Write(&coff, binary.LittleEndian, uint32(0))      // SymbolTableIndex = 0
		binary.Write(&coff, binary.LittleEndian, uint16(0x0003)) // IMAGE_REL_AMD64_ADDR32NB
	}

	// Symbol Table (1 symbol: ".rsrc", SectionNumber=1, StorageClass=IMAGE_SYM_CLASS_STATIC=3)
	coff.Write(secName[:])
	binary.Write(&coff, binary.LittleEndian, uint32(0)) // Value
	binary.Write(&coff, binary.LittleEndian, int16(1))  // SectionNumber = 1
	binary.Write(&coff, binary.LittleEndian, uint16(0)) // Type
	coff.WriteByte(3)                                   // StorageClass = STATIC
	coff.WriteByte(0)                                   // NumberOfAuxSymbols

	// String Table (empty = size 4)
	binary.Write(&coff, binary.LittleEndian, uint32(4))

	return coff.Bytes()
}

func writeResDirHeader(buf *bytes.Buffer, idEntries uint16) {
	binary.Write(buf, binary.LittleEndian, uint32(0))         // Characteristics
	binary.Write(buf, binary.LittleEndian, uint32(0))         // TimeDateStamp
	binary.Write(buf, binary.LittleEndian, uint16(0))         // MajorVersion
	binary.Write(buf, binary.LittleEndian, uint16(0))         // MinorVersion
	binary.Write(buf, binary.LittleEndian, uint16(0))         // NumberOfNamedEntries
	binary.Write(buf, binary.LittleEndian, uint16(idEntries)) // NumberOfIdEntries
}

func align8(n int) int {
	return (n + 7) &^ 7
}

func align4Buf(buf *bytes.Buffer) {
	for buf.Len()%4 != 0 {
		buf.WriteByte(0)
	}
}

func encodeUTF16Z(s string) []byte {
	u := utf16.Encode([]rune(s))
	u = append(u, 0)
	var b bytes.Buffer
	for _, ch := range u {
		binary.Write(&b, binary.LittleEndian, ch)
	}
	return b.Bytes()
}

func buildVersionBlock(key string, val []byte, valIsText bool, children [][]byte) []byte {
	var buf bytes.Buffer
	binary.Write(&buf, binary.LittleEndian, uint16(0)) // wLength placeholder
	if valIsText {
		binary.Write(&buf, binary.LittleEndian, uint16(len(val)/2))
		binary.Write(&buf, binary.LittleEndian, uint16(1)) // wType = text
	} else {
		binary.Write(&buf, binary.LittleEndian, uint16(len(val)))
		binary.Write(&buf, binary.LittleEndian, uint16(0)) // wType = binary
	}
	buf.Write(encodeUTF16Z(key))
	align4Buf(&buf)
	if len(val) > 0 {
		buf.Write(val)
		align4Buf(&buf)
	}
	for _, ch := range children {
		align4Buf(&buf)
		buf.Write(ch)
	}
	out := buf.Bytes()
	binary.LittleEndian.PutUint16(out[0:2], uint16(len(out)))
	return out
}

func buildVersionResource(fileDesc, origFilename string) []byte {
	// VS_FIXEDFILEINFO (52 bytes) for v0.1.0.0
	var ffi bytes.Buffer
	binary.Write(&ffi, binary.LittleEndian, uint32(0xFEEF04BD)) // dwSignature
	binary.Write(&ffi, binary.LittleEndian, uint32(0x00010000)) // dwStrucVersion
	binary.Write(&ffi, binary.LittleEndian, uint32(0x00000003)) // dwFileVersionMS = 0.3
	binary.Write(&ffi, binary.LittleEndian, uint32(0x00000000)) // dwFileVersionLS = 0.0
	binary.Write(&ffi, binary.LittleEndian, uint32(0x00000003)) // dwProductVersionMS = 0.3
	binary.Write(&ffi, binary.LittleEndian, uint32(0x00000000)) // dwProductVersionLS = 0.0
	binary.Write(&ffi, binary.LittleEndian, uint32(0x3F))       // dwFileFlagsMask
	binary.Write(&ffi, binary.LittleEndian, uint32(0))          // dwFileFlags
	binary.Write(&ffi, binary.LittleEndian, uint32(0x00040004)) // VOS_NT_WINDOWS32
	binary.Write(&ffi, binary.LittleEndian, uint32(1))          // VFT_APP
	binary.Write(&ffi, binary.LittleEndian, uint32(0))          // VFT2_UNKNOWN
	binary.Write(&ffi, binary.LittleEndian, uint32(0))          // dwFileDateMS
	binary.Write(&ffi, binary.LittleEndian, uint32(0))          // dwFileDateLS

	kv := [][2]string{
		{"CompanyName", "biner6-coder"},
		{"FileDescription", fileDesc},
		{"FileVersion", "0.3.0.0"},
		{"InternalName", "AIModelsUsageMonitor"},
		{"LegalCopyright", "Copyright (c) 2026 biner6-coder"},
		{"OriginalFilename", origFilename},
		{"ProductName", "AI Models Usage Monitor"},
		{"ProductVersion", "0.3.0"},
	}
	var strNodes [][]byte
	for _, pair := range kv {
		strNodes = append(strNodes, buildVersionBlock(pair[0], encodeUTF16Z(pair[1]), true, nil))
	}
	strTable := buildVersionBlock("040904B0", nil, true, strNodes)
	strFileInfo := buildVersionBlock("StringFileInfo", nil, true, [][]byte{strTable})

	var transVal bytes.Buffer
	binary.Write(&transVal, binary.LittleEndian, uint16(0x0409))
	binary.Write(&transVal, binary.LittleEndian, uint16(1200))
	varNode := buildVersionBlock("Translation", transVal.Bytes(), false, nil)
	varFileInfo := buildVersionBlock("VarFileInfo", nil, true, [][]byte{varNode})

	return buildVersionBlock("VS_VERSION_INFO", ffi.Bytes(), false, [][]byte{strFileInfo, varFileInfo})
}
