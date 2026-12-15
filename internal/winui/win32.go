//go:build windows

package winui

import (
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"github.com/biner6-coder/AI-Models-Usage-Monitor/internal/core"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	gdiplus  = syscall.NewLazyDLL("gdiplus.dll")
	dwmapi   = syscall.NewLazyDLL("dwmapi.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	advapi32 = syscall.NewLazyDLL("advapi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	ole32    = syscall.NewLazyDLL("ole32.dll")

	procRegisterClassExW          = user32.NewProc("RegisterClassExW")
	procCreateWindowExW           = user32.NewProc("CreateWindowExW")
	procDefWindowProcW            = user32.NewProc("DefWindowProcW")
	procDestroyWindow             = user32.NewProc("DestroyWindow")
	procShowWindow                = user32.NewProc("ShowWindow")
	procUpdateWindow              = user32.NewProc("UpdateWindow")
	procInvalidateRect            = user32.NewProc("InvalidateRect")
	procGetMessageW               = user32.NewProc("GetMessageW")
	procTranslateMessage          = user32.NewProc("TranslateMessage")
	procDispatchMessageW          = user32.NewProc("DispatchMessageW")
	procPostQuitMessage           = user32.NewProc("PostQuitMessage")
	procPostMessageW              = user32.NewProc("PostMessageW")
	procSendMessageW              = user32.NewProc("SendMessageW")
	procFindWindowW               = user32.NewProc("FindWindowW")
	procFindWindowExW             = user32.NewProc("FindWindowExW")
	procGetWindowRect             = user32.NewProc("GetWindowRect")
	procGetClientRect             = user32.NewProc("GetClientRect")
	procSetWindowPos              = user32.NewProc("SetWindowPos")
	procMoveWindow                = user32.NewProc("MoveWindow")
	procIsWindowVisible           = user32.NewProc("IsWindowVisible")
	procIsWindow                  = user32.NewProc("IsWindow")
	procSetForegroundWindow       = user32.NewProc("SetForegroundWindow")
	procGetForegroundWindow       = user32.NewProc("GetForegroundWindow")
	procUpdateLayeredWindow       = user32.NewProc("UpdateLayeredWindow")
	procGetDC                     = user32.NewProc("GetDC")
	procReleaseDC                 = user32.NewProc("ReleaseDC")
	procBeginPaint                = user32.NewProc("BeginPaint")
	procEndPaint                  = user32.NewProc("EndPaint")
	procSetTimer                  = user32.NewProc("SetTimer")
	procKillTimer                 = user32.NewProc("KillTimer")
	procLoadCursorW               = user32.NewProc("LoadCursorW")
	procSetCursor                 = user32.NewProc("SetCursor")
	procGetCursorPos              = user32.NewProc("GetCursorPos")
	procScreenToClient            = user32.NewProc("ScreenToClient")
	procTrackMouseEvent           = user32.NewProc("TrackMouseEvent")
	procCreatePopupMenu           = user32.NewProc("CreatePopupMenu")
	procAppendMenuW               = user32.NewProc("AppendMenuW")
	procTrackPopupMenu            = user32.NewProc("TrackPopupMenu")
	procDestroyMenu               = user32.NewProc("DestroyMenu")
	procMessageBoxW               = user32.NewProc("MessageBoxW")
	procCreateIconFromResourceEx  = user32.NewProc("CreateIconFromResourceEx")
	procDestroyIcon               = user32.NewProc("DestroyIcon")
	procGetDpiForWindow           = user32.NewProc("GetDpiForWindow")
	procGetDpiForSystem           = user32.NewProc("GetDpiForSystem")
	procEnumWindows               = user32.NewProc("EnumWindows")
	procEnumChildWindows          = user32.NewProc("EnumChildWindows")
	procGetWindowThreadProcessId  = user32.NewProc("GetWindowThreadProcessId")
	procGetClassNameW             = user32.NewProc("GetClassNameW")
	procGetWindowTextW            = user32.NewProc("GetWindowTextW")
	procSetWindowTextW            = user32.NewProc("SetWindowTextW")
	procGetWindowTextLengthW      = user32.NewProc("GetWindowTextLengthW")
	procMonitorFromWindow         = user32.NewProc("MonitorFromWindow")
	procMonitorFromPoint          = user32.NewProc("MonitorFromPoint")
	procGetMonitorInfoW           = user32.NewProc("GetMonitorInfoW")
	procSetCapture                = user32.NewProc("SetCapture")
	procReleaseCapture            = user32.NewProc("ReleaseCapture")
	procSystemParametersInfoW     = user32.NewProc("SystemParametersInfoW")
	procRegisterWindowMessageW    = user32.NewProc("RegisterWindowMessageW")

	procCreateCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	procDeleteDC           = gdi32.NewProc("DeleteDC")
	procCreateDIBSection   = gdi32.NewProc("CreateDIBSection")
	procSelectObject       = gdi32.NewProc("SelectObject")
	procDeleteObject       = gdi32.NewProc("DeleteObject")
	procCreateFontW        = gdi32.NewProc("CreateFontW")

	procDwmSetWindowAttribute = dwmapi.NewProc("DwmSetWindowAttribute")
	procShellNotifyIconW      = shell32.NewProc("Shell_NotifyIconW")
	procSHBrowseForFolderW    = shell32.NewProc("SHBrowseForFolderW")
	procSHGetPathFromIDListW  = shell32.NewProc("SHGetPathFromIDListW")
	procShellExecuteW         = shell32.NewProc("ShellExecuteW")

	procRegOpenKeyExW    = advapi32.NewProc("RegOpenKeyExW")
	procRegCreateKeyExW  = advapi32.NewProc("RegCreateKeyExW")
	procRegQueryValueExW = advapi32.NewProc("RegQueryValueExW")
	procRegSetValueExW   = advapi32.NewProc("RegSetValueExW")
	procRegDeleteValueW  = advapi32.NewProc("RegDeleteValueW")
	procRegDeleteKeyW    = advapi32.NewProc("RegDeleteKeyW")
	procRegCloseKey      = advapi32.NewProc("RegCloseKey")

	procGetModuleHandleW         = kernel32.NewProc("GetModuleHandleW")
	procGetUserDefaultUILanguage = kernel32.NewProc("GetUserDefaultUILanguage")
	procCreateMutexW             = kernel32.NewProc("CreateMutexW")
	procGetLastError             = kernel32.NewProc("GetLastError")
	procOpenProcess              = kernel32.NewProc("OpenProcess")
	procCloseHandle              = kernel32.NewProc("CloseHandle")
	procQueryFullProcessImageW   = kernel32.NewProc("QueryFullProcessImageNameW")
)

const (
	WS_OVERLAPPED       = 0x00000000
	WS_POPUP            = 0x80000000
	WS_CHILD            = 0x40000000
	WS_VISIBLE          = 0x10000000
	WS_CAPTION          = 0x00C00000
	WS_SYSMENU          = 0x00080000
	WS_MAXIMIZEBOX      = 0x00010000
	WS_MINIMIZEBOX      = 0x00020000
	WS_THICKFRAME       = 0x00040000
	WS_CLIPCHILDREN     = 0x02000000
	WS_BORDER           = 0x00800000
	ES_AUTOHSCROLL      = 0x0080
	WS_OVERLAPPEDWINDOW = WS_OVERLAPPED | WS_CAPTION | WS_SYSMENU | WS_THICKFRAME | WS_MINIMIZEBOX | WS_MAXIMIZEBOX

	WS_EX_TOPMOST    = 0x00000008
	WS_EX_TOOLWINDOW = 0x00000080
	WS_EX_LAYERED    = 0x00080000
	WS_EX_NOACTIVATE = 0x08000000

	SW_HIDE       = 0
	SW_SHOWNORMAL = 1
	SW_SHOW       = 5
	SW_RESTORE    = 9
	SW_SHOWNA     = 8

	WM_CREATE        = 0x0001
	WM_DESTROY       = 0x0002
	WM_SIZE          = 0x0005
	WM_ACTIVATE      = 0x0006
	WM_SETFONT       = 0x0030
	WM_SETICON       = 0x0080
	ICON_SMALL       = 0
	ICON_BIG         = 1
	WM_GETMINMAXINFO = 0x0024
	WM_PAINT         = 0x000F
	WM_CLOSE         = 0x0010
	WM_ERASEBKGND    = 0x0014
	WM_SETTINGCHANGE = 0x001A
	WM_SETCURSOR     = 0x0020
	WM_COMMAND       = 0x0111
	WM_TIMER         = 0x0113
	WM_MOUSEMOVE     = 0x0200
	WM_LBUTTONDOWN   = 0x0201
	WM_LBUTTONUP     = 0x0202
	WM_RBUTTONUP     = 0x0205
	WM_MOUSEWHEEL    = 0x020A
	WM_MOUSELEAVE    = 0x02A3
	WM_DPICHANGED    = 0x02E0
	WM_APP           = 0x8000
	WM_TRAYICON      = WM_APP + 1
	WM_REFRESH_UI    = WM_APP + 2

	WA_INACTIVE = 0

	IDC_ARROW = 32512
	IDC_HAND  = 32649

	HWND_TOPMOST   = ^uintptr(0) // -1
	SWP_NOSIZE     = 0x0001
	SWP_NOMOVE     = 0x0002
	SWP_NOZORDER   = 0x0004
	SWP_NOACTIVATE = 0x0010
	SWP_SHOWWINDOW = 0x0040

	ULW_ALPHA = 0x00000002
	AC_SRC_OVER  = 0x00
	AC_SRC_ALPHA = 0x01

	NIF_MESSAGE = 0x00000001
	NIF_ICON    = 0x00000002
	NIF_TIP     = 0x00000004
	NIM_ADD     = 0x00000000
	NIM_MODIFY  = 0x00000001
	NIM_DELETE  = 0x00000002

	MF_STRING    = 0x00000000
	MF_CHECKED   = 0x00000008
	MF_SEPARATOR = 0x00000800
	TPM_RIGHTBUTTON = 0x0002
	TPM_RETURNCMD   = 0x0100
	TPM_BOTTOMALIGN = 0x0020

	MB_OK          = 0x00000000
	MB_YESNO       = 0x00000004
	MB_ICONINFO    = 0x00000040
	MB_ICONQUESTION = 0x00000020
	IDYES          = 6

	HKEY_CURRENT_USER = uintptr(0x80000001)
	KEY_READ          = 0x20019
	KEY_WRITE         = 0x20006
	REG_SZ            = 1
	REG_DWORD         = 4

	TME_LEAVE = 0x00000002

	PROCESS_QUERY_LIMITED_INFORMATION = 0x1000
	MONITOR_DEFAULTTONEAREST          = 2
	ERROR_ALREADY_EXISTS              = 183
)

type POINT struct {
	X, Y int32
}

type SIZE struct {
	CX, CY int32
}

type RECT struct {
	Left, Top, Right, Bottom int32
}

type WNDCLASSEXW struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

type MSG struct {
	HWnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      POINT
}

type PAINTSTRUCT struct {
	Hdc         uintptr
	FErase      int32
	RcPaint     RECT
	FRestore    int32
	FIncUpdate  int32
	RgbReserved [32]byte
}

type BITMAPINFOHEADER struct {
	BiSize          uint32
	BiWidth         int32
	BiHeight        int32
	BiPlanes        uint16
	BiBitCount      uint16
	BiCompression   uint32
	BiSizeImage     uint32
	BiXPelsPerMeter int32
	BiYPelsPerMeter int32
	BiClrUsed       uint32
	BiClrImportant  uint32
}

type BITMAPINFO struct {
	BmiHeader BITMAPINFOHEADER
	BmiColors [1]uint32
}

type BLENDFUNCTION struct {
	BlendOp             byte
	BlendFlags          byte
	SourceConstantAlpha byte
	AlphaFormat         byte
}

type TRACKMOUSEEVENT struct {
	CbSize      uint32
	DwFlags     uint32
	HwndTrack   uintptr
	DwHoverTime uint32
}

type NOTIFYICONDATAW struct {
	CbSize           uint32
	HWnd             uintptr
	UID              uint32
	UFlags           uint32
	UCallbackMessage uint32
	HIcon            uintptr
	SzTip            [128]uint16
	DwState          uint32
	DwStateMask      uint32
	SzInfo           [256]uint16
	UVersion         uint32
	SzInfoTitle      [64]uint16
	DwInfoFlags      uint32
}

type MONITORINFO struct {
	CbSize    uint32
	RcMonitor RECT
	RcWork    RECT
	DwFlags   uint32
}

type MINMAXINFO struct {
	PtReserved     POINT
	PtMaxSize      POINT
	PtMaxPosition  POINT
	PtMinTrackSize POINT
	PtMaxTrackSize POINT
}

func OpenBrowserURL(url string) {
	procShellExecuteW.Call(
		0,
		uintptr(unsafe.Pointer(u16("open"))),
		uintptr(unsafe.Pointer(u16(url))),
		0,
		0,
		SW_SHOWNORMAL,
	)
}

// LaunchOfficialAgyCLIInstaller opens an interactive PowerShell terminal running Google's official
// Antigravity CLI installer (https://antigravity.google/cli/install.ps1) and `agy` sign-in/usage check.
func LaunchOfficialAgyCLIInstaller() {
	psArgs := `-NoExit -ExecutionPolicy Bypass -Command "Write-Host '=== Official Google Antigravity CLI (agy) Setup ===' -ForegroundColor Cyan; if (-not (Test-Path \"$env:LOCALAPPDATA\agy\bin\agy.exe\")) { irm https://antigravity.google/cli/install.ps1 | iex }; $agy = \"$env:LOCALAPPDATA\agy\bin\agy.exe\"; if (Test-Path $agy) { Write-Host 'Running agy usage check (sign in if prompted)...' -ForegroundColor Green; & $agy usage } else { agy usage }"`
	procShellExecuteW.Call(
		0,
		uintptr(unsafe.Pointer(u16("open"))),
		uintptr(unsafe.Pointer(u16("powershell.exe"))),
		uintptr(unsafe.Pointer(u16(psArgs))),
		0,
		SW_SHOWNORMAL,
	)
}

type BROWSEINFOW struct {
	HwndOwner      uintptr
	PidlRoot       uintptr
	PszDisplayName *uint16
	LpszTitle      *uint16
	UlFlags        uint32
	Lpfn           uintptr
	LParam         uintptr
	IImage         int32
}

func u16(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

func DetectWindowsLanguage() string {
	r, _, _ := procGetUserDefaultUILanguage.Call()
	langID := uint16(r)
	primary := langID & 0x03FF
	sub := langID >> 10
	switch primary {
	case 0x04: // Chinese
		if sub == 0x01 || sub == 0x03 || sub == 0x05 { // TW, HK, MO
			return core.LangZhTW
		}
		return core.LangZhCN
	case 0x11: // Japanese
		return core.LangJaJP
	case 0x12: // Korean
		return core.LangKoKR
	default:
		return core.LangEnUS
	}
}

func IsSystemTaskbarLight() bool {
	val, ok := readPersonalizeDWORD("SystemUsesLightTheme")
	if !ok {
		return false // Windows 10/11 default taskbar is dark
	}
	return val != 0
}

func IsAppsLightTheme() bool {
	val, ok := readPersonalizeDWORD("AppsUseLightTheme")
	if !ok {
		return true
	}
	return val != 0
}

func ResolveAppDarkTheme(themeMode string) bool {
	switch themeMode {
	case core.ThemeModeDark:
		return true
	case core.ThemeModeLight:
		return false
	default:
		return !IsAppsLightTheme()
	}
}

func readPersonalizeDWORD(valueName string) (uint32, bool) {
	var hKey uintptr
	subKey := u16(`Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`)
	ret, _, _ := procRegOpenKeyExW.Call(HKEY_CURRENT_USER, uintptr(unsafe.Pointer(subKey)), 0, KEY_READ, uintptr(unsafe.Pointer(&hKey)))
	if ret != 0 {
		return 0, false
	}
	defer procRegCloseKey.Call(hKey)

	var data uint32
	var dataSize uint32 = 4
	var regType uint32
	ret, _, _ = procRegQueryValueExW.Call(
		hKey,
		uintptr(unsafe.Pointer(u16(valueName))),
		0,
		uintptr(unsafe.Pointer(&regType)),
		uintptr(unsafe.Pointer(&data)),
		uintptr(unsafe.Pointer(&dataSize)),
	)
	return data, ret == 0
}

func ApplyWin11WindowAttributes(hwnd uintptr, dark bool, roundCorners bool) {
	var useDark int32
	if dark {
		useDark = 1
	}
	// DWMWA_USE_IMMERSIVE_DARK_MODE = 20
	_, _, _ = procDwmSetWindowAttribute.Call(hwnd, 20, uintptr(unsafe.Pointer(&useDark)), 4)
	if roundCorners {
		// DWMWA_WINDOW_CORNER_PREFERENCE = 33, DWMWCP_ROUND = 2
		var pref int32 = 2
		_, _, _ = procDwmSetWindowAttribute.Call(hwnd, 33, uintptr(unsafe.Pointer(&pref)), 4)
	}
}

func GetWindowDPI(hwnd uintptr) int {
	if procGetDpiForWindow.Find() == nil && hwnd != 0 {
		if dpi, _, _ := procGetDpiForWindow.Call(hwnd); dpi >= 72 {
			return int(dpi)
		}
	}
	if procGetDpiForSystem.Find() == nil {
		if dpi, _, _ := procGetDpiForSystem.Call(); dpi >= 72 {
			return int(dpi)
		}
	}
	return 96
}

func SetAutoStartRegistry(enable bool, exePath string) {
	var hKey uintptr
	subKey := u16(`Software\Microsoft\Windows\CurrentVersion\Run`)
	ret, _, _ := procRegCreateKeyExW.Call(HKEY_CURRENT_USER, uintptr(unsafe.Pointer(subKey)), 0, 0, 0, KEY_WRITE, 0, uintptr(unsafe.Pointer(&hKey)), 0)
	if ret != 0 {
		return
	}
	defer procRegCloseKey.Call(hKey)

	valName := u16("AIModelsUsageMonitor")
	if !enable {
		_, _, _ = procRegDeleteValueW.Call(hKey, uintptr(unsafe.Pointer(valName)))
		return
	}
	quoted := `"` + exePath + `"`
	utf16Slice, _ := syscall.UTF16FromString(quoted)
	_, _, _ = procRegSetValueExW.Call(
		hKey,
		uintptr(unsafe.Pointer(valName)),
		0,
		REG_SZ,
		uintptr(unsafe.Pointer(&utf16Slice[0])),
		uintptr(len(utf16Slice)*2),
	)
}

// CreateHIconFromICO selects the closest frame in an ICO byte slice and builds a Win32 HICON in memory.
func CreateHIconFromICO(ico []byte, targetSize int) uintptr {
	if len(ico) < 22 {
		return 0
	}
	count := int(uint16(ico[4]) | uint16(ico[5])<<8)
	bestIdx := -1
	bestDiff := 99999
	for i := 0; i < count; i++ {
		entOff := 6 + i*16
		if entOff+16 > len(ico) {
			break
		}
		w := int(ico[entOff])
		if w == 0 {
			w = 256
		}
		diff := w - targetSize
		if diff < 0 {
			diff = -diff
		}
		if diff < bestDiff {
			bestDiff = diff
			bestIdx = i
		}
	}
	if bestIdx < 0 {
		return 0
	}
	entOff := 6 + bestIdx*16
	size := int(uint32(ico[entOff+8]) | uint32(ico[entOff+9])<<8 | uint32(ico[entOff+10])<<16 | uint32(ico[entOff+11])<<24)
	offset := int(uint32(ico[entOff+12]) | uint32(ico[entOff+13])<<8 | uint32(ico[entOff+14])<<16 | uint32(ico[entOff+15])<<24)
	if offset < 0 || size <= 0 || offset+size > len(ico) {
		return 0
	}
	hIcon, _, _ := procCreateIconFromResourceEx.Call(
		uintptr(unsafe.Pointer(&ico[offset])),
		uintptr(size),
		1, // fIcon = TRUE
		0x00030000,
		uintptr(targetSize),
		uintptr(targetSize),
		0,
	)
	return hIcon
}

func ProcessExeBaseName(hwnd uintptr) string {
	var pid uint32
	procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if pid == 0 {
		return ""
	}
	hProc, _, _ := procOpenProcess.Call(PROCESS_QUERY_LIMITED_INFORMATION, 0, uintptr(pid))
	if hProc == 0 {
		return ""
	}
	defer procCloseHandle.Call(hProc)

	var buf [512]uint16
	var sz uint32 = 512
	ret, _, _ := procQueryFullProcessImageW.Call(hProc, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&sz)))
	if ret == 0 {
		return ""
	}
	full := syscall.UTF16ToString(buf[:sz])
	return strings.ToLower(filepath.Base(full))
}

