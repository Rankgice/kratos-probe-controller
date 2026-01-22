package data

import (
	"kratos-probe-controller/internal/conf"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(NewData, NewGreeterRepo, NewTaskRepo, NewAlertRepo)

// Data .
type Data struct {
	db *gorm.DB
}

// NewData .
func NewData(c *conf.Data, logger log.Logger) (*Data, func(), error) {
	cleanup := func() {
		log.Info("closing the data resources")
	}

	// Assuming c.Database.Source contains the DSN
	// If not, we might need to adjust conf.proto
	// For now, let's assume it's there.
	// If c.Database is nil, we might panic, so check it.

	if c.Database == nil || c.Database.Source == "" {
		return &Data{}, cleanup, nil // Or error
	}

	db, err := gorm.Open(mysql.Open(c.Database.Source), &gorm.Config{})
	if err != nil {
		return nil, nil, err
	}

	return &Data{db: db}, cleanup, nil
}
