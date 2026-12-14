package models

// マシン構成情報
type System struct {
	System  SystemInfo        `json:"system"`
	CPU     CPUInfo           `json:"cpu"`
	Memory  Capacity          `json:"memory"`
	Swap    Capacity          `json:"swap"`
	Storage Capacity          `json:"storage"`
}

// システム情報
type SystemInfo struct {
	Hostname     string `json:"hostname"`
	OS           string `json:"os"`
	Kernel       string `json:"kernel"`
	Architecture string `json:"architecture"`
}

// CPU情報
type CPUInfo struct {
	Name         string  `json:"name"`
	Cores        int     `json:"cores"`
	Threads      int     `json:"threads"`
	MaxFrequency *uint64 `json:"max_frequency"`
}
