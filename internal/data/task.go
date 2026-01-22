package data

import (
	"context"
	"encoding/json"
	"time"

	"kratos-probe-controller/internal/biz"

	"github.com/go-kratos/kratos/v2/log"
)

type taskRepo struct {
	data *Data
	log  *log.Helper
}

func NewTaskRepo(data *Data, logger log.Logger) biz.TaskRepo {
	return &taskRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

// DB Models
type TaskEntity struct {
	ID           int64 `gorm:"primaryKey"`
	Name         string
	Url          string
	Method       string
	Headers      string // JSON
	Body         string
	KeywordCheck string
	CronSpec     string
	TimeoutSec   int
	Status       int
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (TaskEntity) TableName() string {
	return "tasks"
}

type ProbeHistoryEntity struct {
	ID           int64 `gorm:"primaryKey"`
	TaskId       int64
	City         string
	AgentId      string
	StatusCode   int
	LatencyMs    int64
	ErrorMsg     string
	IsSuccess    int
	TraceDetails string // JSON
	SslDays      int
	CreatedAt    time.Time
}

func (ProbeHistoryEntity) TableName() string {
	return "probe_history"
}

func (r *taskRepo) ListActiveTasks(ctx context.Context) ([]*biz.Task, error) {
	var entities []TaskEntity
	// Status 1 = Active
	if err := r.data.db.WithContext(ctx).Where("status = ?", 1).Find(&entities).Error; err != nil {
		return nil, err
	}

	tasks := make([]*biz.Task, 0, len(entities))
	for _, e := range entities {
		var headers map[string]string
		if e.Headers != "" {
			_ = json.Unmarshal([]byte(e.Headers), &headers)
		}
		tasks = append(tasks, &biz.Task{
			ID:           e.ID,
			Name:         e.Name,
			Url:          e.Url,
			Method:       e.Method,
			Headers:      headers,
			Body:         e.Body,
			KeywordCheck: e.KeywordCheck,
			CronSpec:     e.CronSpec,
			TimeoutSec:   e.TimeoutSec,
			Status:       e.Status,
		})
	}
	return tasks, nil
}

func (r *taskRepo) SaveProbeResult(ctx context.Context, result *biz.ProbeResult) error {
	entity := &ProbeHistoryEntity{
		TaskId:       result.TaskId,
		City:         "Local", // TODO
		AgentId:      "agent-local",
		StatusCode:   int(result.StatusCode),
		LatencyMs:    result.LatencyMs,
		ErrorMsg:     result.ErrorMsg,
		IsSuccess:    1, // Logic to determine success
		TraceDetails: result.TraceDetails,
		SslDays:      int(result.SslDays),
		CreatedAt:    time.Now(),
	}

	if result.StatusCode != 200 {
		entity.IsSuccess = 0
	}

	return r.data.db.WithContext(ctx).Create(entity).Error
}
