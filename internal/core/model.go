// Package core
package core

type MetricsResponse struct {
	CPU     CPUInfo    `json:"cpu"`
	Memory  MemoryInfo `json:"memory"`
	Disk    DiskInfo   `json:"disk"`
	Network NetInfo    `json:"network"`
	System  SystemInfo `json:"system"`
	GPU     GPUInfo    `json:"gpu"`
	Process ProcInfo   `json:"process"`
}

type CPUInfo struct {
	Usage       float64   `json:"usage"`
	PerCore     []float64 `json:"per_core"`
	Temperature float64   `json:"temperature"`
	Frequency   float64   `json:"frequency"`
	Watt        float64   `json:"watt"`
}

type MemoryInfo struct {
	Total     float64 `json:"total"`
	Used      float64 `json:"used"`
	Available float64 `json:"available"`
	SwapUsed  float64 `json:"swap_used"`
}

type DiskInfo struct {
	Total       float64 `json:"total"`
	Used        float64 `json:"used"`
	Free        float64 `json:"free"`
	Percent     float64 `json:"percent"`
	Temperature float64 `json:"temperature"`
}

type NetInfo struct {
	RxBytes uint64 `json:"rx_bytes"`
	TxBytes uint64 `json:"tx_bytes"`
}

type SystemInfo struct {
	Hostname string `json:"hostname"`
	OS       string `json:"os"`
	Kernel   string `json:"kernel"`
	Uptime   uint64 `json:"uptime"`
}

type GPUInfo struct {
	Usage    float64 `json:"usage"`
	Temp     float64 `json:"temp"`
	VRAMUsed float64 `json:"vram_used"`
	Watt     float64 `json:"watt"`
}

type ProcInfo struct {
	TopCPU ProcessInfo `json:"top_cpu"`
	TopMem ProcessInfo `json:"top_mem"`
}

type ProcessInfo struct {
	Name string  `json:"name"`
	CPU  float64 `json:"cpu"`
	Mem  float64 `json:"mem"`
}
