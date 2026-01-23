// Package probe_history 探测历史领域 - Repo Interface
package probe_history

import "context"

// ProbeHistoryRepo 探测历史仓储接口
type ProbeHistoryRepo interface {
	SaveProbeResult(ctx context.Context, result *ProbeResult) error
	GetProbeHistory(ctx context.Context, taskId int64) ([]*ProbeResult, error)
}
