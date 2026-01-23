// Package alert 告警领域 - Repo Interface
package alert

import "context"

// AlertRepo 告警仓储接口
type AlertRepo interface {
	ListRulesByTaskID(ctx context.Context, taskID int64) ([]*AlertRule, error)
}
