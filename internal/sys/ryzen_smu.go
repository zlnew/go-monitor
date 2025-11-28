package sys

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"time"
)

type RyzenSMU struct {
	CPUModel       string         `json:"cpu_model"`
	Codename       string         `json:"codename"`
	PackageMetrics PackageMetrics `json:"package_metrics"`
	Cores          []Core         `json:"cores"`
}

type PackageMetrics struct {
	PeakCoreFrequency  float64 `json:"peak_core_frequency"`
	PeakTemperature    float64 `json:"peak_temperature"`
	PackagePower       float64 `json:"package_power"`
	PeakCoreVoltage    float64 `json:"peak_core_voltage"`
	AverageCoreVoltage float64 `json:"average_core_voltage"`
}

type Core struct {
	ID          int     `json:"id"`
	Frequency   float64 `json:"frequency"`
	Power       float64 `json:"power"`
	Voltage     float64 `json:"voltage"`
	Temperature float64 `json:"temperature"`
	Sleeping    bool    `json:"sleeping"`
}

func ReadRyzenSMU() (RyzenSMU, error) {
	var info RyzenSMU

	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	cmd := exec.CommandContext(ctx, "/usr/local/bin/ryzen_smu", "-f -j")
	out, err := cmd.Output()
	if err != nil {
		return info, fmt.Errorf("ryzen_smu: failed to execure: %w", err)
	}

	if err := json.Unmarshal(out, &info); err != nil {
		return info, fmt.Errorf("ryzen_smu: failed to parse json: %w", err)
	}

	return info, nil
}
