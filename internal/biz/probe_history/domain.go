// Package probe_history 探测历史领域 - Domain (UseCase)
package probe_history

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"
)

// ProbeHistoryUsecase 探测历史领域业务逻辑
type ProbeHistoryUsecase struct {
	repo ProbeHistoryRepo
	log  *log.Helper
}

// NewProbeHistoryUsecase 创建探测历史 UseCase
func NewProbeHistoryUsecase(repo ProbeHistoryRepo, logger log.Logger) *ProbeHistoryUsecase {
	return &ProbeHistoryUsecase{
		repo: repo,
		log:  log.NewHelper(logger),
	}
}

// SaveResult 保存探测结果
func (uc *ProbeHistoryUsecase) SaveResult(ctx context.Context, result *ProbeResult) error {
	return uc.repo.SaveProbeResult(ctx, result)
}

// GetHistory 获取探测历史（分页+筛选）
func (uc *ProbeHistoryUsecase) GetHistory(ctx context.Context, query *HistoryQuery) ([]*ProbeResult, int64, error) {
	return uc.repo.GetProbeHistory(ctx, query)
}

// DeleteByTaskID 按任务ID删除历史
func (uc *ProbeHistoryUsecase) DeleteByTaskID(ctx context.Context, taskId int64) error {
	return uc.repo.DeleteByTaskID(ctx, taskId)
}
