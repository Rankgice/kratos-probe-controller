// Package alert 告警领域 - Domain (UseCase)
package alert

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"kratos-probe-controller/internal/biz/probe_history"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/uuid"

	alertNotify "kratos-probe-controller/internal/alert"
)

// AlertUsecase 告警领域业务逻辑
type AlertUsecase struct {
	repo       AlertRepo
	dispatcher *alertNotify.Dispatcher
	log        *log.Helper
}

// NewAlertUsecase 创建告警 UseCase
func NewAlertUsecase(repo AlertRepo, dispatcher *alertNotify.Dispatcher, logger log.Logger) *AlertUsecase {
	return &AlertUsecase{
		repo:       repo,
		dispatcher: dispatcher,
		log:        log.NewHelper(logger),
	}
}

// CreateAlertRule 创建告警规则
func (uc *AlertUsecase) CreateAlertRule(ctx context.Context, rule *AlertRule) (int64, error) {
	return uc.repo.CreateAlertRule(ctx, rule)
}

// UpdateAlertRule 更新告警规则
func (uc *AlertUsecase) UpdateAlertRule(ctx context.Context, rule *AlertRule) error {
	return uc.repo.UpdateAlertRule(ctx, rule)
}

// DeleteAlertRule 删除告警规则
func (uc *AlertUsecase) DeleteAlertRule(ctx context.Context, id int64) error {
	return uc.repo.DeleteAlertRule(ctx, id)
}

// DeleteByTaskID 按任务ID删除规则
func (uc *AlertUsecase) DeleteByTaskID(ctx context.Context, taskId int64) error {
	return uc.repo.DeleteByTaskID(ctx, taskId)
}

// ListAlertRules 获取告警规则列表
func (uc *AlertUsecase) ListAlertRules(ctx context.Context, taskId int64) ([]*AlertRule, error) {
	return uc.repo.ListAllRules(ctx, taskId)
}

// CheckAndAlert 检查并触发告警
func (uc *AlertUsecase) CheckAndAlert(ctx context.Context, taskId int64, taskName string, taskUrl string, result *probe_history.ProbeResult) {
	rules, err := uc.repo.ListRulesByTaskID(ctx, taskId)
	if err != nil {
		uc.log.Errorf("Failed to list alert rules: %v", err)
		return
	}

	for _, rule := range rules {
		if rule.IsEnabled == 0 {
			continue
		}

		shouldAlert := false
		var eventType, reasonMsg string

		switch rule.ConditionType {
		case "failure_rate":
			if result.IsSuccess == 0 {
				shouldAlert = true
				eventType = "probe.failed"
				reasonMsg = fmt.Sprintf("探测失败, 状态码: %d", result.StatusCode)
			}
		case "latency_avg":
			if float64(result.LatencyMs) > rule.Threshold {
				shouldAlert = true
				eventType = "latency.high"
				reasonMsg = fmt.Sprintf("延迟过高: %dms > %.0fms", result.LatencyMs, rule.Threshold)
			}
		case "ssl_expiry":
			if result.SslDays != -1 && float64(result.SslDays) < rule.Threshold {
				shouldAlert = true
				eventType = "ssl.expiring"
				reasonMsg = fmt.Sprintf("SSL证书即将过期: %d天 < %.0f天", result.SslDays, rule.Threshold)
			}
		}

		if shouldAlert {
			uc.dispatchAlert(rule, taskId, taskName, taskUrl, eventType, reasonMsg, result)
		}
	}
}

// dispatchAlert 分发告警事件
func (uc *AlertUsecase) dispatchAlert(rule *AlertRule, taskId int64, taskName, taskUrl, eventType, reasonMsg string, result *probe_history.ProbeResult) {
	event := alertNotify.AlertEvent{
		EventID:   uuid.New().String(),
		EventType: eventType,
		Timestamp: time.Now(),
		Target: alertNotify.TargetInfo{
			ID:      taskId,
			Name:    taskName,
			Type:    "http", // TODO: 从任务获取类型
			Address: taskUrl,
		},
		State: alertNotify.StateInfo{
			Previous: "up",
			Current:  getStateFromResult(result),
		},
		Reason: alertNotify.ReasonInfo{
			ErrorType: eventType,
			Message:   reasonMsg,
		},
		Metrics: alertNotify.Metrics{
			LatencyMs:  result.LatencyMs,
			StatusCode: result.StatusCode,
			SslDays:    result.SslDays,
		},
	}

	// 根据规则配置动态设置通知目标
	uc.configureNotifier(rule, &event)

	uc.log.Infof("Dispatching alert: %s - %s", event.EventID, event.EventType)
	uc.dispatcher.Dispatch(event)
}

// configureNotifier 配置通知器（根据规则的 ChannelConfig）
func (uc *AlertUsecase) configureNotifier(rule *AlertRule, event *alertNotify.AlertEvent) {
	// ChannelConfig 是 JSON 字符串，包含具体配置
	// 这里只是记录日志，实际发送由 Dispatcher 处理
	uc.log.Debugf("Alert channel: %s, config: %s", rule.ChannelType, rule.ChannelConfig)
}

// getStateFromResult 从结果获取状态
func getStateFromResult(result *probe_history.ProbeResult) string {
	if result.IsSuccess == 1 {
		return "up"
	}
	return "down"
}

// ParseChannelConfig 解析通道配置
func ParseChannelConfig(channelType, configJson string) (interface{}, error) {
	switch channelType {
	case "webhook":
		var config alertNotify.WebhookConfig
		if err := json.Unmarshal([]byte(configJson), &config); err != nil {
			return nil, err
		}
		return config, nil
	case "email":
		var config alertNotify.EmailConfig
		if err := json.Unmarshal([]byte(configJson), &config); err != nil {
			return nil, err
		}
		return config, nil
	default:
		return nil, fmt.Errorf("unknown channel type: %s", channelType)
	}
}
