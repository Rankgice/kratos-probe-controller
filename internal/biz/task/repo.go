// Package task 任务领域 - Repo Interface
package task

import "context"

// TaskRepo 任务仓储接口
type TaskRepo interface {
	CreateTask(ctx context.Context, task *Task) (int64, error)
	UpdateTask(ctx context.Context, task *Task) error
	DeleteTask(ctx context.Context, id int64) error
	GetTaskByID(ctx context.Context, id int64) (*Task, error)
	ListActiveTasks(ctx context.Context) ([]*Task, error)
	ListTasks(ctx context.Context, query *TaskQuery) ([]*Task, int64, error)
}

// TaskQuery 任务查询条件
type TaskQuery struct {
	Page     int
	PageSize int
	Name     string // 模糊匹配
	Status   int    // -1=全部, 0=停用, 1=启用
}
