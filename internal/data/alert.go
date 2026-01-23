package data

import (
	"context"

	"kratos-probe-controller/internal/biz"

	"github.com/go-kratos/kratos/v2/log"
)

type alertRepo struct {
	data *Data
	log  *log.Helper
}

func NewAlertRepo(data *Data, logger log.Logger) biz.AlertRepo {
	return &alertRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

// AlertRuleModel 已在 task.go 中定义

func (r *alertRepo) ListRulesByTaskID(ctx context.Context, taskID int64) ([]*biz.AlertRule, error) {
	var entities []AlertRuleModel
	if err := r.data.db.WithContext(ctx).Where("task_id = ?", taskID).Find(&entities).Error; err != nil {
		return nil, err
	}

	rules := make([]*biz.AlertRule, 0, len(entities))
	for _, e := range entities {
		rules = append(rules, &biz.AlertRule{
			ID:            e.ID,
			TaskId:        e.TaskId,
			ConditionType: e.ConditionType,
			Threshold:     e.Threshold,
			ChannelType:   e.ChannelType,
			ChannelConfig: e.ChannelConfig,
			IsEnabled:     e.IsEnabled,
		})
	}
	return rules, nil
}
