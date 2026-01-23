// Package probe_history 探测历史领域 - Repo Interface
package probe_history

import (
	"context"
	"time"
)

// ProbeHistoryRepo 探测历史仓储接口
type ProbeHistoryRepo interface {
	SaveProbeResult(ctx context.Context, result *ProbeResult) error
	GetProbeHistory(ctx context.Context, query *HistoryQuery) ([]*ProbeResult, int64, error)
	DeleteByTaskID(ctx context.Context, taskId int64) error
}

// HistoryQuery 历史查询条件
type HistoryQuery struct {
	TaskId    int64
	Status    int // -1=全部, 0=失败, 1=成功
	Page      int
	PageSize  int
	StartTime *time.Time
	EndTime   *time.Time
}

// ProbeResultWithTask 带任务名称的探测结果
type ProbeResultWithTask struct {
	ProbeResult
	TaskName string
}
