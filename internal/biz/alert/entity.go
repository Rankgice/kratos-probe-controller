// Package alert 告警领域 - Entity
package alert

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
