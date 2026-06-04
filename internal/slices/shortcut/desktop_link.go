package shortcut

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	COINIT_APARTMENTTHREADED = 0x2
	CLSCTX_INPROC_SERVER     = 0x1
)

type Shortcut struct {
	TargetPath   string
	ShortcutName string
	Description  string
	WorkingDir   string
}

func New() *Shortcut {
	return &Shortcut{
		ShortcutName: "Hlusov Dashboard.lnk",
		Description:  "Hlusov System Monitoring Dashboard",
	}
}

func (s *Shortcut) Create(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	if s.TargetPath == "" {
		exe, err := os.Executable()
		if err != nil {
			return fmt.Errorf("executable path: %w", err)
		}
		s.TargetPath = exe
	}
	if s.WorkingDir == "" {
		s.WorkingDir = filepath.Dir(s.TargetPath)
	}

	desktop, err := getDesktopPath()
	if err != nil {
		return err
	}
	linkPath := filepath.Join(desktop, s.ShortcutName)

	if err := coInitialize(); err != nil {
		return err
	}
	defer procCoUninitialize.Call()

	var shellLink *IShellLinkW
	hr, _, _ := procCoCreateInstance.Call(
		uintptr(unsafe.Pointer(&CLSID_ShellLink)),
		0,
		CLSCTX_INPROC_SERVER,
		uintptr(unsafe.Pointer(&IID_IShellLinkW)),
		uintptr(unsafe.Pointer(&shellLink)),
	)
	if hr != 0 {
		return fmt.Errorf("CoCreateInstance: 0x%X", hr)
	}
	defer shellLink.Release()

	if err := shellLink.SetPath(s.TargetPath); err != nil {
		return err
	}
	if err := shellLink.SetDescription(s.Description); err != nil {
		return err
	}
	if err := shellLink.SetWorkingDirectory(s.WorkingDir); err != nil {
		return err
	}

	var persistFile *IPersistFile
	if err := shellLink.QueryInterface(&IID_IPersistFile, unsafe.Pointer(&persistFile)); err != nil {
		return err
	}
	defer persistFile.Release()

	return persistFile.Save(linkPath, true)
}

func coInitialize() error {
	hr, _, _ := procCoInitializeEx.Call(0, COINIT_APARTMENTTHREADED)
	if hr != 0 && hr != 1 {
		return fmt.Errorf("CoInitializeEx: 0x%X", hr)
	}
	return nil
}

func getDesktopPath() (string, error) {
	var pathPtr *uint16
	hr, _, _ := procSHGetKnownFolderPath.Call(
		uintptr(unsafe.Pointer(&FOLDERID_Desktop)),
		0,
		0,
		uintptr(unsafe.Pointer(&pathPtr)),
	)
	if hr != 0 {
		return "", fmt.Errorf("SHGetKnownFolderPath: 0x%X", hr)
	}
	defer procCoTaskMemFree.Call(uintptr(unsafe.Pointer(pathPtr)))
	return windows.UTF16PtrToString(pathPtr), nil
}

type GUID struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

