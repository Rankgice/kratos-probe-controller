// Package data 数据层 - 数据源初始化和 Wire Provider Set
package data

import (
	"kratos-probe-controller/internal/conf"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(NewData, NewTaskRepo, NewProbeHistoryRepo, NewAlertRepo, NewAgentRepo)

// Data 数据源
type Data struct {
	db *gorm.DB
}

// NewData 初始化数据源
func NewData(c *conf.Data, logger log.Logger) (*Data, func(), error) {
	cleanup := func() {
		log.Info("closing the data resources")
	}

	if c.Database == nil || c.Database.Source == "" {
		return &Data{}, cleanup, nil
	}

	db, err := gorm.Open(mysql.Open(c.Database.Source), &gorm.Config{})
	if err != nil {
		return nil, nil, err
	}

	// Auto Migration
	if err := db.AutoMigrate(&TaskModel{}, &AlertRuleModel{}, &ProbeHistoryModel{}); err != nil {
		return nil, nil, err
	}

	return &Data{db: db}, cleanup, nil
}
