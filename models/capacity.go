package models

// 容量情報（静的）
// total: 総容量
type Capacity struct {
	Total uint64 `json:"total"`
}

// 容量情報（動的）
// used: 使用済み容量
// total: 総容量
type CapacityStatus struct {
	Capacity
	Used uint64 `json:"used"`
}