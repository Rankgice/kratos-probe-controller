// Package biz 领域层 - 告警领域 UseCase
package biz

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"
)

// AlertUsecase 告警领域业务逻辑
type AlertUsecase struct {
	repo AlertRepo
	log  *log.Helper
}

// NewAlertUsecase 创建告警 UseCase
func NewAlertUsecase(repo AlertRepo, logger log.Logger) *AlertUsecase {
	return &AlertUsecase{repo: repo, log: log.NewHelper(logger)}
}

// CheckAndAlert 检查并触发告警
func (uc *AlertUsecase) CheckAndAlert(ctx context.Context, task *Task, result *ProbeResult) {
	rules, err := uc.repo.ListRulesByTaskID(ctx, task.ID)
	if err != nil {
		uc.log.Errorf("Failed to list alert rules: %v", err)
		return
	}

	for _, rule := range rules {
		if rule.IsEnabled == 0 {
			continue
		}

		shouldAlert := false
		switch rule.ConditionType {
		case "failure_rate":
			if result.StatusCode != 200 {
				shouldAlert = true
			}
		case "latency_avg":
			if float64(result.LatencyMs) > rule.Threshold {
				shouldAlert = true
			}
		case "ssl_expiry":
			if result.SslDays != -1 && float64(result.SslDays) < rule.Threshold {
				shouldAlert = true
			}
		}

		if shouldAlert {
			uc.SendAlert(ctx, rule, task, result)
		}
	}
}

// SendAlert 发送告警通知
func (uc *AlertUsecase) SendAlert(ctx context.Context, rule *AlertRule, task *Task, result *ProbeResult) {
	uc.log.Infof("ALERT TRIGGERED! Task: %s, Rule: %s, Value: %v", task.Name, rule.ConditionType, result)
	// TODO: 实现 webhook/email 发送
}
