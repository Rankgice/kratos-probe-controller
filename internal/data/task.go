// Package data 数据层 - Task 业务
package data

import (
	"context"
	"encoding/json"
	"time"

	"kratos-probe-controller/internal/biz"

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

// ProbeHistoryModel 探测历史记录表
type ProbeHistoryModel struct {
	ID           int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	TaskId       int64     `gorm:"column:task_id;not null;index:idx_task_time" json:"task_id"`
	City         string    `gorm:"column:city;type:varchar(64);not null" json:"city"`
	AgentId      string    `gorm:"column:agent_id;type:varchar(128);not null" json:"agent_id"`
	StatusCode   int       `gorm:"column:status_code;not null" json:"status_code"`
	LatencyMs    int64     `gorm:"column:latency_ms;not null" json:"latency_ms"`
	ErrorMsg     string    `gorm:"column:error_msg;type:varchar(512);default:''" json:"error_msg"`
	IsSuccess    int       `gorm:"column:is_success;type:tinyint;not null" json:"is_success"`
	TraceDetails string    `gorm:"column:trace_details;type:json;default:null" json:"trace_details"`
	SslDays      int       `gorm:"column:ssl_days" json:"ssl_days"`
	CreatedAt    time.Time `gorm:"column:created_at;autoCreateTime;index:idx_task_time" json:"created_at"`
}

func (ProbeHistoryModel) TableName() string {
	return "probe_history"
}

// ==================== Converter ====================

func taskModelToEntity(m *TaskModel) *biz.Task {
	var headers map[string]string
	if m.Headers != "" {
		_ = json.Unmarshal([]byte(m.Headers), &headers)
	}
	return &biz.Task{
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

func taskModelsToEntities(models []TaskModel) []*biz.Task {
	tasks := make([]*biz.Task, 0, len(models))
	for _, m := range models {
		tasks = append(tasks, taskModelToEntity(&m))
	}
	return tasks
}

func taskEntityToModel(e *biz.Task) *TaskModel {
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

func probeHistoryModelToEntity(m *ProbeHistoryModel) *biz.ProbeResult {
	return &biz.ProbeResult{
		TaskId:       m.TaskId,
		StatusCode:   int32(m.StatusCode),
		LatencyMs:    m.LatencyMs,
		ErrorMsg:     m.ErrorMsg,
		TraceDetails: m.TraceDetails,
		SslDays:      int32(m.SslDays),
		CreatedAt:    m.CreatedAt,
	}
}

func probeHistoryModelsToEntities(models []ProbeHistoryModel) []*biz.ProbeResult {
	results := make([]*biz.ProbeResult, 0, len(models))
	for _, m := range models {
		results = append(results, probeHistoryModelToEntity(&m))
	}
	return results
}

func probeResultToHistoryModel(e *biz.ProbeResult) *ProbeHistoryModel {
	isSuccess := 1
	if e.StatusCode != 200 {
		isSuccess = 0
	}
	return &ProbeHistoryModel{
		TaskId:       e.TaskId,
		City:         "Local",
		AgentId:      "agent-local",
		StatusCode:   int(e.StatusCode),
		LatencyMs:    e.LatencyMs,
		ErrorMsg:     e.ErrorMsg,
		IsSuccess:    isSuccess,
		TraceDetails: e.TraceDetails,
		SslDays:      int(e.SslDays),
	}
}

// ==================== Repository ====================

type taskRepo struct {
	data *Data
	log  *log.Helper
}

// NewTaskRepo 创建任务仓储
func NewTaskRepo(data *Data, logger log.Logger) biz.TaskRepo {
	return &taskRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

func (r *taskRepo) CreateTask(ctx context.Context, task *biz.Task) (int64, error) {
	model := taskEntityToModel(task)
	model.Status = 1
	if err := r.data.db.WithContext(ctx).Create(model).Error; err != nil {
		return 0, err
	}
	return model.ID, nil
}

func (r *taskRepo) DeleteTask(ctx context.Context, id int64) error {
	return r.data.db.WithContext(ctx).Delete(&TaskModel{}, id).Error
}

func (r *taskRepo) ListAllTasks(ctx context.Context) ([]*biz.Task, error) {
	var models []TaskModel
	if err := r.data.db.WithContext(ctx).Find(&models).Error; err != nil {
		return nil, err
	}
	return taskModelsToEntities(models), nil
}

func (r *taskRepo) ListActiveTasks(ctx context.Context) ([]*biz.Task, error) {
	var models []TaskModel
	if err := r.data.db.WithContext(ctx).Where("status = ?", 1).Find(&models).Error; err != nil {
		return nil, err
	}
	return taskModelsToEntities(models), nil
}

func (r *taskRepo) SaveProbeResult(ctx context.Context, result *biz.ProbeResult) error {
	model := probeResultToHistoryModel(result)
	return r.data.db.WithContext(ctx).Create(model).Error
}

func (r *taskRepo) GetProbeHistory(ctx context.Context, taskId int64) ([]*biz.ProbeResult, error) {
	var models []ProbeHistoryModel
	if err := r.data.db.WithContext(ctx).
		Where("task_id = ?", taskId).
		Order("created_at desc").
		Limit(50).
		Find(&models).Error; err != nil {
		return nil, err
	}
	return probeHistoryModelsToEntities(models), nil
}
