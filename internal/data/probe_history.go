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

func probeHistoryModelsToEntities(models []ProbeHistoryModel) []*probe_history.ProbeResult {
	results := make([]*probe_history.ProbeResult, 0, len(models))
	for _, m := range models {
		results = append(results, probeHistoryModelToEntity(&m))
	}
	return results
}

func probeResultToHistoryModel(e *probe_history.ProbeResult) *ProbeHistoryModel {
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
	var models []ProbeHistoryModel
	var total int64

	db := r.data.db.WithContext(ctx).Model(&ProbeHistoryModel{})

	// 筛选条件
	if query.TaskId > 0 {
		db = db.Where("task_id = ?", query.TaskId)
	}
	if query.Status >= 0 {
		db = db.Where("is_success = ?", query.Status)
	}
	if query.StartTime != nil {
		db = db.Where("created_at >= ?", query.StartTime)
	}
	if query.EndTime != nil {
		db = db.Where("created_at <= ?", query.EndTime)
	}

	// 获取总数
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页
	if query.Page > 0 && query.PageSize > 0 {
		offset := (query.Page - 1) * query.PageSize
		db = db.Offset(offset).Limit(query.PageSize)
	}

	if err := db.Order("created_at DESC").Find(&models).Error; err != nil {
		return nil, 0, err
	}

	return probeHistoryModelsToEntities(models), total, nil
}

func (r *probeHistoryRepo) DeleteByTaskID(ctx context.Context, taskId int64) error {
	return r.data.db.WithContext(ctx).Where("task_id = ?", taskId).Delete(&ProbeHistoryModel{}).Error
}
