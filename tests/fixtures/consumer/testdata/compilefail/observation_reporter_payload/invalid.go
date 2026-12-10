package compilefail

import (
	"context"
	"github.com/alexchangmy/anvil/observability"
)

var _, _ = observability.New(observability.DefaultConfig(), func(context.Context, error) error { return nil })
