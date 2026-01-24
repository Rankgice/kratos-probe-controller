// Package data 数据层 - ProbeHistory 业务
package data

import (
	"context"
	"time"

	"kratos-probe-controller/internal/biz/probe_history"

	"github.com/go-kratos/kratos/v2/log"
)

// ==================== Model ====================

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

// ProbeHistoryWithTask 带任务名称的探测历史（连表查询结果）
type ProbeHistoryWithTask struct {
	ProbeHistoryModel
	TaskName string `gorm:"column:task_name"`
}

// ==================== Converter ====================

func probeHistoryModelToEntity(m *ProbeHistoryModel) *probe_history.ProbeResult {
	return &probe_history.ProbeResult{
		ID:           m.ID,
		TaskId:       m.TaskId,
		StatusCode:   int32(m.StatusCode),
		LatencyMs:    m.LatencyMs,
		ErrorMsg:     m.ErrorMsg,
		IsSuccess:    m.IsSuccess,
		TraceDetails: m.TraceDetails,
		SslDays:      int32(m.SslDays),
		CreatedAt:    m.CreatedAt,
	}
}

func probeHistoryWithTaskToEntity(m *ProbeHistoryWithTask) *probe_history.ProbeResult {
	return &probe_history.ProbeResult{
		ID:           m.ID,
		TaskId:       m.TaskId,
		TaskName:     m.TaskName,
		StatusCode:   int32(m.StatusCode),
		LatencyMs:    m.LatencyMs,
		ErrorMsg:     m.ErrorMsg,
		IsSuccess:    m.IsSuccess,
		TraceDetails: m.TraceDetails,
		SslDays:      int32(m.SslDays),
		CreatedAt:    m.CreatedAt,
	}
}

func probeHistoryWithTaskToEntities(models []ProbeHistoryWithTask) []*probe_history.ProbeResult {
	results := make([]*probe_history.ProbeResult, 0, len(models))
	for _, m := range models {
		results = append(results, probeHistoryWithTaskToEntity(&m))
	}
	return results
}

func probeResultToHistoryModel(e *probe_history.ProbeResult) *ProbeHistoryModel {
	isSuccess := e.IsSuccess
	if isSuccess == 0 && e.StatusCode >= 200 && e.StatusCode < 300 {
		isSuccess = 1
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

type probeHistoryRepo struct {
	data *Data
	log  *log.Helper
}

// NewProbeHistoryRepo 创建探测历史仓储
func NewProbeHistoryRepo(data *Data, logger log.Logger) probe_history.ProbeHistoryRepo {
	return &probeHistoryRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

func (r *probeHistoryRepo) SaveProbeResult(ctx context.Context, result *probe_history.ProbeResult) error {
	model := probeResultToHistoryModel(result)
	return r.data.db.WithContext(ctx).Create(model).Error
}

func (r *probeHistoryRepo) GetProbeHistory(ctx context.Context, query *probe_history.HistoryQuery) ([]*probe_history.ProbeResult, int64, error) {
	var models []ProbeHistoryWithTask
	var total int64

	// 使用连表查询获取任务名称
	db := r.data.db.WithContext(ctx).
		Table("probe_history").
		Select("probe_history.*, tasks.name as task_name").
		Joins("LEFT JOIN tasks ON probe_history.task_id = tasks.id")

	// 筛选条件
	if query.TaskId > 0 {
		db = db.Where("probe_history.task_id = ?", query.TaskId)
	}
	if query.Status >= 0 {
		db = db.Where("probe_history.is_success = ?", query.Status)
	}
	if query.StartTime != nil {
		db = db.Where("probe_history.created_at >= ?", query.StartTime)
	}
	if query.EndTime != nil {
		db = db.Where("probe_history.created_at <= ?", query.EndTime)
	}

	// 获取总数（不含 Join 以提高性能）
	countDb := r.data.db.WithContext(ctx).Model(&ProbeHistoryModel{})
	if query.TaskId > 0 {
		countDb = countDb.Where("task_id = ?", query.TaskId)
	}
	if query.Status >= 0 {
		countDb = countDb.Where("is_success = ?", query.Status)
	}
	if query.StartTime != nil {
		countDb = countDb.Where("created_at >= ?", query.StartTime)
	}
	if query.EndTime != nil {
		countDb = countDb.Where("created_at <= ?", query.EndTime)
	}
	if err := countDb.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页
	if query.Page > 0 && query.PageSize > 0 {
		offset := (query.Page - 1) * query.PageSize
		db = db.Offset(offset).Limit(query.PageSize)
	}

	if err := db.Order("probe_history.created_at DESC").Find(&models).Error; err != nil {
		return nil, 0, err
	}

	return probeHistoryWithTaskToEntities(models), total, nil
}

func (r *probeHistoryRepo) DeleteByTaskID(ctx context.Context, taskId int64) error {
	return r.data.db.WithContext(ctx).Where("task_id = ?", taskId).Delete(&ProbeHistoryModel{}).Error
}
