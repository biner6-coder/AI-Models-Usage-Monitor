//go:build windows

package winui

import (
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/biner6-coder/AI-Models-Usage-Monitor/assets"
)

func TestResizableWindowStyle(t *testing.T) {
	// 设置/历史窗口必须带 WS_THICKFRAME 才能用鼠标拉伸调整大小
	if WS_OVERLAPPEDWINDOW&WS_THICKFRAME == 0 {
		t.Fatalf("WS_OVERLAPPEDWINDOW missing WS_THICKFRAME: resizing would be impossible")
	}
	if WS_OVERLAPPEDWINDOW&WS_MAXIMIZEBOX == 0 {
		t.Fatalf("WS_OVERLAPPEDWINDOW missing WS_MAXIMIZEBOX")
	}
}

func TestGDIPlusRenderingAndIcons(t *testing.T) {
	InitGDIPlus()
	defer ShutdownGDIPlus()

	// 1. Verify HICON creation from embedded multi-size ICOs
	for name, data := range map[string][]byte{
		"app.ico":        assets.AppICO,
		"tray-light.ico": assets.TrayLightICO,
		"tray-dark.ico":  assets.TrayDarkICO,
	} {
		hIcon := CreateHIconFromICO(data, 16)
		if hIcon == 0 {
			t.Fatalf("CreateHIconFromICO failed for %s", name)
		}
		procDestroyIcon.Call(hIcon)
	}

	// 2. Verify PNG decoding to GDI+ premultiplied bitmap
	bmp := LoadPNGToGdipBitmap(assets.Logo128PNG)
	if bmp == nil || bmp.bmp == 0 {
		t.Fatalf("LoadPNGToGdipBitmap failed")
	}
	defer bmp.Dispose()

	// 3. Verify off-screen DIB rendering (rounded rect, CJK + English text measurement & pixel output)
	surf := NewMemorySurface(200, 60)
	defer surf.Destroy()

	cv := NewCanvas(surf.HDC, true)
	w := cv.MeasureTextWidth("Weekly    68%", 12, true)
	if w < 30 || w > 300 {
		t.Fatalf("unexpected MeasureTextWidth: %.2f", w)
	}
	wCJK := cv.MeasureTextWidth("AI 模型用量监控", 14, true)
	if wCJK < 40 {
		t.Fatalf("unexpected CJK MeasureTextWidth: %.2f", wCJK)
	}

	cv.FillRoundRect(4, 4, 180, 48, 8, NewARGB(255, 22, 185, 121))
	cv.DrawBitmap(bmp, 8, 8, 32, 32)
	cv.DrawText("Weekly    68%", RectF{X: 48, Y: 6, Width: 130, Height: 20}, 12, true, RGB(255, 255, 255), 0, 1, true)
	cv.Close()

	// Check pixel buffer is non-empty
	pix := unsafe.Slice((*uint32)(surf.Bits), 200*60)
	nonZero := 0
	for _, p := range pix {
		if p != 0 {
			nonZero++
		}
	}
	if nonZero < 500 {
		t.Fatalf("expected rendered pixels > 500, got %d", nonZero)
	}

	// 4. Verify COM IShellLinkW .lnk creation
	tmp := t.TempDir()
	lnkPath := filepath.Join(tmp, "TestShortcut.lnk")
	exe, _ := os.Executable()
	if err := CreateShortcutLNK(lnkPath, exe, tmp, "AI Models Usage Monitor", exe); err != nil {
		t.Fatalf("CreateShortcutLNK failed: %v", err)
	}
	fi, err := os.Stat(lnkPath)
	if err != nil || fi.Size() < 64 {
		t.Fatalf("expected valid .lnk file, err=%v", err)
	}
}
