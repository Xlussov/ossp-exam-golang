package opengl

import (
	"fmt"
	"time"
	"unsafe"

	"github.com/Xlussov/ossp-exam-golang/internal/models"
	"github.com/Xlussov/ossp-exam-golang/internal/slices/ui/win32"
	"golang.org/x/sys/windows"
)

type Renderer struct {
	mesh     Mesh
	rotation float32
	lastTime time.Time
	fontBase uint32
}

func NewRenderer(hdc windows.Handle) (*Renderer, error) {
	if err := Init(); err != nil {
		return nil, fmt.Errorf("opengl init: %w", err)
	}

	ClearColor(0.06, 0.08, 0.12, 1.0)
	Enable(DEPTH_TEST)
	DepthFunc(LEQUAL)

	base := GenLists(256)
	_ = win32.BuildFontBitmaps(hdc, 0, 255, base)

	return &Renderer{
		mesh:     BuildTextMesh("HLUSOV"),
		rotation: 0,
		lastTime: time.Now(),
		fontBase: base,
	}, nil
}

func (r *Renderer) Render(width, height int32, metrics models.Metrics, control models.Control, cpuHistory []float64, ramHistory []float64) {
	if width == 0 || height == 0 {
		return
	}

	now := time.Now()
	dt := float32(now.Sub(r.lastTime).Seconds())
	r.lastTime = now
	r.rotation += dt * 30
	if r.rotation >= 360 {
		r.rotation -= 360
	}

	aspect := float64(width) / float64(height)
	Viewport(0, 0, width, height)
	Clear(COLOR_BUFFER_BIT | DEPTH_BUFFER_BIT)

	MatrixMode(PROJECTION)
	LoadIdentity()
	left := -aspect
	right := aspect
	Frustum(left, right, -1, 1, 1, 30)

	MatrixMode(MODELVIEW)
	LoadIdentity()
	Translatef(0, 0, -8)
	Rotatef(12+control.RotationX, 1, 0, 0)
	Rotatef(r.rotation+control.RotationY, 0, 1, 0)

	Color3f(0.2, 0.85, 1.0)
	r.mesh.Draw()

	// 2D HUD
	MatrixMode(PROJECTION)
	PushMatrix()
	LoadIdentity()
	Ortho(0, float64(width), float64(height), 0, -1, 1)

	MatrixMode(MODELVIEW)
	PushMatrix()
	LoadIdentity()
	
	Color3f(0.9, 0.9, 0.9)

	drawText := func(x, y int32, text string) {
		RasterPos2i(x, y)
		ListBase(r.fontBase)
		b := []byte(text)
		if len(b) > 0 {
			CallLists(int32(len(b)), 0x1401, uintptr(unsafe.Pointer(&b[0])))
		}
	}

	drawText(20, 30, "System Monitoring HUD")
	drawText(20, 60, fmt.Sprintf("CPU Load: %.2f%%", metrics.CPUPercent))
	drawText(20, 80, fmt.Sprintf("RAM Used: %d MB (%.1f%%)", metrics.RAMUsedBytes/1024/1024, metrics.RAMPercent))
	drawText(20, 100, fmt.Sprintf("Mic Level: %d%%", metrics.MicLevel))
	drawText(20, 120, fmt.Sprintf("IP Address: %s", metrics.ExternalIP))
	drawText(20, 140, fmt.Sprintf("ISP: %s", metrics.ISP))
	drawText(20, 160, fmt.Sprintf("Location: %s, %s", metrics.Region, metrics.Country))
	drawText(20, 180, fmt.Sprintf("Timezone: %s", metrics.Timezone))

	if control.Paused {
		Color3f(1.0, 0.2, 0.2)
		drawText(20, 210, "[MONITORING PAUSED]")
	}

	// Draw Graphs
	if len(cpuHistory) > 1 || len(ramHistory) > 1 {
		graphX := float32(width)/2 - 100
		if graphX < 250 {
			graphX = 250
		}
		graphY := float32(20)
		graphW := float32(width) - graphX - 20
		graphH := float32(120)

		// Grid
		LineWidth(1.0)
		Color3f(0.1, 0.3, 0.1)
		Begin(LINES)
		hLines := 4
		for i := 0; i <= hLines; i++ {
			y := graphY + float32(i)*(graphH/float32(hLines))
			Vertex3f(graphX, y, 0)
			Vertex3f(graphX+graphW, y, 0)
		}
		vLines := 15
		for i := 0; i <= vLines; i++ {
			x := graphX + float32(i)*(graphW/float32(vLines))
			Vertex3f(x, graphY, 0)
			Vertex3f(x, graphY+graphH, 0)
		}
		End()

		stepX := graphW / float32(150-1)

		// CPU Line
		if len(cpuHistory) > 1 {
			LineWidth(2.0)
			Color3f(0.0, 1.0, 1.0) // Cyan
			Begin(LINE_STRIP)
			startX := graphX + graphW - float32(len(cpuHistory)-1)*stepX
			for i, val := range cpuHistory {
				x := startX + float32(i)*stepX
				y := graphY + graphH - (float32(val)/100.0)*graphH
				Vertex3f(x, y, 0)
			}
			End()
		}

		// RAM Line
		if len(ramHistory) > 1 {
			LineWidth(2.0)
			Color3f(1.0, 0.0, 1.0) // Magenta
			Begin(LINE_STRIP)
			startX := graphX + graphW - float32(len(ramHistory)-1)*stepX
			for i, val := range ramHistory {
				x := startX + float32(i)*stepX
				y := graphY + graphH - (float32(val)/100.0)*graphH
				Vertex3f(x, y, 0)
			}
			End()
		}
		LineWidth(1.0)

		// Labels
		Color3f(0.0, 1.0, 1.0)
		drawText(int32(graphX+10), int32(graphY+20), "CPU")
		Color3f(1.0, 0.0, 1.0)
		drawText(int32(graphX+50), int32(graphY+20), "RAM")
	}

	MatrixMode(PROJECTION)
	PopMatrix()
	MatrixMode(MODELVIEW)
	PopMatrix()
}
