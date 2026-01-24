// Package alert 告警通知模块 - 通知接口和管理器
package alert

import (
	"github.com/go-kratos/kratos/v2/log"
)

// Notifier 告警通道接口
type Notifier interface {
	Name() string
	Notify(event AlertEvent) error
}

// NotifierManager 多通道管理器
type NotifierManager struct {
	webhookNotifier *WebhookNotifier
	emailNotifier   *EmailNotifier
	log             *log.Helper
}

// NewNotifierManager 创建通知管理器
func NewNotifierManager(webhookNotifier *WebhookNotifier, emailNotifier *EmailNotifier, logger log.Logger) *NotifierManager {
	return &NotifierManager{
		webhookNotifier: webhookNotifier,
		emailNotifier:   emailNotifier,
		log:             log.NewHelper(logger),
	}
}

// Notify 根据事件的 ChannelType 发送通知
func (m *NotifierManager) Notify(event AlertEvent) {
	var notifier Notifier

	switch event.ChannelType {
	case "webhook":
		notifier = m.webhookNotifier
	case "email":
		notifier = m.emailNotifier
	default:
		m.log.Warnf("Unknown channel type: %s", event.ChannelType)
		return
	}

	if err := notifier.Notify(event); err != nil {
		m.log.Errorf("Notifier [%s] failed: %v", notifier.Name(), err)
	} else {
		m.log.Infof("Notifier [%s] sent alert for event %s", notifier.Name(), event.EventID)
	}
}
