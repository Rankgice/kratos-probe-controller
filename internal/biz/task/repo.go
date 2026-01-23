// Package task 任务领域 - Repo Interface
package task

import "context"

// TaskRepo 任务仓储接口
type TaskRepo interface {
	CreateTask(ctx context.Context, task *Task) (int64, error)
	DeleteTask(ctx context.Context, id int64) error
	ListActiveTasks(ctx context.Context) ([]*Task, error)
	ListAllTasks(ctx context.Context) ([]*Task, error)
}
