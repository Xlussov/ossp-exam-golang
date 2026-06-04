package app

import (
	"context"
	"fmt"
	"log"
	"path/filepath"

	"github.com/Xlussov/ossp-exam-golang/internal/config"
	"github.com/Xlussov/ossp-exam-golang/internal/models"
	"github.com/Xlussov/ossp-exam-golang/internal/slices/alarm"
	"github.com/Xlussov/ossp-exam-golang/internal/slices/license"
	"github.com/Xlussov/ossp-exam-golang/internal/slices/microphone"
	"github.com/Xlussov/ossp-exam-golang/internal/slices/monitoring"
	"github.com/Xlussov/ossp-exam-golang/internal/slices/network"
	"github.com/Xlussov/ossp-exam-golang/internal/slices/registry"
	"github.com/Xlussov/ossp-exam-golang/internal/slices/shortcut"
	"github.com/Xlussov/ossp-exam-golang/internal/slices/ui"
)

type App struct {
	UI         UISlice
	Monitoring MonitoringSlice
	Alarm      AlarmSlice
	Microphone MicrophoneSlice
	Network    NetworkSlice
	License    LicenseSlice
	Registry   RegistrySlice
	Shortcut   ShortcutSlice
}

func New() *App {
	cfg, err := config.Load(filepath.Join("config", "local.yaml"))
	if err != nil {
		log.Printf("Failed to load config, using defaults: %v", err)
		cfg = &config.Config{
			Alarm: config.AlarmConfig{
				CPUThreshold: 50.0,
				AudioPath:    filepath.Join("assets", "alarm.wav"),
			},
		}
	}

	return &App{
		UI:         ui.New(),
		Monitoring: monitoring.New(),
		Alarm:      alarm.New(cfg.Alarm.CPUThreshold, cfg.Alarm.AudioPath),
		Microphone: microphone.New(),
		Network:    network.New(),
		License:    license.New("LICENCE.txt"),
		Registry:   registry.New(),
		Shortcut:   shortcut.New(),
	}
}

func (a *App) Run(ctx context.Context) error {
	if a.UI == nil {
		return fmt.Errorf("ui slice is required")
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	if a.License != nil {
		if err := a.License.Check(ctx); err != nil {
			return err
		}
	}
	if a.Registry != nil {
		if err := a.Registry.Write(ctx); err != nil {
			return err
		}
	}
	if a.Shortcut != nil {
		if err := a.Shortcut.Create(ctx); err != nil {
			return err
		}
	}

	metricsIn := make(chan models.Metrics, 32)
	metricsUI := make(chan models.Metrics, 32)
	metricsAlarm := make(chan models.Metrics, 32)
	control := make(chan models.Control, 8)

	errCh := make(chan error, 8)

	go fanOut(ctx, metricsIn, metricsUI, metricsAlarm)

	if a.Monitoring != nil {
		go runSlice(ctx, errCh, func() error { return a.Monitoring.Run(ctx, control, metricsIn) })
	}
	if a.Microphone != nil {
		go runSlice(ctx, errCh, func() error { return a.Microphone.Run(ctx, metricsIn) })
	}
	if a.Network != nil {
		go runSlice(ctx, errCh, func() error { return a.Network.Run(ctx, metricsIn) })
	}
	if a.Alarm != nil {
		go runSlice(ctx, errCh, func() error { return a.Alarm.Run(ctx, metricsAlarm) })
	}

	go func() {
		select {
		case err := <-errCh:
			if err != nil {
				log.Printf("Background slice error: %v", err)
				cancel()
			}
		case <-ctx.Done():
		}
	}()

	uiErr := a.UI.Run(ctx, metricsUI, control)
	cancel()

	select {
	case err := <-errCh:
		if err != nil {
			return err
		}
	default:
	}

	return uiErr
}

func runSlice(ctx context.Context, errCh chan<- error, run func() error) {
	if err := run(); err != nil && ctx.Err() == nil {
		select {
		case errCh <- err:
		default:
		}
	}
}

func fanOut(ctx context.Context, in <-chan models.Metrics, outputs ...chan<- models.Metrics) {
	for {
		select {
		case <-ctx.Done():
			return
		case data := <-in:
			for _, out := range outputs {
				select {
				case out <- data:
				default:
				}
			}
		}
	}
}