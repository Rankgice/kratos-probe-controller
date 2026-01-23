// Package biz 领域层 - 任务领域实体定义
package biz

import "time"

// Task 探测任务领域实体
type Task struct {
	ID           int64
	Name         string
	Url          string
	Method       string
	Headers      map[string]string
	Body         string
	KeywordCheck string
	CronSpec     string
	TimeoutSec   int
	Status       int // 1: Enabled, 0: Disabled
}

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

// AlertRule 告警规则领域实体
type AlertRule struct {
	ID            int64
	TaskId        int64
	ConditionType string // failure_rate, latency_avg, ssl_expiry
	Threshold     float64
	ChannelType   string // webhook, email
	ChannelConfig string // JSON
	IsEnabled     int
}
