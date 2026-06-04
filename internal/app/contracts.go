package app

import (
	"context"

	"github.com/Xlussov/ossp-exam-golang/internal/models"
)

type UISlice interface {
	Run(ctx context.Context, metrics <-chan models.Metrics, control chan<- models.Control) error
}

type MonitoringSlice interface {
	Run(ctx context.Context, control <-chan models.Control, metrics chan<- models.Metrics) error
}

type AlarmSlice interface {
	Run(ctx context.Context, metrics <-chan models.Metrics) error
}

type MicrophoneSlice interface {
	Run(ctx context.Context, metrics chan<- models.Metrics) error
}

type NetworkSlice interface {
	Run(ctx context.Context, metrics chan<- models.Metrics) error
}

type LicenseSlice interface {
	Check(ctx context.Context) error
}

type RegistrySlice interface {
	Write(ctx context.Context) error
}

type ShortcutSlice interface {
	Create(ctx context.Context) error
}
