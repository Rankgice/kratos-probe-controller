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

// WebhookConfig Webhook 配置
type WebhookConfig struct {
	URL    string `json:"url"`
	Secret string `json:"secret"`
}

// EmailConfig 邮件配置
type EmailConfig struct {
	SMTPHost string   `json:"smtp_host"`
	SMTPPort int      `json:"smtp_port"`
	Username string   `json:"username"`
	Password string   `json:"password"`
	From     string   `json:"from"`
	To       []string `json:"to"`
}
