// Package biz 领域层 - 任务领域 UseCase
package biz

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v2/log"
)

// TaskUsecase 任务领域业务逻辑
type TaskUsecase struct {
	repo        TaskRepo
	agentClient AgentClient
	alertUc     *AlertUsecase
	log         *log.Helper
}

// NewTaskUsecase 创建任务 UseCase
func NewTaskUsecase(repo TaskRepo, agentClient AgentClient, alertUc *AlertUsecase, logger log.Logger) *TaskUsecase {
	return &TaskUsecase{
		repo:        repo,
		agentClient: agentClient,
		alertUc:     alertUc,
		log:         log.NewHelper(logger),
	}
}

// CreateTask 创建任务
func (uc *TaskUsecase) CreateTask(ctx context.Context, task *Task) (int64, error) {
	return uc.repo.CreateTask(ctx, task)
}

// DeleteTask 删除任务
func (uc *TaskUsecase) DeleteTask(ctx context.Context, id int64) error {
	return uc.repo.DeleteTask(ctx, id)
}

// ListTasks 获取所有任务列表
func (uc *TaskUsecase) ListTasks(ctx context.Context) ([]*Task, error) {
	return uc.repo.ListAllTasks(ctx)
}

// GetProbeHistory 获取探测历史
func (uc *TaskUsecase) GetProbeHistory(ctx context.Context, taskId int64) ([]*ProbeResult, error) {
	return uc.repo.GetProbeHistory(ctx, taskId)
}

// ExecuteProbe 执行探测
func (uc *TaskUsecase) ExecuteProbe(ctx context.Context, task *Task) {
	uc.log.Infof("Executing probe for task: %s (%s)", task.Name, task.Url)

	result, err := uc.agentClient.DoProbe(ctx, task)
	if err != nil {
		uc.log.Errorf("Probe failed: %v", err)
		result = &ProbeResult{
			TaskId:     task.ID,
			StatusCode: 0,
			LatencyMs:  0,
			ErrorMsg:   err.Error(),
			CreatedAt:  time.Now(),
		}
	}

	uc.repo.SaveProbeResult(ctx, result)
	uc.alertUc.CheckAndAlert(ctx, task, result)
}

// StartScheduler 启动调度器
func (uc *TaskUsecase) StartScheduler(ctx context.Context) {
	uc.log.Info("Starting scheduler...")
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			uc.log.Info("Scheduler stopped")
			return
		case <-ticker.C:
			tasks, err := uc.repo.ListActiveTasks(ctx)
			if err != nil {
				uc.log.Errorf("Failed to list tasks: %v", err)
				continue
			}
			for _, task := range tasks {
				go uc.ExecuteProbe(ctx, task)
			}
		}
	}
}
