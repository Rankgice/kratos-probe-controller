package biz

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"
)

type AlertRule struct {
	ID            int64
	TaskId        int64
	ConditionType string // failure_rate, latency_avg, ssl_expiry
	Threshold     float64
	ChannelType   string // webhook, email
	ChannelConfig string // JSON
	IsEnabled     int
}

type AlertRepo interface {
	ListRulesByTaskID(ctx context.Context, taskID int64) ([]*AlertRule, error)
}

type AlertUsecase struct {
	repo AlertRepo
	log  *log.Helper
}

func NewAlertUsecase(repo AlertRepo, logger log.Logger) *AlertUsecase {
	return &AlertUsecase{repo: repo, log: log.NewHelper(logger)}
}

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
			// Need historical data for rate, but for now let's say if status != 200
			// In a real implementation, we would query the last N results
			if result.StatusCode != 200 {
				shouldAlert = true // Simplified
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

func (uc *AlertUsecase) SendAlert(ctx context.Context, rule *AlertRule, task *Task, result *ProbeResult) {
	uc.log.Infof("ALERT TRIGGERED! Task: %s, Rule: %s, Value: %v", task.Name, rule.ConditionType, result)
	// Implementation of webhook/email sending
}
