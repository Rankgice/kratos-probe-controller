package alert

import (
	"github.com/google/wire"
)

// ProviderSet is alert providers.
var ProviderSet = wire.NewSet(
	NewDispatcher,
	NewEmailNotifier,
	NewNotifierManager,
	NewWebhookNotifier,
)
