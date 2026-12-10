package compilefail

import "github.com/alexchangmy/anvil/health"

var dynamic string
var _ = health.Probe{ID: dynamic}