func WindowClassName(hwnd uintptr) string {
	var buf [128]uint16
	n, _, _ := procGetClassNameW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), 128)
	if n == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf[:n])
}

func WindowTitle(hwnd uintptr) string {
	var buf [256]uint16
	n, _, _ := procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), 256)
	if n == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf[:n])
}

func BrowseForFolder(owner uintptr, title string) string {
	var disp [260]uint16
	bi := BROWSEINFOW{
		HwndOwner:      owner,
		PszDisplayName: &disp[0],
		LpszTitle:      u16(title),
		UlFlags:        0x00000041, // BIF_RETURNONLYFSDIRS | BIF_NEWDIALOGSTYLE
	}
	pidl, _, _ := procSHBrowseForFolderW.Call(uintptr(unsafe.Pointer(&bi)))
	if pidl == 0 {
		return ""
	}
	var pathBuf [260]uint16
	ok, _, _ := procSHGetPathFromIDListW.Call(pidl, uintptr(unsafe.Pointer(&pathBuf[0])))
	if ok == 0 {
		return ""
	}
	return syscall.UTF16ToString(pathBuf[:])
}

func AcquireSingleInstanceMutex(name string) (uintptr, bool) {
	h, _, err := procCreateMutexW.Call(0, 1, uintptr(unsafe.Pointer(u16(name))))
	if err == syscall.Errno(ERROR_ALREADY_EXISTS) {
		return h, false
	}
	return h, h != 0
}
