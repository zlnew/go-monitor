package collector

import (
	"syscall"

	"go/monitor/internal/core"
	"go/monitor/internal/sys"
)

func getDiskInfo() core.DiskInfo {
	var stat syscall.Statfs_t

	if err := syscall.Statfs("/srv", &stat); err != nil {
		return core.DiskInfo{}
	}

	bsize := uint64(stat.Bsize)

	totalBytes := float64(stat.Blocks * bsize)
	freeBytes := float64(stat.Bavail * bsize)
	usedBytes := totalBytes - freeBytes

	totalGB := totalBytes / 1024 / 1024 / 1024
	freeGB := freeBytes / 1024 / 1024 / 1024
	usedGB := usedBytes / 1024 / 1024 / 1024

	var percent float64
	if totalGB > 0 {
		percent = (usedGB / totalGB) * 100
	}

	temp := sys.ReadHwmonTemp([]string{"nvme"})

	return core.DiskInfo{
		Total:       totalGB,
		Free:        freeGB,
		Used:        usedGB,
		Percent:     percent,
		Temperature: temp,
	}
}
