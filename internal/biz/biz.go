// Package biz 领域层 - Wire Provider Set
package biz

import "github.com/google/wire"

// ProviderSet is biz providers.
var ProviderSet = wire.NewSet(NewTaskUsecase, NewAlertUsecase)
