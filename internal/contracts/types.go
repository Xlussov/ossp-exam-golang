package contracts

type Metrics struct {
	CPUPercent   float64
	RAMUsedBytes uint64
	MicLevel     int
	ExternalIP   string
	ISP          string
}

type Control struct {
	Paused    bool
	RotationX float32
	RotationY float32
}
