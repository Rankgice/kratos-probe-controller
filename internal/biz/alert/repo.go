// Package alert 告警领域 - Repo Interface
package alert

import "context"

// AlertRepo 告警仓储接口
type AlertRepo interface {
	CreateAlertRule(ctx context.Context, rule *AlertRule) (int64, error)
	UpdateAlertRule(ctx context.Context, rule *AlertRule) error
	DeleteAlertRule(ctx context.Context, id int64) error
	DeleteByTaskID(ctx context.Context, taskId int64) error
	ListRulesByTaskID(ctx context.Context, taskID int64) ([]*AlertRule, error)
	ListAllRules(ctx context.Context, taskId int64) ([]*AlertRule, error)
}
