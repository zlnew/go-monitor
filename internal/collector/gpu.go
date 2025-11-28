package collector

import (
	"go/monitor/internal/core"
	"go/monitor/internal/sys"
)

func getGPUInfo() core.GPUInfo {
	usage := sys.ReadGPUUsage()
	temp := sys.ReadHwmonTemp([]string{"amdgpu"})
	vramUsed := sys.ReadGPUVRAMUsed()
	watt := sys.ReadHwmonPower([]string{"amdgpu"})

	return core.GPUInfo{
		Usage:    usage,
		Temp:     temp,
		VRAMUsed: vramUsed,
		Watt:     watt,
	}
}
