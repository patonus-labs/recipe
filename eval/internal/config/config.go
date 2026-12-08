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

type Fields struct {
	Fields map[string]FieldConfig `yaml:"fields"`
}

type FieldConfig struct {
	Kind string `yaml:"kind"`
	Core bool   `yaml:"core"`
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

func LoadFields(path string) (*Fields, error) {
	var f Fields
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if err := yaml.Unmarshal(data, &f); err != nil {
		return nil, err
	}
	return &f, nil
}
