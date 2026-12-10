package compilefail

import (
	"context"
	"github.com/alexchangmy/anvil/health"
)

var _ = health.Probe{ID: "database", Check: func(context.Context) bool { return true }}
