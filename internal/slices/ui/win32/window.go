//go:build windows

package win32

import (
	"fmt"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	CS_VREDRAW = 0x0001
	CS_HREDRAW = 0x0002
	CS_OWNDC   = 0x0020

	WS_OVERLAPPEDWINDOW = 0x00CF0000
	WS_VISIBLE          = 0x10000000

	CW_USEDEFAULT = 0x80000000

	WM_SIZE     = 0x0005
	WM_DESTROY  = 0x0002
	WM_CLOSE    = 0x0010
	WM_KEYDOWN  = 0x0100
	WM_QUIT     = 0x0012
	WM_MOUSEMOVE   = 0x0200
	WM_LBUTTONDOWN = 0x0201
	WM_LBUTTONUP   = 0x0202
	WM_NCCREATE = 0x0081

	SW_SHOW = 5

	PM_REMOVE = 0x0001

	IDC_ARROW     = 32512
	GWLP_USERDATA = ^uintptr(20)
)

type Window struct {
	HWnd   windows.Handle
	HDC    windows.Handle
	Width  int32
	Height int32
	closed bool

	OnMouseDown func(x, y int32)
	OnMouseUp   func(x, y int32)
	OnMouseMove func(x, y int32)
	OnKeyDown   func(vk uint32)
}

type WNDCLASSEX struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     windows.Handle
	hIcon         windows.Handle
	hCursor       windows.Handle
	hbrBackground windows.Handle
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       windows.Handle
}

type POINT struct {
	X int32
	Y int32
}

type MSG struct {
	hwnd    windows.Handle
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      POINT
	lPrivate uint32
}

type CREATESTRUCT struct {
	lpCreateParams uintptr
	hInstance      windows.Handle
	hMenu          windows.Handle
	hwndParent     windows.Handle
	cy             int32
	cx             int32
	y              int32
	x              int32
	style          int32
	lpszName       *uint16
	lpszClass      *uint16
	dwExStyle      uint32
}

var (
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	user32    = windows.NewLazySystemDLL("user32.dll")
	gdi32     = windows.NewLazySystemDLL("gdi32.dll")
	opengl32  = windows.NewLazySystemDLL("opengl32.dll")

	procGetModuleHandle  = kernel32.NewProc("GetModuleHandleW")
	procRegisterClassEx  = user32.NewProc("RegisterClassExW")
	procCreateWindowEx   = user32.NewProc("CreateWindowExW")
	procDefWindowProc    = user32.NewProc("DefWindowProcW")
	procShowWindow       = user32.NewProc("ShowWindow")
	procUpdateWindow     = user32.NewProc("UpdateWindow")
	procPeekMessage      = user32.NewProc("PeekMessageW")
	procTranslateMessage = user32.NewProc("TranslateMessage")
	procDispatchMessage  = user32.NewProc("DispatchMessageW")
	procPostQuitMessage  = user32.NewProc("PostQuitMessage")
	procDestroyWindow    = user32.NewProc("DestroyWindow")
	procGetDC            = user32.NewProc("GetDC")
	procReleaseDC        = user32.NewProc("ReleaseDC")
	procLoadCursor       = user32.NewProc("LoadCursorW")
	procSetWindowLongPtr = user32.NewProc("SetWindowLongPtrW")
	procGetWindowLongPtr = user32.NewProc("GetWindowLongPtrW")
)

