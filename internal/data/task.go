// Package data 数据层 - Task 业务
package data

import (
	"context"
	"encoding/json"
	"time"

	"kratos-probe-controller/internal/biz/task"

	"github.com/go-kratos/kratos/v2/log"
)

// ==================== Model ====================

// TaskModel 探测任务表
type TaskModel struct {
	ID           int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Name         string    `gorm:"column:name;type:varchar(128);not null" json:"name"`
	Url          string    `gorm:"column:url;type:varchar(1024);not null" json:"url"`
	Method       string    `gorm:"column:method;type:varchar(16);default:GET" json:"method"`
	Headers      string    `gorm:"column:headers;type:json" json:"headers"`
	Body         string    `gorm:"column:body;type:text" json:"body"`
	KeywordCheck string    `gorm:"column:keyword_check;type:varchar(255);default:''" json:"keyword_check"`
	CronSpec     string    `gorm:"column:cron_spec;type:varchar(64);not null" json:"cron_spec"`
	TimeoutSec   int       `gorm:"column:timeout_sec;default:5" json:"timeout_sec"`
	ExpectedCode int       `gorm:"column:expected_code;default:200" json:"expected_code"`
	Status       int       `gorm:"column:status;type:tinyint;default:1" json:"status"`
	CreatedAt    time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (TaskModel) TableName() string {
	return "tasks"
}

// ==================== Converter ====================

func taskModelToEntity(m *TaskModel) *task.Task {
	var headers map[string]string
	if m.Headers != "" {
		_ = json.Unmarshal([]byte(m.Headers), &headers)
	}
	return &task.Task{
		ID:           m.ID,
		Name:         m.Name,
		Url:          m.Url,
		Method:       m.Method,
		Headers:      headers,
		Body:         m.Body,
		KeywordCheck: m.KeywordCheck,
		CronSpec:     m.CronSpec,
		TimeoutSec:   m.TimeoutSec,
		Status:       m.Status,
	}
}

func taskModelsToEntities(models []TaskModel) []*task.Task {
	tasks := make([]*task.Task, 0, len(models))
	for _, m := range models {
		tasks = append(tasks, taskModelToEntity(&m))
	}
	return tasks
}

func taskEntityToModel(e *task.Task) *TaskModel {
	headers, _ := json.Marshal(e.Headers)
	return &TaskModel{
		ID:           e.ID,
		Name:         e.Name,
		Url:          e.Url,
		Method:       e.Method,
		Headers:      string(headers),
		Body:         e.Body,
		KeywordCheck: e.KeywordCheck,
		CronSpec:     e.CronSpec,
		TimeoutSec:   e.TimeoutSec,
		Status:       e.Status,
	}
}

// ==================== Repository ====================

type taskRepo struct {
	data *Data
	log  *log.Helper
}

// NewTaskRepo 创建任务仓储
func NewTaskRepo(data *Data, logger log.Logger) task.TaskRepo {
	return &taskRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

func (r *taskRepo) CreateTask(ctx context.Context, t *task.Task) (int64, error) {
	model := taskEntityToModel(t)
	model.Status = 1
	if err := r.data.db.WithContext(ctx).Create(model).Error; err != nil {
		return 0, err
	}
	return model.ID, nil
}

func (r *taskRepo) DeleteTask(ctx context.Context, id int64) error {
	return r.data.db.WithContext(ctx).Delete(&TaskModel{}, id).Error
}

func (r *taskRepo) ListAllTasks(ctx context.Context) ([]*task.Task, error) {
	var models []TaskModel
	if err := r.data.db.WithContext(ctx).Find(&models).Error; err != nil {
		return nil, err
	}
	return taskModelsToEntities(models), nil
}

func (r *taskRepo) ListActiveTasks(ctx context.Context) ([]*task.Task, error) {
	var models []TaskModel
	if err := r.data.db.WithContext(ctx).Where("status = ?", 1).Find(&models).Error; err != nil {
		return nil, err
	}
	return taskModelsToEntities(models), nil
}
