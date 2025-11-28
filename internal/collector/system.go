package collector

import (
	"bufio"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"go/monitor/internal/core"
)

func getHostname() string {
	name, err := os.Hostname()
	if err != nil {
		return "unknown"
	}
	return name
}

func getKernelVersion() string {
	out, err := exec.Command("uname", "-r").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func getOSName() string {
	f, err := os.Open("/etc/os-release")
	if err != nil {
		return ""
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "PRETTY_NAME=") {
			return strings.Trim(strings.SplitN(line, "=", 2)[1], `"`)
		}
	}

	return ""
}

func getUptime() uint64 {
	b, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return 0
	}

	fields := strings.Fields(string(b))
	secs, _ := strconv.ParseFloat(fields[0], 64)
	return uint64(secs)
}

func getSystemInfo() core.SystemInfo {
	return core.SystemInfo{
		Hostname: getHostname(),
		OS:       getOSName(),
		Kernel:   getKernelVersion(),
		Uptime:   getUptime(),
	}
}
