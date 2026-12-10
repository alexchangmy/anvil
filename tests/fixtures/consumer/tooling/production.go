package tooling

import (
	"context"

	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/diagnostics"
	"github.com/alexchangmy/anvil/foundation"
	"github.com/alexchangmy/anvil/health"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/jobs"
	"github.com/alexchangmy/anvil/observability"
)

const ReadinessProvider foundation.ProviderID = "production.readiness"

var ReadinessKey = foundation.NewKey[*health.Registry]("production.readiness")
var DiagnosticsKey = foundation.NewKey[*diagnostics.Runtime]("production.diagnostics")

func ReadinessModule(requires []foundation.ProviderID, probes func(foundation.Resolver) ([]health.Probe, error)) foundation.Module {
	return health.Module(ReadinessProvider, ReadinessKey, health.DefaultConfig(), requires, probes)
}
func DiagnosticsModule() foundation.Module {
	return diagnostics.Module("production.diagnostics", DiagnosticsKey, ReadinessKey, diagnostics.DefaultConfig(), []foundation.ProviderID{ReadinessProvider})
}

var LiveRoute = anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "operations.live", Method: anvilhttp.GET, Access: anvilhttp.Guarded}, anvilhttp.StaticPath("/operations/live"))
var ReadyRoute = anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "operations.ready", Method: anvilhttp.GET, Access: anvilhttp.Guarded}, anvilhttp.StaticPath("/operations/ready"))
var StatusRoute = anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "operations.status", Method: anvilhttp.GET, Access: anvilhttp.Guarded}, anvilhttp.StaticPath("/operations/status"))
var MetricsRoute = anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "operations.metrics", Method: anvilhttp.GET, Access: anvilhttp.Guarded}, anvilhttp.StaticPath("/operations/metrics"))

// OperationalRoutes requires the application's concrete operator guard and
// permission. Maintenance paths are derived from those same route descriptors.
func OperationalRoutes(runtime *diagnostics.Runtime, binding anvilhttp.GuardBinding[models.User], permission auth.Permission[models.User]) ([]anvilhttp.RouteRegistration, []string, error) {
	var registrations []anvilhttp.RouteRegistration
	var paths []string
	for _, item := range []struct {
		route    anvilhttp.Route[anvilhttp.NoPath]
		endpoint diagnostics.Endpoint
	}{
		{LiveRoute, diagnostics.Liveness}, {ReadyRoute, diagnostics.Readiness}, {StatusRoute, diagnostics.Status}, {MetricsRoute, diagnostics.Metrics},
	} {
		protected := anvilhttp.RouteAuthenticated(item.route, binding, anvilhttp.AllOf(anvilhttp.Permissions(permission)))

		path, err := anvilhttp.AuthenticatedRouteURL(protected, anvilhttp.NoPath{})
		if err != nil {
			return nil, nil, err
		}
		registrations = append(registrations, diagnostics.Route(runtime, protected, item.endpoint))
		paths = append(paths, path)
	}
	return registrations, paths, nil
}

func ObservedTask(ctx context.Context, recorder *observability.Recorder, name observability.Name, run func(context.Context) error) error {
	return observability.Observe(observability.WithContext(ctx, recorder), observability.Operation{Kind: observability.Resource, Name: name}, run)
}

// TracedPending captures the current envelope format with optional trace propagation.
// It requires a nonzero trace context and format-3 activation across retained work and readers.
func TracedPending[P any](ctx context.Context, definition jobs.Definition[P], input P) (jobs.Pending[P], error) {
	return definition.Capture(ctx, input, jobs.Options[P]{PropagateTrace: true})
}
