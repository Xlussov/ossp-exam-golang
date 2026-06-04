package ui

import (
	"context"
	"runtime"
	"time"

	"github.com/Xlussov/ossp-exam-golang/internal/models"
	"github.com/Xlussov/ossp-exam-golang/internal/slices/ui/input"
	"github.com/Xlussov/ossp-exam-golang/internal/slices/ui/opengl"
	"github.com/Xlussov/ossp-exam-golang/internal/slices/ui/win32"
)

type UI struct {
	Title  string
	Width  int32
	Height int32
}

func New() *UI {
	return &UI{
		Title:  "Hlusov Dashboard",
		Width:  1024,
		Height: 768,
	}
}

func (u *UI) Run(ctx context.Context, metrics <-chan models.Metrics, control chan<- models.Control) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	window, err := win32.CreateWindow(u.Title, u.Width, u.Height)
	if err != nil {
		return err
	}
	defer window.Close()

	inputState := input.NewState()
	window.OnMouseDown = inputState.OnMouseDown
	window.OnMouseUp = func(x, y int32) { inputState.OnMouseUp() }
	window.OnMouseMove = inputState.OnMouseMove
	window.OnKeyDown = inputState.OnKeyDown

	if err := win32.SetupPixelFormat(window.HDC); err != nil {
		return err
	}

	glContext, err := win32.CreateContext(window.HDC)
	if err != nil {
		return err
	}
	defer func() { _ = win32.DeleteContext(glContext) }()

	if err := win32.MakeCurrent(window.HDC, glContext); err != nil {
		return err
	}

	renderer, err := opengl.NewRenderer(window.HDC)
	if err != nil {
		return err
	}

	lastMetrics := models.Metrics{}
	cpuHistory := make([]float64, 0, 150)
	ramHistory := make([]float64, 0, 150)
	for window.PumpMessages() {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		for {
			select {
			case m := <-metrics:
				if m.HasNetwork {
					lastMetrics.ExternalIP = m.ExternalIP
					lastMetrics.ISP = m.ISP
					lastMetrics.Country = m.Country
					lastMetrics.Region = m.Region
					lastMetrics.Timezone = m.Timezone
				}
				if m.HasSystem {
					lastMetrics.CPUPercent = m.CPUPercent
					lastMetrics.RAMUsedBytes = m.RAMUsedBytes
					lastMetrics.RAMPercent = m.RAMPercent

					cpuHistory = append(cpuHistory, m.CPUPercent)
					if len(cpuHistory) > 150 {
						cpuHistory = cpuHistory[1:]
					}

					ramHistory = append(ramHistory, m.RAMPercent)
					if len(ramHistory) > 150 {
						ramHistory = ramHistory[1:]
					}
				}
				if m.HasMic {
					lastMetrics.MicLevel = m.MicLevel
				}
			default:
				goto render
			}
		}

	render:
		currentControl := inputState.Control()
		if updated, changed := inputState.ConsumeChanged(); changed {
			select {
			case control <- updated:
			default:
			}
		}
		renderer.Render(window.Width, window.Height, lastMetrics, currentControl, cpuHistory, ramHistory)
		_ = win32.SwapBuffers(window.HDC)
		time.Sleep(16 * time.Millisecond)
	}

	return nil
}
