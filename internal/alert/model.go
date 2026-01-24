// Package alert 告警通知模块 - 核心数据结构
package alert

import "time"

// AlertEvent 告警事件
type AlertEvent struct {
	EventID   string     `json:"event_id"`
	EventType string     `json:"event_type"` // probe.failed, probe.recovered, ssl.expiring, latency.high
	Timestamp time.Time  `json:"timestamp"`
	Target    TargetInfo `json:"target"`
	State     StateInfo  `json:"state"`
	Reason    ReasonInfo `json:"reason"`
	Metrics   Metrics    `json:"metrics"`

	// 通知配置（从告警规则读取）
	ChannelType   string `json:"-"` // webhook, email
	ChannelConfig string `json:"-"` // JSON 配置
}

// TargetInfo 目标信息
type TargetInfo struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Type    string `json:"type"`    // http, tcp, ping
	Address string `json:"address"` // URL or host:port
}

// StateInfo 状态信息
type StateInfo struct {
	Previous string `json:"previous"` // up, down
	Current  string `json:"current"`
}

// ReasonInfo 原因信息
type ReasonInfo struct {
	ErrorType string `json:"error_type"`
	Message   string `json:"message"`
}

// Metrics 指标信息
type Metrics struct {
	LatencyMs  int64 `json:"latency_ms"`
	StatusCode int32 `json:"status_code"`
	SslDays    int32 `json:"ssl_days"`
}

// WebhookRuleConfig Webhook 告警规则配置（存储在 ChannelConfig 中）
type WebhookRuleConfig struct {
	URL    string `json:"url"`
	Secret string `json:"secret"`
}

// EmailRuleConfig Email 告警规则配置（存储在 ChannelConfig 中）
type EmailRuleConfig struct {
	To []string `json:"to"` // 收件人列表
}

// SMTPConfig SMTP 发送配置（从配置文件读取）
type SMTPConfig struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string // 发件人
}
