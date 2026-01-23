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

// ==================== DB Models ====================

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

// AlertRuleModel 告警规则表
type AlertRuleModel struct {
	ID            int64   `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	TaskId        int64   `gorm:"column:task_id;not null;index:idx_task" json:"task_id"`
	ConditionType string  `gorm:"column:condition_type;type:varchar(32);not null" json:"condition_type"`
	Threshold     float64 `gorm:"column:threshold;not null" json:"threshold"`
	ChannelType   string  `gorm:"column:channel_type;type:varchar(32);not null" json:"channel_type"`
	ChannelConfig string  `gorm:"column:channel_config;type:json;not null" json:"channel_config"`
	IsEnabled     int     `gorm:"column:is_enabled;type:tinyint;default:1" json:"is_enabled"`
}

func (AlertRuleModel) TableName() string {
	return "alert_rules"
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

// ==================== Repository Methods ====================

func (r *taskRepo) CreateTask(ctx context.Context, t *biz.Task) (int64, error) {
	headers, _ := json.Marshal(t.Headers)
	entity := &TaskModel{
		Name:         t.Name,
		Url:          t.Url,
		Method:       t.Method,
		Headers:      string(headers),
		Body:         t.Body,
		KeywordCheck: t.KeywordCheck,
		CronSpec:     t.CronSpec,
		TimeoutSec:   t.TimeoutSec,
		Status:       1,
	}
	if err := r.data.db.WithContext(ctx).Create(entity).Error; err != nil {
		return 0, err
	}
	return entity.ID, nil
}

func (r *taskRepo) DeleteTask(ctx context.Context, id int64) error {
	return r.data.db.WithContext(ctx).Delete(&TaskModel{}, id).Error
}

func (r *taskRepo) ListAllTasks(ctx context.Context) ([]*biz.Task, error) {
	var entities []TaskModel
	if err := r.data.db.WithContext(ctx).Find(&entities).Error; err != nil {
		return nil, err
	}
	return r.convertTasks(entities), nil
}

func (r *taskRepo) ListActiveTasks(ctx context.Context) ([]*biz.Task, error) {
	var entities []TaskModel
	if err := r.data.db.WithContext(ctx).Where("status = ?", 1).Find(&entities).Error; err != nil {
		return nil, err
	}
	return r.convertTasks(entities), nil
}

func (r *taskRepo) convertTasks(entities []TaskModel) []*biz.Task {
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
	return tasks
}

func (r *taskRepo) SaveProbeResult(ctx context.Context, result *biz.ProbeResult) error {
	entity := &ProbeHistoryModel{
		TaskId:       result.TaskId,
		City:         "Local",
		AgentId:      "agent-local",
		StatusCode:   int(result.StatusCode),
		LatencyMs:    result.LatencyMs,
		ErrorMsg:     result.ErrorMsg,
		IsSuccess:    1,
		TraceDetails: result.TraceDetails,
		SslDays:      int(result.SslDays),
	}

	if result.StatusCode != 200 {
		entity.IsSuccess = 0
	}

	return r.data.db.WithContext(ctx).Create(entity).Error
}

func (r *taskRepo) GetProbeHistory(ctx context.Context, taskId int64) ([]*biz.ProbeResult, error) {
	var entities []ProbeHistoryModel
	if err := r.data.db.WithContext(ctx).Where("task_id = ?", taskId).Order("created_at desc").Limit(50).Find(&entities).Error; err != nil {
		return nil, err
	}

	results := make([]*biz.ProbeResult, 0, len(entities))
	for _, e := range entities {
		results = append(results, &biz.ProbeResult{
			TaskId:       e.TaskId,
			StatusCode:   int32(e.StatusCode),
			LatencyMs:    e.LatencyMs,
			ErrorMsg:     e.ErrorMsg,
			TraceDetails: e.TraceDetails,
			SslDays:      int32(e.SslDays),
			CreatedAt:    e.CreatedAt,
		})
	}
	return results, nil
}
