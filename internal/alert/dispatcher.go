// Package alert 告警通知模块 - 事件分发器
package alert

import (
	"github.com/go-kratos/kratos/v2/log"
	"kratos-probe-controller/internal/conf"
)

// Dispatcher 告警事件分发器（异步，不阻塞主流程）
type Dispatcher struct {
	queue   chan AlertEvent
	manager *NotifierManager
	log     *log.Helper
}

// NewDispatcher 创建分发器
func NewDispatcher(config *conf.Data, manager *NotifierManager, logger log.Logger) *Dispatcher {
	d := &Dispatcher{
		queue:   make(chan AlertEvent, config.Alert.QueueSize),
		manager: manager,
		log:     log.NewHelper(logger),
	}
	// 启动消费者
	go d.run()
	return d
}

// Dispatch 分发告警事件（非阻塞）
func (d *Dispatcher) Dispatch(event AlertEvent) {
	select {
	case d.queue <- event:
		d.log.Debugf("Alert event dispatched: %s, channel: %s", event.EventID, event.ChannelType)
	default:
		d.log.Warnf("Alert queue full, dropping event: %s", event.EventID)
	}
}

// run 消费队列并发送通知
func (d *Dispatcher) run() {
	for event := range d.queue {
		d.manager.Notify(event)
	}
}

// Close 关闭分发器
func (d *Dispatcher) Close() {
	close(d.queue)
}
