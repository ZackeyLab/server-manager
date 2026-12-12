package models

// システム情報
type System struct {
    Hostname     string  `json:"hostname"`
    OS           string  `json:"os"`
    Architecture string  `json:"architecture"`
    Uptime       uint64  `json:"uptime"`
    CPU          CPU     `json:"cpu"`
    Memory       Memory  `json:"memory"`
    Storage      Storage `json:"storage"`
}

// CPU情報
type CPU struct {
    Name        string   `json:"name"`
    Cores       int      `json:"cores"`
    Usage       float64  `json:"usage"`
    Temperature *float64 `json:"temperature"`
}

// メモリ情報
type Memory struct {
    Total uint64  `json:"total"`
    Used  uint64  `json:"used"`
    Usage float64 `json:"usage"`
}

// ストレージ情報
type Storage struct {
    Total uint64  `json:"total"`
    Used  uint64  `json:"used"`
    Usage float64 `json:"usage"`
}