package collector

import (
	"bufio"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"go/monitor/internal/core"
)

type procCPU struct {
	utime uint64
	stime uint64
}

var (
	lastCPUStat = map[int]procCPU{}
	lastCPUTime = time.Now()
	lastSysCPU  = getSystemCPU()
)

// --------------------------------------------------------
// SAFE PARSER: /proc/[pid]/stat
// --------------------------------------------------------
func parseProcStat(stat string) ([]string, error) {
	// stat format: pid (comm with spaces) rest...
	// Find last ")" that ends process name
	start := strings.Index(stat, "(")
	end := strings.LastIndex(stat, ")")
	if start < 0 || end < 0 || end < start {
		return nil, errors.New("invalid stat format")
	}

	// fields AFTER process name
	rest := strings.Fields(stat[end+2:])
	return rest, nil
}

// --------------------------------------------------------
// Read total system CPU jiffies (for relative scaling)
// --------------------------------------------------------
func getSystemCPU() uint64 {
	f, err := os.Open("/proc/stat")
	if err != nil {
		return 0
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	if !sc.Scan() {
		return 0
	}
	fields := strings.Fields(sc.Text())
	var total uint64
	for _, f := range fields[1:] {
		v, _ := strconv.ParseUint(f, 10, 64)
		total += v
	}
	return total
}

// --------------------------------------------------------
// MAIN PROCESS SCAN
// --------------------------------------------------------
func getTopProcesses() (topCPUName string, topCPU float64, topMemName string, topMem float64) {
	procDirs, _ := filepath.Glob("/proc/[0-9]*")

	now := time.Now()
	deltaTime := now.Sub(lastCPUTime).Seconds()
	if deltaTime <= 0 {
		deltaTime = 1
	}
	lastCPUTime = now

	prevSys := lastSysCPU
	curSys := getSystemCPU()
	lastSysCPU = curSys

	deltaSys := float64(curSys - prevSys)
	if deltaSys <= 0 {
		deltaSys = 1 // safety
	}

	maxCPU := -1.0
	var maxMem uint64 = 0

	// Temp map for cleaning stale PIDs
	activePIDs := map[int]bool{}

	for _, procPath := range procDirs {
		pidStr := filepath.Base(procPath)
		pid, _ := strconv.Atoi(pidStr)
		activePIDs[pid] = true

		// NAME -----------------------
		commBytes, err := os.ReadFile(filepath.Join(procPath, "comm"))
		if err != nil {
			continue
		}
		name := strings.TrimSpace(string(commBytes))

		// CPU ------------------------
		statBytes, err := os.ReadFile(filepath.Join(procPath, "stat"))
		if err != nil {
			continue
		}

		rest, err := parseProcStat(string(statBytes))
		if err != nil || len(rest) < 15 {
			continue
		}

		utime, _ := strconv.ParseUint(rest[13], 10, 64)
		stime, _ := strconv.ParseUint(rest[14], 10, 64)

		cur := procCPU{utime: utime, stime: stime}
		prev, exists := lastCPUStat[pid]

		lastCPUStat[pid] = cur

		var cpuUsage float64
		if exists {
			deltaProc := float64((cur.utime + cur.stime) - (prev.utime + prev.stime))
			if deltaProc < 0 {
				deltaProc = 0
			}

			// REAL CPU %
			cpuUsage = (deltaProc / deltaSys) * 100
		}

		if cpuUsage > maxCPU {
			maxCPU = cpuUsage
			topCPUName = name
			topCPU = cpuUsage
		}

		// MEMORY ----------------------
		statusBytes, err := os.ReadFile(filepath.Join(procPath, "status"))
		if err != nil {
			continue
		}

		var rssKB uint64
		sc := bufio.NewScanner(strings.NewReader(string(statusBytes)))
		for sc.Scan() {
			line := sc.Text()
			if strings.HasPrefix(line, "VmRSS:") {
				parts := strings.Fields(line)
				rssKB, _ = strconv.ParseUint(parts[1], 10, 64)
				break
			}
		}

		rssBytes := rssKB * 1024
		if rssBytes > maxMem {
			maxMem = rssBytes
			topMemName = name
			topMem = float64(rssBytes) / (1024 * 1024) // MB
		}
	}

	// CLEANUP STALE PIDS
	for pid := range lastCPUStat {
		if !activePIDs[pid] {
			delete(lastCPUStat, pid)
		}
	}

	return
}

// --------------------------------------------------------
// STRUCT WRAPPER
// --------------------------------------------------------
func getProcInfo() core.ProcInfo {
	cpuName, cpuPerc, memName, memMB := getTopProcesses()

	return core.ProcInfo{
		TopCPU: core.ProcessInfo{
			Name: cpuName,
			CPU:  cpuPerc,
		},
		TopMem: core.ProcessInfo{
			Name: memName,
			Mem:  memMB,
		},
	}
}
