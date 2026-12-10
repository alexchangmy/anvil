package compilefail

import (
	"github.com/alexchangmy/anvil/foundation"
	"github.com/alexchangmy/anvil/plugin"
)

var _ plugin.ID = foundation.ProviderID("provider")
