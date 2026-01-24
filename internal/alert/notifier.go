// Package alert 告警通知模块 - 通知接口和管理器
package alert

import (
	"sync"

	"github.com/go-kratos/kratos/v2/log"
)

// Notifier 告警通道接口
type Notifier interface {
	Name() string
	Notify(event AlertEvent) error
}

// NotifierManager 多通道管理器
type NotifierManager struct {
	notifiers []Notifier
	log       *log.Helper
}

// NewNotifierManager 创建通知管理器
func NewNotifierManager(logger log.Logger, notifiers ...Notifier) *NotifierManager {
	return &NotifierManager{
		notifiers: notifiers,
		log:       log.NewHelper(logger),
	}
}

// NotifyAll 并发发送到所有通道
func (m *NotifierManager) NotifyAll(event AlertEvent) {
	var wg sync.WaitGroup
	for _, n := range m.notifiers {
		notifier := n
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := notifier.Notify(event); err != nil {
				m.log.Errorf("Notifier [%s] failed: %v", notifier.Name(), err)
			} else {
				m.log.Infof("Notifier [%s] sent alert for event %s", notifier.Name(), event.EventID)
			}
		}()
	}
	wg.Wait()
}
