// Package biz 领域层 - Repository 接口定义
package biz

import "context"

// TaskRepo 任务仓储接口
type TaskRepo interface {
	CreateTask(ctx context.Context, task *Task) (int64, error)
	DeleteTask(ctx context.Context, id int64) error
	ListActiveTasks(ctx context.Context) ([]*Task, error)
	ListAllTasks(ctx context.Context) ([]*Task, error)
	SaveProbeResult(ctx context.Context, result *ProbeResult) error
	GetProbeHistory(ctx context.Context, taskId int64) ([]*ProbeResult, error)
}

// AlertRepo 告警仓储接口
type AlertRepo interface {
	ListRulesByTaskID(ctx context.Context, taskID int64) ([]*AlertRule, error)
}

// AgentClient Agent 远程调用接口
type AgentClient interface {
	DoProbe(ctx context.Context, task *Task) (*ProbeResult, error)
}
