// Package collector
package collector

import "go/monitor/internal/core"

type Collector struct{}

func NewCollector() *Collector {
	return &Collector{}
}

func (c *Collector) CollectAll() (*core.MetricsResponse, error) {
	return &core.MetricsResponse{
		CPU:     getCPUInfo(),
		GPU:     getGPUInfo(),
		Memory:  getMemoryInfo(),
		Disk:    getDiskInfo(),
		Network: getNetInfo(),
		System:  getSystemInfo(),
		Process: getProcInfo(),
	}, nil
}
