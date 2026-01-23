// Package data 数据层 - Alert 业务
package data

import (
	"context"

	"kratos-probe-controller/internal/biz/alert"

	"github.com/go-kratos/kratos/v2/log"
)

// ==================== Model ====================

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

// ==================== Converter ====================

func alertRuleModelToEntity(m *AlertRuleModel) *alert.AlertRule {
	return &alert.AlertRule{
		ID:            m.ID,
		TaskId:        m.TaskId,
		ConditionType: m.ConditionType,
		Threshold:     m.Threshold,
		ChannelType:   m.ChannelType,
		ChannelConfig: m.ChannelConfig,
		IsEnabled:     m.IsEnabled,
	}
}

func alertRuleModelsToEntities(models []AlertRuleModel) []*alert.AlertRule {
	rules := make([]*alert.AlertRule, 0, len(models))
	for _, m := range models {
		rules = append(rules, alertRuleModelToEntity(&m))
	}
	return rules
}

func alertRuleEntityToModel(e *alert.AlertRule) *AlertRuleModel {
	return &AlertRuleModel{
		ID:            e.ID,
		TaskId:        e.TaskId,
		ConditionType: e.ConditionType,
		Threshold:     e.Threshold,
		ChannelType:   e.ChannelType,
		ChannelConfig: e.ChannelConfig,
		IsEnabled:     e.IsEnabled,
	}
}

// ==================== Repository ====================

type alertRepo struct {
	data *Data
	log  *log.Helper
}

// NewAlertRepo 创建告警仓储
func NewAlertRepo(data *Data, logger log.Logger) alert.AlertRepo {
	return &alertRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

func (r *alertRepo) CreateAlertRule(ctx context.Context, rule *alert.AlertRule) (int64, error) {
	model := alertRuleEntityToModel(rule)
	model.IsEnabled = 1
	if err := r.data.db.WithContext(ctx).Create(model).Error; err != nil {
		return 0, err
	}
	return model.ID, nil
}

func (r *alertRepo) UpdateAlertRule(ctx context.Context, rule *alert.AlertRule) error {
	return r.data.db.WithContext(ctx).Model(&AlertRuleModel{}).Where("id = ?", rule.ID).Updates(map[string]interface{}{
		"condition_type": rule.ConditionType,
		"threshold":      rule.Threshold,
		"channel_type":   rule.ChannelType,
		"channel_config": rule.ChannelConfig,
		"is_enabled":     rule.IsEnabled,
	}).Error
}

func (r *alertRepo) DeleteAlertRule(ctx context.Context, id int64) error {
	return r.data.db.WithContext(ctx).Delete(&AlertRuleModel{}, id).Error
}

func (r *alertRepo) DeleteByTaskID(ctx context.Context, taskId int64) error {
	return r.data.db.WithContext(ctx).Where("task_id = ?", taskId).Delete(&AlertRuleModel{}).Error
}

func (r *alertRepo) ListRulesByTaskID(ctx context.Context, taskID int64) ([]*alert.AlertRule, error) {
	var models []AlertRuleModel
	if err := r.data.db.WithContext(ctx).Where("task_id = ? AND is_enabled = 1", taskID).Find(&models).Error; err != nil {
		return nil, err
	}
	return alertRuleModelsToEntities(models), nil
}

func (r *alertRepo) ListAllRules(ctx context.Context, taskId int64) ([]*alert.AlertRule, error) {
	var models []AlertRuleModel
	db := r.data.db.WithContext(ctx)
	if taskId > 0 {
		db = db.Where("task_id = ?", taskId)
	}
	if err := db.Find(&models).Error; err != nil {
		return nil, err
	}
	return alertRuleModelsToEntities(models), nil
}
