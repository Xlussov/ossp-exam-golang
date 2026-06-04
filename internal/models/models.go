package models

type Metrics struct {
	HasSystem    bool
	CPUPercent   float64
	RAMUsedBytes uint64
	RAMPercent   float64

	HasMic   bool
	MicLevel int

	HasNetwork bool
	ExternalIP string
	ISP        string
	Country    string
	Region     string
	Timezone   string
}

type Control struct {
	Paused    bool
	RotationX float32
	RotationY float32
}
