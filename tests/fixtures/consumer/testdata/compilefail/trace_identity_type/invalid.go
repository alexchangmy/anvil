package compilefail

import "github.com/alexchangmy/anvil/tracing"

var _ tracing.TraceID = tracing.SpanID{}
