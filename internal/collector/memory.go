package collector

import (
	"bufio"
	"os"
	"strconv"
	"strings"

	"go/monitor/internal/core"
)

func getMemoryInfo() core.MemoryInfo {
	file, err := os.Open("/proc/meminfo")
	if err != nil {
		return core.MemoryInfo{}
	}
	defer file.Close()

	var memTotal, memAvailable uint64
	var swapTotal, swapFree uint64

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 2 {
			continue
		}

		key := strings.TrimSuffix(fields[0], ":")
		valueKB, _ := strconv.ParseUint(fields[1], 10, 64)

		switch key {
		case "MemTotal":
			memTotal = valueKB * 1024
		case "MemAvailable":
			memAvailable = valueKB * 1024
		case "SwapTotal":
			swapTotal = valueKB * 1024
		case "SwapFree":
			swapFree = valueKB * 1024
		}
	}

	used := memTotal - memAvailable
	swapUsed := swapTotal - swapFree

	totalGB := float64(memTotal) / 1024 / 1024 / 1024
	availableGB := float64(memAvailable) / 1024 / 1024 / 1024
	usedGB := float64(used) / 1024 / 1024 / 1024
	swapUsedGB := float64(swapUsed) / 1024 / 1024 / 1024

	return core.MemoryInfo{
		Total:     totalGB,
		Available: availableGB,
		Used:      usedGB,
		SwapUsed:  swapUsedGB,
	}
}
