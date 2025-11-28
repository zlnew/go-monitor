package sys

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	utils "go/monitor/internal"
)

func ReadHwmonTemp(targets []string) float64 {
	paths, err := filepath.Glob("/sys/class/hwmon/hwmon*/temp*_input")
	if err != nil || len(paths) == 0 {
		return 0
	}

	for _, sensorPath := range paths {
		dir := filepath.Dir(sensorPath)
		namePath := filepath.Join(dir, "name")

		nameBytes, err := os.ReadFile(namePath)
		if err != nil {
			continue
		}
		name := strings.TrimSpace(string(nameBytes))

		if !utils.ContainsAny(name, targets) {
			continue
		}

		b, err := os.ReadFile(sensorPath)
		if err != nil {
			continue
		}

		v, err := strconv.ParseFloat(strings.TrimSpace(string(b)), 64)
		if err != nil {
			continue
		}

		return v / 1000.0
	}

	return 0
}
