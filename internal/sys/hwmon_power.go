package sys

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	utils "go/monitor/internal"
)

func ReadHwmonPower(targets []string) float64 {
	hwmons, _ := filepath.Glob("/sys/class/hwmon/hwmon*")

	for _, h := range hwmons {
		nameBytes, _ := os.ReadFile(filepath.Join(h, "name"))
		name := strings.ToLower(strings.TrimSpace(string(nameBytes)))

		if !utils.ContainsAny(name, targets) {
			continue
		}

		avgs, _ := filepath.Glob(filepath.Join(h, "power*_average"))
		for _, avg := range avgs {
			if w, err := readMicroW(avg); err == nil {
				return w
			}
		}

		// fallback
		inputs, _ := filepath.Glob(filepath.Join(h, "power*_input"))
		for _, in := range inputs {
			if w, err := readMicroW(in); err == nil {
				return w
			}
		}
	}

	return 0
}

func readMicroW(path string) (float64, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}

	microW, err := strconv.ParseFloat(strings.TrimSpace(string(b)), 64)
	if err != nil {
		return 0, err
	}

	return microW / 1_000_000, nil
}
