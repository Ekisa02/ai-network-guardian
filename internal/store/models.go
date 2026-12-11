package store

import "time"

// Flow represents an observed network flow/event
type Flow struct {
	ID        uint `gorm:"primarykey"`
	SrcIP     string
	DstIP     string
	SrcPort   int
	DstPort   int
	Proto     string
	Bytes     int64
	Packets   int64
	CreatedAt time.Time
}

// Alert represents a triggered security alert
type Alert struct {
	ID        uint `gorm:"primarykey"`
	FlowID    uint
	Score     float64
	Severity  string
	Message   string
	CreatedAt time.Time
}

// Policy for alerting or handling anomalies
type Policy struct {
	ID        uint `gorm:"primarykey"`
	Name      string `gorm:"uniqueIndex"`
	Threshold float64
	Action    string
	CreatedAt time.Time
}
