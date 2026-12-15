//go:build windows

package winui

import (
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

var (
	procCoInitializeEx     = ole32.NewProc("CoInitializeEx")
	procCoUninitialize     = ole32.NewProc("CoUninitialize")
	procCoCreateInstance   = ole32.NewProc("CoCreateInstance")
	procSHGetFolderPathW   = shell32.NewProc("SHGetFolderPathW")
)

type GUID struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

var (
	CLSID_ShellLink = GUID{0x00021401, 0x0000, 0x0000, [8]byte{0xC0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}
	IID_IShellLinkW = GUID{0x000214F9, 0x0000, 0x0000, [8]byte{0xC0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}
	IID_IPersistFile = GUID{0x0000010b, 0x0000, 0x0000, [8]byte{0xC0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}
)

const (
	CSIDL_DESKTOPDIRECTORY = 0x0010
	CSIDL_PROGRAMS         = 0x0002 // User Start Menu\Programs
)

func GetSpecialFolderPath(csidl int) string {
	var buf [260]uint16
	hr, _, _ := procSHGetFolderPathW.Call(0, uintptr(csidl), 0, 0, uintptr(unsafe.Pointer(&buf[0])))
	if hr != 0 {
		return ""
	}
	return syscall.UTF16ToString(buf[:])
}

type iShellLinkWVtbl struct {
	QueryInterface      uintptr
	AddRef              uintptr
	Release             uintptr
	GetPath             uintptr
	GetIDList           uintptr
	SetIDList           uintptr
	GetDescription      uintptr
	SetDescription      uintptr
	GetWorkingDirectory uintptr
	SetWorkingDirectory uintptr
	GetArguments        uintptr
	SetArguments        uintptr
	GetHotkey           uintptr
	SetHotkey           uintptr
	GetShowCmd          uintptr
	SetShowCmd          uintptr
	GetIconLocation     uintptr
	SetIconLocation     uintptr
	SetRelativePath     uintptr
	Resolve             uintptr
	SetPath             uintptr
}

type iShellLinkW struct {
	lpVtbl *iShellLinkWVtbl
}

type iPersistFileVtbl struct {
	QueryInterface uintptr
	AddRef         uintptr
	Release        uintptr
	GetClassID     uintptr
	IsDirty        uintptr
	Load           uintptr
	Save           uintptr
	SaveCompleted  uintptr
	GetCurFile     uintptr
}

type iPersistFile struct {
	lpVtbl *iPersistFileVtbl
}

// CreateShortcutLNK creates a native Windows .lnk shortcut via COM IShellLinkW (zero script/PowerShell spawning).
func CreateShortcutLNK(lnkPath, targetExe, workDir, description, iconPath string) error {
	_ = os.MkdirAll(filepath.Dir(lnkPath), 0755)

	procCoInitializeEx.Call(0, 2) // COINIT_APARTMENTTHREADED
	defer procCoUninitialize.Call()

	var psl *iShellLinkW
	const CLSCTX_INPROC_SERVER = 1
	hr, _, _ := procCoCreateInstance.Call(
		uintptr(unsafe.Pointer(&CLSID_ShellLink)),
		0,
		CLSCTX_INPROC_SERVER,
		uintptr(unsafe.Pointer(&IID_IShellLinkW)),
		uintptr(unsafe.Pointer(&psl)),
	)
	if hr != 0 || psl == nil {
		return syscall.Errno(hr)
	}
	defer syscall.SyscallN(psl.lpVtbl.Release, uintptr(unsafe.Pointer(psl)))

	syscall.SyscallN(psl.lpVtbl.SetPath, uintptr(unsafe.Pointer(psl)), uintptr(unsafe.Pointer(u16(targetExe))))
	syscall.SyscallN(psl.lpVtbl.SetWorkingDirectory, uintptr(unsafe.Pointer(psl)), uintptr(unsafe.Pointer(u16(workDir))))
	syscall.SyscallN(psl.lpVtbl.SetDescription, uintptr(unsafe.Pointer(psl)), uintptr(unsafe.Pointer(u16(description))))
	if iconPath != "" {
		syscall.SyscallN(psl.lpVtbl.SetIconLocation, uintptr(unsafe.Pointer(psl)), uintptr(unsafe.Pointer(u16(iconPath))), 0)
	}

	var ppf *iPersistFile
	hr, _, _ = syscall.SyscallN(
		psl.lpVtbl.QueryInterface,
		uintptr(unsafe.Pointer(psl)),
		uintptr(unsafe.Pointer(&IID_IPersistFile)),
		uintptr(unsafe.Pointer(&ppf)),
	)
	if hr != 0 || ppf == nil {
		return syscall.Errno(hr)
	}
	defer syscall.SyscallN(ppf.lpVtbl.Release, uintptr(unsafe.Pointer(ppf)))

	hr, _, _ = syscall.SyscallN(
		ppf.lpVtbl.Save,
		uintptr(unsafe.Pointer(ppf)),
		uintptr(unsafe.Pointer(u16(lnkPath))),
		1,
	)
	if hr != 0 {
		return syscall.Errno(hr)
	}
	return nil
}

const UninstallRegSubKey = `Software\Microsoft\Windows\CurrentVersion\Uninstall\AIModelsUsageMonitor`

func RegisterUninstallEntry(installDir, mainExe, uninsExe string, estimatedSizeKB uint32) error {
	var hKey uintptr
	ret, _, _ := procRegCreateKeyExW.Call(
		HKEY_CURRENT_USER,
		uintptr(unsafe.Pointer(u16(UninstallRegSubKey))),
		0, 0, 0, KEY_WRITE, 0,
		uintptr(unsafe.Pointer(&hKey)), 0,
	)
	if ret != 0 {
		return syscall.Errno(ret)
	}
	defer procRegCloseKey.Call(hKey)

	setStr := func(name, val string) {
		s, _ := syscall.UTF16FromString(val)
		procRegSetValueExW.Call(hKey, uintptr(unsafe.Pointer(u16(name))), 0, REG_SZ, uintptr(unsafe.Pointer(&s[0])), uintptr(len(s)*2))
	}
	setDWORD := func(name string, val uint32) {
		procRegSetValueExW.Call(hKey, uintptr(unsafe.Pointer(u16(name))), 0, REG_DWORD, uintptr(unsafe.Pointer(&val)), 4)
	}

	setStr("DisplayName", "AI Models Usage Monitor")
	setStr("DisplayVersion", "0.3")
	setStr("Publisher", "biner6-coder")
	setStr("DisplayIcon", mainExe+",0")
	setStr("InstallLocation", installDir)
	setStr("UninstallString", `"`+uninsExe+`"`)
	setStr("QuietUninstallString", `"`+uninsExe+`" /S`)
	setStr("URLInfoAbout", "https://github.com/biner6-coder/AI-Models-Usage-Monitor")
	setDWORD("NoModify", 1)
	setDWORD("NoRepair", 1)
	setDWORD("EstimatedSize", estimatedSizeKB)
	return nil
}

func RemoveUninstallEntry() {
	procRegDeleteKeyW.Call(HKEY_CURRENT_USER, uintptr(unsafe.Pointer(u16(UninstallRegSubKey))))
}

// ReadPreviousInstallDir detects the previous installation folder from the Windows Uninstall registry.
func ReadPreviousInstallDir() string {
	const hkeyLocalMachine = uintptr(0x80000002)
	for _, root := range []uintptr{HKEY_CURRENT_USER, hkeyLocalMachine} {
		var hKey uintptr
		ret, _, _ := procRegOpenKeyExW.Call(root, uintptr(unsafe.Pointer(u16(UninstallRegSubKey))), 0, KEY_READ, uintptr(unsafe.Pointer(&hKey)))
		if ret != 0 {
			continue
		}
		var buf [520]uint16
		var sz uint32 = uint32(len(buf) * 2)
		var regType uint32
		r2, _, _ := procRegQueryValueExW.Call(
			hKey,
			uintptr(unsafe.Pointer(u16("InstallLocation"))),
			0,
			uintptr(unsafe.Pointer(&regType)),
			uintptr(unsafe.Pointer(&buf[0])),
			uintptr(unsafe.Pointer(&sz)),
		)
		procRegCloseKey.Call(hKey)
		if r2 == 0 && regType == REG_SZ && sz >= 2 {
			path := syscall.UTF16ToString(buf[:sz/2])
			if path != "" {
				return path
			}
		}
	}
	return ""
}

func StopRunningMonitorInstance() {
	hwnd, _, _ := procFindWindowW.Call(uintptr(unsafe.Pointer(u16("AIModelsUsageMonitor_TaskbarOverlay"))), 0)
	if hwnd != 0 {
		procSendMessageW.Call(hwnd, WM_DESTROY, 0, 0)
	}
}

func ShowMessageBox(owner uintptr, text, title string, flags uintptr) uintptr {
	res, _, _ := procMessageBoxW.Call(owner, uintptr(unsafe.Pointer(u16(text))), uintptr(unsafe.Pointer(u16(title))), flags)
	return res
}
