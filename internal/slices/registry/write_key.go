package registry

import (
	"context"
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	HKEY_CURRENT_USER = 0x80000001
	KEY_WRITE         = 0x20006
	REG_SZ            = 1
)

type Registry struct {
	KeyPath  string
	Value    string
	ValueKey string
}

func New() *Registry {
	return &Registry{
		KeyPath:  `Software\HlusovDashboard`,
		ValueKey: "Surname",
		Value:    "Hlusov",
	}
}

func (r *Registry) Write(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	keyPath, err := windows.UTF16PtrFromString(r.KeyPath)
	if err != nil {
		return fmt.Errorf("key path: %w", err)
	}

	var hKey windows.Handle
	ret, _, callErr := procRegCreateKeyEx.Call(
		uintptr(HKEY_CURRENT_USER),
		uintptr(unsafe.Pointer(keyPath)),
		0,
		0,
		0,
		KEY_WRITE,
		0,
		uintptr(unsafe.Pointer(&hKey)),
		0,
	)
	if ret != 0 {
		return fmt.Errorf("RegCreateKeyExW: %w", callErr)
	}
	defer procRegCloseKey.Call(uintptr(hKey))

	valueName, err := windows.UTF16PtrFromString(r.ValueKey)
	if err != nil {
		return fmt.Errorf("value name: %w", err)
	}
	data, err := windows.UTF16FromString(r.Value)
	if err != nil {
		return fmt.Errorf("value data: %w", err)
	}
	dataBytes := uintptr(len(data) * 2)

	ret, _, callErr = procRegSetValueEx.Call(
		uintptr(hKey),
		uintptr(unsafe.Pointer(valueName)),
		0,
		REG_SZ,
		uintptr(unsafe.Pointer(&data[0])),
		dataBytes,
	)
	if ret != 0 {
		return fmt.Errorf("RegSetValueExW: %w", callErr)
	}
	return nil
}

var (
	advapi32           = windows.NewLazySystemDLL("advapi32.dll")
	procRegCreateKeyEx = advapi32.NewProc("RegCreateKeyExW")
	procRegSetValueEx  = advapi32.NewProc("RegSetValueExW")
	procRegCloseKey    = advapi32.NewProc("RegCloseKey")
)
