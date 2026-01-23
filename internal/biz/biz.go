// Package biz 领域层 - Wire Provider Set
package biz

import (
	"kratos-probe-controller/internal/biz/alert"
	"kratos-probe-controller/internal/biz/probe_history"
	"kratos-probe-controller/internal/biz/task"

	"github.com/google/wire"
)

// ProviderSet is biz providers.
var ProviderSet = wire.NewSet(
	task.NewTaskUsecase,
	probe_history.NewProbeHistoryUsecase,
	alert.NewAlertUsecase,
)
