//go:build windows

package win32

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	PFD_DRAW_TO_WINDOW = 0x00000004
	PFD_SUPPORT_OPENGL = 0x00000020
	PFD_DOUBLEBUFFER   = 0x00000001

	PFD_TYPE_RGBA  = 0
	PFD_MAIN_PLANE = 0
)

type PIXELFORMATDESCRIPTOR struct {
	nSize           uint16
	nVersion        uint16
	dwFlags         uint32
	iPixelType      byte
	cColorBits      byte
	cRedBits        byte
	cRedShift       byte
	cGreenBits      byte
	cGreenShift     byte
	cBlueBits       byte
	cBlueShift      byte
	cAlphaBits      byte
	cAlphaShift     byte
	cAccumBits      byte
	cAccumRedBits   byte
	cAccumGreenBits byte
	cAccumBlueBits  byte
	cAccumAlphaBits byte
	cDepthBits      byte
	cStencilBits    byte
	cAuxBuffers     byte
	iLayerType      byte
	bReserved       byte
	dwLayerMask     uint32
	dwVisibleMask   uint32
	dwDamageMask    uint32
}

var (
	procChoosePixelFormat = gdi32.NewProc("ChoosePixelFormat")
	procSetPixelFormat    = gdi32.NewProc("SetPixelFormat")
	procSwapBuffers       = gdi32.NewProc("SwapBuffers")

	procWglCreateContext = opengl32.NewProc("wglCreateContext")
	procWglMakeCurrent   = opengl32.NewProc("wglMakeCurrent")
	procWglDeleteContext = opengl32.NewProc("wglDeleteContext")
	procWglUseFontBitmaps = opengl32.NewProc("wglUseFontBitmapsW")

	procCreateFontW  = gdi32.NewProc("CreateFontW")
	procSelectObject = gdi32.NewProc("SelectObject")
	procDeleteObject = gdi32.NewProc("DeleteObject")
)

type WGLContext struct {
	Handle windows.Handle
}

func BuildFontBitmaps(hdc windows.Handle, first, count, listBase uint32) error {
	const FW_NORMAL = 400
	const ANSI_CHARSET = 0
	hFont, _, _ := procCreateFontW.Call(
		uintptr(24), 0, 0, 0,
		FW_NORMAL, 0, 0, 0,
		ANSI_CHARSET, 0, 0, 0, 0,
		uintptr(unsafe.Pointer(windows.StringToUTF16Ptr("Consolas"))),
	)
	if hFont != 0 {
		oldFont, _, _ := procSelectObject.Call(uintptr(hdc), hFont)
		defer procSelectObject.Call(uintptr(hdc), oldFont)
		defer procDeleteObject.Call(hFont)
	}

	ret, _, err := procWglUseFontBitmaps.Call(uintptr(hdc), uintptr(first), uintptr(count), uintptr(listBase))
	if ret == 0 {
		return fmt.Errorf("wglUseFontBitmaps: %w", err)
	}
	return nil
}

func SetupPixelFormat(hdc windows.Handle) error {
	pfd := PIXELFORMATDESCRIPTOR{
		nSize:      uint16(unsafe.Sizeof(PIXELFORMATDESCRIPTOR{})),
		nVersion:   1,
		dwFlags:    PFD_DRAW_TO_WINDOW | PFD_SUPPORT_OPENGL | PFD_DOUBLEBUFFER,
		iPixelType: PFD_TYPE_RGBA,
		cColorBits: 24,
		cDepthBits: 24,
		iLayerType: PFD_MAIN_PLANE,
	}

	format, _, err := procChoosePixelFormat.Call(uintptr(hdc), uintptr(unsafe.Pointer(&pfd)))
	if format == 0 {
		return fmt.Errorf("ChoosePixelFormat: %w", err)
	}

	ret, _, err := procSetPixelFormat.Call(uintptr(hdc), format, uintptr(unsafe.Pointer(&pfd)))
	if ret == 0 {
		return fmt.Errorf("SetPixelFormat: %w", err)
	}

	return nil
}

func CreateContext(hdc windows.Handle) (WGLContext, error) {
	ctx, _, err := procWglCreateContext.Call(uintptr(hdc))
	if ctx == 0 {
		return WGLContext{}, fmt.Errorf("wglCreateContext: %w", err)
	}
	return WGLContext{Handle: windows.Handle(ctx)}, nil
}

func MakeCurrent(hdc windows.Handle, ctx WGLContext) error {
	ret, _, err := procWglMakeCurrent.Call(uintptr(hdc), uintptr(ctx.Handle))
	if ret == 0 {
		return fmt.Errorf("wglMakeCurrent: %w", err)
	}
	return nil
}

func DeleteContext(ctx WGLContext) error {
	if ctx.Handle == 0 {
		return nil
	}
	ret, _, err := procWglDeleteContext.Call(uintptr(ctx.Handle))
	if ret == 0 {
		return fmt.Errorf("wglDeleteContext: %w", err)
	}
	return nil
}

func SwapBuffers(hdc windows.Handle) error {
	ret, _, err := procSwapBuffers.Call(uintptr(hdc))
	if ret == 0 {
		return fmt.Errorf("SwapBuffers: %w", err)
	}
	return nil
}