var (
	CLSID_ShellLink  = GUID{0x00021401, 0x0000, 0x0000, [8]byte{0xC0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}
	IID_IShellLinkW  = GUID{0x000214F9, 0x0000, 0x0000, [8]byte{0xC0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}
	IID_IPersistFile = GUID{0x0000010B, 0x0000, 0x0000, [8]byte{0xC0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}

	FOLDERID_Desktop = GUID{0xB4BFCC3A, 0xDB2C, 0x424C, [8]byte{0xB0, 0x29, 0x7F, 0xE9, 0x9A, 0x87, 0xC6, 0x41}}
)

type IShellLinkW struct {
	lpVtbl *IShellLinkWVtbl
}

type IShellLinkWVtbl struct {
	QueryInterface       uintptr
	AddRef               uintptr
	Release              uintptr
	GetPath              uintptr
	GetIDList            uintptr
	SetIDList            uintptr
	GetDescription       uintptr
	SetDescription       uintptr
	GetWorkingDirectory  uintptr
	SetWorkingDirectory  uintptr
	GetArguments         uintptr
	SetArguments         uintptr
	GetHotkey            uintptr
	SetHotkey            uintptr
	GetShowCmd           uintptr
	SetShowCmd           uintptr
	GetIconLocation      uintptr
	SetIconLocation      uintptr
	SetRelativePath      uintptr
	Resolve              uintptr
	SetPath              uintptr
}

func (s *IShellLinkW) QueryInterface(riid *GUID, ppvObject unsafe.Pointer) error {
	hr, _, _ := syscall.Syscall(
		s.lpVtbl.QueryInterface,
		3,
		uintptr(unsafe.Pointer(s)),
		uintptr(unsafe.Pointer(riid)),
		uintptr(ppvObject),
	)
	if hr != 0 {
		return fmt.Errorf("QueryInterface: 0x%X", hr)
	}
	return nil
}

func (s *IShellLinkW) Release() {
	syscall.Syscall(s.lpVtbl.Release, 1, uintptr(unsafe.Pointer(s)), 0, 0)
}

func (s *IShellLinkW) SetPath(path string) error {
	ptr, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return fmt.Errorf("shortcut path: %w", err)
	}
	hr, _, _ := syscall.Syscall(
		s.lpVtbl.SetPath,
		2,
		uintptr(unsafe.Pointer(s)),
		uintptr(unsafe.Pointer(ptr)),
		0,
	)
	if hr != 0 {
		return fmt.Errorf("SetPath: 0x%X", hr)
	}
	return nil
}

func (s *IShellLinkW) SetDescription(desc string) error {
	if desc == "" {
		return nil
	}
	ptr, err := windows.UTF16PtrFromString(desc)
	if err != nil {
		return fmt.Errorf("description: %w", err)
	}
	hr, _, _ := syscall.Syscall(
		s.lpVtbl.SetDescription,
		2,
		uintptr(unsafe.Pointer(s)),
		uintptr(unsafe.Pointer(ptr)),
		0,
	)
	if hr != 0 {
		return fmt.Errorf("SetDescription: 0x%X", hr)
	}
	return nil
}

func (s *IShellLinkW) SetWorkingDirectory(dir string) error {
	if dir == "" {
		return nil
	}
	ptr, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return fmt.Errorf("working directory: %w", err)
	}
	hr, _, _ := syscall.Syscall(
		s.lpVtbl.SetWorkingDirectory,
		2,
		uintptr(unsafe.Pointer(s)),
		uintptr(unsafe.Pointer(ptr)),
		0,
	)
	if hr != 0 {
		return fmt.Errorf("SetWorkingDirectory: 0x%X", hr)
	}
	return nil
}

type IPersistFile struct {
	lpVtbl *IPersistFileVtbl
}

type IPersistFileVtbl struct {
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

func (p *IPersistFile) Release() {
	syscall.Syscall(p.lpVtbl.Release, 1, uintptr(unsafe.Pointer(p)), 0, 0)
}

func (p *IPersistFile) Save(path string, remember bool) error {
	ptr, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return fmt.Errorf("link path: %w", err)
	}
	flag := uintptr(0)
	if remember {
		flag = 1
	}
	hr, _, _ := syscall.Syscall(
		p.lpVtbl.Save,
		3,
		uintptr(unsafe.Pointer(p)),
		uintptr(unsafe.Pointer(ptr)),
		flag,
	)
	if hr != 0 {
		return fmt.Errorf("Save: 0x%X", hr)
	}
	return nil
}

var (
	ole32   = windows.NewLazySystemDLL("ole32.dll")
	shell32 = windows.NewLazySystemDLL("shell32.dll")

	procCoInitializeEx      = ole32.NewProc("CoInitializeEx")
	procCoUninitialize      = ole32.NewProc("CoUninitialize")
	procCoCreateInstance    = ole32.NewProc("CoCreateInstance")
	procCoTaskMemFree       = ole32.NewProc("CoTaskMemFree")
	procSHGetKnownFolderPath = shell32.NewProc("SHGetKnownFolderPath")
)
