package models

// マシン構成情報
type System struct {
	System  SystemInfo        `json:"system"`
	CPU     CPUInfo           `json:"cpu"`
	Memory  Capacity          `json:"memory"`
	Swap    Capacity          `json:"swap"`
	Storage Capacity          `json:"storage"`
	Network []NetworkInfo     `json:"network"`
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

// ネットワーク情報
type NetworkInfo struct {
	Interface  string   `json:"interface"`
	MACAddress string   `json:"mac_address"`
	IPv4       []string `json:"ipv4"`
	IPv6       []string `json:"ipv6"`
}