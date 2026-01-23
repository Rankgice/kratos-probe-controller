// Package task 任务领域 - Domain (UseCase)
package task

import (
	"context"
	"time"

	"kratos-probe-controller/internal/biz/alert"
	"kratos-probe-controller/internal/biz/probe_history"

	"github.com/go-kratos/kratos/v2/log"
)

// AgentClient Agent 远程调用接口
type AgentClient interface {
	DoProbe(ctx context.Context, task *Task) (*probe_history.ProbeResult, error)
}

// TaskUsecase 任务领域业务逻辑
type TaskUsecase struct {
	taskRepo    TaskRepo
	historyUc   *probe_history.ProbeHistoryUsecase
	agentClient AgentClient
	alertUc     *alert.AlertUsecase
	log         *log.Helper
}

// NewTaskUsecase 创建任务 UseCase
func NewTaskUsecase(
	taskRepo TaskRepo,
	historyUc *probe_history.ProbeHistoryUsecase,
	agentClient AgentClient,
	alertUc *alert.AlertUsecase,
	logger log.Logger,
) *TaskUsecase {
	return &TaskUsecase{
		taskRepo:    taskRepo,
		historyUc:   historyUc,
		agentClient: agentClient,
		alertUc:     alertUc,
		log:         log.NewHelper(logger),
	}
}

// CreateTask 创建任务
func (uc *TaskUsecase) CreateTask(ctx context.Context, task *Task) (int64, error) {
	return uc.taskRepo.CreateTask(ctx, task)
}

// DeleteTask 删除任务
func (uc *TaskUsecase) DeleteTask(ctx context.Context, id int64) error {
	return uc.taskRepo.DeleteTask(ctx, id)
}

// ListTasks 获取所有任务列表
func (uc *TaskUsecase) ListTasks(ctx context.Context) ([]*Task, error) {
	return uc.taskRepo.ListAllTasks(ctx)
}

// GetProbeHistory 获取探测历史
func (uc *TaskUsecase) GetProbeHistory(ctx context.Context, taskId int64) ([]*probe_history.ProbeResult, error) {
	return uc.historyUc.GetHistory(ctx, taskId)
}

// ExecuteProbe 执行探测
func (uc *TaskUsecase) ExecuteProbe(ctx context.Context, task *Task) {
	uc.log.Infof("Executing probe for task: %s (%s)", task.Name, task.Url)

	result, err := uc.agentClient.DoProbe(ctx, task)
	if err != nil {
		uc.log.Errorf("Probe failed: %v", err)
		result = &probe_history.ProbeResult{
			TaskId:     task.ID,
			StatusCode: 0,
			LatencyMs:  0,
			ErrorMsg:   err.Error(),
			CreatedAt:  time.Now(),
		}
	}

	uc.historyUc.SaveResult(ctx, result)
	uc.alertUc.CheckAndAlert(ctx, task.ID, task.Name, result)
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
			tasks, err := uc.taskRepo.ListActiveTasks(ctx)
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
