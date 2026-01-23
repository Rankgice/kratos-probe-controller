// Package probe_history 探测历史领域 - Entity
package probe_history

import "time"

// ProbeResult 探测结果领域实体
type ProbeResult struct {
	TaskId       int64
	StatusCode   int32
	LatencyMs    int64
	ErrorMsg     string
	TraceDetails string // JSON string
	SslDays      int32
	CreatedAt    time.Time
}
