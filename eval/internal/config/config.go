// Package config loads eval field gates and mode thresholds.
package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Thresholds struct {
	Modes  map[string]ModeThreshold `yaml:"modes"`
	Fields map[string]FieldGate     `yaml:"fields"`
}

type ModeThreshold struct {
	ExactRate           float64 `yaml:"exact_rate"`
	FuzzyThreshold      float64 `yaml:"fuzzy_threshold"`
	ListF1              float64 `yaml:"list_f1"`
	MetadataMatch       float64 `yaml:"metadata_match"`
	TimeToleranceMinute float64 `yaml:"time_tolerance_minutes"`
}

type FieldGate struct {
	Match  float64 `yaml:"match"`
	Metric string  `yaml:"metric"`
}

func LoadThresholds(path string) (*Thresholds, error) {
	var t Thresholds
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if err := yaml.Unmarshal(data, &t); err != nil {
		return nil, err
	}
	return &t, nil
}