func CreateWindow(title string, width, height int32) (*Window, error) {
	instance, err := getModuleHandle()
	if err != nil {
		return nil, err
	}

	className := windows.StringToUTF16Ptr("HlusovDashboardWindow")
	wndProc := syscall.NewCallback(windowProc)
	cursor, _, _ := procLoadCursor.Call(0, uintptr(IDC_ARROW))

	wc := WNDCLASSEX{
		cbSize:        uint32(unsafe.Sizeof(WNDCLASSEX{})),
		style:         CS_HREDRAW | CS_VREDRAW | CS_OWNDC,
		lpfnWndProc:   wndProc,
		hInstance:     instance,
		hCursor:       windows.Handle(cursor),
		lpszClassName: className,
	}

	atom, _, regErr := procRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))
	if atom == 0 {
		if errno, ok := regErr.(syscall.Errno); ok && errno != windows.ERROR_CLASS_ALREADY_EXISTS {
			return nil, fmt.Errorf("RegisterClassEx: %w", regErr)
		}
	}

	window := &Window{Width: width, Height: height}
	titlePtr := windows.StringToUTF16Ptr(title)
	hwnd, _, createErr := procCreateWindowEx.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(titlePtr)),
		WS_OVERLAPPEDWINDOW|WS_VISIBLE,
		CW_USEDEFAULT,
		CW_USEDEFAULT,
		uintptr(width),
		uintptr(height),
		0,
		0,
		uintptr(instance),
		uintptr(unsafe.Pointer(window)),
	)
	if hwnd == 0 {
		return nil, fmt.Errorf("CreateWindowEx: %w", createErr)
	}

	hdc, _, dcErr := procGetDC.Call(hwnd)
	if hdc == 0 {
		return nil, fmt.Errorf("GetDC: %w", dcErr)
	}

	window.HWnd = windows.Handle(hwnd)
	window.HDC = windows.Handle(hdc)

	procShowWindow.Call(hwnd, SW_SHOW)
	procUpdateWindow.Call(hwnd)

	return window, nil
}

func (w *Window) PumpMessages() bool {
	var msg MSG
	for {
		ret, _, _ := procPeekMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0, PM_REMOVE)
		if ret == 0 {
			break
		}
		if msg.message == WM_QUIT {
			w.closed = true
			return false
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatchMessage.Call(uintptr(unsafe.Pointer(&msg)))
	}
	return !w.closed
}

func (w *Window) Close() {
	if w.HDC != 0 && w.HWnd != 0 {
		procReleaseDC.Call(uintptr(w.HWnd), uintptr(w.HDC))
		w.HDC = 0
	}
	if w.HWnd != 0 {
		procDestroyWindow.Call(uintptr(w.HWnd))
		w.HWnd = 0
	}
}

func windowProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case WM_NCCREATE:
		cs := (*CREATESTRUCT)(unsafe.Pointer(lParam))
		procSetWindowLongPtr.Call(hwnd, GWLP_USERDATA, cs.lpCreateParams)
		return 1
	case WM_SIZE:
		win := windowFromHandle(hwnd)
		if win != nil {
			win.Width = int32(uint16(lParam & 0xFFFF))
			win.Height = int32(uint16((lParam >> 16) & 0xFFFF))
		}
		return 0
	case WM_LBUTTONDOWN:
		if win := windowFromHandle(hwnd); win != nil && win.OnMouseDown != nil {
			x, y := decodePoint(lParam)
			win.OnMouseDown(x, y)
		}
		return 0
	case WM_LBUTTONUP:
		if win := windowFromHandle(hwnd); win != nil && win.OnMouseUp != nil {
			x, y := decodePoint(lParam)
			win.OnMouseUp(x, y)
		}
		return 0
	case WM_MOUSEMOVE:
		if win := windowFromHandle(hwnd); win != nil && win.OnMouseMove != nil {
			x, y := decodePoint(lParam)
			win.OnMouseMove(x, y)
		}
		return 0
	case WM_KEYDOWN:
		if win := windowFromHandle(hwnd); win != nil && win.OnKeyDown != nil {
			win.OnKeyDown(uint32(wParam))
		}
		return 0
	case WM_CLOSE:
		procDestroyWindow.Call(hwnd)
		return 0
	case WM_DESTROY:
		procPostQuitMessage.Call(0)
		return 0
	}

	ret, _, _ := procDefWindowProc.Call(hwnd, uintptr(msg), wParam, lParam)
	return ret
}

func windowFromHandle(hwnd uintptr) *Window {
	ptr, _, _ := procGetWindowLongPtr.Call(hwnd, GWLP_USERDATA)
	if ptr == 0 {
		return nil
	}
	return (*Window)(unsafe.Pointer(ptr))
}

func decodePoint(lParam uintptr) (int32, int32) {
	x := int32(int16(lParam & 0xFFFF))
	y := int32(int16((lParam >> 16) & 0xFFFF))
	return x, y
}

func getModuleHandle() (windows.Handle, error) {
	handle, _, err := procGetModuleHandle.Call(0)
	if handle == 0 {
		return 0, fmt.Errorf("GetModuleHandleW: %w", err)
	}
	return windows.Handle(handle), nil
}
