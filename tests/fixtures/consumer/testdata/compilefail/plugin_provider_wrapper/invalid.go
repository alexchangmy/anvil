package compilefail

import "github.com/alexchangmy/anvil/foundation"

var _ = foundation.NewBuilder().RegisterPlugin(foundation.Module{Name: "legacy"})
