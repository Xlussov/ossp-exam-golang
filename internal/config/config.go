package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Alarm AlarmConfig `yaml:"alarm"`
}

type AlarmConfig struct {
	CPUThreshold float64 `yaml:"cpu_threshold"`
	AudioPath    string  `yaml:"audio_path"`
}

func Load(path string) (*Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var c Config
	if err := yaml.Unmarshal(b, &c); err != nil {
		return nil, err
	}
	return &c, nil
}
