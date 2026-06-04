package alarm

import (
	"context"
	"fmt"
	"time"
	"unsafe"

	"github.com/Xlussov/ossp-exam-golang/internal/models"
	"golang.org/x/sys/windows"
)

const (
	SND_ASYNC     = 0x0001
	SND_NODEFAULT = 0x0002
	SND_FILENAME  = 0x00020000
)

type Alarm struct {
	Threshold float64
	Cooldown  time.Duration
	SoundPath string
}

func New(threshold float64, soundPath string) *Alarm {
	return &Alarm{
		Threshold: threshold,
		Cooldown:  5 * time.Second,
		SoundPath: soundPath,
	}
}

func (a *Alarm) Run(ctx context.Context, metrics <-chan models.Metrics) error {
	if a.SoundPath == "" {
		return fmt.Errorf("sound path is required")
	}

	lastPlayed := time.Time{}
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case data := <-metrics:
			if data.CPUPercent < a.Threshold {
				continue
			}
			if !lastPlayed.IsZero() && time.Since(lastPlayed) < a.Cooldown {
				continue
			}
			if err := playSound(a.SoundPath); err != nil {
				return err
			}
			lastPlayed = time.Now()
		}
	}
}

var (
	winmm         = windows.NewLazySystemDLL("winmm.dll")
	procPlaySound = winmm.NewProc("PlaySoundW")
)

func playSound(path string) error {
	ptr, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return fmt.Errorf("sound path: %w", err)
	}
	ret, _, callErr := procPlaySound.Call(
		uintptr(unsafe.Pointer(ptr)),
		0,
		uintptr(SND_FILENAME|SND_ASYNC|SND_NODEFAULT),
	)
	if ret == 0 {
		return fmt.Errorf("PlaySoundW: %w", callErr)
	}
	return nil
}
