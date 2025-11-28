package collector

import (
	"bufio"
	"os"
	"sort"
	"strconv"
	"strings"

	"go/monitor/internal/core"
	"go/monitor/internal/sys"
)

//
// -----------------------------------------------------------------------------
// Total CPU Usage
// -----------------------------------------------------------------------------

type cpuTimes struct {
	user, nice, system, idle, iowait, irq, softirq, steal uint64
}

var lastCPUTimes *cpuTimes

func getCPUUsage() float64 {
	cur, err := readCPUTimes()
	if err != nil {
		return 0
	}

	if lastCPUTimes == nil {
		lastCPUTimes = cur
		return 0
	}

	prev := lastCPUTimes

	prevTotal := getCPUTotal(prev)
	curTotal := getCPUTotal(cur)

	if curTotal <= prevTotal {
		lastCPUTimes = cur
		return 0
	}

	deltaTotal := float64(curTotal - prevTotal)

	prevIdle := prev.idle + prev.iowait
	curIdle := cur.idle + cur.iowait

	deltaIdle := float64(curIdle - prevIdle)
	if deltaIdle < 0 {
		deltaIdle = 0
	}

	usage := (1 - deltaIdle/deltaTotal) * 100

	lastCPUTimes = cur
	return usage
}

func readCPUTimes() (*cpuTimes, error) {
	f, err := os.Open("/proc/stat")
	if err != nil {
		return nil, err
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	if !sc.Scan() {
		return nil, err
	}

	fields := strings.Fields(sc.Text())
	if len(fields) < 9 {
		return nil, err
	}

	vals := make([]uint64, 8)
	for i, f := range fields[1:9] {
		v, err := strconv.ParseUint(f, 10, 64)
		if err != nil {
			return nil, err
		}
		vals[i] = v
	}

	return &cpuTimes{
		user:    vals[0],
		nice:    vals[1],
		system:  vals[2],
		idle:    vals[3],
		iowait:  vals[4],
		irq:     vals[5],
		softirq: vals[6],
		steal:   vals[7],
	}, nil
}

func getCPUTotal(t *cpuTimes) uint64 {
	return t.user + t.nice + t.system +
		t.idle + t.iowait + t.irq + t.softirq + t.steal
}

//
// -----------------------------------------------------------------------------
// Per-Core CPU Usage
// -----------------------------------------------------------------------------

type coreTimes struct {
	user, nice, system, idle, iowait, irq, softirq, steal uint64
}

var lastCoreTimes = map[int]coreTimes{}

func getPerCoreUsage() []float64 {
	f, err := os.Open("/proc/stat")
	if err != nil {
		return nil
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	usages := map[int]float64{}

	for sc.Scan() {
		line := sc.Text()

		if !strings.HasPrefix(line, "cpu") {
			continue
		}
		if line == "cpu" || strings.HasPrefix(line, "cpu ") {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 9 {
			continue
		}

		coreStr := strings.TrimPrefix(fields[0], "cpu")
		coreID, err := strconv.Atoi(coreStr)
		if err != nil {
			continue
		}

		vals := parseCPUFields(fields[1:])
		if len(vals) < 8 {
			continue
		}

		cur := coreTimes{
			user:    vals[0],
			nice:    vals[1],
			system:  vals[2],
			idle:    vals[3],
			iowait:  vals[4],
			irq:     vals[5],
			softirq: vals[6],
			steal:   vals[7],
		}

		prev, exists := lastCoreTimes[coreID]
		if !exists {
			lastCoreTimes[coreID] = cur
			usages[coreID] = 0
			continue
		}

		usages[coreID] = computeCoreDelta(prev, cur)
		lastCoreTimes[coreID] = cur
	}

	var keys []int
	for k := range usages {
		keys = append(keys, k)
	}
	sort.Ints(keys)

	out := make([]float64, len(keys))
	for i, k := range keys {
		out[i] = usages[k]
	}

	return out
}

func parseCPUFields(f []string) []uint64 {
	vals := make([]uint64, 0, len(f))
	for i := 0; i < len(f); i++ {
		v, err := strconv.ParseUint(f[i], 10, 64)
		if err != nil {
			return nil
		}
		vals = append(vals, v)
	}
	return vals
}

func computeCoreDelta(prev, cur coreTimes) float64 {
	prevIdle := prev.idle + prev.iowait
	curIdle := cur.idle + cur.iowait

	prevTotal := prev.user + prev.nice + prev.system +
		prev.idle + prev.iowait + prev.irq + prev.softirq + prev.steal

	curTotal := cur.user + cur.nice + cur.system +
		cur.idle + cur.iowait + cur.irq + cur.softirq + cur.steal

	deltaTotal := float64(curTotal - prevTotal)
	if deltaTotal <= 0 {
		return 0
	}

	deltaIdle := float64(curIdle - prevIdle)
	if deltaIdle < 0 {
		deltaIdle = 0
	}

	return (1 - deltaIdle/deltaTotal) * 100
}

//
// -----------------------------------------------------------------------------
// CPU Basic Info
// -----------------------------------------------------------------------------

func getCPUFreq() float64 {
	return sys.ReadCPUFreq()
}

func getCPUTemp() float64 {
	return sys.ReadHwmonTemp([]string{"cpu", "k10temp", "coretemp", "zenpower"})
}

func getCPUWatt() float64 {
	if w := sys.ReadIntelRAPL(); w > 0 {
		return w
	}
	if w := sys.ReadHwmonPower([]string{"cpu", "package", "zenpower"}); w > 0 {
		return w
	}
	return 0
}

//
// -----------------------------------------------------------------------------
// Final CPU Aggregator
// -----------------------------------------------------------------------------

func getCPUInfo() core.CPUInfo {
	info := core.CPUInfo{
		Usage:       getCPUUsage(),
		PerCore:     getPerCoreUsage(),
		Frequency:   getCPUFreq(),
		Temperature: getCPUTemp(),
		Watt:        getCPUWatt(),
	}

	if smu, err := sys.ReadRyzenSMU(); err == nil {
		info.Frequency = smu.PackageMetrics.PeakCoreFrequency
		info.Temperature = smu.PackageMetrics.PeakTemperature
		info.Watt = smu.PackageMetrics.PackagePower
	}

	return info
}
