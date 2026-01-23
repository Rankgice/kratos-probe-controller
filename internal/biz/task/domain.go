// Package task 任务领域 - Domain (UseCase)
package task

import (
	"context"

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
	agentClient AgentClient
	log         *log.Helper
}

// NewTaskUsecase 创建任务 UseCase
func NewTaskUsecase(
	taskRepo TaskRepo,
	agentClient AgentClient,
	logger log.Logger,
) *TaskUsecase {
	return &TaskUsecase{
		taskRepo:    taskRepo,
		agentClient: agentClient,
		log:         log.NewHelper(logger),
	}
}

// CreateTask 创建任务
func (uc *TaskUsecase) CreateTask(ctx context.Context, task *Task) (int64, error) {
	return uc.taskRepo.CreateTask(ctx, task)
}

// UpdateTask 更新任务
func (uc *TaskUsecase) UpdateTask(ctx context.Context, task *Task) error {
	return uc.taskRepo.UpdateTask(ctx, task)
}

// DeleteTask 删除任务
func (uc *TaskUsecase) DeleteTask(ctx context.Context, id int64) error {
	return uc.taskRepo.DeleteTask(ctx, id)
}

// GetTaskByID 获取单个任务
func (uc *TaskUsecase) GetTaskByID(ctx context.Context, id int64) (*Task, error) {
	return uc.taskRepo.GetTaskByID(ctx, id)
}

// ListTasks 获取任务列表（分页+筛选）
func (uc *TaskUsecase) ListTasks(ctx context.Context, query *TaskQuery) ([]*Task, int64, error) {
	return uc.taskRepo.ListTasks(ctx, query)
}

// ListActiveTasks 获取启用的任务列表
func (uc *TaskUsecase) ListActiveTasks(ctx context.Context) ([]*Task, error) {
	return uc.taskRepo.ListActiveTasks(ctx)
}

// ExecuteProbe 执行探测（只负责探测，返回结果）
func (uc *TaskUsecase) ExecuteProbe(ctx context.Context, task *Task) (*probe_history.ProbeResult, error) {
	uc.log.Infof("Executing probe for task: %s (%s)", task.Name, task.Url)
	return uc.agentClient.DoProbe(ctx, task)
}
