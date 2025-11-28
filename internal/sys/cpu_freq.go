// Package sys
package sys

import (
	"os"
	"strconv"
	"strings"
)

func ReadCPUFreq() float64 {
	data, err := os.ReadFile("/sys/devices/system/cpu/cpu0/cpufreq/scaling_cur_freq")
	if err != nil {
		return 0
	}

	val, _ := strconv.ParseFloat(strings.TrimSpace(string(data)), 64)

	return val / 1000.0
}
