package compilefail

import (
	"context"
	"github.com/alexchangmy/anvil/observability"
)

var _ = observability.Config{TraceExporters: []observability.TraceExporter{func(context.Context, observability.ErrorReport) error { return nil }}}
