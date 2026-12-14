package models

// マシン稼働情報
type Status struct {
	System  SystemStatus  `json:"system"`
	CPU     CPUStatus     `json:"cpu"`
	Memory  CapacityStatus `json:"memory"`
	Swap    CapacityStatus `json:"swap"`
	Storage CapacityStatus `json:"storage"`
	Network NetworkStatus  `json:"network"`
}

// システム稼働情報
type SystemStatus struct {
	Uptime uint64 `json:"uptime"`
}

// CPU稼働情報
type CPUStatus struct {
	Usage       float64  `json:"usage"`
	Temperature *float64 `json:"temperature"`
}

// ネットワーク稼働情報
type NetworkStatus struct {
	RxRate uint64 `json:"rx_rate"`
	TxRate uint64 `json:"tx_rate"`
}