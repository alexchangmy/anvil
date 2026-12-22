package anvil_test

import (
	"context"

	"github.com/alexchangmy/anvil/application"
	"github.com/alexchangmy/anvil/diagnostics"
	"github.com/alexchangmy/anvil/foundation"
	"github.com/alexchangmy/anvil/telemetry"
)

// Pin the configured surface alongside the source-owned API discovery inventory.
var (
	_ func(*application.Builder, foundation.Key[*diagnostics.Runtime]) *application.Builder = (*application.Builder).TelemetryReadiness
	_ func(application.Services) (*telemetry.Engine, error)                                 = application.Services.Telemetry
	_ foundation.Key[*telemetry.Engine]                                                     = application.TelemetryKey
	_ foundation.ProviderID                                                                 = application.TelemetryProvider
	_ application.TelemetrySettings                                                         = application.FeatureSettings{}.Telemetry
	_ func(*telemetry.Engine, context.Context) error                                        = (*telemetry.Engine).Close
)
