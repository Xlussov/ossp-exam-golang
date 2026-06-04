package opengl

import (
	"math"

	"golang.org/x/sys/windows"
)

const (
	DEPTH_TEST       = 0x0B71
	LEQUAL           = 0x0203
	COLOR_BUFFER_BIT = 0x00004000
	DEPTH_BUFFER_BIT = 0x00000100
	PROJECTION       = 0x1701
	MODELVIEW        = 0x1700
	LINES            = 0x0001
	LINE_STRIP       = 0x0003
	TRIANGLES        = 0x0004
)

var (
	opengl32 = windows.NewLazySystemDLL("opengl32.dll")

	procClearColor = opengl32.NewProc("glClearColor")
	procEnable     = opengl32.NewProc("glEnable")
	procDepthFunc  = opengl32.NewProc("glDepthFunc")
	procClear      = opengl32.NewProc("glClear")
	procViewport   = opengl32.NewProc("glViewport")
	procMatrixMode = opengl32.NewProc("glMatrixMode")
	procLoadID     = opengl32.NewProc("glLoadIdentity")
	procFrustum    = opengl32.NewProc("glFrustum")
	procTranslatef = opengl32.NewProc("glTranslatef")
	procRotatef    = opengl32.NewProc("glRotatef")
	procBegin      = opengl32.NewProc("glBegin")
	procEnd        = opengl32.NewProc("glEnd")
	procVertex3f   = opengl32.NewProc("glVertex3f")
	procColor3f    = opengl32.NewProc("glColor3f")
	procGenLists   = opengl32.NewProc("glGenLists")
	procListBase   = opengl32.NewProc("glListBase")
	procCallLists  = opengl32.NewProc("glCallLists")
	procRasterPos2i = opengl32.NewProc("glRasterPos2i")
	procOrtho      = opengl32.NewProc("glOrtho")
	procPushMatrix = opengl32.NewProc("glPushMatrix")
	procPopMatrix  = opengl32.NewProc("glPopMatrix")
	procLineWidth  = opengl32.NewProc("glLineWidth")
)

func Init() error {
	return opengl32.Load()
}

func ClearColor(r, g, b, a float32) {
	procClearColor.Call(f32(r), f32(g), f32(b), f32(a))
}

func Enable(cap uint32) {
	procEnable.Call(uintptr(cap))
}

func DepthFunc(fn uint32) {
	procDepthFunc.Call(uintptr(fn))
}

func Clear(mask uint32) {
	procClear.Call(uintptr(mask))
}

func Viewport(x, y, width, height int32) {
	procViewport.Call(uintptr(x), uintptr(y), uintptr(width), uintptr(height))
}

func MatrixMode(mode uint32) {
	procMatrixMode.Call(uintptr(mode))
}

func LoadIdentity() {
	procLoadID.Call()
}

func Frustum(left, right, bottom, top, near, far float64) {
	procFrustum.Call(f64(left), f64(right), f64(bottom), f64(top), f64(near), f64(far))
}

func Translatef(x, y, z float32) {
	procTranslatef.Call(f32(x), f32(y), f32(z))
}

func Rotatef(angle, x, y, z float32) {
	procRotatef.Call(f32(angle), f32(x), f32(y), f32(z))
}

func Begin(mode uint32) {
	procBegin.Call(uintptr(mode))
}

func End() {
	procEnd.Call()
}

func Vertex3f(x, y, z float32) {
	procVertex3f.Call(f32(x), f32(y), f32(z))
}

func Color3f(r, g, b float32) {
	procColor3f.Call(f32(r), f32(g), f32(b))
}

func f32(v float32) uintptr {
	return uintptr(math.Float32bits(v))
}

func f64(v float64) uintptr {
	return uintptr(math.Float64bits(v))
}

func GenLists(range_ uint32) uint32 {
	ret, _, _ := procGenLists.Call(uintptr(range_))
	return uint32(ret)
}

func ListBase(base uint32) {
	procListBase.Call(uintptr(base))
}

func CallLists(n int32, type_ uint32, lists uintptr) {
	procCallLists.Call(uintptr(n), uintptr(type_), lists)
}

func RasterPos2i(x, y int32) {
	procRasterPos2i.Call(uintptr(x), uintptr(y))
}

func Ortho(left, right, bottom, top, near, far float64) {
	procOrtho.Call(f64(left), f64(right), f64(bottom), f64(top), f64(near), f64(far))
}

func PushMatrix() {
	procPushMatrix.Call()
}

func PopMatrix() {
	procPopMatrix.Call()
}

func LineWidth(width float32) {
	procLineWidth.Call(f32(width))
}
