// Package biz 领域层 - Task 业务（Entity + Repo接口 + UseCase）
package biz

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v2/log"
)

// ==================== Entity ====================

// Task 探测任务领域实体
type Task struct {
	ID           int64
	Name         string
	Url          string
	Method       string
	Headers      map[string]string
	Body         string
	KeywordCheck string
	CronSpec     string
	TimeoutSec   int
	Status       int // 1: Enabled, 0: Disabled
}

// ProbeResult 探测结果领域实体
type ProbeResult struct {
	TaskId       int64
	StatusCode   int32
	LatencyMs    int64
	ErrorMsg     string
	TraceDetails string // JSON string
	SslDays      int32
	CreatedAt    time.Time
}

// ==================== Repo Interface ====================

// TaskRepo 任务仓储接口
type TaskRepo interface {
	CreateTask(ctx context.Context, task *Task) (int64, error)
	DeleteTask(ctx context.Context, id int64) error
	ListActiveTasks(ctx context.Context) ([]*Task, error)
	ListAllTasks(ctx context.Context) ([]*Task, error)
}

// ProbeHistoryRepo 探测历史仓储接口
type ProbeHistoryRepo interface {
	SaveProbeResult(ctx context.Context, result *ProbeResult) error
	GetProbeHistory(ctx context.Context, taskId int64) ([]*ProbeResult, error)
}

// AgentClient Agent 远程调用接口
type AgentClient interface {
	DoProbe(ctx context.Context, task *Task) (*ProbeResult, error)
}

// ==================== UseCase ====================

// TaskUsecase 任务领域业务逻辑
type TaskUsecase struct {
	taskRepo    TaskRepo
	historyRepo ProbeHistoryRepo
	agentClient AgentClient
	alertUc     *AlertUsecase
	log         *log.Helper
}

// NewTaskUsecase 创建任务 UseCase
func NewTaskUsecase(taskRepo TaskRepo, historyRepo ProbeHistoryRepo, agentClient AgentClient, alertUc *AlertUsecase, logger log.Logger) *TaskUsecase {
	return &TaskUsecase{
		taskRepo:    taskRepo,
		historyRepo: historyRepo,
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
func (uc *TaskUsecase) GetProbeHistory(ctx context.Context, taskId int64) ([]*ProbeResult, error) {
	return uc.historyRepo.GetProbeHistory(ctx, taskId)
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

	uc.historyRepo.SaveProbeResult(ctx, result)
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
