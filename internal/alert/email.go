// Package alert 告警通知模块 - Email 通知器
package alert

import (
	"encoding/json"
	"fmt"
	"kratos-probe-controller/internal/conf"
	"net/smtp"
	"strings"

	"github.com/go-kratos/kratos/v2/log"
)

// EmailNotifier 邮件通知器
type EmailNotifier struct {
	smtpConfig *conf.Data_Alert_SMTP // 从配置文件读取的 SMTP 配置
	log        *log.Helper
}

// NewEmailNotifier 创建邮件通知器
func NewEmailNotifier(config *conf.Data, logger log.Logger) *EmailNotifier {
	return &EmailNotifier{
		smtpConfig: config.Alert.Smtp,
		log:        log.NewHelper(logger),
	}
}

func (e *EmailNotifier) Name() string {
	return "email"
}

func (e *EmailNotifier) Notify(event AlertEvent) error {
	// 检查 SMTP 配置
	if e.smtpConfig.Host == "" {
		e.log.Warn("SMTP not configured, skip email notification")
		return nil
	}

	// 从告警规则配置中解析收件人
	var config EmailRuleConfig
	if err := json.Unmarshal([]byte(event.ChannelConfig), &config); err != nil {
		return fmt.Errorf("parse email config failed: %w", err)
	}

	if len(config.To) == 0 {
		e.log.Warn("No email recipients, skip")
		return nil
	}

	subject := e.buildSubject(event)
	body := e.buildBody(event)

	// 构建邮件内容
	msg := e.buildMessage(config.To, subject, body)

	// SMTP 认证
	auth := smtp.PlainAuth(
		"",
		e.smtpConfig.Username,
		e.smtpConfig.Password,
		e.smtpConfig.Host,
	)

	addr := fmt.Sprintf("%s:%d", e.smtpConfig.Host, e.smtpConfig.Port)

	err := smtp.SendMail(addr, auth, e.smtpConfig.From, config.To, msg)
	if err != nil {
		return fmt.Errorf("send email failed: %w", err)
	}

	e.log.Infof("Email sent to %v", config.To)
	return nil
}

// buildSubject 构建邮件主题
func (e *EmailNotifier) buildSubject(event AlertEvent) string {
	var icon string
	switch event.EventType {
	case "probe.failed":
		icon = "🔴"
	case "probe.recovered":
		icon = "🟢"
	case "ssl.expiring":
		icon = "⚠️"
	case "latency.high":
		icon = "🟡"
	default:
		icon = "📢"
	}

	return fmt.Sprintf("%s [%s] %s - %s",
		icon,
		strings.ToUpper(event.EventType),
		event.Target.Name,
		event.Reason.Message,
	)
}

// buildBody 构建邮件正文
func (e *EmailNotifier) buildBody(event AlertEvent) string {
	return fmt.Sprintf(`
========================================
          告警通知 / Alert Notification
========================================

📌 目标信息
   名称: %s
   类型: %s
   地址: %s

📊 状态变化
   %s → %s

❌ 告警原因
   类型: %s
   信息: %s

📈 指标数据
   延迟: %d ms
   状态码: %d
   SSL剩余天数: %d

⏰ 时间: %s

----------------------------------------
此邮件由 Kratos Probe 监控系统自动发送
`,
		event.Target.Name,
		event.Target.Type,
		event.Target.Address,
		event.State.Previous,
		event.State.Current,
		event.Reason.ErrorType,
		event.Reason.Message,
		event.Metrics.LatencyMs,
		event.Metrics.StatusCode,
		event.Metrics.SslDays,
		event.Timestamp.Format("2006-01-02 15:04:05"),
	)
}

// buildMessage 构建完整邮件消息
func (e *EmailNotifier) buildMessage(to []string, subject, body string) []byte {
	headers := make(map[string]string)
	headers["From"] = e.smtpConfig.From
	headers["To"] = strings.Join(to, ",")
	headers["Subject"] = subject
	headers["MIME-Version"] = "1.0"
	headers["Content-Type"] = "text/plain; charset=UTF-8"

	var msg strings.Builder
	for k, v := range headers {
		msg.WriteString(fmt.Sprintf("%s: %s\r\n", k, v))
	}
	msg.WriteString("\r\n")
	msg.WriteString(body)

	return []byte(msg.String())
}
